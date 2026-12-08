// Command gateway is the entrypoint for the AI Gateway server.
//
// It boots configuration, datastores, the provider registry, and the
// Anthropic-compatible HTTP API. See AGENTS.md and ARCHITECTURE.md for the
// overall design.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	v1 "github.com/prasanga/ai-gateway/internal/api/v1"
	"github.com/prasanga/ai-gateway/internal/api/v1/core"
	"github.com/prasanga/ai-gateway/internal/cache"
	"github.com/prasanga/ai-gateway/internal/config"
	"github.com/prasanga/ai-gateway/internal/database"
	"github.com/prasanga/ai-gateway/internal/migrate"
	"github.com/prasanga/ai-gateway/internal/observability"
	"github.com/prasanga/ai-gateway/internal/payment"
	"github.com/prasanga/ai-gateway/internal/payment/khalti"
	"github.com/prasanga/ai-gateway/internal/payment/oxapay"
	"github.com/prasanga/ai-gateway/internal/pipeline"
	"github.com/prasanga/ai-gateway/internal/provider/anthropic"
	"github.com/prasanga/ai-gateway/internal/provider/openai"
	"github.com/prasanga/ai-gateway/internal/provider/registry"
	"github.com/prasanga/ai-gateway/internal/queue"
	"github.com/prasanga/ai-gateway/internal/store"
	"github.com/prasanga/ai-gateway/internal/worker/analytics"
	"github.com/prasanga/ai-gateway/internal/worker/mail"
	paymentsworker "github.com/prasanga/ai-gateway/internal/worker/payments"
	plansworker "github.com/prasanga/ai-gateway/internal/worker/plans"
	"github.com/prasanga/ai-gateway/pkg/auth"
	"github.com/prasanga/ai-gateway/pkg/logx"
	"github.com/prasanga/ai-gateway/pkg/upstash"
	"github.com/prasanga/ai-gateway/pkg/version"
	"github.com/prasanga/ai-gateway/pkg/vision"
)

// queueAdapter bridges the concrete *queue.Queue to the core.JobQueue port. The
// two Job interfaces are structurally identical, so a core.Job value satisfies
// queue.Job and forwards unchanged.
type queueAdapter struct{ q *queue.Queue }

func (a queueAdapter) Publish(job core.Job) bool { return a.q.Publish(job) }

// runMigrate applies the embedded database migrations and exits. It connects to
// the direct (non-pooled) endpoint, which is the correct target for DDL.
func runMigrate(ctx context.Context, cfg config.Config, args []string) {
	dsn := cfg.DatabaseURL
	if dsn == "" {
		dsn = cfg.AppDatabaseURL()
	}
	db, err := database.New(ctx, database.DefaultConfig(dsn))
	if err != nil {
		log.Fatalf("migrate: %v", err)
	}
	defer db.Close()

	cmd := "up"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "up":
		if err := migrate.Up(ctx, db.Pool); err != nil {
			log.Fatalf("migrate: %v", err)
		}
		log.Println("migrate: up to date")
	case "down":
		if err := migrate.Down(ctx, db.Pool); err != nil {
			log.Fatalf("migrate: %v", err)
		}
		log.Println("migrate: rolled back one migration")
	case "status":
		out, err := migrate.Status(ctx, db.Pool)
		if err != nil {
			log.Fatalf("migrate: %v", err)
		}
		fmt.Print(out)
	default:
		log.Fatalf("migrate: unknown command %q (use up|down|status)", cmd)
	}
}

func main() {
	ctx := context.Background()
	cfg := config.Load()
	logger := logx.New(cfg.Env)

	// `gateway migrate [up|down|status]` applies the embedded schema and exits.
	// Runs against the direct endpoint; no psql or shell script required.
	if len(os.Args) > 1 && os.Args[1] == "migrate" {
		runMigrate(ctx, cfg, os.Args[2:])
		return
	}

	// Initialize OpenTelemetry tracing
	shutdownTracer := observability.InitTracer("ai-gateway", cfg.Env)
	defer func() {
		if err := shutdownTracer(context.Background()); err != nil {
			log.Printf("failed to shutdown tracer: %v", err)
		}
	}()
	log.Println("ai-gateway: tracing initialized")

	v := version.Get()
	logger.Info("ai-gateway: starting", "version", v.Version, "commit", v.Commit)

	// Postgres (Neon). Prefer the pooled endpoint for the stateless API server.
	dbCfg := database.DefaultConfig(cfg.AppDatabaseURL())
	if cfg.DBMaxConns > 0 {
		dbCfg.MaxConns = cfg.DBMaxConns
	}
	if cfg.DBMinConns > 0 {
		dbCfg.MinConns = cfg.DBMinConns
	}
	db, err := database.New(ctx, dbCfg)
	if err != nil {
		log.Fatalf("ai-gateway: %v", err)
	}
	defer db.Close()
	log.Println("ai-gateway: postgres ok")

	// Redis (Upstash). Optional: if unset or unreachable, the gateway runs
	// without the response cache rather than failing to boot.
	var respCache *cache.ResponseCache
	if cfg.RedisURL != "" {
		rdb, rerr := cache.New(ctx, cfg.RedisURL)
		if rerr != nil {
			logger.Warn("redis unavailable; response cache disabled", "error", rerr)
		} else {
			defer rdb.Close()
			respCache = cache.NewResponseCache(rdb, logger)
			log.Println("ai-gateway: redis ok (response cache enabled)")
		}
	} else {
		logger.Warn("REDIS_URL not set; response cache disabled")
	}

	// Provider registry.
	reg := registry.New()
	if cfg.GPTAPIKey != "" {
		reg.Register(openai.New(cfg.GPTAPIKey, cfg.OpenAIBaseURL))
	}
	if cfg.AnthropicAPIKey != "" {
		reg.Register(anthropic.New(cfg.AnthropicAPIKey, cfg.AnthropicBaseURL))
	}
	// Open-model pool (DeepSeek, Kimi, Qwen, Llama, MiniMax, GLM). All speak the
	// OpenAI-compatible wire format, so one adapter backs them all. Each is
	// registered only when its API key is configured.
	for _, op := range cfg.OpenProviders {
		reg.Register(openai.NewCompatible(op.Slug, op.APIKey, op.BaseURL, op.CompletionsPath))
	}
	log.Printf("ai-gateway: providers registered: %v", reg.List())

	// Payment providers. Nil-safe: payment endpoints report 503 if none set.
	// OxaPay (crypto/USD) stays the default; Khalti (wallet/NPR) is opt-in.
	paymentProviders := map[string]payment.Provider{}
	var payments *oxapay.Client
	if cfg.OxaPayAPIKey != "" {
		payments = oxapay.New(cfg.OxaPayAPIKey, cfg.OxaPayBaseURL)
		paymentProviders["oxapay"] = payments
		log.Println("ai-gateway: oxapay payments enabled")
	}
	if cfg.KhaltiSecretKey != "" {
		paymentProviders["khalti"] = khalti.New(cfg.KhaltiSecretKey, cfg.KhaltiBaseURL)
		log.Println("ai-gateway: khalti payments enabled")
	}

	// Default provider = the first registered one (prefer openai for GPT testing).
	defaultProvider := "openai"
	if _, ok := reg.Get("openai"); !ok {
		if list := reg.List(); len(list) > 0 {
			defaultProvider = list[0]
		}
	}

	// Shared datastore, used by both the HTTP handlers and background workers.
	st := store.New(db.Pool)

	// Background worker pool + scheduler. Non-critical work (usage logging) is
	// published here so it runs off the request path; periodic jobs (daily
	// analytics rollup) are dispatched by the scheduler onto the same pool.
	jobQueue := queue.New(queue.Config{
		Workers: cfg.QueueWorkers,
		Buffer:  cfg.QueueBuffer,
	}, logger)
	jobQueue.Start()
	scheduler := queue.NewScheduler(jobQueue)
	scheduler.Every(10*time.Minute, analytics.RollupJob{Store: st})
	scheduler.Every(15*time.Minute, paymentsworker.ExpireJob{Store: st})
	scheduler.Every(1*time.Hour, plansworker.ExpireJob{Store: st})
	scheduler.Start()
	log.Println("ai-gateway: background workers started")

	var neon *auth.NeonVerifier
	if cfg.NeonAuthURL != "" {
		if neon, err = auth.NewNeonVerifier(cfg.NeonAuthURL); err != nil {
			log.Fatalf("ai-gateway: neon auth: %v", err)
		}
		log.Println("ai-gateway: neon auth enabled")
	}

	// Transactional email (Resend). Optional: without a key, mail is skipped.
	var emailer core.Emailer
	if cfg.ResendAPIKey != "" {
		emailer = mail.New(cfg.ResendAPIKey, cfg.ResendFromEmail)
		log.Println("ai-gateway: resend email enabled")
	}

	// QStash email queue. When configured, emails are published to QStash which
	// calls back /api/v1/webhooks/qstash/email (retried, durable) to send them;
	// otherwise the sender falls back to an inline goroutine.
	var qstashClient *upstash.Client
	var qstashVerifier *upstash.Verifier
	if cfg.QStashToken != "" {
		qstashClient = upstash.New(cfg.QStashURL, cfg.QStashToken,
			strings.TrimRight(cfg.PublicBaseURL, "/")+"/api/v1/webhooks/qstash/email")
		qstashVerifier = upstash.NewVerifier(cfg.QStashCurrentKey, cfg.QStashNextKey)
		log.Println("ai-gateway: qstash email queue enabled")
	}

	// Vision engine registry. Built when VISION_ENGINE_KEY is set; without it,
	// the vision fallback pipeline is a no-op and models need native vision. The
	// image-analysis result cache rides the same Redis instance as the response
	// cache, so re-analyzing an already-seen image is instant (a pure cache read)
	// instead of another upstream vision round-trip.
	var visionReg *pipeline.VisionRegistry
	if cfg.VisionEngineKey != "" && cfg.VisionEngineURL != "" {
		flashModel := "nvidia/nemotron-3.5-super-vl:free"
		maxModel := "inclusionai/ling-3.2-flash:free"
		if strings.Contains(cfg.VisionEngineURL, "mulerouter") {
			flashModel = "qwen3-vl-flash"
			maxModel = "qwen-vl-max"
		}
		flashClient := vision.New(cfg.VisionEngineURL, cfg.VisionEngineKey, flashModel)
		maxClient := vision.New(cfg.VisionEngineURL, cfg.VisionEngineKey, maxModel)
		clients := map[string]*vision.Client{
			"qwen-vl-flash":                     flashClient,
			"qwen-vl-max":                       maxClient,
			"nvidia/nemotron-3.5-super-vl:free": flashClient,
			"inclusionai/ling-3.2-flash:free":   maxClient,
			"auto":                              flashClient,
			"default":                           flashClient,
		}
		visionReg = pipeline.NewVisionRegistry(clients)
		if respCache != nil {
			visionReg.SetCache(respCache, cfg.CacheTTL)
		}
		log.Println("ai-gateway: vision engine enabled")
	}

	// HTTP API.
	srv := &v1.Server{
		Store:            st,
		Registry:         reg,
		Tokens:           auth.NewTokenManager(cfg.JWTSecret, 1*time.Hour, 30*24*time.Hour),
		Config:           cfg,
		Logger:           logger,
		DefaultProvider:  defaultProvider,
		FallbackProvider: cfg.FallbackProvider,
		PublicBaseURL:    cfg.PublicBaseURL,
		CacheTTL:         cfg.CacheTTL,
		Queue:            queueAdapter{jobQueue},
		Neon:             neon,
		Emailer:          emailer,
		QStash:           qstashClient,
		QStashVerifier:   qstashVerifier,
		VisionRegistry:   visionReg,
	}
	if respCache != nil {
		srv.Cache = respCache
	}
	if payments != nil {
		srv.Payments = payments
	}
	if len(paymentProviders) > 0 {
		srv.PaymentProviders = paymentProviders
	}

	// Probe provider health once at startup so the admin page shows real status
	// instead of "unknown" on first load. Best-effort, off the boot path.
	go func() {
		hctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
		defer cancel()
		if _, herr := (&core.Deps{Store: st, Registry: reg}).SyncProviderHealth(hctx); herr != nil {
			logger.Warn("startup provider health probe failed", "error", herr)
		}
	}()

	httpSrv := &http.Server{
		Addr:              net.JoinHostPort(cfg.Host, cfg.Port),
		Handler:           srv.NewRouter(),
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	// Graceful shutdown.
	go func() {
		log.Printf("ai-gateway: listening on %s", net.JoinHostPort(cfg.Host, cfg.Port))
		if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("ai-gateway: http server: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop
	log.Println("ai-gateway: shutting down...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := httpSrv.Shutdown(shutdownCtx); err != nil {
		log.Printf("ai-gateway: shutdown error: %v", err)
	}
	// HTTP is stopped, so no new jobs are enqueued. Halt the scheduler, then
	// drain in-flight background jobs within the same deadline.
	scheduler.Stop()
	jobQueue.Shutdown(shutdownCtx)
	log.Println("ai-gateway: stopped")
}

package live

import (
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"testing"

	v1 "github.com/prasanga/ai-gateway/internal/api/v1"
	"github.com/prasanga/ai-gateway/internal/provider"
	"github.com/prasanga/ai-gateway/test/helpers"
)

// keyPath is where the seeded API key is published so a shell session can curl
// the gateway without scraping stdout.
const keyPath = "/tmp/gwlive/key.txt"

// TestServeLive boots the real v1 router on 127.0.0.1:8099 backed by the
// in-memory store, seeds a user + API key + priced models, and blocks until
// signalled. It exists to exercise wire compatibility with agent CLIs (Claude
// Code, Codex, Kimi) over real HTTP; it never touches a real database or a real
// provider. GW_TOOLS makes every reply a tool call, and GW_TOOL_ID/GW_TOOL_ARGS
// force the empty and malformed cases that agents must still be able to parse.
func TestServeLive(t *testing.T) {
	if os.Getenv("GW_LIVE") == "" {
		t.Skip("set GW_LIVE=1")
	}
	e := helpers.NewTestEnv(t, func(s *v1.Server) {})
	userID, access := helpers.RegisterUser(t, e, "live@test.local", "password123")
	key := helpers.CreateAPIKey(t, e, access)
	for _, m := range []string{"claude-sonnet-4-6", "gpt-4o", "kimi-k2", "deepseek-chat", "qwen-max", "gpt-5"} {
		e.Store.AddModel(m, "openai", 1000, 2000)
	}
	e.Store.SetBalance(userID, 100)
	if os.Getenv("GW_TOOLS") != "" {
		e.Provider.Resp.ToolCalls = []provider.ToolCall{
			{ID: os.Getenv("GW_TOOL_ID"), Name: "get_weather", Arguments: os.Getenv("GW_TOOL_ARGS")},
		}
		e.Provider.Resp.FinishReason = "tool_calls"
	}

	ln, err := net.Listen("tcp", "127.0.0.1:8099")
	if err != nil {
		t.Fatal(err)
	}
	fmt.Printf("READY key=%s upstream=%s\n", key, e.Server.URL)
	if err := os.MkdirAll(filepath.Dir(keyPath), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(keyPath, []byte(key), 0o600); err != nil {
		t.Fatal(err)
	}

	go http.Serve(ln, e.Server.Config.Handler)
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGTERM, syscall.SIGINT)
	<-ch
	ln.Close()
}

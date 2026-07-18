---
name: resend-email
description: "Send transactional email from the ai-gateway via Resend. Covers the Emailer port (internal/api/v1/core), the Resend sender (internal/worker/mail), and the embedded HTML templates + renderer (internal/usage/email). Apply when adding a new email (verification, receipt, alert), wiring a handler to send mail, editing an email template, or debugging why mail isn't delivered."
user-invocable: true
license: MIT
compatibility: Designed for Claude Code or similar AI coding agents, for the ai-gateway Go backend using Resend.
metadata:
  author: prasangapokharel
  version: "1.0.0"
  openclaw:
    emoji: "✉️"
    homepage: https://resend.com/docs
    requires:
      bins:
        - go
    install: []
allowed-tools: Read Edit Write Glob Grep Bash(go:*) Bash(git:*) Agent WebFetch WebSearch
---

**Persona:** You are a backend engineer wiring transactional email into the ai-gateway. Mail is best-effort: it must never block or fail an HTTP response, and it must never leak secrets or enable user enumeration.

**Modes:**

- **Add-email mode** — introduce a new transactional email (receipt, alert, verification). Add a template + renderer function, then call it from the handler via the `core.Emailer` port.
- **Edit-template mode** — change copy or layout of an existing email. Touch only the `.html` file; the renderer and handlers are unaffected.
- **Debug mode** — mail not arriving. Check config → nil-emailer → provider errors in that order.

# Resend Email in ai-gateway

## Architecture

Three packages, one port. Never import the Resend SDK outside `internal/worker/mail`.

| Layer | Path | Responsibility |
| --- | --- | --- |
| Port | `internal/api/v1/core/core.go` | `Emailer` interface: `Send(ctx, to, subject, html string) error`. Handlers depend on this, not on Resend. |
| Sender | `internal/worker/mail/mail.go` | `*Sender` implements `Emailer` via `resend-go/v3`. Constructed in `cmd/gateway/main.go` only when `RESEND_API_KEY` is set. |
| Templates | `internal/usage/email/` | `//go:embed templates/*.html`, parsed once at init with `html/template`. Exposes render funcs returning `{Subject, HTML}`. |

The `Emailer` field on `Deps`/`Server` is **nil when unconfigured** — a `var emailer core.Emailer` left nil disables mail cleanly. Always nil-check `h.Emailer != nil` before sending.

## Non-negotiable rules

1. **Best-effort, never blocking.** Render synchronously (so template errors surface), then send on a **detached-context goroutine** with a ~15s timeout. A slow provider must never delay the HTTP response.
2. **No user enumeration.** Flows like forgot-password always return `200` whether or not the account exists — only actually send when the user exists.
3. **Secrets only via env.** `RESEND_API_KEY` comes from the gitignored `.env`; `.env.example` holds a blank placeholder. Never hardcode or log the key. If a key appears in chat/source, treat it as compromised — rotate in the Resend dashboard.
4. **Auto-escaping.** Templates use `html/template`, so user-supplied values (name, email) are escaped. Do not switch to `text/template` for HTML.
5. **Minimal Go comments.** Zero by default, 1–2 per file max — match the surrounding module shape.

## Add a new email

1. **Template** — create `internal/usage/email/templates/<name>.html`: clean inline-CSS responsive HTML. Interpolate with `{{.AppName}}`, `{{.Name}}`, `{{.Link}}`, `{{.ExpiresIn}}` (extend the `Data` struct if you need more fields).
2. **Renderer** — add a func in `internal/usage/email/email.go`:
   ```go
   func Receipt(d Data) (Rendered, error) { return render("receipt.html", "Your receipt", d) }
   ```
   `render` defaults `AppName` and executes the named template into a buffer.
3. **Send from the handler** — via the port, off the request path:
   ```go
   msg, err := email.Receipt(email.Data{Name: name, Link: url})
   if err != nil { /* log, do not fail the response */ }
   if h.Emailer != nil {
       go func() {
           ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
           defer cancel()
           _ = h.Emailer.Send(ctx, to, msg.Subject, msg.HTML)
       }()
   }
   ```

## Testing

Use the fake emailer, not the real provider. `test/helpers/server.go` exposes `FakeEmailer` (captures `Sent []SentEmail`) and `WithEmailer(...)`. Because sends are async, poll `Messages()` (e.g. up to 50×10ms) before asserting. Extract links from captured HTML with a regex on the query param.

```bash
go build ./... && go vet ./... && gofmt -l internal/ cmd/
go test ./test/... && go test -race ./test/unit/auth/...
```

After backend changes, rebuild + restart the gateway:
```bash
go build -o gateway ./cmd/gateway
pkill -f '[/]gateway'
nohup bash -c 'set -a; . ./.env; set +a; exec ./gateway' >/tmp/gw.log 2>&1 & disown
```
`grep resend /tmp/gw.log` — "resend email enabled" logs only when `RESEND_API_KEY` is set.

## Debug: mail not arriving

1. **Config** — is `RESEND_API_KEY` in `.env`? Without it `emailer` stays nil and nothing sends (by design). Check the startup log line.
2. **Nil port** — confirm the handler nil-checks and that `Server.Emailer` is threaded from `main.go` → `NewRouter` → `Deps`.
3. **Provider** — the goroutine swallows the send error by design; temporarily log it, or check the Resend dashboard's Logs. Verify `RESEND_FROM_EMAIL` uses a verified domain (`onboarding@resend.dev` works only for testing).
4. **Template** — a render error is returned synchronously; if the handler ignores it, the send is skipped silently. Log render errors during development.

## References

- [Resend Go SDK](https://github.com/resend/resend-go) — `resend-go/v3`, `client.Emails.SendWithContext`.
- [Resend API docs](https://resend.com/docs) — domains, from-address verification, delivery logs.

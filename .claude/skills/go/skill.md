# Skill: Go conventions

Module: `github.com/prasanga/ai-gateway`. Go 1.26. No web framework — stdlib `net/http`.

## Prime directive
Write the least code that works, in the house style below. When in doubt, cut —
delete before you add, reuse before you write, and prefer boring code over clever code.

## Minimalism (hard rules)
- **Least code that works.** No speculative helpers, options, params, interfaces, or
  abstraction layers for a single caller. If a func/method/type already does this,
  call it — don't wrap it.
- **Almost no comments. Default to zero.** A comment is allowed only when it captures
  a non-obvious *why* — a trap, an invariant, a spec quirk, a workaround for a library
  bug. Never restate the *what*. **Hard cap: 1–2 comments per file, inline, one line
  each.** No section banners, no restated function signatures, no "// TODO" narration.
- **Self-documenting first.** If a comment feels needed, try renaming or splitting the
  function before reaching for a comment.
- **One package-doc line max**, only where it aids discovery. Skip per-symbol doc
  comments entirely — the name and signature should carry the meaning.
- **No redundancy.** Every route, query, and mapping is defined in exactly one place,
  in normalized form. If you're about to define the same route/query/struct twice,
  stop and find the single source of truth instead.
- **Small, focused files.** Match the size and shape of surrounding files in the same
  package — don't let a new file balloon past its neighbors.

## Before writing anything
1. Search the package (and `core`) for an existing func/method/type that already does
   this. Reuse it. Only write new code when nothing fits.
2. Check whether the change needs to ripple through `store`, `core.Datastore`, and the
   memstore mock (see below) — do all three in the same change, never partially.
3. Prefer editing/removing existing code over adding new code around it.

## Style
- Errors: wrap with context — `fmt.Errorf("pkg: doing x: %w", err)`. Keep the message
  lowercase, no trailing punctuation, and specific enough to locate the failure.
- Sentinel errors live in `store` (`ErrNotFound`, `ErrDuplicate`,
  `ErrInsufficientFunds`); callers compare with `errors.Is`, never string matching.
- Always thread `context.Context` as the first arg of any func that can block, call
  out to I/O, or recurse into one that does; honor cancellation, don't swallow it.
- Prefer pointers for nullable struct fields (`*string`, `*time.Time`) so pgx scans
  NULL safely — don't use zero-value sentinels ("", zero time) for "unset".
- Early returns over nested conditionals. Guard clauses at the top of a function, not
  deep `if/else` chains.

## New resource = mirror the existing shape (consistency)
Every resource looks the same; a new one must too — never invent a new pattern:
- `type Handlers struct{ *core.Deps }` + `New(d)` + handler methods
- a `store.go` with `Register(core.Router, *core.Deps)`
- one line added to `internal/api/v1/store.go`

**New store call → three places, always together:** the concrete `store`
implementation, the `core.Datastore` interface, and the memstore mock. Adding it to
only one or two is a broken change, not a partial one. See [[api]].

## HTTP (Go 1.22+ ServeMux)
- Method+path patterns: `mux.HandleFunc("POST /api/v1/api-keys/{id}/rotate", h)`.
- Path params: `r.PathValue("id")`.
- Wrap for auth: `mux.Handle("POST /api/v1/messages", apiKey(http.HandlerFunc(h)))`.
- Define each route exactly once, in the resource's `store.go` — no duplicate
  registration and no route strings copy-pasted elsewhere.

## Build / run / verify (run in this order, all must be clean)
All Go commands run from `backend/` (the module root; `frontend/` and skills live above it).
```bash
go build ./...        # compiles
go vet ./...           # also: -tags='integration live load'
make test              # vet + unit
```
- `Date.now` / `rand` are fine in normal code but **must not** appear in Workflow
  scripts (breaks determinism/replay).

## Deps in use — don't introduce alternatives
pgx/v5, go-redis/v9, golang-jwt/v5, x/crypto/bcrypt; tests: miniredis/v2.
If a task seems to need a new dependency, prefer stdlib or one of the above first.

## Community skills (`.agents/skills/`)
- [[golang-concurrency]] — goroutines, channels, sync, pipelines, leak prevention
- [[golang-performance]] — profiling, allocation, I/O, caching, benchstat
- [[golang-code-style]] — naming, formatting, idiomatic Go
- [[golang-security]] — input validation, secrets, supply chain, SQLi, XSS
- [[golang-error-handling]] — sentinel/opaque errors, wrap/unwrap, panics

## Related
[[architecture]] [[testing]] [[logging]]
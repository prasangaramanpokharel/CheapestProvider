Use this as your implementation prompt for your existing project:

---

# Refactor Existing Go Project to Use Shared `pkg/` Modules

Refactor the **existing Go project** without changing its functionality. The goal is to make the codebase cleaner, more maintainable, and highly reusable by centralizing common functionality into the shared `pkg/` packages.

## Rules

* Do **NOT** change any API behavior.
* Do **NOT** break existing endpoints.
* Do **NOT** duplicate code.
* Reuse existing logic whenever possible.
* If duplicate logic exists in multiple files, move it into the appropriate `pkg/` package.
* Keep business logic inside `internal/`.
* `pkg/` must only contain generic reusable utilities.
* Follow idiomatic Go.
* Keep packages small and focused.
* Ensure zero circular imports.
* Keep everything production-ready.

---

## Required pkg structure

```text
pkg/
├── auth/
├── config/
├── crypto/
├── errors/
├── httpx/
├── logx/
├── pagination/
├── ratelimit/
├── response/
├── retry/
├── validator/
└── version/
```

> No `pkg/id` or `pkg/migration` in this project: every table PK is
> `uuid DEFAULT uuidv7()` (Postgres generates IDs — never in Go), and migrations
> are goose SQL under `internal/migrate/migrations/`, embedded and applied by
> `gateway migrate`. Do not add a `google/uuid`/`ulid` dependency. See
> `.agents/skills/shared-pkg/SKILL.md`.

---

# auth

Move all reusable authentication helpers here.

Examples:

* JWT generation
* JWT validation
* OAuth helper
* Password hashing
* Password verification
* Token parsing

No business logic.

---

# config

Centralize configuration.

Remove duplicated

* os.Getenv
* environment parsing
* default values

Provide one reusable configuration loader.

---

# crypto

Move reusable crypto utilities.

Examples

* SHA256
* HMAC
* AES
* Random string
* Random bytes

---

# errors

Create reusable typed errors.

Example

```go
errors.BadRequest(...)
errors.NotFound(...)
errors.Unauthorized(...)
errors.Forbidden(...)
errors.Conflict(...)
errors.Internal(...)
```

HTTP middleware should automatically convert them into responses.

Never manually return JSON errors.

---

# httpx

Move reusable HTTP utilities.

Examples

* HTTP client
* Request builder
* Retry transport
* JSON request helper
* JSON response helper
* Context timeout
* User-Agent helper

No business logic.

---

# id

Centralize ID generation.

Support

* UUID
* ULID

Never generate IDs directly inside handlers.

---

# logx

Use slog.

Create one logger.

Every package should reuse it.

Never instantiate multiple loggers.

Support

* Info
* Warn
* Error
* Debug
* Request logging

---

# migration

Move migration runner.

No migration logic should exist elsewhere.

---

# pagination

All pagination must use this package.

Instead of writing

```go
limit := 20
offset := page * limit
```

use

```go
pagination.New(...)
```

Provide

```go
Pagination

Offset()

Limit()

Meta()

Links()
```

Repository functions must accept pagination objects instead of raw limit/offset values.

---

# ratelimit

Centralize rate limiting.

Support

* IP
* API Key
* User

Reusable middleware.

---

# response

Every endpoint must return the exact same response format.

Example success

```json
{
    "success": true,
    "data": {},
    "meta": {},
    "error": null
}
```

Example error

```json
{
    "success": false,
    "data": null,
    "error": {
        "code": "bad_request",
        "message": "..."
    }
}
```

No handler should manually build JSON.

Use

```go
response.OK(...)
response.Created(...)
response.NoContent(...)
response.BadRequest(...)
response.NotFound(...)
response.Internal(...)
```

---

# retry

Move retry logic.

Support

* HTTP
* Database
* External APIs

Reusable configuration.

---

# validator

Use one validator instance.

Never instantiate validator multiple times.

Move

* request validation
* struct validation
* custom validation

here.

---

# version

Store

* Version
* Git Commit
* Build Date
* Go Version

Inject using ldflags.

---

# Refactor existing code

Search the entire project.

Replace duplicated logic with shared packages.

Examples

## Replace duplicated JSON responses

Before

```go
ctx.JSON(...)
```

After

```go
httpx.WriteJSON(w, status, v)   // success; errors → httpx.WriteError / response.Fail
```

---

## Replace duplicated validation

Before

```go
validator.New()
```

After

```go
validator.Struct(req)   // single shared instance; "" == valid
```

---

## Replace duplicated retry

Before

```go
retryablehttp.NewClient()
```

After

```go
retry.NewClient(...)
```

---

## Replace duplicated pagination

Before

```go
limit
offset
page
```

After

```go
pagination.New(...)
```

---

## Replace duplicated logger

Before

```go
slog.New(...)
```

After

```go
logx.New(env)
```

---

## Replace duplicated JWT

Before

```go
jwt.Parse(...)
jwt.Sign(...)
```

After

```go
tm.IssueAccess(userID)  // pkg/auth TokenManager
tm.ParseAccess(token)
```

---

## Replace duplicated UUID

This project generates IDs in Postgres (`uuid PRIMARY KEY DEFAULT uuidv7()`), so
there is **no** `uuid.New()`/`id.UUID()` to introduce. Do not add a UUID package.
Application-level tokens (API keys, referral/redeem codes, request IDs) come from
`pkg/crypto` (`RandomHex`/`RandomURLToken`), not a UUID library.

---

## Replace duplicated HTTP client

Before

```go
&http.Client{}
```

After

```go
httpx.Client(timeout)        // plain
httpx.PooledClient(timeout)  // large keep-alive pool (repeated calls to one host)
```

---

# Quality Requirements

* Remove all duplicate helper functions.
* One responsibility per package.
* No dead code.
* No unused packages.
* No global mutable state.
* Thread-safe implementations.
* Context-aware APIs.
* Follow Go 1.24+ best practices.
* Keep functions small and composable.
* Maintain backward compatibility.
* Ensure the project builds and all tests pass after the refactor.

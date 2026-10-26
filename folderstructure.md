# Folder Structure — Reusable Scalable Blueprint

Generic, clean, nested folder structure. Copy this into any new project.
Folders only — no files mapped. Rename domains, keep the shape.

## Root

```
/
├── backend/
├── frontend/
├── docs/
├── scripts/
├── configs/
├── .agents/
├── .claude/
├── Dockerfile
├── docker-compose.yml
├── .env.example
├── Makefile
└── README.md
```

Rules:
- `backend/` = all server code. `frontend/` = all UI code. Never mix.
- Root stays flat. All nesting lives inside `backend/` and `frontend/`.
- One Docker image serves both. One compose file runs everything.
- `docs/`, `scripts/`, `configs/` are top-level, shared by both sides.

## Backend

```
backend/
├── cmd/
│   └── gateway/
├── configs/
├── internal/
│   ├── api/
│   │   └── v1/
│   │       ├── admin/
│   │       │   ├── analytics/
│   │       │   ├── users/
│   │       │   ├── plans/
│   │       │   ├── settings/
│   │       │   ├── records/
│   │       │   └── tickets/
│   │       ├── auth/
│   │       │   └── forget-password/
│   │       ├── chat/
│   │       ├── core/
│   │       ├── messages/
│   │       ├── payments/
│   │       │   └── billing/
│   │       │       └── invoice/
│   │       ├── wallet/
│   │       ├── usage/
│   │       ├── logs/
│   │       ├── dashboard/
│   │       ├── plans/
│   │       ├── webhooks/
│   │       └── health/
│   ├── middleware/
│   ├── provider/
│   │   ├── registry/
│   │   ├── anthropic/
│   │   └── openai/
│   ├── store/
│   ├── cache/
│   ├── queue/
│   ├── worker/
│   │   ├── analytics/
│   │   ├── mail/
│   │   ├── payments/
│   │   ├── plans/
│   │   └── usage/
│   ├── billing/
│   ├── models/
│   ├── database/
│   ├── migrate/
│   ├── config/
│   ├── logger/
│   ├── observability/
│   ├── pipeline/
│   ├── storage/
│   ├── stream/
│   └── usage/
├── pkg/
│   ├── auth/
│   ├── config/
│   ├── crypto/
│   ├── errors/
│   ├── httpx/
│   ├── logx/
│   ├── pagination/
│   ├── ratelimit/
│   ├── response/
│   ├── retry/
│   ├── validator/
│   ├── version/
│   └── vision/
│       └── prompt/
├── test/
├── scripts/
└── docs/
    ├── api/
    │   └── v1/
    ├── sse/
    ├── provider/
    │   └── newadd/
    └── business/
```

### Nested-domain rules

1. `cmd/<app>/` = entrypoint only. No logic.
2. `internal/api/v1/<domain>/` = HTTP handlers for one domain only.
   New domain = new folder. Never add cross-domain logic here.
3. `internal/api/v1/admin/<domain>/` = admin plane mirrors user plane.
   Same nesting, separate authz.
4. Sub-nesting only when a domain has its own lifecycle:
   `auth/forget-password/`, `payments/billing/invoice/`.
5. `internal/store/` = ONLY SQL layer. Handlers never write SQL.
6. `internal/provider/<name>/` + `internal/provider/registry/` =
   add providers without touching business logic.
7. `internal/worker/<job>/` = one folder per background job.
8. `pkg/` = generic, reusable, no business logic. `pkg/` must never
   import `internal/`.
9. `internal/` = private business logic. Never imported externally.

### How to scale backend

- New feature → `internal/api/v1/<feature>/` + `internal/store/<feature>.go` + `internal/worker/<feature>/` if async.
- New version → `internal/api/v2/` alongside v1. Never break v1.
- New provider → `internal/provider/<name>/`, register in `registry/`.
- New shared util → `pkg/<util>/` only if 2+ domains use it.

## Frontend (Next.js App Router)

```
frontend/
├── app/
│   ├── (auth)/
│   │   ├── login/
│   │   ├── signup/
│   │   ├── forgot-password/
│   │   ├── reset-password/
│   │   └── auth/
│   │       └── callback/
│   ├── (dashboard)/
│   │   ├── api-keys/
│   │   ├── billing/
│   │   ├── docs/
│   │   ├── logs/
│   │   ├── payments/
│   │   │   └── return/
│   │   ├── plans/
│   │   ├── profile/
│   │   ├── refer/
│   │   ├── support/
│   │   │   └── [id]/
│   │   ├── usage/
│   │   └── wallet/
│   ├── admin/
│   │   ├── users/
│   │   │   └── [id]/
│   │   ├── plans/
│   │   ├── payments/
│   │   ├── logs/
│   │   ├── settings/
│   │   ├── providers/
│   │   └── tickets/
│   └── api/
│       └── auth/
├── components/
│   ├── admin/
│   ├── auth/
│   ├── api-keys/
│   ├── billing/
│   ├── dashboard/
│   └── ui/
├── lib/
├── hooks/
├── services/
├── i18n/
├── messages/
└── public/
    └── docs/
        └── api/
            └── v1/
```

### Nested UI rules

1. `app/(auth)/`, `app/(dashboard)/`, `app/admin/` = route groups.
   Layout per group, not per page.
2. One route = one folder. Dynamic = `[id]/` nested inside.
3. `components/<domain>/` mirrors `app/` domains. Shared only in `components/ui/`.
4. `services/` = API clients per domain. `hooks/` = per-domain hooks.
   `lib/` = generic helpers only.
5. New page → new `app/<group>/<domain>/` + `components/<domain>/`.
   Never put domain UI in root `components/`.

## Skills (AI / Agent Knowledge)

```
.agents/
└── skills/
    ├── shared-pkg/
    ├── golang-code-style/
    ├── golang-concurrency/
    ├── golang-error-handling/
    ├── golang-performance/
    └── golang-security/

.claude/
└── skills/
    ├── architecture/
    ├── api/
    ├── auth/
    ├── billing/
    ├── database/
    ├── provider/
    ├── queue/
    ├── cache/
    ├── testing/
    ├── security/
    └── logging/
```

Rules:
- `.agents/skills/` = language-level skills (Go, email, shared libs).
- `.claude/skills/` = project-domain skills (api, auth, billing, provider).
- Read matching `skill.md` before working in that domain.
- When a convention changes, update its `skill.md` in the same PR.

## Single-Docker Strategy

```
Dockerfile          # multi-stage: build backend + frontend → one image
docker-compose.yml  # app + postgres + redis
```

- Stage 1: build frontend.
- Stage 2: build Go binary.
- Stage 3: single slim runtime — Go binary serves API + static frontend.
- Compose runs 3 services only: `app`, `db`, `cache`.
- Scale by adding `app` replicas behind a load balancer. No code change.
- Env via `.env.example` → `.env`. Never bake secrets into image.

## Reuse In Another Project

1. Copy this tree.
2. Rename `cmd/gateway/` to `cmd/<yourapp>/`.
3. Rename `internal/api/v1/<domain>/` folders to your domains.
4. Rename `internal/provider/<name>/` to your integrations.
5. Keep `pkg/`, `middleware/`, `store/`, `worker/`, route groups as-is.
6. Keep skill folders, rewrite each `skill.md` for new domain names.

## Golden Rules

- Nest by domain, never by file type.
- One folder = one responsibility.
- Flat root, deep domains.
- Version all public APIs (`v1/`, `v2/`).
- No business logic branches on provider/integration name — use registry.
- IDs from DB, never generated in handlers.

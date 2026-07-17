# .skills — project skill library

Compact, project-specific references. **Read the relevant `skill.md` before working
in a domain** instead of re-scanning the codebase — this is how we save tokens.

Each file states this project's actual conventions, file paths, and rules, and
links related skills with `[[name]]`.

| Skill | When to read |
|---|---|
| [architecture](architecture/skill.md) | Any cross-cutting change; orientation |
| [go](go/skill.md) | Writing Go; style, errors, HTTP mux, build/verify. Also see community skills in `.agents/skills/`: [[golang-concurrency]], [[golang-performance]], [[golang-code-style]], [[golang-security]], [[golang-error-handling]] |
| [api](api/skill.md) | Adding/changing `/api/v1` endpoints |
| [auth](auth/skill.md) | JWT, passwords, API keys |
| [neon-auth](neon-auth/skill.md) | Neon Managed Better Auth sign-in + JWT exchange |
| [rbac](rbac/skill.md) | Roles, `RequireRole`, admin plane authz |
| [billing](billing/skill.md) | Wallets, ledger, pricing, usage |
| [database](database/skill.md) | `store` / pgx queries |
| [postgres](postgres/skill.md) | Neon connection, pooler, PG18 features |
| [redis](redis/skill.md) | Cache client (Upstash/go-redis) |
| [cache](cache/skill.md) | Caching strategy (prompt/response/dedup) |
| [queue](queue/skill.md) | Background jobs, worker pool, scheduler |
| [provider](provider/skill.md) | Adding/using AI providers |
| [anthropic](anthropic/skill.md) | Messages API compatibility |
| [migrations](migrations/skill.md) | Schema changes, `scripts/migrate.sh` |
| [testing](testing/skill.md) | Writing tests, helpers, load/bench |
| [security](security/skill.md) | Secrets, authz, input handling |
| [logging](logging/skill.md) | Logs, request IDs, metrics |
| [oxapay](oxapay/skill.md) | Crypto payments / credit top-ups (OxaPay) |

## Maintenance
When a convention changes, update the matching `skill.md` in the same PR.
Keep entries short — link to code paths rather than duplicating code.

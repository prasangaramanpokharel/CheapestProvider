# Admin

Enterprise control plane. **All routes require a JWT whose user has the `admin` role**
(`401` without a token, `403` without the role). Every mutation is written to the audit log.
Bootstrap the first admin with `scripts/grant-admin.sh <email>`.

## Users
- `GET /api/v1/admin/users?limit=&offset=&search=` → `{ "data":[ {…user, "balance", "roles":[…]} ] }`
- `GET /api/v1/admin/users/{id}` → user + roles
- `PATCH /api/v1/admin/users/{id}` — `{ "status":"active"|"suspended"|"deleted" }`
- `POST /api/v1/admin/users/{id}/roles` — `{ "role":"admin" }` (assign)
- `DELETE /api/v1/admin/users/{id}/roles/{slug}` (revoke)

## Credits
- `POST /api/v1/admin/credits` — `{ "user_id", "amount", "type"?, "description"? }`.
  `amount > 0` credits (default type `admin_credit`); `amount < 0` debits (`admin_debit`).
  Writes an immutable ledger entry.

## Catalog
- `GET /api/v1/admin/providers` · `PATCH /api/v1/admin/providers/{id}` (`{enabled?,priority?,health_status?,region?}`) · `POST /api/v1/admin/providers/sync`
- `GET /api/v1/admin/models` · `PATCH /api/v1/admin/models/{id}` (`{enabled?,display_name?}`)
- `PUT /api/v1/admin/models/{id}/pricing` — `{ "input_cost", "output_cost" }` (credits per 1M tokens; time-versioned)

### Revenue routing & pricing (R1 / R2 / R4)
These lower our provider cost or raise our take at the **same user-facing price**;
see `docs/business/profit.md` §5 for the economics.

- **R1 — Cheapest-provider routing.** When a model slug is served by more than one
  provider, `GetModelBySlug` picks the cheapest routable option: enabled provider+model
  with active pricing, then lowest blended (input+output) cost, then lowest provider
  `priority`. Add a second provider for a slug (same `models.slug`, different
  `provider_id` + a `model_pricing` row) and traffic routes to whichever is cheaper.
  Single-provider slugs are unaffected. Tune the tie-break with the provider `priority`
  PATCH above (lower = preferred).
- **R2 — Captured cache discount.** Set `model_pricing.cache_read_cost` (credits per 1M
  tokens, the provider's discounted cache-read rate). When the provider serves input
  from its own prompt cache, the user still pays the full input rate but our recorded
  `estimated_cost` drops by `cache_read_tokens × (input_cost − cache_read_cost)` — the
  spread is margin. Leave it `NULL`/≥`input_cost` to disable.
- **R4 — Per-model margin override.** Set `models.margin_override` (numeric ≥ 1.0) to
  charge that model at `metered_cost × margin_override` instead of the global
  `margin_multiplier`. `NULL` = use the global margin.

> `cache_read_cost` and `margin_override` are configured directly in the DB
> (seed/migration or SQL) today — there is no dedicated PATCH field for them yet. The
> billing pipeline reads them live via `GetModelBySlug`, so changes take effect on the
> next request with no redeploy.

## Settings
- `GET /api/v1/admin/settings` → `{ "data":[ {key,value,description,updated_at} ] }`
- `PATCH /api/v1/admin/settings` — `{ "margin_multiplier":1.3, "usd_to_credit_rate":1 }` (any key→value)

## Analytics & ops
- `GET /api/v1/admin/usage` → `{ "total_users","active_users","revenue":{requests,total_charged,total_cost,gross_revenue} }`
- `GET /api/v1/admin/payments` → all payments
- `GET /api/v1/admin/audit?limit=&offset=` → audit entries (newest first)
- `GET /api/v1/admin/health` → `{ "database":{"ok":true},"providers":[…],"stats":{…} }`

## Tickets
- `GET /api/v1/admin/tickets` · `GET /api/v1/admin/tickets/{id}`
- `POST /api/v1/admin/tickets/{id}/replies` — `{ "message" }` (marked `is_staff`)
- `PATCH /api/v1/admin/tickets/{id}` — `{ "status":"open"|"pending"|"resolved"|"closed" }`

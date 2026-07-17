# Skill: RBAC (roles)

Authorization is **role-based**, enforced at the route layer. Two seeded roles:
`admin` and `user`. There is **no permissions table** — checks are per-role.

## Schema (`migrations/000011_rbac.up.sql`)
- `roles` — `id`, `slug` (UNIQUE: `admin`, `user`), `name`, `created_at`. Seeded
  with `('admin','Administrator')` and `('user','User')`.
- `user_roles` — `id`, `user_id` FK, `role_id` FK, `created_at`, `UNIQUE(user_id, role_id)`.
  A user may hold multiple roles. FK covering indexes in `000029`.

## Store (`internal/store/roles.go`)
- `HasRole(ctx, userID, slug)` — the authorization check used by middleware.
- `UserRoles(ctx, userID)` — slugs a user holds (drives `models.User.Roles`).
- `AssignRole(ctx, userID, slug)` — insert by slug; `ON CONFLICT DO NOTHING`;
  returns `ErrNotFound` when the slug is unknown.
- `RevokeRole(ctx, userID, slug)` — delete the assignment.

## Enforcement (`internal/middleware/auth.go`)
- `RequireRole(store, "admin")` — 401 if unauthenticated, 403 (`forbidden`) if the
  user lacks the role. Chain it **after** `RequireJWT`:
  `jwt(RequireRole(store, "admin")(h))`.
- The `admin` registration plane in `internal/api/v1/server.go` applies this to
  every admin route; see [[api]].

## Admin endpoints (`internal/api/v1/admin/users`)
- `POST /api/v1/admin/users/{id}/roles` → `AssignRole` (body `{"role": "..."}`).
- `DELETE /api/v1/admin/users/{id}/roles/{slug}` → `RevokeRole`.
- Both write an audit row via `admin/audit`.

## Rules
- Gate by role at the route (the `admin` plane), never with an ad-hoc
  `if user.Role == "admin"` in a handler.
- Roles are additive; absence of a role denies. Fail closed on lookup error (500).

## Future (not built)
If per-action authorization is ever needed, grow into `permissions` +
`role_permissions` join tables and a `RequirePermission("resource.action")`
middleware. The current `roles`/`user_roles` tables remain valid under that
design — no data migration of existing assignments required.

## Related
[[auth]] [[api]] [[security]] [[database]] [[migrations]]

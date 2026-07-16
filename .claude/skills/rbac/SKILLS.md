Yes. For a production SaaS, I would use a **fully normalized RBAC schema in 3NF**. Avoid storing permissions in JSON or comma-separated lists, and avoid a single `role` column on the `users` table.

## 3NF RBAC Schema

```text
users
-----
id (PK)
email (UNIQUE)
name
status
created_at
updated_at
```

No role information belongs here.

---

```text
roles
-----
id (PK)
slug (UNIQUE)
name
description
is_system
created_at
updated_at
```

Examples:

```text
owner
admin
developer
support
finance
viewer
```

---

```text
user_roles
----------
user_id (FK -> users.id)
role_id (FK -> roles.id)
assigned_by (FK -> users.id, NULL)
assigned_at

PRIMARY KEY (user_id, role_id)
```

A composite primary key is sufficient; you don't need a separate `id` column.

---

```text
permissions
-----------
id (PK)
resource
action
slug (UNIQUE)
description
created_at
```

Examples:

```text
users.read
users.create
users.update
users.delete

payments.read
payments.refund

providers.update

models.update

settings.update
```

---

```text
role_permissions
----------------
role_id (FK -> roles.id)
permission_id (FK -> permissions.id)

PRIMARY KEY (role_id, permission_id)
```

No surrogate `id` is needed because the pair is naturally unique.

---

# Relationships

```text
users
   │
   ├──────────────┐
   │              │
   ▼              │
user_roles        │
   │              │
   ▼              │
roles             │
   │              │
   ▼              │
role_permissions  │
   │              │
   ▼              │
permissions ◄─────┘
```

---

# Why this is 3NF

✅ Every table stores one concept only.

* `users` → user data
* `roles` → role definitions
* `permissions` → permission definitions
* `user_roles` → user-role assignments
* `role_permissions` → role-permission assignments

No duplicated permission names.

No duplicated role names.

No repeating groups.

No transitive dependencies.

No multi-valued columns.

---

# Indexes

```sql
CREATE UNIQUE INDEX idx_roles_slug
ON roles(slug);

CREATE UNIQUE INDEX idx_permissions_slug
ON permissions(slug);

CREATE INDEX idx_user_roles_user
ON user_roles(user_id);

CREATE INDEX idx_user_roles_role
ON user_roles(role_id);

CREATE INDEX idx_role_permissions_role
ON role_permissions(role_id);

CREATE INDEX idx_role_permissions_permission
ON role_permissions(permission_id);
```

---

# Authorization

Never check roles directly:

```go
// ❌
if user.Role == "admin"
```

Always check permissions:

```go
RequirePermission("payments.refund")
```

The middleware resolves:

```text
User

↓

Roles

↓

Permissions

↓

Authorize
```

---

# Future-proof design

Without changing this schema, you can later add:

```text
organizations
projects
teams
team_roles
organization_roles
custom_roles
custom_permissions
role_groups
permission_groups
```

The existing RBAC tables remain valid.

---

## Final recommendation

Use exactly these five RBAC tables:

```text
users
roles
user_roles
permissions
role_permissions
```

This is the standard, normalized (3NF) RBAC design used by many enterprise systems. It is simple, avoids redundancy, supports multiple roles per user, and scales cleanly as your application grows.

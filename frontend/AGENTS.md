<!-- BEGIN:nextjs-agent-rules -->
# This is NOT the Next.js you know

This version has breaking changes — APIs, conventions, and file structure may all differ from your training data. Read the relevant guide in `node_modules/next/dist/docs/` before writing any code. Heed deprecation notices.
<!-- END:nextjs-agent-rules -->

# Frontend rules (always apply)

Read these before writing UI — they are the source of truth (also in `.cursor/rules/`):

- **`.cursor/rules/ui-components.mdc`** — shadcn/ui only (no raw HTML primitives), hugeicons,
  `cn()` for extras, folder-first `components/<feature>/`, App Router route groups `app/(<group>)/`.
- **`.cursor/rules/shadcn-blocks.mdc`** — build whole sections from **shadcn blocks via the CLI**
  (`npx shadcn@latest add sidebar-06`, a login block, a signup block); wire, don't restyle.
- **`.cursor/rules/services.mdc`** — typed API service layer, **one folder per module**
  (`services/<module>/<resource>.ts`, e.g. `services/auth/auth.ts`) over a shared `services/http.ts`;
  components never `fetch()` inline.

## Stack
Next.js App Router (RSC), shadcn/ui (`components.json`, style `base-maia`, `@base-ui/react`),
**hugeicons**, Tailwind, alias `@/*`. Backend API: `/api/v1` (default `http://localhost:8080`) —
full endpoint + response docs in **`../docs/api/v1/`** and Postman **`../docs/postman/collection.json`**.

## Workflow for a new screen
1. Find the closest **block** → `npx shadcn@latest add <block>`. Missing primitive → `add <name>`.
2. Move feature parts into `components/<feature>/`; keep `components/ui/` for primitives only.
3. Add/extend the **service** in `services/<module>/…` (typed, via `http.ts`); wire the block to it.
4. Compose in a thin page under `app/(<group>)/…`. Handle `ApiError` with `Alert`/`Sonner`.

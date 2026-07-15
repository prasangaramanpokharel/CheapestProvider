// Shared API client. Reads the ONE clean env var NEXT_PUBLIC_API_URL, which
// already includes the /api/v1 prefix. Every service calls through api().
export const API_URL =
  process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080/api/v1"

export class ApiError extends Error {
  constructor(
    public status: number,
    public code: string,
    message: string,
  ) {
    super(message)
    this.name = "ApiError"
  }
}

export async function api<T>(
  path: string,
  opts: RequestInit & { token?: string } = {},
): Promise<T> {
  const { token, headers, ...rest } = opts
  const res = await fetch(`${API_URL}${path}`, {
    ...rest,
    headers: {
      "Content-Type": "application/json",
      ...(token ? { Authorization: `Bearer ${token}` } : {}),
      ...headers,
    },
  })
  const body = (await res.json().catch(() => ({}))) as {
    error?: { code?: string; message?: string }
  }
  if (!res.ok) {
    // Session expired / invalid: clear tokens and bounce to login so no page
    // hangs on a stale credential. (Skip on the auth endpoints themselves.)
    if (res.status === 401 && typeof window !== "undefined" && !path.startsWith("/auth/")) {
      window.localStorage.removeItem("access_token")
      window.localStorage.removeItem("refresh_token")
      if (window.location.pathname !== "/login") {
        window.location.href = "/login"
      }
    }
    const e = body.error ?? {}
    throw new ApiError(res.status, e.code ?? "error", e.message ?? res.statusText)
  }
  return body as T
}

// ── Client-side GET cache ──────────────────────────────────────────────
// A tiny in-memory TTL cache with in-flight de-duplication. Cuts server load
// when the user navigates back to a page inside the TTL window (SPA nav does
// not hit Next.js's fetch cache, so we cache here). Not persisted — safe for
// per-user data since it lives only in the current tab's memory.
type Entry<T> = { value?: T; expires: number; inflight?: Promise<T> }
const cacheStore = new Map<string, Entry<unknown>>()

// cachedGet returns a cached response when fresh, de-dupes concurrent calls to
// the same key, and otherwise fetches. `ttlMs` defaults to 30s.
export async function cachedGet<T>(
  key: string,
  fetcher: () => Promise<T>,
  ttlMs = 30_000,
): Promise<T> {
  const now = Date.now()
  const hit = cacheStore.get(key) as Entry<T> | undefined
  if (hit) {
    if (hit.inflight) return hit.inflight
    if (hit.value !== undefined && hit.expires > now) return hit.value
  }
  const inflight = fetcher()
    .then((value) => {
      cacheStore.set(key, { value, expires: Date.now() + ttlMs })
      return value
    })
    .catch((err) => {
      cacheStore.delete(key)
      throw err
    })
  cacheStore.set(key, { expires: now + ttlMs, inflight })
  return inflight
}

// invalidate drops cache entries. Pass a prefix to clear a group (e.g.
// "wallet"), or no argument to clear everything (e.g. on logout).
export function invalidate(prefix?: string): void {
  if (!prefix) {
    cacheStore.clear()
    return
  }
  for (const k of cacheStore.keys()) {
    if (k.startsWith(prefix)) cacheStore.delete(k)
  }
}

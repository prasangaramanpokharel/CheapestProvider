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

// Shared across concurrent 401s so a burst of expired-token requests triggers a
// single /auth/refresh instead of one per request.
let refreshing: Promise<string | null> | null = null

// tryRefresh exchanges the stored refresh token for a fresh pair exactly once,
// persists it, and returns the new access token (or null when refresh is
// impossible/failed). On failure it clears the session so the caller logs out.
function tryRefresh(): Promise<string | null> {
  if (typeof window === "undefined") return Promise.resolve(null)
  if (refreshing) return refreshing
  const refreshToken = window.localStorage.getItem("refresh_token")
  if (!refreshToken) return Promise.resolve(null)
  refreshing = fetch(`${API_URL}/auth/refresh`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ refresh_token: refreshToken }),
  })
    .then(async (res) => {
      if (!res.ok) return null
      const data = (await res.json().catch(() => null)) as {
        access_token?: string
        refresh_token?: string
      } | null
      if (!data?.access_token || !data?.refresh_token) return null
      window.localStorage.setItem("access_token", data.access_token)
      window.localStorage.setItem("refresh_token", data.refresh_token)
      return data.access_token
    })
    .catch(() => null)
    .finally(() => {
      refreshing = null
    })
  return refreshing
}

function logoutRedirect(): void {
  if (typeof window === "undefined") return
  window.localStorage.removeItem("access_token")
  window.localStorage.removeItem("refresh_token")
  if (window.location.pathname !== "/login") {
    window.location.href = "/login"
  }
}

export async function api<T>(
  path: string,
  opts: RequestInit & { token?: string } = {},
): Promise<T> {
  const { token, headers, ...rest } = opts

  const doFetch = (accessToken?: string) =>
    fetch(`${API_URL}${path}`, {
      ...rest,
      headers: {
        "Content-Type": "application/json",
        ...(accessToken ? { Authorization: `Bearer ${accessToken}` } : {}),
        ...headers,
      },
    })

  let res = await doFetch(token)

  // Session expired: try a silent refresh once, then retry the original request
  // with the new access token. Auth endpoints are exempt so refresh/login never
  // recurse. Only when refresh is impossible or fails do we log the user out.
  if (res.status === 401 && !path.startsWith("/auth/")) {
    const fresh = await tryRefresh()
    if (fresh) {
      res = await doFetch(fresh)
    } else if (typeof window !== "undefined") {
      logoutRedirect()
    }
  }

  const body = (await res.json().catch(() => ({}))) as {
    error?: { code?: string; message?: string }
  }
  if (!res.ok) {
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

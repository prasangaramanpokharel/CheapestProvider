import { api, cachedGet, invalidate } from "@/services/http"
import type { LogsPage } from "@/services/types"

export interface LogsQuery {
  status?: string
  model?: string
  search?: string
  limit?: number
  offset?: number
}

export const getLogs = (token: string, q: LogsQuery = {}) => {
  const params = new URLSearchParams()
  if (q.status) params.set("status", q.status)
  if (q.model) params.set("model", q.model)
  if (q.search) params.set("search", q.search)
  if (q.limit) params.set("limit", String(q.limit))
  if (q.offset) params.set("offset", String(q.offset))
  const qs = params.toString()
  // Keyed by the full query so each filter/page combination caches separately;
  // short TTL — the Refresh button calls refreshLogs() for explicit freshness.
  return cachedGet(`logs:${qs}`, () =>
    api<LogsPage>(`/logs${qs ? `?${qs}` : ""}`, { token }), 10_000)
}

// refreshLogs drops every cached logs query so the next getLogs hits the API.
export const refreshLogs = () => invalidate("logs")

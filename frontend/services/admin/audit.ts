import { api, cachedGet } from "@/services/http"

export interface AuditEntry {
  id: string
  actor_user_id?: string | null
  action: string
  target_type?: string | null
  target_id?: string | null
  metadata?: Record<string, unknown>
  created_at: string
}

export const getAuditLog = (token: string, limit?: number, offset?: number) => {
  const params = new URLSearchParams()
  if (limit) params.set("limit", String(limit))
  if (offset) params.set("offset", String(offset))
  const qs = params.toString()
  return cachedGet(`admin:audit:${qs}`, () =>
    api<{ data: AuditEntry[] }>(`/admin/audit${qs ? `?${qs}` : ""}`, { token }), 15_000)
}

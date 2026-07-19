import { api, cachedGet } from "@/services/http"
import type {
  AdminUsageLog,
  AdminTransaction,
  AdminAPIKey,
  AdminReferral,
  AdminWebhookEvent,
  AdminRole,
  AdminMember,
  Paginated,
} from "@/services/types"

// qs builds a query string from a page + optional filters, dropping empties.
function qs(params: Record<string, string | number | undefined>) {
  const sp = new URLSearchParams()
  for (const [k, v] of Object.entries(params)) {
    if (v !== undefined && v !== "") sp.set(k, String(v))
  }
  const s = sp.toString()
  return s ? `?${s}` : ""
}

export const adminListLogs = (token: string, opts: { status?: string; search?: string; offset?: number } = {}) =>
  api<Paginated<AdminUsageLog>>(`/admin/logs${qs({ ...opts, limit: 50 })}`, { token })

export const adminListErrors = (token: string, opts: { search?: string; offset?: number } = {}) =>
  api<Paginated<AdminUsageLog>>(`/admin/errors${qs({ ...opts, limit: 50 })}`, { token })

export const adminListTransactions = (token: string, opts: { type?: string; offset?: number } = {}) =>
  api<Paginated<AdminTransaction>>(`/admin/transactions${qs({ ...opts, limit: 50 })}`, { token })

export const adminListApiKeys = (token: string, opts: { search?: string; offset?: number } = {}) =>
  api<Paginated<AdminAPIKey>>(`/admin/api-keys${qs({ ...opts, limit: 50 })}`, { token })

export const adminListReferrals = (token: string, opts: { offset?: number } = {}) =>
  api<Paginated<AdminReferral>>(`/admin/referrals${qs({ ...opts, limit: 50 })}`, { token })

export const adminListWebhooks = (token: string, opts: { offset?: number } = {}) =>
  api<Paginated<AdminWebhookEvent>>(`/admin/webhooks${qs({ ...opts, limit: 50 })}`, { token })

export const adminListRoles = (token: string) =>
  cachedGet("admin:roles", () => api<{ data: AdminRole[] }>("/admin/roles", { token }), 15_000)

export const adminListAdmins = (token: string) =>
  cachedGet("admin:admins", () => api<{ data: AdminMember[] }>("/admin/admins", { token }), 15_000)

import { api, cachedGet, invalidate } from "@/services/http"
import type {
  AdminUser,
  AdminUserDetail,
  LogsPage,
  Transaction,
} from "@/services/types"

export const listUsers = (token: string, limit?: number, offset?: number, search?: string, status?: string) => {
  const params = new URLSearchParams()
  if (limit) params.set("limit", String(limit))
  if (offset) params.set("offset", String(offset))
  if (search) params.set("search", search)
  if (status) params.set("status", status)
  const qs = params.toString()
  return cachedGet(`admin:users:${qs}`, () =>
    api<{ data: AdminUser[]; total: number; counts?: Record<string, number> }>(
      `/admin/users${qs ? `?${qs}` : ""}`,
      { token },
    ), 15_000)
}

export const createUser = async (
  token: string,
  input: { email: string; name?: string; password: string; status?: string },
) => {
  const res = await api<AdminUser>("/admin/users", {
    method: "POST",
    token,
    body: JSON.stringify(input),
  })
  invalidate("admin:users")
  return res
}

export const getUser = (token: string, id: string) =>
  api<AdminUserDetail>(`/admin/users/${id}`, { token })

export const getUserLogs = (
  token: string,
  id: string,
  limit?: number,
  offset?: number,
) => {
  const params = new URLSearchParams()
  if (limit) params.set("limit", String(limit))
  if (offset) params.set("offset", String(offset))
  const qs = params.toString()
  return api<LogsPage>(`/admin/users/${id}/logs${qs ? `?${qs}` : ""}`, { token })
}

export const getUserTransactions = (
  token: string,
  id: string,
  limit?: number,
  offset?: number,
) => {
  const params = new URLSearchParams()
  if (limit) params.set("limit", String(limit))
  if (offset) params.set("offset", String(offset))
  const qs = params.toString()
  return api<{ data: Transaction[] }>(
    `/admin/users/${id}/transactions${qs ? `?${qs}` : ""}`,
    { token },
  )
}

export const updateUser = async (token: string, id: string, status: string) => {
  const res = await api<AdminUser>(`/admin/users/${id}`, {
    method: "PATCH",
    token,
    body: JSON.stringify({ status }),
  })
  invalidate("admin:users")
  return res
}

export const assignRole = async (token: string, id: string, role: string) => {
  const res = await api<AdminUser>(`/admin/users/${id}/roles`, {
    method: "POST",
    token,
    body: JSON.stringify({ role }),
  })
  invalidate("admin:users")
  return res
}

export const revokeRole = async (token: string, id: string, slug: string) => {
  const res = await api<{ status: string }>(`/admin/users/${id}/roles/${slug}`, {
    method: "DELETE",
    token,
  })
  invalidate("admin:users")
  return res
}

export const grantCredit = async (
  token: string,
  userId: string,
  amount: number,
  type?: string,
  description?: string,
) => {
  const res = await api<{ status: string }>("/admin/credits", {
    method: "POST",
    token,
    body: JSON.stringify({ user_id: userId, amount, type, description }),
  })
  invalidate("admin:users")
  return res
}

export const getUsage = (token: string) =>
  cachedGet(
    "admin-usage",
    () =>
      api<{
        total_users: number
        active_users: number
        revenue: {
          requests: number
          total_charged: number
          total_cost: number
          gross_revenue: number
        }
      }>("/admin/usage", { token }),
    20_000,
  )

export const getHealth = (token: string) =>
  cachedGet(
    "admin-health",
    () =>
      api<{
        database: { ok: boolean }
        providers: unknown[]
        stats: unknown
      }>("/admin/health", { token }),
    20_000,
  )

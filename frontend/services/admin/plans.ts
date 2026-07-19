import { api, cachedGet, invalidate } from "@/services/http"
import type { Plan } from "@/services/types"

export const adminListPlans = (token: string) =>
  cachedGet("admin:plans", () => api<{ data: Plan[] }>("/admin/plans", { token }), 15_000)

export interface PlanInput {
  name: string
  price: number
  duration_days: number
  description?: string | null
  limit_5h_usd: number
  limit_7d_usd: number
  status: string
}

export const createPlan = async (token: string, data: PlanInput) => {
  const res = await api<Plan>("/admin/plans", {
    method: "POST",
    token,
    body: JSON.stringify(data),
  })
  invalidate("admin:plans")
  return res
}

export const updatePlan = async (token: string, id: string, data: PlanInput) => {
  const res = await api<Plan>(`/admin/plans/${id}`, {
    method: "PATCH",
    token,
    body: JSON.stringify(data),
  })
  invalidate("admin:plans")
  return res
}

export const deletePlan = async (token: string, id: string) => {
  const res = await api<unknown>(`/admin/plans/${id}`, { method: "DELETE", token })
  invalidate("admin:plans")
  return res
}

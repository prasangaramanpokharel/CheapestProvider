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
  bonus_percent: number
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

export const getPlanModels = (token: string, planId: string) =>
  api<{ model_ids: string[] }>(`/admin/plans/${planId}/models`, { token }).then(
    (r) => r.model_ids,
  )

export const setPlanModels = (token: string, planId: string, modelIds: string[]) =>
  api<unknown>(`/admin/plans/${planId}/models`, {
    method: "PUT",
    token,
    body: JSON.stringify({ model_ids: modelIds }),
  })

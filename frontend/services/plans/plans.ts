import { api, cachedGet, invalidate } from "@/services/http"
import type { Plan, PlanEnrollment } from "@/services/types"

export const listPlans = (token: string) =>
  cachedGet("plans", () => api<{ data: Plan[] }>("/plans", { token }), 60_000)

export const getCurrentPlan = (token: string) =>
  cachedGet("plans:current", () => api<PlanEnrollment>("/plans/current", { token }), 30_000)

export const enrollPlan = async (token: string, planId: string) => {
  const res = await api<PlanEnrollment>("/plans/enroll", {
    method: "POST",
    token,
    body: JSON.stringify({ plan_id: planId }),
  })
  invalidate("plans")
  invalidate("usage-limits") // new plan caps apply immediately
  return res
}

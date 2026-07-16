import { api } from "@/services/http"
import type { Plan, PlanEnrollment } from "@/services/types"

export const listPlans = (token: string) =>
  api<{ data: Plan[] }>("/plans", { token })

export const getCurrentPlan = (token: string) =>
  api<PlanEnrollment>("/plans/current", { token })

export const enrollPlan = (token: string, planId: string) =>
  api<PlanEnrollment>("/plans/enroll", {
    method: "POST",
    token,
    body: JSON.stringify({ plan_id: planId }),
  })

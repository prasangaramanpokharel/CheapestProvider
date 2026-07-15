import { api, cachedGet } from "@/services/http"
import type { DashboardData } from "@/services/types"

export const getDashboard = (token: string) =>
  cachedGet("dashboard", () => api<DashboardData>("/dashboard", { token }), 20_000)

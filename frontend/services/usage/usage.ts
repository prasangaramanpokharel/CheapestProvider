import { api, cachedGet } from "@/services/http"
import type { UsageLimits, UsageSummary, ModelUsage, DailyUsage } from "@/services/types"

export const getUsageSummary = (token: string) =>
  cachedGet("usage-summary", () => api<UsageSummary>("/usage/summary", { token }), 15_000)

export const getUsageLimits = (token: string) =>
  cachedGet("usage-limits", () => api<UsageLimits>("/usage/limits", { token }), 15_000)

export const getTopModels = (token: string, limit = 5) =>
  cachedGet(
    `usage-top-models-${limit}`,
    () => api<{ data: ModelUsage[] }>(`/usage/top-models?limit=${limit}`, { token }),
    15_000,
  )

export const getDailyUsage = (token: string, days = 30) =>
  cachedGet(
    `usage-daily-${days}`,
    () => api<{ data: DailyUsage[] }>(`/usage/daily?days=${days}`, { token }),
    15_000,
  )

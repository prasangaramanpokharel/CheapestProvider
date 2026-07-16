import { api, cachedGet } from "@/services/http"
import type { UsageLimits, UsageSummary } from "@/services/types"

export const getUsageSummary = (token: string) =>
  cachedGet("usage-summary", () => api<UsageSummary>("/usage/summary", { token }), 20_000)

export const getUsageLimits = (token: string) =>
  cachedGet("usage-limits", () => api<UsageLimits>("/usage/limits", { token }), 20_000)

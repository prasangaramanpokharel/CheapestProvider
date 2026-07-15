import { api, cachedGet } from "@/services/http"
import type { UsageSummary } from "@/services/types"

export const getUsageSummary = (token: string) =>
  cachedGet("usage-summary", () => api<UsageSummary>("/usage/summary", { token }), 20_000)

import { api, cachedGet } from "@/services/http"

// RevenueReport mirrors GET /admin/revenue: platform profit + cache economics.
export interface RevenueReport {
  revenue: {
    requests: number
    total_charged: number
    total_cost: number
    gross_revenue: number
    cache_hits: number
    cache_read_tokens: number
    cache_savings: number
  }
  margin_pct: number
  cache_hit_rate_pct: number
  cache_saving_pct: number
}

export const getRevenue = (token: string) =>
  cachedGet(
    "admin-revenue",
    () => api<RevenueReport>("/admin/revenue", { token }),
    20_000,
  )

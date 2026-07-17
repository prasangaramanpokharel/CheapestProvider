// Derives each plan's feature list on the client from data the plans page already
// fetches. This adds zero API/DB/server load — it is pure render logic — so it stays
// fully concurrency-safe. Tier detection mirrors the backend's routing rule
// (includePremium := plan.Price > 0 in internal/api/v1/core/auto.go) so what the UI
// advertises and what auto routing actually does never diverge.
import type { Plan } from "@/services/types"

// Feature is one row in a plan card. `key` resolves against the plans.features.*
// i18n namespace; `vars` are interpolated by the caller's t(); `included` toggles the
// checkmark vs the muted "not included" style.
export interface Feature {
  key: string
  included: boolean
  vars?: Record<string, string | number>
}

// isFreeTier matches the backend: only price-0 plans are the open-pool free tier.
export function isFreeTier(plan: Plan): boolean {
  return plan.price === 0
}

// planFeatures returns the ordered feature rows for a plan. Rows are the same across
// tiers so the cards line up visually; only `included` and the cap numbers change,
// which makes the free-vs-paid difference obvious at a glance.
export function planFeatures(plan: Plan): Feature[] {
  const paid = !isFreeTier(plan)
  const caps = {
    limit5h: plan.limit_5h_usd.toFixed(2),
    limit7d: plan.limit_7d_usd.toFixed(2),
  }
  return [
    { key: "autoRouting", included: true },
    { key: "agentic", included: true },
    { key: "failover", included: true },
    { key: "caps", included: true, vars: caps },
    { key: "premiumModels", included: paid },
    { key: "namedModel", included: paid },
    { key: "priority", included: paid },
  ]
}

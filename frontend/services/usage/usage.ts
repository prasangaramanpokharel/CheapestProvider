import { api } from "@/services/http"
import type { UsageSummary } from "@/services/types"

export const getUsageSummary = (token: string) =>
  api<UsageSummary>("/usage/summary", { token })

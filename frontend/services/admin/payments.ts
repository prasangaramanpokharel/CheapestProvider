import { api, cachedGet } from "@/services/http"
import type { Payment } from "@/services/types"

export const adminListPayments = (token: string) =>
  cachedGet("admin:payments", () => api<{ data: Payment[] }>("/admin/payments", { token }), 15_000)

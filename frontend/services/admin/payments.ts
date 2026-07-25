import { api, cachedGet } from "@/services/http"
import type { Payment } from "@/services/types"

export const adminListPayments = (token: string, offset = 0, limit = 50) =>
  cachedGet(`admin:payments:${offset}:${limit}`, () =>
    api<{ data: Payment[]; total: number }>(
      `/admin/payments?limit=${limit}&offset=${offset}`, { token }), 15_000)

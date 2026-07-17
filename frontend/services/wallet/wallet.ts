import { api, cachedGet } from "@/services/http"
import type { Wallet, Transaction } from "@/services/types"

export const getWallet = (token: string) =>
  cachedGet("wallet", () => api<Wallet>("/wallet", { token }), 15_000)

export const getBalance = (token: string) =>
  cachedGet("wallet:balance", () => api<{ balance: number }>("/wallet/balance", { token }), 15_000)

export const getTransactions = (
  token: string,
  limit?: number,
  offset?: number,
) => {
  const params = new URLSearchParams()
  if (limit) params.set("limit", String(limit))
  if (offset) params.set("offset", String(offset))
  const qs = params.toString()
  return cachedGet(`wallet:txns:${qs}`, () =>
    api<{ data: Transaction[]; limit: number; offset: number }>(
      `/wallet/transactions${qs ? `?${qs}` : ""}`,
      { token },
    ), 15_000)
}

import { api, invalidate } from "@/services/http"
import type { Plan, Transaction } from "@/services/types"

export interface RedeemResult {
  credited: number
  balance: number
  transaction?: Transaction
  plan?: Plan
}

export const redeemCode = async (token: string, code: string) => {
  const res = await api<RedeemResult>("/redeem-codes/redeem", {
    method: "POST",
    token,
    body: JSON.stringify({ code }),
  })
  invalidate("wallet")
  invalidate("plans")
  invalidate("dashboard")
  return res
}

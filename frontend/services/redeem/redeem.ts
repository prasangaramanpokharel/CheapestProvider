import { api, cachedGet, invalidate } from "@/services/http"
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

export interface RedeemCode {
  id: string
  code: string
  credit: number
  currency: string
  status: "active" | "claimed" | "expired" | "disabled"
  plan_id?: string
  plan_name?: string
  expires_at?: string
  claimed_by?: string
  claimed_at?: string
  created_at: string
}

export interface GenerateCodesInput {
  credit: number
  plan_id?: string
  expires_at?: string
  count: number
}

export const adminListRedeemCodes = (token: string, status?: string, offset = 0, limit = 50) => {
  const qs = new URLSearchParams({ limit: String(limit), offset: String(offset) })
  if (status) qs.set("status", status)
  return cachedGet(`admin:redeem-codes:${status ?? ""}:${offset}:${limit}`, () =>
    api<{ data: RedeemCode[]; total: number }>(`/admin/redeem-codes?${qs}`, { token }), 10_000)
}

export const adminGenerateRedeemCodes = async (token: string, data: GenerateCodesInput) => {
  const res = await api<{ data: RedeemCode[] }>("/admin/redeem-codes", {
    method: "POST",
    token,
    body: JSON.stringify(data),
  })
  invalidate("admin:redeem-codes")
  return res
}

export const adminSetRedeemCodeStatus = async (token: string, id: string, status: "active" | "disabled") => {
  await api<void>(`/admin/redeem-codes/${id}`, {
    method: "PATCH",
    token,
    body: JSON.stringify({ status }),
  })
  invalidate("admin:redeem-codes")
}

export const adminDeleteRedeemCode = async (token: string, id: string) => {
  await api<void>(`/admin/redeem-codes/${id}`, { method: "DELETE", token })
  invalidate("admin:redeem-codes")
}

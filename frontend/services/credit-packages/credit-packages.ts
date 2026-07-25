import { api, cachedGet, invalidate } from "@/services/http"
import type { CreditPackage } from "@/services/types"

// User-facing catalog: active packages only.
export const listCreditPackages = (token: string) =>
  cachedGet("credit-packages", () =>
    api<{ data: CreditPackage[]; min_topup_usd?: number }>("/credit-packages", { token }), 30_000)

// Admin: every package including inactive.
export const adminListCreditPackages = (token: string) =>
  cachedGet("admin:credit-packages", () =>
    api<{ data: CreditPackage[] }>("/admin/credit-packages", { token }), 15_000)

export interface CreditPackageInput {
  name: string
  price: number
  bonus_percent: number
  sort_order?: number
  status?: string
}

export const createCreditPackage = async (token: string, data: CreditPackageInput) => {
  const res = await api<CreditPackage>("/admin/credit-packages", {
    method: "POST",
    token,
    body: JSON.stringify(data),
  })
  invalidate("admin:credit-packages")
  invalidate("credit-packages")
  return res
}

export const updateCreditPackage = async (token: string, id: string, data: CreditPackageInput) => {
  const res = await api<CreditPackage>(`/admin/credit-packages/${id}`, {
    method: "PATCH",
    token,
    body: JSON.stringify(data),
  })
  invalidate("admin:credit-packages")
  invalidate("credit-packages")
  return res
}

export const deleteCreditPackage = async (token: string, id: string) => {
  await api<void>(`/admin/credit-packages/${id}`, { method: "DELETE", token })
  invalidate("admin:credit-packages")
  invalidate("credit-packages")
}

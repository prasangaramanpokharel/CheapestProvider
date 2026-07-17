import { api, cachedGet, invalidate } from "@/services/http"
import type { Payment } from "@/services/types"

export type PaymentMethod = "oxapay" | "khalti"

export const createPayment = async (
  token: string,
  amount: number,
  method: PaymentMethod = "oxapay",
  packageId?: string,
) => {
  const res = await api<Payment>("/payments", {
    method: "POST",
    token,
    body: JSON.stringify({ amount, method, package_id: packageId }),
  })
  invalidate("payments")
  return res
}

export const listPayments = (token: string) =>
  cachedGet("payments", () => api<{ data: Payment[] }>("/payments", { token }), 15_000)

export const getPayment = (token: string, id: string) =>
  api<Payment>(`/payments/${id}`, { token })

export const verifyPayment = async (token: string, id: string) => {
  const res = await api<Payment>(`/payments/${id}/verify`, { method: "POST", token })
  invalidate("payments")
  return res
}

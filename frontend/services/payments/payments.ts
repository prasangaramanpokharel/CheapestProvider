import { api, cachedGet, invalidate, API_URL, ApiError } from "@/services/http"
import type { Payment } from "@/services/types"

export type PaymentMethod = "oxapay" | "khalti"

export const createPayment = async (
  token: string,
  amount: number,
  method: PaymentMethod = "oxapay",
  packageId?: string,
  planId?: string,
) => {
  const res = await api<Payment>("/payments", {
    method: "POST",
    token,
    body: JSON.stringify({ amount, method, package_id: packageId, plan_id: planId }),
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

// downloadReceipt fetches the server-rendered receipt as an authenticated blob
// (a plain <a href> can't attach the bearer token) and triggers a browser save.
export const downloadReceipt = async (token: string, id: string) => {
  const res = await fetch(`${API_URL}/payments/${id}/receipt`, {
    headers: { Authorization: `Bearer ${token}` },
  })
  if (!res.ok) {
    const body = (await res.json().catch(() => ({}))) as { error?: { code?: string; message?: string } }
    const e = body.error ?? {}
    throw new ApiError(res.status, e.code ?? "error", e.message ?? res.statusText)
  }
  const blob = await res.blob()
  const url = URL.createObjectURL(blob)
  const a = document.createElement("a")
  a.href = url
  a.download = `receipt-${id.slice(0, 8)}.html`
  document.body.appendChild(a)
  a.click()
  a.remove()
  URL.revokeObjectURL(url)
}

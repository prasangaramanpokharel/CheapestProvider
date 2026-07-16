import { api } from "@/services/http"
import type { Payment } from "@/services/types"

export type PaymentMethod = "oxapay" | "khalti"

export const createPayment = (token: string, amount: number, method: PaymentMethod = "oxapay") =>
  api<Payment>("/payments", {
    method: "POST",
    token,
    body: JSON.stringify({ amount, method }),
  })

export const listPayments = (token: string) =>
  api<{ data: Payment[] }>("/payments", { token })

export const getPayment = (token: string, id: string) =>
  api<Payment>(`/payments/${id}`, { token })

export const verifyPayment = (token: string, id: string) =>
  api<Payment>(`/payments/${id}/verify`, { method: "POST", token })

import { api } from "@/services/http"
import type { Payment } from "@/services/types"

export const createPayment = (token: string, amount: number) =>
  api<Payment>("/payments", {
    method: "POST",
    token,
    body: JSON.stringify({ amount }),
  })

export const listPayments = (token: string) =>
  api<{ data: Payment[] }>("/payments", { token })

export const getPayment = (token: string, id: string) =>
  api<Payment>(`/payments/${id}`, { token })

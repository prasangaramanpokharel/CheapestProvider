import { api } from "@/services/http"
import type { Payment } from "@/services/types"

export const adminListPayments = (token: string) =>
  api<{ data: Payment[] }>("/admin/payments", { token })

"use client"

import useSWR from "swr"
import { getToken } from "@/services/token"
import { listPayments } from "@/services/payments/payments"
import { authKey } from "./swr-keys"

// Payment / invoice history. refresh() after creating or verifying a payment.
export function usePayments() {
  const token = getToken()
  const { data, error, isLoading, mutate } = useSWR(
    authKey(token, "payments"),
    () => listPayments(token!),
  )
  return { payments: data?.data ?? [], error, isLoading, refresh: mutate }
}

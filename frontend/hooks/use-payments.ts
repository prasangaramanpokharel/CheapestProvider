"use client"

import useSWR from "swr"
import { getToken } from "@/services/token"
import { listPayments } from "@/services/payments/payments"
import type { Payment } from "@/services/types"
import { authKey } from "./swr-keys"

// Payment / invoice history.
export function usePayments() {
  const token = getToken()
  const { data, error, isLoading, isValidating, mutate } = useSWR(
    authKey(token, "payments"),
    () => listPayments(token!),
    {
      dedupingInterval: 5_000,
    },
  )

  return {
    payments: (data?.data ?? []) as Payment[],
    error,
    isLoading,
    isValidating,
    refresh: mutate,
  }
}

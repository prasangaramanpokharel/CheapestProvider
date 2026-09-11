"use client"

import useSWR from "swr"
import { getToken } from "@/services/token"
import {
  listCreditPackages,
  adminListCreditPackages,
} from "@/services/credit-packages/credit-packages"
import type { CreditPackage } from "@/services/types"
import { authKey } from "./swr-keys"

// User-facing credit package catalog (active only).
// Catalog is static so we deduplicate for 60s and skip revalidation on window focus.
export function useCreditPackages() {
  const token = getToken()
  const { data, error, isLoading, isValidating, mutate } = useSWR(
    authKey(token, "credit-packages"),
    () => listCreditPackages(token!),
    {
      dedupingInterval: 60_000,
      revalidateOnFocus: false,
    },
  )

  return {
    packages: (data?.data ?? []) as CreditPackage[],
    minTopUp: data?.min_topup_usd ?? 0,
    error,
    isLoading,
    isValidating,
    refresh: mutate,
  }
}

// Admin catalog: every package including inactive.
export function useAdminCreditPackages() {
  const token = getToken()
  const { data, error, isLoading, isValidating, mutate } = useSWR(
    authKey(token, "admin:credit-packages"),
    () => adminListCreditPackages(token!),
    {
      dedupingInterval: 10_000,
    },
  )

  return {
    packages: (data?.data ?? []) as CreditPackage[],
    error,
    isLoading,
    isValidating,
    refresh: mutate,
  }
}

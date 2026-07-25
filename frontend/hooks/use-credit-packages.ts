"use client"

import useSWR from "swr"
import { getToken } from "@/services/token"
import {
  listCreditPackages,
  adminListCreditPackages,
} from "@/services/credit-packages/credit-packages"
import { authKey } from "./swr-keys"

// User-facing credit package catalog (active only).
export function useCreditPackages() {
  const token = getToken()
  const { data, error, isLoading, mutate } = useSWR(
    authKey(token, "credit-packages"),
    () => listCreditPackages(token!),
  )
  return {
    packages: data?.data ?? [],
    minTopUp: data?.min_topup_usd ?? 0,
    error,
    isLoading,
    refresh: mutate,
  }
}

// Admin catalog: every package including inactive.
export function useAdminCreditPackages() {
  const token = getToken()
  const { data, error, isLoading, mutate } = useSWR(
    authKey(token, "admin:credit-packages"),
    () => adminListCreditPackages(token!),
  )
  return { packages: data?.data ?? [], error, isLoading, refresh: mutate }
}

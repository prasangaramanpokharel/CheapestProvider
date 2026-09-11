"use client"

import useSWR from "swr"
import { getToken } from "@/services/token"
import { listPlans, getCurrentPlan } from "@/services/plans/plans"
import { listModels } from "@/services/admin/catalog"
import type { Plan, PlanEnrollment, Model } from "@/services/types"
import { authKey } from "./swr-keys"

// User-facing plans catalog. Marked with long deduping interval because plans
// rarely change within a session.
export function usePlans() {
  const token = getToken()
  const { data, error, isLoading, isValidating, mutate } = useSWR(
    authKey(token, "plans"),
    () => listPlans(token!),
    {
      dedupingInterval: 60_000,
      revalidateOnFocus: false,
    },
  )

  return {
    plans: (data?.data ?? []) as Plan[],
    error,
    isLoading,
    isValidating,
    refresh: mutate,
  }
}

// User's active plan subscription.
export function useCurrentPlan() {
  const token = getToken()
  const { data, error, isLoading, isValidating, mutate } = useSWR(
    authKey(token, "plans:current"),
    () => getCurrentPlan(token!).catch(() => null),
    {
      dedupingInterval: 10_000,
    },
  )

  return {
    current: (data ?? null) as PlanEnrollment | null,
    error,
    isLoading,
    isValidating,
    refresh: mutate,
  }
}

// Available model catalog.
export function useModels() {
  const token = getToken()
  const { data, error, isLoading, isValidating, mutate } = useSWR(
    authKey(token, "models"),
    () => listModels(token!),
    {
      dedupingInterval: 60_000,
      revalidateOnFocus: false,
    },
  )

  return {
    models: (data?.data ?? []) as Model[],
    error,
    isLoading,
    isValidating,
    refresh: mutate,
  }
}

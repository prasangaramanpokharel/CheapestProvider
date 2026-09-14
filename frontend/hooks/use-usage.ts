"use client"

import useSWR from "swr"
import { getToken } from "@/services/token"
import {
  getUsageSummary,
  getUsageLimits,
  getTopModels,
  getDailyUsage,
} from "@/services/usage/usage"
import type { UsageSummary, UsageLimits, ModelUsage, DailyUsage } from "@/services/types"
import { authKey } from "./swr-keys"

// Current user usage summary (tokens, cost, requests).
export function useUsageSummary() {
  const token = getToken()
  const { data, error, isLoading, isValidating, mutate } = useSWR(
    authKey(token, "usage:summary"),
    () => getUsageSummary(token!),
    {
      dedupingInterval: 5_000,
    },
  )

  return {
    summary: (data ?? null) as UsageSummary | null,
    error,
    isLoading,
    isValidating,
    refresh: mutate,
  }
}

// User rolling limits and throughput caps.
export function useUsageLimits() {
  const token = getToken()
  const { data, error, isLoading, isValidating, mutate } = useSWR(
    authKey(token, "usage:limits"),
    () => getUsageLimits(token!),
    {
      dedupingInterval: 10_000,
    },
  )

  return {
    limits: (data ?? null) as UsageLimits | null,
    error,
    isLoading,
    isValidating,
    refresh: mutate,
  }
}

// Top models by request count and spend.
export function useTopModels(limit = 5) {
  const token = getToken()
  const { data, error, isLoading, isValidating, mutate } = useSWR(
    authKey(token, `usage:top-models:${limit}`),
    () => getTopModels(token!, limit),
    {
      dedupingInterval: 10_000,
    },
  )

  return {
    topModels: (data?.data ?? []) as ModelUsage[],
    error,
    isLoading,
    isValidating,
    refresh: mutate,
  }
}

// Per-day usage breakdown over the past N days.
export function useDailyUsage(days = 30) {
  const token = getToken()
  const { data, error, isLoading, isValidating, mutate } = useSWR(
    authKey(token, `usage:daily:${days}`),
    () => getDailyUsage(token!, days),
    {
      dedupingInterval: 15_000,
    },
  )

  return {
    dailyUsage: (data?.data ?? []) as DailyUsage[],
    error,
    isLoading,
    isValidating,
    refresh: mutate,
  }
}

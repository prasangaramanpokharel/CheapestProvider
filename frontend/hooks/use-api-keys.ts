"use client"

import useSWR from "swr"
import { getToken } from "@/services/token"
import { listKeys } from "@/services/api-keys/api-keys"
import type { ApiKey } from "@/services/types"
import { authKey } from "./swr-keys"

// API keys list with per-key spend metrics and optimistic mutation helpers.
export function useApiKeys() {
  const token = getToken()
  const key = authKey(token, "api-keys")

  const { data, error, isLoading, isValidating, mutate } = useSWR(
    key,
    () => listKeys(token!),
    {
      dedupingInterval: 5_000,
    },
  )

  const optimisticDelete = (id: string) => {
    return mutate(
      (prev) => (prev ? { ...prev, data: (prev.data ?? []).filter((k) => k.id !== id) } : prev),
      { revalidate: false },
    )
  }

  const optimisticToggle = (id: string, active: boolean) => {
    return mutate(
      (prev) =>
        prev
          ? {
              ...prev,
              data: (prev.data ?? []).map((k) => (k.id === id ? { ...k, is_active: active } : k)),
            }
          : prev,
      { revalidate: false },
    )
  }

  return {
    keys: (data?.data ?? []) as ApiKey[],
    error,
    isLoading,
    isValidating,
    refresh: mutate,
    optimisticDelete,
    optimisticToggle,
  }
}

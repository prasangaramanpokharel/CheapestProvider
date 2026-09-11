"use client"

import useSWR from "swr"
import { getToken } from "@/services/token"
import { me } from "@/services/auth/auth"
import type { User } from "@/services/types"
import { authKey } from "./swr-keys"

// Current authenticated user. Shared by header, sidebar, and profile.
// SWR deduplicates across all mounted components.
export function useMe() {
  const token = getToken()
  const { data, error, isLoading, isValidating, mutate } = useSWR(
    authKey(token, "me"),
    () => me(token!),
    {
      dedupingInterval: 5_000,
    },
  )

  const optimisticUpdateUser = (patch: Partial<User>) => {
    return mutate(
      (prev) => (prev ? { ...prev, ...patch } : prev),
      { revalidate: false },
    )
  }

  return {
    user: (data ?? null) as User | null,
    error,
    isLoading,
    isValidating,
    refresh: mutate,
    optimisticUpdateUser,
  }
}

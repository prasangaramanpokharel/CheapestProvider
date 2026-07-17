"use client"

import useSWR from "swr"
import { getToken } from "@/services/token"
import { me } from "@/services/auth/auth"
import { authKey } from "./swr-keys"

// Current authenticated user. Shared by the header, sidebar, and profile — SWR
// dedupes so they trigger a single request.
export function useMe() {
  const token = getToken()
  const { data, error, isLoading, mutate } = useSWR(
    authKey(token, "me"),
    () => me(token!),
  )
  return { user: data ?? null, error, isLoading, refresh: mutate }
}

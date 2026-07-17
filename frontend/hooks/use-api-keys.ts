"use client"

import useSWR from "swr"
import { getToken } from "@/services/token"
import { listKeys } from "@/services/api-keys/api-keys"
import { authKey } from "./swr-keys"

// API keys list (with per-key spend from the backend). Mutations in the page
// call refresh() after the awaited create/rotate/delete.
export function useApiKeys() {
  const token = getToken()
  const { data, error, isLoading, mutate } = useSWR(
    authKey(token, "api-keys"),
    () => listKeys(token!),
  )
  return { keys: data?.data ?? [], error, isLoading, refresh: mutate }
}

"use client"

import useSWR from "swr"
import { getToken } from "@/services/token"
import { getDashboard } from "@/services/dashboard/dashboard"
import { invalidate } from "@/services/http"
import { authKey } from "./swr-keys"

// Dashboard overview stats. refresh() drops the TTL cache then revalidates so
// the Refresh button always pulls fresh data from the API.
export function useDashboard() {
  const token = getToken()
  const { data, error, isLoading, mutate } = useSWR(
    authKey(token, "dashboard"),
    () => getDashboard(token!),
  )
  return {
    data: data ?? null,
    error,
    isLoading,
    refresh: () => {
      invalidate("dashboard")
      return mutate()
    },
  }
}

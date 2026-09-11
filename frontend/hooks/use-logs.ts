"use client"

import useSWR from "swr"
import { getToken } from "@/services/token"
import { getLogs, refreshLogs, type LogsQuery } from "@/services/logs/logs"
import type { LogsPage, UsageLog } from "@/services/types"
import { authKey } from "./swr-keys"

// Request logs list with filtering and pagination.
export function useLogs(query: LogsQuery = {}) {
  const token = getToken()
  const { status, model, search, limit = 25, offset = 0 } = query

  const { data, error, isLoading, isValidating, mutate } = useSWR(
    authKey(token, "logs", status ?? "", model ?? "", search ?? "", limit, offset),
    () => getLogs(token!, { status, model, search, limit, offset }),
    {
      keepPreviousData: true,
      dedupingInterval: 5_000,
    },
  )

  const handleRefresh = async () => {
    refreshLogs()
    return mutate()
  }

  return {
    page: data as LogsPage | undefined,
    logs: (data?.data ?? []) as UsageLog[],
    total: data?.total ?? 0,
    error,
    isLoading,
    isValidating,
    refresh: handleRefresh,
  }
}

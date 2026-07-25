"use client"

import useSWR from "swr"
import { getToken } from "@/services/token"
import { adminListRedeemCodes } from "@/services/redeem/redeem"
import { authKey } from "./swr-keys"

// Admin redeem-code list, optionally filtered by status.
export function useAdminRedeemCodes(status?: string, offset = 0, limit = 50) {
  const token = getToken()
  const { data, error, isLoading, mutate } = useSWR(
    authKey(token, "admin:redeem-codes", `${status ?? ""}:${offset}`),
    () => adminListRedeemCodes(token!, status, offset, limit),
  )
  return {
    codes: data?.data ?? [],
    total: data?.total ?? 0,
    error,
    isLoading,
    refresh: mutate,
  }
}

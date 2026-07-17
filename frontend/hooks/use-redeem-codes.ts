"use client"

import useSWR from "swr"
import { getToken } from "@/services/token"
import { adminListRedeemCodes } from "@/services/redeem/redeem"
import { authKey } from "./swr-keys"

// Admin redeem-code list, optionally filtered by status.
export function useAdminRedeemCodes(status?: string) {
  const token = getToken()
  const { data, error, isLoading, mutate } = useSWR(
    authKey(token, "admin:redeem-codes", status),
    () => adminListRedeemCodes(token!, status),
  )
  return { codes: data?.data ?? [], error, isLoading, refresh: mutate }
}

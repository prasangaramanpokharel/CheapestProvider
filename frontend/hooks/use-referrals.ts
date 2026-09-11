"use client"

import useSWR from "swr"
import { getToken } from "@/services/token"
import { getReferralOverview, type ReferralOverview } from "@/services/referrals/referrals"
import { authKey } from "./swr-keys"

// Current user referral statistics, invite code, and reward history.
export function useReferralOverview() {
  const token = getToken()
  const { data, error, isLoading, isValidating, mutate } = useSWR(
    authKey(token, "referrals"),
    () => getReferralOverview(token!).catch(() => null),
    {
      dedupingInterval: 30_000,
      revalidateOnFocus: false,
    },
  )

  return {
    referral: (data ?? null) as ReferralOverview | null,
    error,
    isLoading,
    isValidating,
    refresh: mutate,
  }
}

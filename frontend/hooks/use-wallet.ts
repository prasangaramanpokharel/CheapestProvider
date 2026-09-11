"use client"

import useSWR from "swr"
import { getToken } from "@/services/token"
import { getWallet, getTransactions } from "@/services/wallet/wallet"
import type { Wallet, Transaction } from "@/services/types"
import { authKey } from "./swr-keys"

// Current user wallet balance.
export function useWallet() {
  const token = getToken()
  const { data, error, isLoading, isValidating, mutate } = useSWR(
    authKey(token, "wallet"),
    () => getWallet(token!),
    {
      dedupingInterval: 5_000,
    },
  )

  return {
    wallet: (data ?? null) as Wallet | null,
    error,
    isLoading,
    isValidating,
    refresh: mutate,
  }
}

// User transaction history with pagination support.
export function useTransactions(limit = 20) {
  const token = getToken()
  const { data, error, isLoading, isValidating, mutate } = useSWR(
    authKey(token, "wallet:txns", limit),
    () => getTransactions(token!, limit),
    {
      dedupingInterval: 5_000,
      keepPreviousData: true,
    },
  )

  return {
    transactions: (data?.data ?? []) as Transaction[],
    error,
    isLoading,
    isValidating,
    refresh: mutate,
  }
}

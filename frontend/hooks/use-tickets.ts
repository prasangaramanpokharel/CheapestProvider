"use client"

import useSWR from "swr"
import { getToken } from "@/services/token"
import { listTickets, getTicket } from "@/services/support/tickets"
import type { Ticket } from "@/services/types"
import { authKey } from "./swr-keys"

// List all support tickets for current user.
export function useTickets() {
  const token = getToken()
  const { data, error, isLoading, isValidating, mutate } = useSWR(
    authKey(token, "support:tickets"),
    () => listTickets(token!),
    {
      dedupingInterval: 5_000,
    },
  )

  return {
    tickets: (data?.data ?? []) as Ticket[],
    error,
    isLoading,
    isValidating,
    refresh: mutate,
  }
}

// Single support ticket with thread history.
export function useTicket(id: string) {
  const token = getToken()
  const { data, error, isLoading, isValidating, mutate } = useSWR(
    id ? authKey(token, "ticket", id) : null,
    () => getTicket(token!, id),
    {
      dedupingInterval: 5_000,
    },
  )

  return {
    ticket: (data ?? null) as Ticket | null,
    error,
    isLoading,
    isValidating,
    refresh: mutate,
  }
}

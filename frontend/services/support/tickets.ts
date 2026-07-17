import { api, cachedGet, invalidate } from "@/services/http"
import type { Ticket } from "@/services/types"

export const createTicket = async (token: string, subject: string, message: string) => {
  const res = await api<Ticket>("/support/tickets", {
    method: "POST",
    token,
    body: JSON.stringify({ subject, message }),
  })
  invalidate("tickets")
  return res
}

export const listTickets = (token: string) =>
  cachedGet("tickets", () => api<{ data: Ticket[] }>("/support/tickets", { token }), 15_000)

export const getTicket = (token: string, id: string) =>
  api<Ticket>(`/support/tickets/${id}`, { token })

export const replyToTicket = async (token: string, id: string, message: string) => {
  const res = await api<Ticket>(`/support/tickets/${id}/replies`, {
    method: "POST",
    token,
    body: JSON.stringify({ message }),
  })
  invalidate("tickets")
  return res
}

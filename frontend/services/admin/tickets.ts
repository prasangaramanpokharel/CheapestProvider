import { api, cachedGet, invalidate } from "@/services/http"
import type { Ticket } from "@/services/types"

export const listTickets = (token: string) =>
  cachedGet("admin:tickets", () => api<{ data: Ticket[] }>("/admin/tickets", { token }), 15_000)

export const getTicket = (token: string, id: string) =>
  api<Ticket>(`/admin/tickets/${id}`, { token })

export const replyToTicket = async (token: string, id: string, message: string) => {
  const res = await api<Ticket>(`/admin/tickets/${id}/replies`, {
    method: "POST",
    token,
    body: JSON.stringify({ message }),
  })
  invalidate("admin:tickets")
  return res
}

export const updateTicketStatus = async (
  token: string,
  id: string,
  status: "open" | "pending" | "resolved" | "closed",
) => {
  const res = await api<Ticket>(`/admin/tickets/${id}`, {
    method: "PATCH",
    token,
    body: JSON.stringify({ status }),
  })
  invalidate("admin:tickets")
  return res
}

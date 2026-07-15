import { api } from "@/services/http"
import type { Ticket } from "@/services/types"

export const listTickets = (token: string) =>
  api<{ data: Ticket[] }>("/admin/tickets", { token })

export const getTicket = (token: string, id: string) =>
  api<Ticket>(`/admin/tickets/${id}`, { token })

export const replyToTicket = (token: string, id: string, message: string) =>
  api<Ticket>(`/admin/tickets/${id}/replies`, {
    method: "POST",
    token,
    body: JSON.stringify({ message }),
  })

export const updateTicketStatus = (
  token: string,
  id: string,
  status: "open" | "pending" | "resolved" | "closed",
) =>
  api<Ticket>(`/admin/tickets/${id}`, {
    method: "PATCH",
    token,
    body: JSON.stringify({ status }),
  })

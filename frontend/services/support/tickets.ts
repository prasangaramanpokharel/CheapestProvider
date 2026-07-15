import { api } from "@/services/http"
import type { Ticket } from "@/services/types"

export const createTicket = (token: string, subject: string, message: string) =>
  api<Ticket>("/support/tickets", {
    method: "POST",
    token,
    body: JSON.stringify({ subject, message }),
  })

export const listTickets = (token: string) =>
  api<{ data: Ticket[] }>("/support/tickets", { token })

export const getTicket = (token: string, id: string) =>
  api<Ticket>(`/support/tickets/${id}`, { token })

export const replyToTicket = (token: string, id: string, message: string) =>
  api<Ticket>(`/support/tickets/${id}/replies`, {
    method: "POST",
    token,
    body: JSON.stringify({ message }),
  })

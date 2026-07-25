"use client"

import { useState } from "react"
import Link from "next/link"
import { useTranslations } from "next-intl"
import useSWR from "swr"

import { authKey } from "@/hooks/swr-keys"
import { getToken } from "@/services/token"
import { getTicket, replyToTicket } from "@/services/support/tickets"
import { ApiError } from "@/services/http"
import type { Ticket } from "@/services/types"

import { Card, CardContent } from "@/components/ui/card"
import { Button } from "@/components/ui/button"
import { Textarea } from "@/components/ui/textarea"
import { Badge } from "@/components/ui/badge"
import { Skeleton } from "@/components/ui/skeleton"
import { EmptyState } from "@/components/ui/empty-state"
import { Message, MessageContent, MessageFooter, MessageGroup } from "@/components/ui/message"
import { Bubble, BubbleContent } from "@/components/ui/bubble"
import { toast } from "sonner"
import { HugeiconsIcon } from "@hugeicons/react"
import { ArrowLeft01Icon } from "@hugeicons/core-free-icons"

const statusBadge: Record<Ticket["status"], "default" | "secondary" | "outline" | "destructive"> = {
  open: "default",
  pending: "secondary",
  resolved: "outline",
  closed: "outline",
}

export function TicketView({ ticketId }: { ticketId: string }) {
  const t = useTranslations("support")
  const token = getToken() || ""
  const [reply, setReply] = useState("")
  const [sending, setSending] = useState(false)

  const { data: ticket, isLoading, mutate } = useSWR(
    authKey(token || null, "ticket", ticketId),
    () => getTicket(token, ticketId),
  )

  // Resolved/closed tickets are read-only; reopening happens by filing a new one.
  const locked = ticket?.status === "resolved" || ticket?.status === "closed"

  async function handleReply() {
    if (!token || !reply.trim()) return
    setSending(true)
    try {
      await replyToTicket(token, ticketId, reply.trim())
      setReply("")
      await mutate()
    } catch (err) {
      if (err instanceof ApiError) toast.error(err.message)
    } finally {
      setSending(false)
    }
  }

  if (isLoading) {
    return (
      <div className="flex flex-col gap-4">
        <Skeleton className="h-8 w-48" />
        <Skeleton className="h-64 w-full" />
      </div>
    )
  }

  if (!ticket) {
    return (
      <EmptyState
        illustration="logs"
        title={t("notFoundTitle")}
        description={t("notFoundDesc")}
        action={
          <Button render={<Link href="/support" />}>
            {t("backToTickets")}
          </Button>
        }
      />
    )
  }

  return (
    <div className="flex flex-col gap-6">
      <div className="flex flex-col gap-2">
        <Link
          href="/support"
          className="flex w-fit items-center gap-1 text-sm text-muted-foreground hover:text-foreground"
        >
          <HugeiconsIcon icon={ArrowLeft01Icon} strokeWidth={2} className="size-4" />
          {t("backToTickets")}
        </Link>
        <div className="flex flex-wrap items-center gap-3">
          <h2 className="font-heading text-xl font-semibold tracking-tight">{ticket.subject}</h2>
          <Badge variant={statusBadge[ticket.status] || "outline"} className="capitalize">
            {ticket.status}
          </Badge>
        </div>
        <p className="text-xs text-muted-foreground">
          {t("openedOn", { date: new Date(ticket.created_at).toLocaleString() })}
        </p>
      </div>

      <Card>
        <CardContent className="p-4">
          {ticket.messages.length === 0 ? (
            <p className="py-6 text-center text-sm text-muted-foreground">{t("noMessages")}</p>
          ) : (
            <MessageGroup>
              {ticket.messages.map((m) => (
                <Message key={m.id} align={m.is_staff ? "start" : "end"}>
                  <MessageContent>
                    <Bubble
                      variant={m.is_staff ? "muted" : "default"}
                      align={m.is_staff ? "start" : "end"}
                    >
                      <BubbleContent className="rounded-lg px-3 py-2 text-sm">
                        {m.body}
                      </BubbleContent>
                    </Bubble>
                    <MessageFooter>
                      {m.is_staff ? t("staffLabel") : t("youLabel")} ·{" "}
                      {new Date(m.created_at).toLocaleString()}
                    </MessageFooter>
                  </MessageContent>
                </Message>
              ))}
            </MessageGroup>
          )}
        </CardContent>
      </Card>

      {locked ? (
        <p className="text-sm text-muted-foreground">{t("ticketClosedNote")}</p>
      ) : (
        <div className="flex flex-col gap-2">
          <Textarea
            rows={4}
            placeholder={t("replyPlaceholder")}
            value={reply}
            onChange={(e) => setReply(e.target.value)}
          />
          <div className="flex justify-end">
            <Button onClick={handleReply} disabled={sending || !reply.trim()}>
              {sending ? t("sending") : t("sendReply")}
            </Button>
          </div>
        </div>
      )}
    </div>
  )
}

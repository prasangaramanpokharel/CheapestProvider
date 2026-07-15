"use client"

import * as React from "react"
import { useState } from "react"
import { Card, CardContent } from "@/components/ui/card"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { Badge } from "@/components/ui/badge"
import { Skeleton } from "@/components/ui/skeleton"
import { toast } from "sonner"
import { HugeiconsIcon } from "@hugeicons/react"
import {
  TicketIcon,
  Message01Icon,
} from "@hugeicons/core-free-icons"
import type { Ticket } from "@/services/types"
import { listTickets as adminListTickets, getTicket, replyToTicket, updateTicketStatus } from "@/services/admin/tickets"
import { ApiError } from "@/services/http"

export function AdminTicketsPage() {
  const [tickets, setTickets] = useState<Ticket[]>([])
  const [loading, setLoading] = useState(true)
  const [selected, setSelected] = useState<Ticket | null>(null)
  const [detailOpen, setDetailOpen] = useState(false)
  const [replyText, setReplyText] = useState("")
  const [replying, setReplying] = useState(false)

  const token = typeof window !== "undefined" ? localStorage.getItem("access_token") || "" : ""

  React.useEffect(() => {
    if (!token) { setLoading(false); return }
    adminListTickets(token)
      .then((res) => setTickets(res.data))
      .catch(() => {})
      .finally(() => setLoading(false))
  }, [token])

  async function openDetail(id: string) {
    if (!token) { setLoading(false); return }
    try {
      const t = await getTicket(token, id)
      setSelected(t)
      setDetailOpen(true)
    } catch {}
  }

  async function handleReply() {
    if (!token || !selected || !replyText) return
    setReplying(true)
    try {
      await replyToTicket(token, selected.id, replyText)
      toast.success("Reply sent")
      setReplyText("")
      const updated = await getTicket(token, selected.id)
      setSelected(updated)
    } catch (err) {
      if (err instanceof ApiError) toast.error(err.message)
    } finally {
      setReplying(false)
    }
  }

  async function handleStatus(id: string, status: "open" | "pending" | "resolved" | "closed") {
    if (!token) { setLoading(false); return }
    try {
      await updateTicketStatus(token, id, status)
      toast.success(`Status set to ${status}`)
      const res = await adminListTickets(token)
      setTickets(res.data)
      if (selected?.id === id) {
        const updated = await getTicket(token, id)
        setSelected(updated)
      }
    } catch (err) {
      if (err instanceof ApiError) toast.error(err.message)
    }
  }

  const statusBadge: Record<string, "default" | "secondary" | "outline" | "destructive"> = {
    open: "default",
    pending: "secondary",
    resolved: "outline",
    closed: "destructive",
  }

  return (
    <div className="space-y-6">
      <div>
        <h2 className="text-2xl font-bold tracking-tight">Support Tickets</h2>
        <p className="text-sm text-muted-foreground">Manage all user support tickets</p>
      </div>

      <Card>
        <CardContent className="p-0">
          {loading ? (
            <div className="space-y-3 p-6">
              {[1, 2, 3].map((i) => <Skeleton key={i} className="h-12 w-full" />)}
            </div>
          ) : tickets.length === 0 ? (
            <div className="flex flex-col items-center justify-center py-12 text-center">
              <HugeiconsIcon icon={TicketIcon} strokeWidth={1} className="size-12 text-muted-foreground/30 mb-4" />
              <p className="text-lg font-medium text-muted-foreground">No tickets</p>
            </div>
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Subject</TableHead>
                  <TableHead>Status</TableHead>
                  <TableHead>Messages</TableHead>
                  <TableHead>Created</TableHead>
                  <TableHead>Actions</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {tickets.map((t) => (
                  <TableRow key={t.id}>
                    <TableCell className="font-medium">{t.subject}</TableCell>
                    <TableCell>
                      <Badge variant={statusBadge[t.status] || "outline"} className="capitalize">{t.status}</Badge>
                    </TableCell>
                    <TableCell className="text-sm text-muted-foreground">{t.messages?.length ?? 0}</TableCell>
                    <TableCell className="text-sm text-muted-foreground">{new Date(t.created_at).toLocaleDateString()}</TableCell>
                    <TableCell>
                      <div className="flex gap-1">
                        <Button variant="ghost" size="icon-sm" onClick={() => openDetail(t.id)}>
                          <HugeiconsIcon icon={Message01Icon} strokeWidth={2} className="size-4" />
                        </Button>
                      </div>
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          )}
        </CardContent>
      </Card>

      <Dialog open={detailOpen} onOpenChange={setDetailOpen}>
        {selected && (
          <DialogContent className="max-w-lg max-h-[80vh] overflow-y-auto">
            <DialogHeader>
              <DialogTitle>{selected.subject}</DialogTitle>
              <DialogDescription>
                <Badge variant={statusBadge[selected.status] || "outline"} className="capitalize">{selected.status}</Badge>
              </DialogDescription>
            </DialogHeader>
            <div className="space-y-4 py-2">
              {selected.messages?.map((m) => (
                <div key={m.id} className={`p-3 rounded-lg ${m.is_staff ? "bg-primary/10 ml-4" : "bg-muted mr-4"}`}>
                  <p className="text-xs text-muted-foreground mb-1">{m.is_staff ? "Staff" : "User"}</p>
                  <p className="text-sm">{m.body}</p>
                  <p className="text-[10px] text-muted-foreground mt-1">{new Date(m.created_at).toLocaleString()}</p>
                </div>
              ))}
              {(selected.status === "open" || selected.status === "pending") && (
                <div className="space-y-2 pt-2 border-t">
                  <label className="text-sm font-medium">Reply as Staff</label>
                  <Input value={replyText} onChange={(e) => setReplyText(e.target.value)} placeholder="Type your reply..." />
                  <div className="flex justify-between">
                    <div className="flex gap-2">
                      <Button size="sm" variant="outline" onClick={() => handleStatus(selected.id, "resolved")}>Resolve</Button>
                      <Button size="sm" variant="outline" onClick={() => handleStatus(selected.id, "closed")}>Close</Button>
                    </div>
                    <Button size="sm" onClick={handleReply} disabled={replying || !replyText}>
                      {replying ? "Sending..." : "Send Reply"}
                    </Button>
                  </div>
                </div>
              )}
            </div>
          </DialogContent>
        )}
      </Dialog>
    </div>
  )
}

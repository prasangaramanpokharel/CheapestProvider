"use client"

import { useState } from "react"
import { useRouter } from "next/navigation"
import { useTranslations } from "next-intl"
import useSWR from "swr"
import { authKey } from "@/hooks/swr-keys"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Textarea } from "@/components/ui/textarea"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { Badge } from "@/components/ui/badge"
import { Skeleton } from "@/components/ui/skeleton"
import { toast } from "sonner"
import { HugeiconsIcon } from "@hugeicons/react"
import {
  HeadsetIcon,
  Add01Icon,
  Message01Icon,
} from "@hugeicons/core-free-icons"
import { createTicket, listTickets } from "@/services/support/tickets"
import { ApiError } from "@/services/http"

export function SupportPage() {
  const router = useRouter()
  const t = useTranslations("support")
  const tc = useTranslations("common")
  const [subject, setSubject] = useState("")
  const [message, setMessage] = useState("")
  const [creating, setCreating] = useState(false)
  const [open, setOpen] = useState(false)

  const token = typeof window !== "undefined" ? localStorage.getItem("access_token") || "" : ""

  const { data: res, isLoading: loading, mutate } = useSWR(
    authKey(token || null, "support:tickets"),
    () => listTickets(token),
  )
  const tickets = res?.data ?? []

  async function handleCreate() {
    if (!token || !subject || !message) return
    setCreating(true)
    try {
      await createTicket(token, subject, message)
      toast.success(t("ticketCreated"))
      await mutate()
      setOpen(false)
      setSubject("")
      setMessage("")
    } catch (err) {
      if (err instanceof ApiError) toast.error(err.message)
    } finally {
      setCreating(false)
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
      <div className="flex items-center justify-between">
        <div>
          <h2 className="text-2xl font-bold tracking-tight">{t("title")}</h2>
          <p className="text-sm text-muted-foreground">{t("subtitle")}</p>
        </div>
        <Dialog open={open} onOpenChange={setOpen}>
          <DialogTrigger render={<Button />}>
            <HugeiconsIcon icon={Add01Icon} strokeWidth={2} className="mr-2 size-4" />
            {t("newTicket")}
          </DialogTrigger>
          <DialogContent>
            <DialogHeader>
              <DialogTitle>{t("createTicket")}</DialogTitle>
              <DialogDescription>{t("createTicketDesc")}</DialogDescription>
            </DialogHeader>
            <div className="space-y-4 py-4">
              <div className="space-y-2">
                <label className="text-sm font-medium">{t("subject")}</label>
                <Input placeholder={t("subjectPlaceholder")} value={subject} onChange={(e) => setSubject(e.target.value)} />
              </div>
              <div className="space-y-2">
                <label className="text-sm font-medium">{t("message")}</label>
                <Textarea placeholder={t("messagePlaceholder")} value={message} onChange={(e) => setMessage(e.target.value)} rows={4} />
              </div>
            </div>
            <DialogFooter>
              <Button variant="outline" onClick={() => setOpen(false)}>{tc("cancel")}</Button>
              <Button onClick={handleCreate} disabled={creating || !subject || !message}>
                {creating ? t("submitting") : t("submit")}
              </Button>
            </DialogFooter>
          </DialogContent>
        </Dialog>
      </div>

      <Card>
        <CardHeader>
          <CardTitle className="text-lg">{t("yourTickets")}</CardTitle>
        </CardHeader>
        <CardContent className="p-0">
          {loading ? (
            <div className="space-y-3 p-6">
              {[1, 2].map((i) => <Skeleton key={i} className="h-12 w-full" />)}
            </div>
          ) : tickets.length === 0 ? (
            <div className="flex flex-col items-center justify-center py-12 text-center">
              <HugeiconsIcon icon={HeadsetIcon} strokeWidth={1} className="size-12 text-muted-foreground/30 mb-4" />
              <p className="text-lg font-medium text-muted-foreground">{t("noTickets")}</p>
              <p className="text-sm text-muted-foreground/60 mt-1">{t("noTicketsHint")}</p>
            </div>
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>{t("colSubject")}</TableHead>
                  <TableHead>{t("colStatus")}</TableHead>
                  <TableHead>{t("colMessages")}</TableHead>
                  <TableHead>{t("colCreated")}</TableHead>
                  <TableHead>{t("colUpdated")}</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {tickets.map((t) => (
                  <TableRow
                    key={t.id}
                    className="cursor-pointer"
                    onClick={() => router.push(`/support/${t.id}`)}
                  >
                    <TableCell className="font-medium">{t.subject}</TableCell>
                    <TableCell>
                      <Badge variant={statusBadge[t.status] || "outline"} className="capitalize">{t.status}</Badge>
                    </TableCell>
                    <TableCell className="text-sm text-muted-foreground">
                      <span className="flex items-center gap-1">
                        <HugeiconsIcon icon={Message01Icon} strokeWidth={2} className="size-3.5" />
                        {t.message_count ?? t.messages?.length ?? 0}
                      </span>
                    </TableCell>
                    <TableCell className="text-sm text-muted-foreground">{new Date(t.created_at).toLocaleDateString()}</TableCell>
                    <TableCell className="text-sm text-muted-foreground">{new Date(t.updated_at).toLocaleDateString()}</TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          )}
        </CardContent>
      </Card>
    </div>
  )
}

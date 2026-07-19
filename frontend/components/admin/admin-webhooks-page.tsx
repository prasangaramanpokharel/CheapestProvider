"use client"

import { useState } from "react"
import useSWR from "swr"
import { Card, CardContent } from "@/components/ui/card"
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Skeleton } from "@/components/ui/skeleton"
import { HugeiconsIcon } from "@hugeicons/react"
import { ConnectIcon } from "@hugeicons/core-free-icons"
import { adminListWebhooks } from "@/services/admin/records"
import { authKey } from "@/hooks/swr-keys"
import { useTranslations } from "next-intl"

export function AdminWebhooksPage() {
  const t = useTranslations("admin")
  const token = typeof window !== "undefined" ? localStorage.getItem("access_token") || "" : ""
  const [offset, setOffset] = useState(0)

  const { data: res, isLoading: loading } = useSWR(
    authKey(token || null, `admin:webhooks:${offset}`),
    () => adminListWebhooks(token, { offset }),
  )
  const events = res?.data ?? []
  const total = res?.total ?? 0

  return (
    <div className="space-y-6">
      <div>
        <h2 className="text-2xl font-bold tracking-tight">{t("webhooks")}</h2>
        <p className="text-sm text-muted-foreground">{t("webhooksSubtitle")}</p>
      </div>

      <Card>
        <CardContent className="p-0">
          {loading ? (
            <div className="space-y-3 p-6">
              {[1, 2, 3, 4].map((i) => <Skeleton key={i} className="h-12 w-full" />)}
            </div>
          ) : events.length === 0 ? (
            <div className="flex flex-col items-center justify-center py-12 text-center">
              <HugeiconsIcon icon={ConnectIcon} strokeWidth={1} className="size-12 text-muted-foreground/30 mb-4" />
              <p className="text-lg font-medium text-muted-foreground">{t("noWebhooks")}</p>
            </div>
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>{t("colProvider")}</TableHead>
                  <TableHead>{t("colEvent")}</TableHead>
                  <TableHead>{t("colPayment")}</TableHead>
                  <TableHead>{t("colStatus")}</TableHead>
                  <TableHead>{t("colDate")}</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {events.map((ev) => (
                  <TableRow key={ev.id}>
                    <TableCell className="text-sm capitalize">{ev.provider}</TableCell>
                    <TableCell className="font-mono text-xs">{ev.event_type}</TableCell>
                    <TableCell className="font-mono text-xs">{ev.payment_id.slice(0, 8)}…</TableCell>
                    <TableCell>
                      <Badge variant={ev.processed ? "default" : "secondary"}>
                        {ev.processed ? t("processed") : t("pendingState")}
                      </Badge>
                    </TableCell>
                    <TableCell className="text-sm text-muted-foreground whitespace-nowrap">{new Date(ev.created_at).toLocaleString()}</TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          )}
        </CardContent>
      </Card>

      <div className="flex items-center justify-between text-sm text-muted-foreground">
        <span>{t("totalCount", { count: total })}</span>
        <div className="flex gap-2">
          <Button variant="outline" size="sm" disabled={offset === 0} onClick={() => setOffset(Math.max(0, offset - 50))}>{t("prev")}</Button>
          <Button variant="outline" size="sm" disabled={offset + 50 >= total} onClick={() => setOffset(offset + 50)}>{t("next")}</Button>
        </div>
      </div>
    </div>
  )
}

"use client"

import { useState } from "react"
import useSWR from "swr"
import { Card, CardContent } from "@/components/ui/card"
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table"
import { Badge } from "@/components/ui/badge"
import { Input } from "@/components/ui/input"
import { Button } from "@/components/ui/button"
import { Skeleton } from "@/components/ui/skeleton"
import { HugeiconsIcon } from "@hugeicons/react"
import { CodeIcon } from "@hugeicons/core-free-icons"
import { adminListLogs, adminListErrors } from "@/services/admin/records"
import { authKey } from "@/hooks/swr-keys"
import { useTranslations } from "next-intl"

function statusVariant(s: string): "default" | "secondary" | "destructive" | "outline" {
  if (s === "success") return "default"
  if (s === "error" || s === "timeout") return "destructive"
  return "secondary"
}

// AdminLogsPage renders platform-wide request logs. When errorsOnly is set it
// drives the Errors view (failed requests only, no status filter).
export function AdminLogsPage({ errorsOnly = false }: { errorsOnly?: boolean }) {
  const t = useTranslations("admin")
  const token = typeof window !== "undefined" ? localStorage.getItem("access_token") || "" : ""
  const [search, setSearch] = useState("")
  const [status, setStatus] = useState("")
  const [offset, setOffset] = useState(0)

  const key = errorsOnly ? "admin:errors" : "admin:logs"
  const { data: res, isLoading: loading } = useSWR(
    authKey(token || null, `${key}:${search}:${status}:${offset}`),
    () => errorsOnly
      ? adminListErrors(token, { search, offset })
      : adminListLogs(token, { search, status, offset }),
  )
  const logs = res?.data ?? []
  const total = res?.total ?? 0

  return (
    <div className="space-y-6">
      <div>
        <h2 className="text-2xl font-bold tracking-tight">{errorsOnly ? t("errors") : t("requests")}</h2>
        <p className="text-sm text-muted-foreground">
          {errorsOnly ? t("errorsSubtitle") : t("requestsSubtitle")}
        </p>
      </div>

      <div className="flex flex-wrap gap-2">
        <Input
          placeholder={t("searchLogs")}
          value={search}
          onChange={(e) => { setSearch(e.target.value); setOffset(0) }}
          className="max-w-xs"
        />
        {!errorsOnly && (
          <select
            value={status}
            onChange={(e) => { setStatus(e.target.value); setOffset(0) }}
            className="h-9 rounded-md border bg-transparent px-3 text-sm"
          >
            <option value="">{t("allStatuses")}</option>
            <option value="success">success</option>
            <option value="error">error</option>
            <option value="timeout">timeout</option>
          </select>
        )}
      </div>

      <Card>
        <CardContent className="p-0">
          {loading ? (
            <div className="space-y-3 p-6">
              {[1, 2, 3, 4].map((i) => <Skeleton key={i} className="h-12 w-full" />)}
            </div>
          ) : logs.length === 0 ? (
            <div className="flex flex-col items-center justify-center py-12 text-center">
              <HugeiconsIcon icon={CodeIcon} strokeWidth={1} className="size-12 text-muted-foreground/30 mb-4" />
              <p className="text-lg font-medium text-muted-foreground">{t("noLogs")}</p>
            </div>
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>{t("colUser")}</TableHead>
                  <TableHead>{t("colModel")}</TableHead>
                  <TableHead>{t("colStatus")}</TableHead>
                  <TableHead className="text-right">{t("colTokens")}</TableHead>
                  <TableHead className="text-right">{t("colCredits")}</TableHead>
                  <TableHead className="text-right">{t("colLatency")}</TableHead>
                  <TableHead>{t("colDate")}</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {logs.map((l) => (
                  <TableRow key={l.id}>
                    <TableCell className="text-sm">{l.user_email}</TableCell>
                    <TableCell className="font-mono text-xs">{l.model || "—"}</TableCell>
                    <TableCell>
                      <Badge variant={statusVariant(l.request_status)} className="capitalize">{l.request_status}</Badge>
                    </TableCell>
                    <TableCell className="text-right">{l.total_tokens.toLocaleString()}</TableCell>
                    <TableCell className="text-right">{l.credits_charged.toFixed(4)}</TableCell>
                    <TableCell className="text-right text-sm text-muted-foreground">{l.latency_ms ? `${l.latency_ms}ms` : "—"}</TableCell>
                    <TableCell className="text-sm text-muted-foreground whitespace-nowrap">{new Date(l.created_at).toLocaleString()}</TableCell>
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
          <Button variant="outline" size="sm" disabled={offset === 0} onClick={() => setOffset(Math.max(0, offset - 50))}>
            {t("prev")}
          </Button>
          <Button variant="outline" size="sm" disabled={offset + 50 >= total} onClick={() => setOffset(offset + 50)}>
            {t("next")}
          </Button>
        </div>
      </div>
    </div>
  )
}

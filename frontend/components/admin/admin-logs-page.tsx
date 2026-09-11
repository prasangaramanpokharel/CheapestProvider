"use client"

import { Fragment, useState } from "react"
import useSWR from "swr"
import { Card, CardContent } from "@/components/ui/card"
import { TablePagination } from "@/components/admin/table-pagination"
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table"
import { Badge } from "@/components/ui/badge"
import { Input } from "@/components/ui/input"
import { Skeleton } from "@/components/ui/skeleton"
import { HugeiconsIcon } from "@hugeicons/react"
import { CodeIcon, ArrowDown01Icon, ArrowRight01Icon } from "@hugeicons/core-free-icons"
import { adminListLogs, adminListErrors } from "@/services/admin/records"
import { authKey } from "@/hooks/swr-keys"
import { getToken } from "@/services/token"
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
  const token = getToken()
  const [search, setSearch] = useState("")
  const [status, setStatus] = useState("")
  const [offset, setOffset] = useState(0)
  const [expanded, setExpanded] = useState<string | null>(null)

  const key = errorsOnly ? "admin:errors" : "admin:logs"
  const { data: res, isLoading: loading } = useSWR(
    authKey(token, key, search, status, offset),
    () => errorsOnly
      ? adminListErrors(token!, { search, offset })
      : adminListLogs(token!, { search, status, offset }),
    {
      keepPreviousData: true,
      dedupingInterval: 5_000,
    },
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
                  <TableHead className="w-10" />
                </TableRow>
              </TableHeader>
              <TableBody>
                {logs.map((l) => {
                  const open = expanded === l.id
                  return (
                  <Fragment key={l.id}>
                  <TableRow
                    className="cursor-pointer"
                    onClick={() => setExpanded(open ? null : l.id)}
                  >
                    <TableCell className="text-sm">{l.user_email}</TableCell>
                    <TableCell className="font-mono text-xs">{l.model || "—"}</TableCell>
                    <TableCell>
                      <Badge variant={statusVariant(l.request_status)} className="capitalize">{l.request_status}</Badge>
                    </TableCell>
                    <TableCell className="text-right">{l.total_tokens.toLocaleString()}</TableCell>
                    <TableCell className="text-right">{l.credits_charged.toFixed(4)}</TableCell>
                    <TableCell className="text-right text-sm text-muted-foreground">{l.latency_ms ? `${l.latency_ms}ms` : "—"}</TableCell>
                    <TableCell className="text-sm text-muted-foreground whitespace-nowrap">{new Date(l.created_at).toLocaleString()}</TableCell>
                    <TableCell>
                      <HugeiconsIcon
                        icon={open ? ArrowDown01Icon : ArrowRight01Icon}
                        strokeWidth={2}
                        className="size-4 text-muted-foreground"
                      />
                    </TableCell>
                  </TableRow>
                  {open ? (
                    <TableRow className="hover:bg-transparent">
                      <TableCell colSpan={8} className="bg-muted/30">
                        <div className="grid gap-x-8 gap-y-2 p-2 text-xs sm:grid-cols-2 lg:grid-cols-3">
                          <Detail label="Request ID" value={l.request_ref} mono />
                          <Detail label="Endpoint" value={l.request_path} mono />
                          <Detail label="Method" value={l.request_method} />
                          <Detail label="Provider" value={l.provider} />
                          <Detail label="Model" value={l.model} mono />
                          <Detail label="Status" value={l.request_status} />
                          <Detail label="Input tokens" value={l.prompt_tokens.toLocaleString()} />
                          <Detail label="Output tokens" value={l.completion_tokens.toLocaleString()} />
                          <Detail label="Total tokens" value={l.total_tokens.toLocaleString()} />
                          <Detail label="Cache read" value={l.cache_read_tokens.toLocaleString()} />
                          <Detail label="Cache write" value={l.cache_write_tokens.toLocaleString()} />
                          <Detail label="Latency" value={l.latency_ms ? `${l.latency_ms} ms` : "—"} />
                          <Detail label="Provider cost" value={`$${l.estimated_cost.toFixed(6)}`} />
                          <Detail label="Charged" value={`$${l.credits_charged.toFixed(6)}`} />
                          <Detail label="User" value={l.user_email} />
                          <Detail label="Timestamp" value={new Date(l.created_at).toLocaleString()} />
                        </div>
                        {l.request_status !== "success" ? (
                          <p className="px-2 pb-2 text-xs text-muted-foreground">
                            Zero tokens with a non-success status means the upstream provider rejected the
                            request before generating — the latency shown is time spent failing over.
                          </p>
                        ) : null}
                      </TableCell>
                    </TableRow>
                  ) : null}
                  </Fragment>
                  )
                })}
              </TableBody>
            </Table>
          )}
        </CardContent>
      </Card>

      <TablePagination
        offset={offset}
        pageSize={50}
        total={total}
        onOffsetChange={setOffset}
        summary={t("totalCount", { count: total })}
        prevLabel={t("prev")}
        nextLabel={t("next")}
      />
    </div>
  )
}

// Detail is one label/value pair in the expanded log row.
function Detail({ label, value, mono }: { label: string; value?: string | null; mono?: boolean }) {
  return (
    <div className="flex items-baseline justify-between gap-3">
      <span className="text-muted-foreground">{label}</span>
      <span className={mono ? "font-mono break-all text-right" : "text-right"}>{value || "—"}</span>
    </div>
  )
}

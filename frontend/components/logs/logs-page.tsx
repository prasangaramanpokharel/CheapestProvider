"use client"

import * as React from "react"
import { useCallback, useEffect, useState } from "react"
import { Card, CardContent } from "@/components/ui/card"
import { Badge } from "@/components/ui/badge"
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
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from "@/components/ui/tooltip"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { Skeleton } from "@/components/ui/skeleton"
import { HugeiconsIcon } from "@hugeicons/react"
import {
  ArrowDown01Icon,
  ArrowRight01Icon,
  File01Icon,
  Search01Icon,
  RefreshIcon,
} from "@hugeicons/core-free-icons"
import type { LogsPage, UsageLog } from "@/services/types"
import { getLogs, refreshLogs } from "@/services/logs/logs"
import { cn, formatCost, formatTokens, formatLatency, formatTime } from "@/lib/utils"

const PAGE_SIZE = 25

const STATUS_STYLE: Record<string, string> = {
  success: "bg-primary/10 text-primary border-primary/20",
  error: "bg-destructive/10 text-destructive border-destructive/20",
  timeout: "bg-amber-500/10 text-amber-600 border-amber-500/20",
  partial: "bg-amber-500/10 text-amber-600 border-amber-500/20",
  cancelled: "bg-muted text-muted-foreground border-border",
}

function statusCode(status: string): number {
  switch (status) {
    case "success":
      return 200
    case "error":
      return 500
    case "timeout":
      return 504
    case "cancelled":
      return 499
    default:
      return 200
  }
}

export function LogsPageView() {
  const [page, setPage] = useState<LogsPage | null>(null)
  const [loading, setLoading] = useState(true)
  const [status, setStatus] = useState("all")
  const [search, setSearch] = useState("")
  const [offset, setOffset] = useState(0)
  const [expanded, setExpanded] = useState<string | null>(null)

  const token =
    typeof window !== "undefined" ? localStorage.getItem("access_token") || "" : ""

  const load = useCallback(() => {
    if (!token) {
      setLoading(false)
      return
    }
    setLoading(true)
    getLogs(token, {
      status: status === "all" ? undefined : status,
      search: search || undefined,
      limit: PAGE_SIZE,
      offset,
    })
      .then(setPage)
      .catch(() => {})
      .finally(() => setLoading(false))
  }, [token, status, search, offset])

  useEffect(() => {
    load()
  }, [load])

  const rows = page?.data ?? []
  const total = page?.total ?? 0
  const from = total === 0 ? 0 : offset + 1
  const to = Math.min(offset + PAGE_SIZE, total)

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h2 className="text-2xl font-bold tracking-tight">Logs</h2>
          <p className="text-sm text-muted-foreground">
            Every request through the gateway — tokens, cost and latency.
          </p>
        </div>
        <Button variant="outline" size="sm" onClick={() => { refreshLogs(); load() }}>
          <HugeiconsIcon icon={RefreshIcon} strokeWidth={2} className="size-4" />
          Refresh
        </Button>
      </div>

      <div className="flex flex-wrap items-center gap-2">
        <div className="relative flex-1 min-w-[200px]">
          <HugeiconsIcon
            icon={Search01Icon}
            strokeWidth={2}
            className="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground"
          />
          <Input
            placeholder="Search model, request id or path…"
            value={search}
            onChange={(e) => {
              setOffset(0)
              setSearch(e.target.value)
            }}
            className="pl-9"
          />
        </div>
        <Select
          value={status}
          onValueChange={(v) => {
            setOffset(0)
            setStatus(v ?? "all")
          }}
        >
          <SelectTrigger className="w-40">
            <SelectValue placeholder="Status" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="all">All statuses</SelectItem>
            <SelectItem value="success">Success</SelectItem>
            <SelectItem value="error">Error</SelectItem>
            <SelectItem value="timeout">Timeout</SelectItem>
            <SelectItem value="cancelled">Cancelled</SelectItem>
          </SelectContent>
        </Select>
      </div>

      <Card>
        <CardContent className="p-0">
          {loading ? (
            <div className="space-y-px p-2">
              {Array.from({ length: 8 }).map((_, i) => (
                <div key={i} className="flex items-center gap-4 px-2 py-3">
                  <Skeleton className="h-4 w-20" />
                  <Skeleton className="h-4 w-16" />
                  <Skeleton className="h-4 flex-1" />
                  <Skeleton className="h-4 w-16" />
                </div>
              ))}
            </div>
          ) : rows.length === 0 ? (
            <div className="flex flex-col items-center justify-center py-16 text-center">
              <HugeiconsIcon
                icon={File01Icon}
                strokeWidth={1}
                className="mb-4 size-12 text-muted-foreground/30"
              />
              <p className="text-lg font-medium text-muted-foreground">No requests yet</p>
              <p className="text-sm text-muted-foreground/70">
                Make an API request to see it logged here.
              </p>
            </div>
          ) : (
            <Table>
              <TableHeader>
                <TableRow className="hover:bg-transparent">
                  <TableHead className="text-xs font-medium uppercase tracking-wide text-muted-foreground">
                    Time
                  </TableHead>
                  <TableHead className="text-xs font-medium uppercase tracking-wide text-muted-foreground">
                    Method
                  </TableHead>
                  <TableHead className="text-xs font-medium uppercase tracking-wide text-muted-foreground">
                    Model
                  </TableHead>
                  <TableHead className="text-right text-xs font-medium uppercase tracking-wide text-muted-foreground">
                    Tokens (in / out / c·r / c·w)
                  </TableHead>
                  <TableHead className="text-right text-xs font-medium uppercase tracking-wide text-muted-foreground">
                    Cost
                  </TableHead>
                  <TableHead className="text-right text-xs font-medium uppercase tracking-wide text-muted-foreground">
                    Latency
                  </TableHead>
                  <TableHead className="text-right text-xs font-medium uppercase tracking-wide text-muted-foreground">
                    Status
                  </TableHead>
                  <TableHead className="w-10" />
                </TableRow>
              </TableHeader>
              <TableBody>
                {rows.map((row) => (
                  <LogRow
                    key={row.id}
                    row={row}
                    open={expanded === row.id}
                    onToggle={() =>
                      setExpanded((cur) => (cur === row.id ? null : row.id))
                    }
                  />
                ))}
              </TableBody>
            </Table>
          )}
        </CardContent>
      </Card>

      {total > 0 && (
        <div className="flex items-center justify-between text-sm text-muted-foreground">
          <span>
            {from}–{to} of {formatTokens(total)}
          </span>
          <div className="flex gap-2">
            <Button
              variant="outline"
              size="sm"
              disabled={offset === 0}
              onClick={() => setOffset(Math.max(0, offset - PAGE_SIZE))}
            >
              Previous
            </Button>
            <Button
              variant="outline"
              size="sm"
              disabled={to >= total}
              onClick={() => setOffset(offset + PAGE_SIZE)}
            >
              Next
            </Button>
          </div>
        </div>
      )}
    </div>
  )
}

function LogRow({
  row,
  open,
  onToggle,
}: {
  row: UsageLog
  open: boolean
  onToggle: () => void
}) {
  const style =
    STATUS_STYLE[row.request_status] ?? "bg-muted text-muted-foreground border-border"
  const cacheR = row.cache_read_tokens
  const cacheW = row.cache_write_tokens

  return (
    <>
      <TableRow
        aria-expanded={open}
        onClick={onToggle}
        className="cursor-pointer"
      >
        <TableCell className="font-mono text-xs text-muted-foreground">
          {formatTime(row.created_at)}
        </TableCell>
        <TableCell>
          <Badge variant="outline" className="font-mono text-[10px]">
            {row.request_method ?? "POST"}
          </Badge>
        </TableCell>
        <TableCell className="font-medium">{row.model ?? "unknown"}</TableCell>
        <TableCell className="text-right font-mono text-xs tabular-nums">
          <span className="text-muted-foreground">in</span> {formatTokens(row.prompt_tokens)}{" "}
          <span className="text-muted-foreground">out</span> {formatTokens(row.completion_tokens)}{" "}
          <span className="text-muted-foreground">c·r</span> {formatTokens(cacheR)}{" "}
          <span className="text-muted-foreground">c·w</span> {formatTokens(cacheW)}
        </TableCell>
        <TableCell className="text-right font-mono text-xs font-medium tabular-nums">
          ${formatCost(row.credits_charged)}
        </TableCell>
        <TableCell className="text-right font-mono text-xs tabular-nums text-muted-foreground">
          {row.latency_ms ? formatLatency(row.latency_ms) : "—"}
        </TableCell>
        <TableCell className="text-right">
          <Badge variant="outline" className={cn("font-mono text-[10px]", style)}>
            {statusCode(row.request_status)}
          </Badge>
        </TableCell>
        <TableCell className="text-right">
          <Tooltip>
            <TooltipTrigger
              render={
                <Button
                  variant="ghost"
                  size="icon-sm"
                  onClick={(e) => {
                    e.stopPropagation()
                    onToggle()
                  }}
                />
              }
            >
              <HugeiconsIcon
                icon={open ? ArrowDown01Icon : ArrowRight01Icon}
                strokeWidth={2}
                className="size-4"
              />
            </TooltipTrigger>
            <TooltipContent>{open ? "Hide breakdown" : "Cost breakdown"}</TooltipContent>
          </Tooltip>
        </TableCell>
      </TableRow>
      {open && (
        <TableRow className="hover:bg-transparent">
          <TableCell colSpan={8} className="p-0">
            <CostBreakdown row={row} />
          </TableCell>
        </TableRow>
      )}
    </>
  )
}

function CostBreakdown({ row }: { row: UsageLog }) {
  const lines: { label: string; tokens: number }[] = [
    { label: "Input", tokens: row.prompt_tokens },
    { label: "Output", tokens: row.completion_tokens },
    { label: "Cache read", tokens: row.cache_read_tokens },
    { label: "Cache write", tokens: row.cache_write_tokens },
  ].filter((l) => l.tokens > 0)

  return (
    <div className="border-t bg-muted/30 px-4 py-4 md:px-6">
      <p className="mb-3 text-xs font-semibold uppercase tracking-wide text-muted-foreground">
        Cost breakdown
      </p>
      <div className="grid gap-4 md:grid-cols-2">
        <div className="space-y-1.5 font-mono text-xs">
          {lines.map((l) => (
            <div key={l.label} className="flex items-center justify-between gap-4">
              <span className="text-muted-foreground">{l.label}</span>
              <span className="tabular-nums">{formatTokens(l.tokens)} tok</span>
            </div>
          ))}
          <div className="flex items-center justify-between gap-4 border-t pt-1.5">
            <span className="text-muted-foreground">Total tokens</span>
            <span className="tabular-nums">{formatTokens(row.total_tokens)}</span>
          </div>
        </div>
        <div className="space-y-1.5 font-mono text-xs">
          <div className="flex items-center justify-between gap-4">
            <span className="text-muted-foreground">Provider</span>
            <span>{row.provider ?? "—"}</span>
          </div>
          <div className="flex items-center justify-between gap-4">
            <span className="text-muted-foreground">Provider cost</span>
            <span className="tabular-nums">${formatCost(row.estimated_cost)}</span>
          </div>
          <div className="flex items-center justify-between gap-4">
            <span className="text-muted-foreground">Latency</span>
            <span className="tabular-nums">
              {row.latency_ms ? formatLatency(row.latency_ms) : "—"}
            </span>
          </div>
          {row.request_ref && (
            <div className="flex items-center justify-between gap-4">
              <span className="text-muted-foreground">Request ID</span>
              <span className="truncate">{row.request_ref}</span>
            </div>
          )}
          <div className="flex items-center justify-between gap-4 border-t pt-1.5">
            <span className="font-semibold text-foreground">Charged</span>
            <span className="font-semibold tabular-nums">
              ${formatCost(row.credits_charged)}
            </span>
          </div>
        </div>
      </div>
    </div>
  )
}

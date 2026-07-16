"use client"

import * as React from "react"
import { useEffect, useState } from "react"
import { useTranslations } from "next-intl"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from "@/components/ui/tooltip"
import { Skeleton } from "@/components/ui/skeleton"
import { HugeiconsIcon } from "@hugeicons/react"
import {
  Wallet02Icon,
  ChartBarLineIcon,
  ApiIcon,
  Database01Icon,
  InformationCircleIcon,
  Clock01Icon,
  RefreshIcon,
} from "@hugeicons/core-free-icons"
import type { DashboardData } from "@/services/types"
import { getDashboard } from "@/services/dashboard/dashboard"
import { invalidate } from "@/services/http"
import { formatBalance, formatCost, formatTokens, formatLatency, formatTime } from "@/lib/utils"

interface DashboardOverviewProps {
  // Optional overrides. When omitted, the component fetches its own data.
  data?: DashboardData
  loading?: boolean
}

export function DashboardOverview({ data: dataProp, loading: loadingProp }: DashboardOverviewProps) {
  const t = useTranslations("dashboard")
  const tc = useTranslations("common")
  const [fetched, setFetched] = useState<DashboardData | null>(null)
  const [selfLoading, setSelfLoading] = useState(true)
  const [refreshing, setRefreshing] = useState(false)

  const token = typeof window !== "undefined" ? localStorage.getItem("access_token") || "" : ""

  const load = React.useCallback(() => {
    if (!token) { setSelfLoading(false); return }
    getDashboard(token)
      .then(setFetched)
      .catch(() => {})
      .finally(() => setSelfLoading(false))
  }, [token])

  useEffect(() => {
    // Only self-fetch when no data was passed in.
    if (dataProp === undefined) load()
  }, [dataProp, load])

  async function handleRefresh() {
    setRefreshing(true)
    invalidate("dashboard")
    try {
      const fresh = await getDashboard(token)
      setFetched(fresh)
    } catch {
      // keep last-known data
    } finally {
      setRefreshing(false)
    }
  }

  const data = dataProp ?? fetched ?? undefined
  const loading = loadingProp ?? (dataProp === undefined && selfLoading)

  if (loading) {
    return (
      <div className="space-y-6">
        <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-4">
          <StatSkeleton />
          <StatSkeleton />
          <StatSkeleton />
          <StatSkeleton />
        </div>
        <Card>
          <CardHeader><Skeleton className="h-5 w-32" /></CardHeader>
          <CardContent><Skeleton className="h-40 w-full" /></CardContent>
        </Card>
      </div>
    )
  }

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h2 className="text-2xl font-bold tracking-tight">{t("overview")}</h2>
          <p className="text-sm text-muted-foreground">{t("subtitle")}</p>
        </div>
        <Button variant="outline" size="sm" onClick={handleRefresh} disabled={refreshing}>
          <HugeiconsIcon icon={RefreshIcon} strokeWidth={2} className={`mr-2 size-4 ${refreshing ? "animate-spin" : ""}`} />
          {tc("refresh")}
        </Button>
      </div>

      <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-4">
        <Card>
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <CardTitle className="text-sm font-medium text-muted-foreground">
              <span className="flex items-center gap-1">
                {t("walletBalance")}
                <Tooltip>
                  <TooltipTrigger>
                    <span className="cursor-help"><HugeiconsIcon icon={InformationCircleIcon} strokeWidth={2} className="size-3.5 text-muted-foreground/60" /></span>
                  </TooltipTrigger>
                  <TooltipContent>{t("walletBalanceHint")}</TooltipContent>
                </Tooltip>
              </span>
            </CardTitle>
            <HugeiconsIcon icon={Wallet02Icon} strokeWidth={1.5} className="size-4 text-muted-foreground/80" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold font-mono tabular-nums">${formatBalance(data?.wallet.balance)}</div>
            <p className="text-xs text-muted-foreground mt-1">
              {t("lifetimeEarned", { amount: formatBalance(data?.wallet.lifetime_earned) })}
            </p>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <CardTitle className="text-sm font-medium text-muted-foreground">{t("totalRequests")}</CardTitle>
            <HugeiconsIcon icon={ChartBarLineIcon} strokeWidth={1.5} className="size-4 text-muted-foreground/80" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold">{formatTokens(data?.usage.requests ?? 0)}</div>
            <p className="text-xs text-muted-foreground mt-1">
              {t("tokensProcessed", { tokens: formatTokens(data?.usage.total_tokens ?? 0) })}
            </p>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <CardTitle className="text-sm font-medium text-muted-foreground">
              <span className="flex items-center gap-1">
                {t("activeApiKeys")}
                <Tooltip>
                  <TooltipTrigger>
                    <span className="cursor-help"><HugeiconsIcon icon={InformationCircleIcon} strokeWidth={2} className="size-3.5 text-muted-foreground/60" /></span>
                  </TooltipTrigger>
                  <TooltipContent>{t("activeApiKeysHint")}</TooltipContent>
                </Tooltip>
              </span>
            </CardTitle>
            <HugeiconsIcon icon={ApiIcon} strokeWidth={1.5} className="size-4 text-muted-foreground/80" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold">{data?.active_api_keys ?? 0}</div>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <CardTitle className="text-sm font-medium text-muted-foreground">{t("creditsSpent")}</CardTitle>
            <HugeiconsIcon icon={Database01Icon} strokeWidth={1.5} className="size-4 text-muted-foreground/80" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold font-mono tabular-nums">${formatCost(data?.usage.credits_spent ?? 0)}</div>
          </CardContent>
        </Card>
      </div>

      <div className="grid gap-4 sm:grid-cols-3">
        <MiniStat
          label={t("avgLatency")}
          value={data?.usage.avg_latency_ms ? formatLatency(data.usage.avg_latency_ms) : "—"}
          icon={Clock01Icon}
        />
        <MiniStat
          label={t("successRate")}
          value={successRate(data)}
          icon={ChartBarLineIcon}
        />
        <MiniStat
          label={t("cacheReads")}
          value={formatTokens(data?.usage.cache_read_tokens ?? 0)}
          icon={Database01Icon}
        />
      </div>

      {data?.top_models && data.top_models.length > 0 && (
        <Card>
          <CardHeader>
            <CardTitle className="text-lg">{t("topModels")}</CardTitle>
          </CardHeader>
          <CardContent>
            <div className="space-y-3">
              {data.top_models.map((m) => (
                <div key={m.model} className="flex items-center justify-between">
                  <div>
                    <p className="font-medium text-sm">{m.model}</p>
                    <p className="text-xs text-muted-foreground">{t("requests", { count: m.requests })}</p>
                  </div>
                  <div className="text-right">
                    <p className="text-sm font-medium font-mono tabular-nums">${formatCost(m.credits)}</p>
                    <p className="text-xs text-muted-foreground">{t("tokens", { tokens: formatTokens(m.tokens) })}</p>
                  </div>
                </div>
              ))}
            </div>
          </CardContent>
        </Card>
      )}

      {data?.recent_requests && data.recent_requests.length > 0 && (
        <Card>
          <CardHeader>
            <CardTitle className="text-lg">{t("recentRequests")}</CardTitle>
          </CardHeader>
          <CardContent>
            <div className="space-y-3">
              {data.recent_requests.map((r) => (
                <div key={r.id} className="flex items-center justify-between py-1">
                  <div className="flex items-center gap-2">
                    <Badge variant={r.request_status === "success" ? "default" : "destructive"} className="h-5 px-1.5 text-[10px]">
                      {r.request_status}
                    </Badge>
                    <div>
                      <p className="text-sm">{r.model}</p>
                      <p className="text-xs text-muted-foreground">
                        {t("tokens", { tokens: formatTokens(r.total_tokens) })}
                        {r.latency_ms ? ` · ${formatLatency(r.latency_ms)}` : ""}
                        {` · ${formatTime(r.created_at)}`}
                      </p>
                    </div>
                  </div>
                  <p className="text-sm font-medium font-mono tabular-nums">-${formatCost(r.credits_charged)}</p>
                </div>
              ))}
            </div>
          </CardContent>
        </Card>
      )}

      {(!data?.top_models || data.top_models.length === 0) && (!data?.recent_requests || data.recent_requests.length === 0) && (
        <Card>
          <CardContent className="flex flex-col items-center justify-center py-12 text-center">
            <HugeiconsIcon icon={Database01Icon} strokeWidth={1} className="size-12 text-muted-foreground/30 mb-4" />
            <p className="text-lg font-medium text-muted-foreground">{t("noActivity")}</p>
            <p className="text-sm text-muted-foreground/60 mt-1">{t("noActivityHint")}</p>
          </CardContent>
        </Card>
      )}
    </div>
  )
}

function StatSkeleton() {
  return (
    <Card>
      <CardHeader className="pb-2">
        <Skeleton className="h-4 w-24" />
      </CardHeader>
      <CardContent>
        <Skeleton className="h-8 w-20" />
        <Skeleton className="h-3 w-32 mt-2" />
      </CardContent>
    </Card>
  )
}

function MiniStat({
  label,
  value,
  icon,
}: {
  label: string
  value: string
  icon: React.ComponentProps<typeof HugeiconsIcon>["icon"]
}) {
  return (
    <Card>
      <CardContent className="flex items-center gap-3 py-4">
        <span className="flex size-9 items-center justify-center rounded-md bg-muted text-muted-foreground">
          <HugeiconsIcon icon={icon} strokeWidth={1.5} className="size-4" />
        </span>
        <div>
          <p className="text-xs text-muted-foreground">{label}</p>
          <p className="text-lg font-bold font-mono tabular-nums">{value}</p>
        </div>
      </CardContent>
    </Card>
  )
}

function successRate(data?: DashboardData): string {
  const s = data?.usage.success_count ?? 0
  const e = data?.usage.error_count ?? 0
  const total = s + e
  if (total === 0) return "—"
  return `${((s / total) * 100).toFixed(1)}%`
}

"use client"

import * as React from "react"
import Link from "next/link"
import { useTranslations } from "next-intl"
import { Card, CardContent, CardHeader, CardTitle, CardDescription } from "@/components/ui/card"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from "@/components/ui/tooltip"
import { Skeleton } from "@/components/ui/skeleton"
import { EmptyState } from "@/components/ui/empty-state"
import { Progress, ProgressValue } from "@/components/ui/progress"
import { BarChart, Bar, XAxis, YAxis, CartesianGrid } from "recharts"
import {
  ChartContainer,
  ChartTooltip,
  ChartTooltipContent,
  type ChartConfig,
} from "@/components/ui/chart"
import { HugeiconsIcon } from "@hugeicons/react"
import {
  ArrowDownLeft01Icon,
  ArrowUpRight01Icon,
  ChartBarLineIcon,
  Database01Icon,
  InformationCircleIcon,
  Layers01Icon,
  Clock01Icon,
  RefreshIcon,
  Activity01Icon,
  CheckmarkCircle01Icon,
  AlertCircleIcon,
  Money01Icon,
  FlashIcon,
  CpuIcon,
} from "@hugeicons/core-free-icons"
import type { UsageWindow, ModelUsage, DailyUsage } from "@/services/types"
import {
  useUsageSummary,
  useUsageLimits,
  useTopModels,
  useDailyUsage,
} from "@/hooks/use-usage"
import { cn, formatCost, formatTokens, formatLatency } from "@/lib/utils"

const chartConfig = {
  requests: {
    label: "Total Requests",
    color: "var(--primary)",
  },
  success_count: {
    label: "Successful",
    color: "oklch(0.62 0.18 150)",
  },
  error_count: {
    label: "Failed",
    color: "oklch(0.577 0.245 27.325)",
  },
  prompt_tokens: {
    label: "Input Tokens",
    color: "oklch(0.65 0.18 240)",
  },
  completion_tokens: {
    label: "Output Tokens",
    color: "oklch(0.62 0.22 300)",
  },
  cache_read_tokens: {
    label: "Cache Read",
    color: "oklch(0.72 0.19 160)",
  },
  credits_spent: {
    label: "Spend ($)",
    color: "var(--primary)",
  },
} satisfies ChartConfig

export function UsagePage() {
  const t = useTranslations("usage")
  const tc = useTranslations("common")

  const { summary: data, isLoading: loadingSummary, isValidating: validatingSummary, refresh: refreshSummary } = useUsageSummary()
  const { limits, isLoading: loadingLimits, isValidating: validatingLimits, refresh: refreshLimits } = useUsageLimits()
  const { topModels, isLoading: loadingTop, refresh: refreshTop } = useTopModels(8)
  const { dailyUsage, isLoading: loadingDaily, refresh: refreshDaily } = useDailyUsage(30)

  const [refreshing, setRefreshing] = React.useState(false)
  const [selectedDay, setSelectedDay] = React.useState<DailyUsage | null>(null)
  const [metric, setMetric] = React.useState<"requests" | "tokens" | "spend">("requests")

  const chartData = React.useMemo(() => {
    const map = new Map<string, DailyUsage>()
    for (const item of dailyUsage) {
      if (item.date) {
        map.set(item.date.slice(0, 10), item)
      }
    }

    const today = new Date()
    let anchor = new Date(today.getFullYear(), today.getMonth(), today.getDate())
    for (const item of dailyUsage) {
      if (item.date) {
        const d = new Date(item.date)
        if (!isNaN(d.getTime()) && d > anchor) {
          anchor = d
        }
      }
    }

    const result: (DailyUsage & { dateLabel: string })[] = []
    for (let i = 29; i >= 0; i--) {
      const d = new Date(anchor)
      d.setDate(anchor.getDate() - i)
      const y = d.getFullYear()
      const m = String(d.getMonth() + 1).padStart(2, "0")
      const day = String(d.getDate()).padStart(2, "0")
      const dateStr = `${y}-${m}-${day}`
      const isoStr = d.toISOString().slice(0, 10)

      const dateLabel = d.toLocaleDateString("en-US", {
        month: "short",
        day: "numeric",
      })

      const existing = map.get(dateStr) || map.get(isoStr)
      if (existing) {
        result.push({
          ...existing,
          date: dateStr,
          dateLabel,
        })
      } else {
        result.push({
          date: dateStr,
          dateLabel,
          requests: 0,
          prompt_tokens: 0,
          completion_tokens: 0,
          total_tokens: 0,
          cache_read_tokens: 0,
          cache_write_tokens: 0,
          credits_spent: 0,
          estimated_cost: 0,
          success_count: 0,
          error_count: 0,
        })
      }
    }
    return result
  }, [dailyUsage])

  const stats30d = React.useMemo(() => {
    let reqs = 0
    let toks = 0
    let spend = 0
    let errs = 0
    for (const d of chartData) {
      reqs += d.requests
      toks += d.total_tokens
      spend += d.credits_spent
      errs += d.error_count
    }
    return { reqs, toks, spend, errs }
  }, [chartData])

  const handleRefresh = async () => {
    setRefreshing(true)
    try {
      await Promise.all([
        refreshSummary(),
        refreshLimits(),
        refreshTop(),
        refreshDaily(),
      ])
    } finally {
      setRefreshing(false)
    }
  }

  const loading = loadingSummary || loadingLimits

  if (loading) {
    return (
      <div className="space-y-6">
        <div className="flex items-center justify-between">
          <div className="space-y-1">
            <Skeleton className="h-8 w-40" />
            <Skeleton className="h-4 w-64" />
          </div>
          <Skeleton className="h-9 w-28" />
        </div>
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
          {[1, 2, 3, 4, 5, 6, 7, 8].map((i) => (
            <Card key={i}>
              <CardHeader className="pb-2">
                <Skeleton className="h-4 w-24" />
              </CardHeader>
              <CardContent className="space-y-1">
                <Skeleton className="h-8 w-28" />
                <Skeleton className="h-3 w-36" />
              </CardContent>
            </Card>
          ))}
        </div>
        <Card>
          <CardHeader>
            <Skeleton className="h-5 w-48" />
          </CardHeader>
          <CardContent>
            <Skeleton className="h-32 w-full" />
          </CardContent>
        </Card>
      </div>
    )
  }

  const totalReqs = data?.requests ?? 0
  const successCount = data?.success_count ?? 0
  const errorCount = data?.error_count ?? 0
  const successRate = totalReqs > 0 ? ((successCount / totalReqs) * 100) : 100
  const promptToks = data?.prompt_tokens ?? 0
  const cacheReadToks = data?.cache_read_tokens ?? 0
  const cacheWriteToks = data?.cache_write_tokens ?? 0
  const cacheHitRatio = (promptToks + cacheReadToks) > 0 ? (cacheReadToks / (promptToks + cacheReadToks)) * 100 : 0
  const totalTokens = data?.total_tokens ?? 0
  const creditsSpent = data?.credits_spent ?? 0
  const estimatedCost = data?.estimated_cost ?? 0
  const avgLatency = data?.avg_latency_ms ?? 0

  // 30-day chart max requests for scaling
  const maxDailyRequests = Math.max(...(dailyUsage.map((d) => d.requests) || [1]), 1)

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h2 className="text-2xl font-bold tracking-tight">{t("title")}</h2>
          <p className="text-sm text-muted-foreground">{t("subtitle")}</p>
        </div>
        <div className="flex items-center gap-2">
          <Button
            variant="outline"
            size="sm"
            onClick={handleRefresh}
            disabled={refreshing || validatingSummary || validatingLimits}
            className="gap-1.5"
          >
            <HugeiconsIcon
              icon={RefreshIcon}
              strokeWidth={2}
              className={`size-3.5 ${refreshing || validatingSummary ? "animate-spin" : ""}`}
            />
            {tc("refresh")}
          </Button>
          <Button variant="default" size="sm" render={<Link href="/logs" />} className="gap-1.5">
            <HugeiconsIcon icon={Activity01Icon} strokeWidth={2} className="size-3.5" />
            {t("viewLogs")}
          </Button>
        </div>
      </div>

      {/* Primary Metrics Grid (8 Cards) */}
      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        {/* Total Requests */}
        <Card className="relative overflow-hidden border-border/60 bg-gradient-to-br from-card to-card/70 shadow-sm transition-all hover:border-border">
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <CardTitle className="text-sm font-medium text-muted-foreground">
              <span className="flex items-center gap-1">
                {t("requests")}
                <Tooltip>
                  <TooltipTrigger>
                    <span className="cursor-help"><HugeiconsIcon icon={InformationCircleIcon} strokeWidth={2} className="size-3.5" /></span>
                  </TooltipTrigger>
                  <TooltipContent>{t("requestsHint")}</TooltipContent>
                </Tooltip>
              </span>
            </CardTitle>
            <div className="rounded-md bg-primary/10 p-1.5 text-primary">
              <HugeiconsIcon icon={ChartBarLineIcon} strokeWidth={1.75} className="size-4" />
            </div>
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold tracking-tight">{totalReqs.toLocaleString()}</div>
            <div className="mt-1 flex items-center gap-2 text-xs text-muted-foreground">
              <span className="inline-flex items-center text-emerald-600 dark:text-emerald-400 font-medium">
                {successCount.toLocaleString()} ok
              </span>
              {errorCount > 0 && (
                <span className="inline-flex items-center text-rose-600 dark:text-rose-400 font-medium">
                  {errorCount.toLocaleString()} err
                </span>
              )}
            </div>
          </CardContent>
        </Card>

        {/* Total Tokens */}
        <Card className="relative overflow-hidden border-border/60 bg-gradient-to-br from-card to-card/70 shadow-sm transition-all hover:border-border">
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <CardTitle className="text-sm font-medium text-muted-foreground">
              <span className="flex items-center gap-1">
                {t("totalTokens")}
                <Tooltip>
                  <TooltipTrigger>
                    <span className="cursor-help"><HugeiconsIcon icon={InformationCircleIcon} strokeWidth={2} className="size-3.5" /></span>
                  </TooltipTrigger>
                  <TooltipContent>{t("totalTokensHint")}</TooltipContent>
                </Tooltip>
              </span>
            </CardTitle>
            <div className="rounded-md bg-blue-500/10 p-1.5 text-blue-500">
              <HugeiconsIcon icon={Database01Icon} strokeWidth={1.75} className="size-4" />
            </div>
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold tracking-tight">{formatTokens(totalTokens)}</div>
            <p className="mt-1 text-xs text-muted-foreground">
              {formatTokens(promptToks)} in / {formatTokens(data?.completion_tokens ?? 0)} out
            </p>
          </CardContent>
        </Card>

        {/* Prompt Cache Read */}
        <Card className="relative overflow-hidden border-border/60 bg-gradient-to-br from-card to-card/70 shadow-sm transition-all hover:border-border">
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <CardTitle className="text-sm font-medium text-muted-foreground">
              <span className="flex items-center gap-1">
                {t("cacheReadTokens")}
                <Tooltip>
                  <TooltipTrigger>
                    <span className="cursor-help"><HugeiconsIcon icon={InformationCircleIcon} strokeWidth={2} className="size-3.5" /></span>
                  </TooltipTrigger>
                  <TooltipContent>{t("cacheReadTokensHint")}</TooltipContent>
                </Tooltip>
              </span>
            </CardTitle>
            <div className="rounded-md bg-emerald-500/10 p-1.5 text-emerald-500">
              <HugeiconsIcon icon={FlashIcon} strokeWidth={1.75} className="size-4" />
            </div>
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold tracking-tight text-emerald-600 dark:text-emerald-400">
              {formatTokens(cacheReadToks)}
            </div>
            <p className="mt-1 text-xs text-muted-foreground">
              {cacheHitRatio > 0 ? `${cacheHitRatio.toFixed(1)}% cache hit ratio` : "Tokens served from cache"}
            </p>
          </CardContent>
        </Card>

        {/* Prompt Cache Write */}
        <Card className="relative overflow-hidden border-border/60 bg-gradient-to-br from-card to-card/70 shadow-sm transition-all hover:border-border">
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <CardTitle className="text-sm font-medium text-muted-foreground">
              <span className="flex items-center gap-1">
                {t("cacheWriteTokens")}
                <Tooltip>
                  <TooltipTrigger>
                    <span className="cursor-help"><HugeiconsIcon icon={InformationCircleIcon} strokeWidth={2} className="size-3.5" /></span>
                  </TooltipTrigger>
                  <TooltipContent>{t("cacheWriteTokensHint")}</TooltipContent>
                </Tooltip>
              </span>
            </CardTitle>
            <div className="rounded-md bg-amber-500/10 p-1.5 text-amber-500">
              <HugeiconsIcon icon={ArrowDownLeft01Icon} strokeWidth={1.75} className="size-4" />
            </div>
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold tracking-tight">{formatTokens(cacheWriteToks)}</div>
            <p className="mt-1 text-xs text-muted-foreground">
              Context cached for fast reuse
            </p>
          </CardContent>
        </Card>

        {/* Credits Spent */}
        <Card className="relative overflow-hidden border-border/60 bg-gradient-to-br from-card to-card/70 shadow-sm transition-all hover:border-border">
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <CardTitle className="text-sm font-medium text-muted-foreground">
              <span className="flex items-center gap-1">
                {t("creditsSpent")}
                <Tooltip>
                  <TooltipTrigger>
                    <span className="cursor-help"><HugeiconsIcon icon={InformationCircleIcon} strokeWidth={2} className="size-3.5" /></span>
                  </TooltipTrigger>
                  <TooltipContent>{t("creditsSpentHint")}</TooltipContent>
                </Tooltip>
              </span>
            </CardTitle>
            <div className="rounded-md bg-purple-500/10 p-1.5 text-purple-500">
              <HugeiconsIcon icon={Money01Icon} strokeWidth={1.75} className="size-4" />
            </div>
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold tracking-tight">${creditsSpent.toFixed(2)}</div>
            <p className="mt-1 text-xs text-muted-foreground">
              Across all provider endpoints
            </p>
          </CardContent>
        </Card>

        {/* Estimated Cost */}
        <Card className="relative overflow-hidden border-border/60 bg-gradient-to-br from-card to-card/70 shadow-sm transition-all hover:border-border">
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <CardTitle className="text-sm font-medium text-muted-foreground">
              <span className="flex items-center gap-1">
                {t("estimatedCost")}
                <Tooltip>
                  <TooltipTrigger>
                    <span className="cursor-help"><HugeiconsIcon icon={InformationCircleIcon} strokeWidth={2} className="size-3.5" /></span>
                  </TooltipTrigger>
                  <TooltipContent>{t("estimatedCostHint")}</TooltipContent>
                </Tooltip>
              </span>
            </CardTitle>
            <div className="rounded-md bg-sky-500/10 p-1.5 text-sky-500">
              <HugeiconsIcon icon={ArrowUpRight01Icon} strokeWidth={1.75} className="size-4" />
            </div>
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold tracking-tight">${formatCost(estimatedCost)}</div>
            <p className="mt-1 text-xs text-muted-foreground">
              Provider compute cost
            </p>
          </CardContent>
        </Card>

        {/* Average Latency */}
        <Card className="relative overflow-hidden border-border/60 bg-gradient-to-br from-card to-card/70 shadow-sm transition-all hover:border-border">
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <CardTitle className="text-sm font-medium text-muted-foreground">
              <span className="flex items-center gap-1">
                {t("avgLatency")}
                <Tooltip>
                  <TooltipTrigger>
                    <span className="cursor-help"><HugeiconsIcon icon={InformationCircleIcon} strokeWidth={2} className="size-3.5" /></span>
                  </TooltipTrigger>
                  <TooltipContent>{t("avgLatencyHint")}</TooltipContent>
                </Tooltip>
              </span>
            </CardTitle>
            <div className="rounded-md bg-indigo-500/10 p-1.5 text-indigo-500">
              <HugeiconsIcon icon={Clock01Icon} strokeWidth={1.75} className="size-4" />
            </div>
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold tracking-tight">{formatLatency(avgLatency)}</div>
            <p className="mt-1 text-xs text-muted-foreground">
              Average end-to-end response
            </p>
          </CardContent>
        </Card>

        {/* Success Rate */}
        <Card className="relative overflow-hidden border-border/60 bg-gradient-to-br from-card to-card/70 shadow-sm transition-all hover:border-border">
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <CardTitle className="text-sm font-medium text-muted-foreground">
              <span className="flex items-center gap-1">
                {t("successRate")}
                <Tooltip>
                  <TooltipTrigger>
                    <span className="cursor-help"><HugeiconsIcon icon={InformationCircleIcon} strokeWidth={2} className="size-3.5" /></span>
                  </TooltipTrigger>
                  <TooltipContent>{t("successRateHint")}</TooltipContent>
                </Tooltip>
              </span>
            </CardTitle>
            <div className={`rounded-md p-1.5 ${successRate >= 99 ? "bg-emerald-500/10 text-emerald-500" : successRate >= 95 ? "bg-amber-500/10 text-amber-500" : "bg-rose-500/10 text-rose-500"}`}>
              <HugeiconsIcon icon={successRate >= 95 ? CheckmarkCircle01Icon : AlertCircleIcon} strokeWidth={1.75} className="size-4" />
            </div>
          </CardHeader>
          <CardContent>
            <div className={`text-2xl font-bold tracking-tight ${successRate >= 99 ? "text-emerald-600 dark:text-emerald-400" : successRate >= 95 ? "text-amber-600 dark:text-amber-400" : "text-rose-600 dark:text-rose-400"}`}>
              {totalReqs > 0 ? `${successRate.toFixed(1)}%` : "100%"}
            </div>
            <p className="mt-1 text-xs text-muted-foreground">
              {totalReqs > 0 ? `${successCount} / ${totalReqs} requests OK` : "No failures recorded"}
            </p>
          </CardContent>
        </Card>
      </div>

      {/* Plan Rolling Spend Windows */}
      {limits && limits.windows?.some((wnd: UsageWindow) => wnd.limit_usd > 0) && (
        <Card className="border-border/70 shadow-sm">
          <CardHeader className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3 pb-3">
            <div>
              <CardTitle className="text-lg flex items-center gap-2">
                <HugeiconsIcon icon={Layers01Icon} strokeWidth={2} className="size-5 text-primary" />
                {t("limitsTitle")}
              </CardTitle>
              <CardDescription>
                {t("limitsSubtitle", { plan: limits.plan })}
              </CardDescription>
            </div>
            <Button variant="outline" size="sm" render={<Link href="/plans" />}>
              <HugeiconsIcon icon={Layers01Icon} strokeWidth={2} className="mr-1.5 size-4" />
              {t("adjustLimits")}
            </Button>
          </CardHeader>
          <CardContent className="space-y-4 pt-2">
            <div className="grid gap-4 md:grid-cols-2">
              {limits.windows?.map((wnd: UsageWindow) => {
                const unlimited = wnd.limit_usd <= 0
                const pct = unlimited
                  ? 0
                  : Math.min(100, Math.round((wnd.spent_usd / wnd.limit_usd) * 100))
                const isNearCap = pct >= 85

                return (
                  <div key={wnd.window} className="rounded-lg border border-border/50 bg-muted/20 p-3.5 space-y-2">
                    <div className="flex items-center justify-between text-sm">
                      <span className="font-semibold">{t(`window.${wnd.window}`)}</span>
                      <span className="font-mono text-xs text-muted-foreground">
                        {unlimited
                          ? t("unlimited")
                          : `$${wnd.spent_usd.toFixed(2)} / $${wnd.limit_usd.toFixed(2)}`}
                      </span>
                    </div>
                    {!unlimited && (
                      <div className="space-y-1">
                        <Progress value={pct}>
                          <ProgressValue />
                        </Progress>
                        <div className="flex items-center justify-between text-[11px] text-muted-foreground">
                          <span>{pct}% used</span>
                          <span className={isNearCap ? "text-amber-500 font-medium" : ""}>
                            ${Math.max(0, wnd.remaining).toFixed(2)} remaining
                          </span>
                        </div>
                      </div>
                    )}
                  </div>
                )
              })}
            </div>
          </CardContent>
        </Card>
      )}

      {/* 30-Day Activity & Token Trends Chart */}
      <Card className="border-border/70 shadow-sm">
        <CardHeader className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between pb-3">
          <div>
            <CardTitle className="text-lg flex items-center gap-2">
              <HugeiconsIcon icon={ChartBarLineIcon} strokeWidth={2} className="size-5 text-primary" />
              {t("dailyActivityTitle")}
            </CardTitle>
            <CardDescription>{t("dailyActivitySubtitle")}</CardDescription>
          </div>

          <div className="flex flex-wrap items-center gap-2">
            {/* Metric Selector Tabs */}
            <div className="flex items-center rounded-lg border border-border/60 bg-muted/30 p-1 text-xs">
              <button
                type="button"
                onClick={() => setMetric("requests")}
                className={cn(
                  "px-3 py-1 font-medium rounded-md transition-all cursor-pointer",
                  metric === "requests"
                    ? "bg-background text-foreground shadow-xs border border-border/70 font-semibold"
                    : "text-muted-foreground hover:text-foreground"
                )}
              >
                Requests
              </button>
              <button
                type="button"
                onClick={() => setMetric("tokens")}
                className={cn(
                  "px-3 py-1 font-medium rounded-md transition-all cursor-pointer",
                  metric === "tokens"
                    ? "bg-background text-foreground shadow-xs border border-border/70 font-semibold"
                    : "text-muted-foreground hover:text-foreground"
                )}
              >
                Tokens
              </button>
              <button
                type="button"
                onClick={() => setMetric("spend")}
                className={cn(
                  "px-3 py-1 font-medium rounded-md transition-all cursor-pointer",
                  metric === "spend"
                    ? "bg-background text-foreground shadow-xs border border-border/70 font-semibold"
                    : "text-muted-foreground hover:text-foreground"
                )}
              >
                Spend ($)
              </button>
            </div>

            {selectedDay && (
              <Badge
                variant="secondary"
                className="text-xs font-mono cursor-pointer hover:bg-muted"
                onClick={() => setSelectedDay(null)}
                title="Click to clear filter"
              >
                {selectedDay.date}: {selectedDay.requests} reqs · ${selectedDay.credits_spent.toFixed(3)} ✕
              </Badge>
            )}
          </div>
        </CardHeader>

        <CardContent className="pt-1 space-y-4">
          {/* Quick 30-day stats pills */}
          <div className="grid grid-cols-2 sm:grid-cols-4 gap-2 rounded-lg border border-border/40 bg-muted/15 p-2.5">
            <div>
              <div className="text-[11px] text-muted-foreground font-medium">30d Requests</div>
              <div className="text-sm font-bold font-mono text-foreground">
                {stats30d.reqs.toLocaleString()}{" "}
                {stats30d.errs > 0 && (
                  <span className="text-[11px] font-normal text-rose-500">({stats30d.errs} err)</span>
                )}
              </div>
            </div>
            <div>
              <div className="text-[11px] text-muted-foreground font-medium">30d Total Tokens</div>
              <div className="text-sm font-bold font-mono text-foreground">{formatTokens(stats30d.toks)}</div>
            </div>
            <div>
              <div className="text-[11px] text-muted-foreground font-medium">30d Total Spend</div>
              <div className="text-sm font-bold font-mono text-foreground">${stats30d.spend.toFixed(4)}</div>
            </div>
            <div>
              <div className="text-[11px] text-muted-foreground font-medium">Active Days</div>
              <div className="text-sm font-bold font-mono text-foreground">
                {dailyUsage.length} <span className="text-[11px] font-normal text-muted-foreground">/ 30 days</span>
              </div>
            </div>
          </div>

          {loadingDaily ? (
            <Skeleton className="h-[260px] w-full rounded-lg" />
          ) : (
            <ChartContainer config={chartConfig} className="h-[260px] w-full min-w-0 aspect-auto">
              <BarChart
                key={metric}
                accessibilityLayer
                data={chartData}
                margin={{ top: 12, right: 12, left: -16, bottom: 0 }}
              >
                <CartesianGrid vertical={false} strokeDasharray="3 3" className="stroke-border/40" />
                <XAxis
                  dataKey="dateLabel"
                  tickLine={false}
                  axisLine={false}
                  tickMargin={8}
                  minTickGap={28}
                  fontSize={11}
                  className="fill-muted-foreground font-mono"
                />
                <YAxis
                  tickLine={false}
                  axisLine={false}
                  fontSize={11}
                  className="fill-muted-foreground font-mono"
                  width={48}
                  tickFormatter={(val: number) => {
                    if (metric === "spend") return `$${val < 1 && val > 0 ? val.toFixed(2) : Math.round(val)}`
                    if (metric === "tokens") return formatTokens(val)
                    return val >= 1000 ? `${(val / 1000).toFixed(0)}k` : `${val}`
                  }}
                />
                <ChartTooltip
                  content={
                    <ChartTooltipContent
                      labelFormatter={(_label, payload) => {
                        const item = payload?.[0]?.payload as (DailyUsage & { dateLabel: string }) | undefined
                        if (!item) return _label
                        return (
                          <div className="font-semibold text-foreground flex items-center justify-between gap-4 pb-1 mb-1 border-b border-border/40">
                            <span>{item.date}</span>
                            <span className="font-mono text-[11px] text-muted-foreground">
                              ${item.credits_spent.toFixed(4)}
                            </span>
                          </div>
                        )
                      }}
                      formatter={(value, name) => {
                        if (typeof value === "number") {
                          if (name === "credits_spent" || name === "Spend ($)") {
                            return `$${value.toFixed(4)}`
                          }
                          if (name === "prompt_tokens" || name === "completion_tokens" || name === "cache_read_tokens") {
                            return formatTokens(value)
                          }
                          return value.toLocaleString()
                        }
                        return value
                      }}
                    />
                  }
                />
                {metric === "requests" && (
                  <>
                    <Bar
                      dataKey="success_count"
                      name="Successful"
                      stackId="req"
                      fill="var(--color-success_count)"
                      radius={[0, 0, 0, 0]}
                      onClick={(entry) => setSelectedDay(entry as unknown as DailyUsage)}
                      className="cursor-pointer"
                    />
                    <Bar
                      dataKey="error_count"
                      name="Failed"
                      stackId="req"
                      fill="var(--color-error_count)"
                      radius={[3, 3, 0, 0]}
                      onClick={(entry) => setSelectedDay(entry as unknown as DailyUsage)}
                      className="cursor-pointer"
                    />
                  </>
                )}
                {metric === "tokens" && (
                  <>
                    <Bar
                      dataKey="prompt_tokens"
                      name="Input Tokens"
                      stackId="tok"
                      fill="var(--color-prompt_tokens)"
                      radius={[0, 0, 0, 0]}
                      onClick={(entry) => setSelectedDay(entry as unknown as DailyUsage)}
                      className="cursor-pointer"
                    />
                    <Bar
                      dataKey="completion_tokens"
                      name="Output Tokens"
                      stackId="tok"
                      fill="var(--color-completion_tokens)"
                      radius={[0, 0, 0, 0]}
                      onClick={(entry) => setSelectedDay(entry as unknown as DailyUsage)}
                      className="cursor-pointer"
                    />
                    <Bar
                      dataKey="cache_read_tokens"
                      name="Cache Read"
                      stackId="tok"
                      fill="var(--color-cache_read_tokens)"
                      radius={[3, 3, 0, 0]}
                      onClick={(entry) => setSelectedDay(entry as unknown as DailyUsage)}
                      className="cursor-pointer"
                    />
                  </>
                )}
                {metric === "spend" && (
                  <Bar
                    dataKey="credits_spent"
                    name="Spend ($)"
                    fill="var(--color-credits_spent)"
                    radius={[3, 3, 0, 0]}
                    onClick={(entry) => setSelectedDay(entry as unknown as DailyUsage)}
                    className="cursor-pointer"
                  />
                )}
              </BarChart>
            </ChartContainer>
          )}

          {/* Timeline date axis labels */}
          <div className="flex items-center justify-between text-[11px] text-muted-foreground px-1 font-mono">
            <span>{chartData[0]?.date || "30 days ago"}</span>
            <span className="text-muted-foreground/60">Showing continuous 30-day timeline</span>
            <span>{chartData[chartData.length - 1]?.date || "Today"}</span>
          </div>
        </CardContent>
      </Card>

      {/* Top Models Breakdown */}
      {topModels.length > 0 && (
        <Card className="border-border/70 shadow-sm">
          <CardHeader className="pb-3">
            <CardTitle className="text-lg flex items-center gap-2">
              <HugeiconsIcon icon={CpuIcon} strokeWidth={2} className="size-5 text-primary" />
              {t("topModelsTitle")}
            </CardTitle>
            <CardDescription>{t("topModelsSubtitle")}</CardDescription>
          </CardHeader>
          <CardContent>
            <div className="divide-y divide-border/50">
              {topModels.map((m: ModelUsage, idx: number) => {
                const reqPct = totalReqs > 0 ? Math.round((m.requests / totalReqs) * 100) : 0
                return (
                  <div key={m.model} className="flex flex-col sm:flex-row sm:items-center justify-between py-3.5 gap-2.5">
                    <div className="flex items-center gap-3">
                      <span className="flex size-6 items-center justify-center rounded-full bg-muted text-xs font-mono text-muted-foreground font-semibold">
                        {idx + 1}
                      </span>
                      <div>
                        <div className="font-mono text-sm font-semibold">{m.model}</div>
                        <div className="text-xs text-muted-foreground">
                          {m.requests.toLocaleString()} requests ({reqPct}% of total)
                        </div>
                      </div>
                    </div>

                    <div className="flex items-center gap-6 sm:text-right pl-9 sm:pl-0">
                      <div>
                        <div className="text-xs font-medium text-foreground">{formatTokens(m.tokens)} tokens</div>
                        <div className="text-[11px] text-muted-foreground">processed</div>
                      </div>
                      <div className="min-w-[80px]">
                        <div className="text-sm font-semibold font-mono text-foreground">${m.credits.toFixed(3)}</div>
                        <div className="text-[11px] text-muted-foreground">spent</div>
                      </div>
                    </div>
                  </div>
                )
              })}
            </div>
          </CardContent>
        </Card>
      )}

      {/* Empty State if absolutely zero requests */}
      {totalReqs === 0 && (
        <Card className="border-border/70 shadow-sm">
          <CardContent className="p-0">
            <EmptyState
              illustration="usage"
              title={t("noUsage")}
              description={t("noUsageHint")}
              action={
                <Button variant="default" size="sm" render={<Link href="/api-keys" />}>
                  Generate API Key
                </Button>
              }
              className="py-16"
            />
          </CardContent>
        </Card>
      )}
    </div>
  )
}

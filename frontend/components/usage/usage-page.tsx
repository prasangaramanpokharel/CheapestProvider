"use client"

import * as React from "react"
import { useState } from "react"
import { useTranslations } from "next-intl"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from "@/components/ui/tooltip"
import { Skeleton } from "@/components/ui/skeleton"
import { EmptyState } from "@/components/ui/empty-state"
import { Progress, ProgressValue } from "@/components/ui/progress"
import { HugeiconsIcon } from "@hugeicons/react"
import {
  ChartBarLineIcon,
  Database01Icon,
  InformationCircleIcon,
} from "@hugeicons/core-free-icons"
import type { UsageLimits, UsageSummary } from "@/services/types"
import { getUsageLimits, getUsageSummary } from "@/services/usage/usage"

export function UsagePage() {
  const t = useTranslations("usage")
  const [data, setData] = useState<UsageSummary | null>(null)
  const [limits, setLimits] = useState<UsageLimits | null>(null)
  const [loading, setLoading] = useState(true)

  const token = typeof window !== "undefined" ? localStorage.getItem("access_token") || "" : ""

  React.useEffect(() => {
    if (!token) { setLoading(false); return }
    Promise.all([
      getUsageSummary(token).then(setData).catch(() => {}),
      getUsageLimits(token).then(setLimits).catch(() => {}),
    ]).finally(() => setLoading(false))
  }, [token])

  if (loading) {
    return (
      <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-4">
        {[1, 2, 3, 4].map((i) => (
          <Card key={i}><CardHeader><Skeleton className="h-4 w-24" /></CardHeader><CardContent><Skeleton className="h-8 w-20" /></CardContent></Card>
        ))}
      </div>
    )
  }

  return (
    <div className="space-y-6">
      <div>
        <h2 className="text-2xl font-bold tracking-tight">{t("title")}</h2>
        <p className="text-sm text-muted-foreground">{t("subtitle")}</p>
      </div>
      <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-4">
        <Card>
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
            <HugeiconsIcon icon={ChartBarLineIcon} strokeWidth={1.5} className="size-4 text-muted-foreground/80" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold">{data?.requests ?? 0}</div>
          </CardContent>
        </Card>
        <Card>
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <CardTitle className="text-sm font-medium text-muted-foreground">
              <span className="flex items-center gap-1">
                {t("promptTokens")}
                <Tooltip>
                  <TooltipTrigger>
                    <span className="cursor-help"><HugeiconsIcon icon={InformationCircleIcon} strokeWidth={2} className="size-3.5" /></span>
                  </TooltipTrigger>
                  <TooltipContent>{t("promptTokensHint")}</TooltipContent>
                </Tooltip>
              </span>
            </CardTitle>
            <HugeiconsIcon icon={InformationCircleIcon} strokeWidth={1.5} className="size-4 text-muted-foreground/80" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold">{data?.prompt_tokens.toLocaleString() ?? 0}</div>
          </CardContent>
        </Card>
        <Card>
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <CardTitle className="text-sm font-medium text-muted-foreground">
              <span className="flex items-center gap-1">
                {t("completionTokens")}
                <Tooltip>
                  <TooltipTrigger>
                    <span className="cursor-help"><HugeiconsIcon icon={InformationCircleIcon} strokeWidth={2} className="size-3.5" /></span>
                  </TooltipTrigger>
                  <TooltipContent>{t("completionTokensHint")}</TooltipContent>
                </Tooltip>
              </span>
            </CardTitle>
            <HugeiconsIcon icon={InformationCircleIcon} strokeWidth={1.5} className="size-4 text-muted-foreground/80" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold">{data?.completion_tokens.toLocaleString() ?? 0}</div>
          </CardContent>
        </Card>
        <Card>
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
            <HugeiconsIcon icon={Database01Icon} strokeWidth={1.5} className="size-4 text-muted-foreground/80" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold">{data?.total_tokens.toLocaleString() ?? 0}</div>
          </CardContent>
        </Card>
      </div>
      {data && data.requests === 0 && (
        <Card>
          <CardContent className="p-0">
            <EmptyState illustration="usage" title={t("noUsage")} description={t("noUsageHint")} className="py-16" />
          </CardContent>
        </Card>
      )}
      {data && data.requests > 0 && (
        <Card>
          <CardHeader>
            <CardTitle className="text-lg">{t("creditsSpent")}</CardTitle>
          </CardHeader>
          <CardContent>
            <div className="text-3xl font-bold">${data.credits_spent.toFixed(2)}</div>
            <p className="text-xs text-muted-foreground mt-1">{t("creditsSpentHint")}</p>
          </CardContent>
        </Card>
      )}
      {limits && limits.windows.some((wnd) => wnd.limit_usd > 0) && (
        <Card>
          <CardHeader>
            <CardTitle className="text-lg">{t("limitsTitle")}</CardTitle>
            <p className="text-sm text-muted-foreground">
              {t("limitsSubtitle", { plan: limits.plan })}
            </p>
          </CardHeader>
          <CardContent className="space-y-5">
            {limits.windows.map((wnd) => {
              const unlimited = wnd.limit_usd <= 0
              const pct = unlimited
                ? 0
                : Math.min(100, Math.round((wnd.spent_usd / wnd.limit_usd) * 100))
              return (
                <div key={wnd.window} className="space-y-1.5">
                  <div className="flex items-center justify-between text-sm">
                    <span className="font-medium">{t(`window.${wnd.window}`)}</span>
                    <span className="text-muted-foreground tabular-nums">
                      {unlimited
                        ? t("unlimited")
                        : `$${wnd.spent_usd.toFixed(2)} / $${wnd.limit_usd.toFixed(2)}`}
                    </span>
                  </div>
                  {!unlimited && (
                    <Progress value={pct}>
                      <ProgressValue />
                    </Progress>
                  )}
                </div>
              )
            })}
          </CardContent>
        </Card>
      )}
    </div>
  )
}

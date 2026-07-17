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
import { HugeiconsIcon } from "@hugeicons/react"
import {
  ChartBarLineIcon,
  Coins01Icon,
  Database01Icon,
  InformationCircleIcon,
} from "@hugeicons/core-free-icons"
import { getRevenue, type RevenueReport } from "@/services/admin/revenue"

export function AdminRevenuePage() {
  const t = useTranslations("admin.revenuePage")
  const [data, setData] = useState<RevenueReport | null>(null)
  const [loading, setLoading] = useState(true)

  const token = typeof window !== "undefined" ? localStorage.getItem("access_token") || "" : ""

  React.useEffect(() => {
    if (!token) { setLoading(false); return }
    getRevenue(token)
      .then(setData)
      .catch(() => {})
      .finally(() => setLoading(false))
  }, [token])

  const rev = data?.revenue

  return (
    <div className="space-y-6">
      <div>
        <h2 className="text-2xl font-bold tracking-tight">{t("title")}</h2>
        <p className="text-sm text-muted-foreground">{t("subtitle")}</p>
      </div>

      <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-4">
        <Card>
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <CardTitle className="text-sm font-medium text-muted-foreground">{t("grossRevenue")}</CardTitle>
            <HugeiconsIcon icon={Coins01Icon} strokeWidth={1.5} className="size-4 text-muted-foreground/80" />
          </CardHeader>
          <CardContent>
            {loading ? <Skeleton className="h-8 w-20" /> : (
              <div className="text-2xl font-bold">${rev?.gross_revenue?.toFixed(2) ?? "0.00"}</div>
            )}
          </CardContent>
        </Card>
        <Card>
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <CardTitle className="text-sm font-medium text-muted-foreground">
              <span className="flex items-center gap-1">
                {t("margin")}
                <Tooltip>
                  <TooltipTrigger>
                    <span className="cursor-help"><HugeiconsIcon icon={InformationCircleIcon} strokeWidth={2} className="size-3.5" /></span>
                  </TooltipTrigger>
                  <TooltipContent>{t("marginHint")}</TooltipContent>
                </Tooltip>
              </span>
            </CardTitle>
            <HugeiconsIcon icon={ChartBarLineIcon} strokeWidth={1.5} className="size-4 text-muted-foreground/80" />
          </CardHeader>
          <CardContent>
            {loading ? <Skeleton className="h-8 w-16" /> : (
              <div className="text-2xl font-bold">{data?.margin_pct?.toFixed(1) ?? "0.0"}%</div>
            )}
          </CardContent>
        </Card>
        <Card>
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <CardTitle className="text-sm font-medium text-muted-foreground">
              <span className="flex items-center gap-1">
                {t("cacheHitRate")}
                <Tooltip>
                  <TooltipTrigger>
                    <span className="cursor-help"><HugeiconsIcon icon={InformationCircleIcon} strokeWidth={2} className="size-3.5" /></span>
                  </TooltipTrigger>
                  <TooltipContent>{t("cacheHitRateHint")}</TooltipContent>
                </Tooltip>
              </span>
            </CardTitle>
            <HugeiconsIcon icon={Database01Icon} strokeWidth={1.5} className="size-4 text-muted-foreground/80" />
          </CardHeader>
          <CardContent>
            {loading ? <Skeleton className="h-8 w-16" /> : (
              <div className="text-2xl font-bold">{data?.cache_hit_rate_pct?.toFixed(1) ?? "0.0"}%</div>
            )}
          </CardContent>
        </Card>
        <Card>
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <CardTitle className="text-sm font-medium text-muted-foreground">
              <span className="flex items-center gap-1">
                {t("cacheSavings")}
                <Tooltip>
                  <TooltipTrigger>
                    <span className="cursor-help"><HugeiconsIcon icon={InformationCircleIcon} strokeWidth={2} className="size-3.5" /></span>
                  </TooltipTrigger>
                  <TooltipContent>{t("cacheSavingsHint")}</TooltipContent>
                </Tooltip>
              </span>
            </CardTitle>
            <HugeiconsIcon icon={Coins01Icon} strokeWidth={1.5} className="size-4 text-muted-foreground/80" />
          </CardHeader>
          <CardContent>
            {loading ? <Skeleton className="h-8 w-20" /> : (
              <div className="text-2xl font-bold">${rev?.cache_savings?.toFixed(2) ?? "0.00"}</div>
            )}
          </CardContent>
        </Card>
      </div>

      <Card>
        <CardHeader>
          <CardTitle className="text-lg">{t("breakdown")}</CardTitle>
        </CardHeader>
        <CardContent>
          {loading ? (
            <div className="grid gap-4 md:grid-cols-3">
              {[1, 2, 3, 4, 5, 6].map((i) => <Skeleton key={i} className="h-12 w-full" />)}
            </div>
          ) : (
            <div className="grid gap-4 md:grid-cols-3">
              <div>
                <p className="text-sm text-muted-foreground">{t("totalRequests")}</p>
                <p className="text-xl font-bold">{rev?.requests?.toLocaleString() ?? 0}</p>
              </div>
              <div>
                <p className="text-sm text-muted-foreground">{t("totalCharged")}</p>
                <p className="text-xl font-bold">${rev?.total_charged?.toFixed(2) ?? "0.00"}</p>
              </div>
              <div>
                <p className="text-sm text-muted-foreground">{t("totalCost")}</p>
                <p className="text-xl font-bold">${rev?.total_cost?.toFixed(2) ?? "0.00"}</p>
              </div>
              <div>
                <p className="text-sm text-muted-foreground">
                  <span className="flex items-center gap-1">
                    {t("cacheHits")}
                    <Tooltip>
                      <TooltipTrigger>
                        <span className="cursor-help"><HugeiconsIcon icon={InformationCircleIcon} strokeWidth={2} className="size-3.5" /></span>
                      </TooltipTrigger>
                      <TooltipContent>{t("cacheHitsHint")}</TooltipContent>
                    </Tooltip>
                  </span>
                </p>
                <p className="text-xl font-bold">{rev?.cache_hits?.toLocaleString() ?? 0}</p>
              </div>
              <div>
                <p className="text-sm text-muted-foreground">{t("tokensSaved")}</p>
                <p className="text-xl font-bold">{rev?.cache_read_tokens?.toLocaleString() ?? 0}</p>
              </div>
              <div>
                <p className="text-sm text-muted-foreground">{t("cacheSaving")}</p>
                <p className="text-xl font-bold">{data?.cache_saving_pct?.toFixed(1) ?? "0.0"}%</p>
              </div>
            </div>
          )}
        </CardContent>
      </Card>
    </div>
  )
}

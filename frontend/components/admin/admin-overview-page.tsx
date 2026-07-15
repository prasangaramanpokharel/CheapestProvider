"use client"

import * as React from "react"
import { useState } from "react"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from "@/components/ui/tooltip"
import { Skeleton } from "@/components/ui/skeleton"
import { HugeiconsIcon } from "@hugeicons/react"
import {
  UserGroupIcon,
  Database01Icon,
  CpuIcon,
  InformationCircleIcon,
  Settings01Icon,
} from "@hugeicons/core-free-icons"
import { getHealth, getUsage } from "@/services/admin/users"

export function AdminOverviewPage() {
  const [healthData, setHealthData] = useState<{ database?: { ok: boolean }; providers?: unknown[] } | null>(null)
  const [usageData, setUsageData] = useState<{
    total_users?: number
    active_users?: number
    revenue?: {
      requests: number
      total_charged: number
      total_cost: number
      gross_revenue: number
      cache_hits?: number
      cache_read_tokens?: number
    }
  } | null>(null)
  const [loading, setLoading] = useState(true)

  const token = typeof window !== "undefined" ? localStorage.getItem("access_token") || "" : ""

  React.useEffect(() => {
    if (!token) { setLoading(false); return }
    Promise.all([
      getHealth(token),
      getUsage(token),
    ])
      .then(([h, u]) => {
        setHealthData(h)
        setUsageData(u)
      })
      .catch(() => {})
      .finally(() => setLoading(false))
  }, [token])

  return (
    <div className="space-y-6">
      <div>
        <h2 className="text-2xl font-bold tracking-tight">Admin Dashboard</h2>
        <p className="text-sm text-muted-foreground">Platform overview and health</p>
      </div>

      <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-4">
        <Card>
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <CardTitle className="text-sm font-medium text-muted-foreground">Total Users</CardTitle>
            <HugeiconsIcon icon={UserGroupIcon} strokeWidth={1.5} className="size-4 text-muted-foreground/80" />
          </CardHeader>
          <CardContent>
            {loading ? <Skeleton className="h-8 w-16" /> : (
              <div className="text-2xl font-bold">{usageData?.total_users ?? 0}</div>
            )}
          </CardContent>
        </Card>
        <Card>
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <CardTitle className="text-sm font-medium text-muted-foreground">
              <span className="flex items-center gap-1">
                Active Users
                <Tooltip>
                  <TooltipTrigger>
                    <span className="cursor-help"><HugeiconsIcon icon={InformationCircleIcon} strokeWidth={2} className="size-3.5" /></span>
                  </TooltipTrigger>
                  <TooltipContent>Users with activity in the last 30 days</TooltipContent>
                </Tooltip>
              </span>
            </CardTitle>
            <HugeiconsIcon icon={Database01Icon} strokeWidth={1.5} className="size-4 text-muted-foreground/80" />
          </CardHeader>
          <CardContent>
            {loading ? <Skeleton className="h-8 w-16" /> : (
              <div className="text-2xl font-bold">{usageData?.active_users ?? 0}</div>
            )}
          </CardContent>
        </Card>
        <Card>
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <CardTitle className="text-sm font-medium text-muted-foreground">Gross Revenue</CardTitle>
            <HugeiconsIcon icon={Settings01Icon} strokeWidth={1.5} className="size-4 text-muted-foreground/80" />
          </CardHeader>
          <CardContent>
            {loading ? <Skeleton className="h-8 w-20" /> : (
              <div className="text-2xl font-bold">${usageData?.revenue?.gross_revenue?.toFixed(2) ?? "0.00"}</div>
            )}
          </CardContent>
        </Card>
        <Card>
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <CardTitle className="text-sm font-medium text-muted-foreground">Database</CardTitle>
            <HugeiconsIcon icon={CpuIcon} strokeWidth={1.5} className="size-4" />
          </CardHeader>
          <CardContent>
            {loading ? <Skeleton className="h-8 w-16" /> : (
              <div className="text-2xl font-bold">
                <span className={healthData?.database?.ok ? "text-green-600" : "text-destructive"}>
                  {healthData?.database?.ok ? "OK" : "DOWN"}
                </span>
              </div>
            )}
          </CardContent>
        </Card>
      </div>

      {usageData?.revenue && (
        <Card>
          <CardHeader>
            <CardTitle className="text-lg">Revenue Breakdown</CardTitle>
          </CardHeader>
          <CardContent>
            <div className="grid gap-4 md:grid-cols-3">
              <div>
                <p className="text-sm text-muted-foreground">Total Requests</p>
                <p className="text-xl font-bold">{usageData.revenue.requests?.toLocaleString() ?? 0}</p>
              </div>
              <div>
                <p className="text-sm text-muted-foreground">Total Charged</p>
                <p className="text-xl font-bold">${usageData.revenue.total_charged?.toFixed(2) ?? "0.00"}</p>
              </div>
              <div>
                <p className="text-sm text-muted-foreground">Total Cost</p>
                <p className="text-xl font-bold">${usageData.revenue.total_cost?.toFixed(2) ?? "0.00"}</p>
              </div>
              <div>
                <p className="text-sm text-muted-foreground">
                  <span className="flex items-center gap-1">
                    Cache Hits
                    <Tooltip>
                      <TooltipTrigger>
                        <span className="cursor-help"><HugeiconsIcon icon={InformationCircleIcon} strokeWidth={2} className="size-3.5" /></span>
                      </TooltipTrigger>
                      <TooltipContent>Requests served from the response cache (no provider cost)</TooltipContent>
                    </Tooltip>
                  </span>
                </p>
                <p className="text-xl font-bold">{usageData.revenue.cache_hits?.toLocaleString() ?? 0}</p>
              </div>
              <div>
                <p className="text-sm text-muted-foreground">Tokens Saved</p>
                <p className="text-xl font-bold">{usageData.revenue.cache_read_tokens?.toLocaleString() ?? 0}</p>
              </div>
            </div>
          </CardContent>
        </Card>
      )}
    </div>
  )
}

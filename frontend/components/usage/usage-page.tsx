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
  ChartBarLineIcon,
  Database01Icon,
  InformationCircleIcon,
} from "@hugeicons/core-free-icons"
import type { UsageSummary } from "@/services/types"
import { getUsageSummary } from "@/services/usage/usage"

export function UsagePage() {
  const [data, setData] = useState<UsageSummary | null>(null)
  const [loading, setLoading] = useState(true)

  const token = typeof window !== "undefined" ? localStorage.getItem("access_token") || "" : ""

  React.useEffect(() => {
    if (!token) { setLoading(false); return }
    getUsageSummary(token)
      .then(setData)
      .catch(() => {})
      .finally(() => setLoading(false))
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
        <h2 className="text-2xl font-bold tracking-tight">Usage</h2>
        <p className="text-sm text-muted-foreground">Your API usage summary</p>
      </div>
      <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-4">
        <Card>
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <CardTitle className="text-sm font-medium text-muted-foreground">
              <span className="flex items-center gap-1">
                Requests
                <Tooltip>
                  <TooltipTrigger>
                    <span className="cursor-help"><HugeiconsIcon icon={InformationCircleIcon} strokeWidth={2} className="size-3.5" /></span>
                  </TooltipTrigger>
                  <TooltipContent>Total API requests made</TooltipContent>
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
                Prompt Tokens
                <Tooltip>
                  <TooltipTrigger>
                    <span className="cursor-help"><HugeiconsIcon icon={InformationCircleIcon} strokeWidth={2} className="size-3.5" /></span>
                  </TooltipTrigger>
                  <TooltipContent>Tokens in your requests</TooltipContent>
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
                Completion Tokens
                <Tooltip>
                  <TooltipTrigger>
                    <span className="cursor-help"><HugeiconsIcon icon={InformationCircleIcon} strokeWidth={2} className="size-3.5" /></span>
                  </TooltipTrigger>
                  <TooltipContent>Tokens in responses</TooltipContent>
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
                Total Tokens
                <Tooltip>
                  <TooltipTrigger>
                    <span className="cursor-help"><HugeiconsIcon icon={InformationCircleIcon} strokeWidth={2} className="size-3.5" /></span>
                  </TooltipTrigger>
                  <TooltipContent>Total tokens processed across all requests</TooltipContent>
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
      {data && (
        <Card>
          <CardHeader>
            <CardTitle className="text-lg">Credits Spent</CardTitle>
          </CardHeader>
          <CardContent>
            <div className="text-3xl font-bold">${data.credits_spent.toFixed(2)}</div>
            <p className="text-xs text-muted-foreground mt-1">Total credits consumed across all models</p>
          </CardContent>
        </Card>
      )}
    </div>
  )
}

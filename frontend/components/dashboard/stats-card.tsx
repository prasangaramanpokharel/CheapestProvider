"use client"

import * as React from "react"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Skeleton } from "@/components/ui/skeleton"
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from "@/components/ui/tooltip"
import { HugeiconsIcon } from "@hugeicons/react"
import { InformationCircleIcon } from "@hugeicons/core-free-icons"

interface StatsCardProps {
  title: string
  value: string | number
  description?: string
  icon?: React.ComponentProps<typeof HugeiconsIcon>["icon"]
  loading?: boolean
  tooltip?: string
}

export function StatsCard({ title, value, description, icon, loading, tooltip }: StatsCardProps) {
  return (
    <Card>
      <CardHeader className="flex flex-row items-center justify-between pb-2">
        <CardTitle className="text-sm font-medium text-muted-foreground">
          <span className="flex items-center gap-1">
            {title}
            {tooltip && (
              <Tooltip>
                <TooltipTrigger>
                  <span className="cursor-help">
                    <HugeiconsIcon icon={InformationCircleIcon} strokeWidth={2} className="size-3.5 text-muted-foreground/60" />
                  </span>
                </TooltipTrigger>
                <TooltipContent>{tooltip}</TooltipContent>
              </Tooltip>
            )}
          </span>
        </CardTitle>
        {icon && <HugeiconsIcon icon={icon} strokeWidth={1.5} className="size-4 text-muted-foreground/80" />}
      </CardHeader>
      <CardContent>
        {loading ? (
          <Skeleton className="h-8 w-24" />
        ) : (
          <div className="text-2xl font-bold">{value}</div>
        )}
        {description && <p className="text-xs text-muted-foreground mt-1">{description}</p>}
      </CardContent>
    </Card>
  )
}

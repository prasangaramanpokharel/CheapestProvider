"use client"

import { HugeiconsIcon } from "@hugeicons/react"
import { CheckmarkBadge02Icon } from "@hugeicons/core-free-icons"
import { cn } from "@/lib/utils"

// Verified-style tick shown next to the user's name: green for pro, gold for
// max. Free plans render nothing — the badge is the premium feel.
export function PlanBadge({ plan, className }: { plan?: string; className?: string }) {
  if (plan !== "pro" && plan !== "max") return null
  return (
    <HugeiconsIcon
      icon={CheckmarkBadge02Icon}
      strokeWidth={2.5}
      className={cn(
        "size-3.5 shrink-0",
        plan === "max" ? "text-amber-400" : "text-emerald-500",
        className
      )}
      aria-label={plan}
    />
  )
}

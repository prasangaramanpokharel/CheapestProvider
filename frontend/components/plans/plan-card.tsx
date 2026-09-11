"use client"

import * as React from "react"
import { useTranslations } from "next-intl"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Button } from "@/components/ui/button"
import { Badge } from "@/components/ui/badge"
import { HugeiconsIcon } from "@hugeicons/react"
import { CheckmarkCircle02Icon, MinusSignIcon } from "@hugeicons/core-free-icons"
import type { Plan } from "@/services/types"
import { planFeatures } from "./features"

interface PlanCardProps {
  plan: Plan
  active: boolean
  enrolling: boolean
  onEnroll: (plan: Plan) => void
}

// PlanCard renders one subscription tier: price, description, the client-derived
// feature list, spend caps, and the enroll button. Memoized so per-plan enroll
// state changes only re-render the affected card, not the whole grid.
function PlanCardBase({ plan, active, enrolling, onEnroll }: PlanCardProps) {
  const t = useTranslations("plans")
  const features = React.useMemo(() => planFeatures(plan), [plan])

  return (
    <Card className={active ? "border-primary" : undefined}>
      <CardHeader className="flex flex-row items-center justify-between pb-2">
        <CardTitle className="text-lg capitalize">{plan.name}</CardTitle>
        {active && (
          <Badge variant="secondary" className="gap-1">
            <HugeiconsIcon icon={CheckmarkCircle02Icon} strokeWidth={2} className="size-3.5" />
            {t("currentBadge")}
          </Badge>
        )}
      </CardHeader>
      <CardContent className="space-y-4">
        <div>
          <span className="text-3xl font-bold">${plan.price.toFixed(2)}</span>
          <span className="text-sm text-muted-foreground"> / {t("perDays", { days: plan.duration_days })}</span>
        </div>
        {plan.price > 0 && (
          <div className="rounded-md bg-primary/10 border border-primary/20 px-3 py-1.5 text-xs font-medium text-primary flex items-center justify-between">
            <span>Includes spendable credits</span>
            <span className="font-mono font-bold">${(plan.price * (1 + plan.bonus_percent / 100)).toFixed(2)}</span>
          </div>
        )}
        {plan.description && (
          <p className="text-sm text-muted-foreground">{plan.description}</p>
        )}
        <ul className="space-y-1.5 text-sm">
          {features.map((f) => (
            <li key={f.key} className="flex items-center gap-2">
              <HugeiconsIcon
                icon={f.included ? CheckmarkCircle02Icon : MinusSignIcon}
                strokeWidth={2}
                className={f.included ? "size-4 shrink-0 text-primary" : "size-4 shrink-0 text-muted-foreground/50"}
              />
              <span className={f.included ? undefined : "text-muted-foreground/60 line-through"}>
                {t(`features.${f.key}`, f.vars)}
              </span>
            </li>
          ))}
        </ul>
        <Button
          className="w-full"
          variant={active ? "outline" : "default"}
          disabled={active || enrolling}
          onClick={() => onEnroll(plan)}
        >
          {active ? t("currentPlan") : enrolling ? t("enrolling") : t("enroll")}
        </Button>
      </CardContent>
    </Card>
  )
}

export const PlanCard = React.memo(PlanCardBase)

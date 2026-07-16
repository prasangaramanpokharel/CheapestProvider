"use client"

import * as React from "react"
import { useState } from "react"
import { useTranslations } from "next-intl"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Button } from "@/components/ui/button"
import { Badge } from "@/components/ui/badge"
import { Skeleton } from "@/components/ui/skeleton"
import { toast } from "sonner"
import { HugeiconsIcon } from "@hugeicons/react"
import { CheckmarkCircle02Icon } from "@hugeicons/core-free-icons"
import type { Plan, PlanEnrollment } from "@/services/types"
import { enrollPlan, getCurrentPlan, listPlans } from "@/services/plans/plans"
import { ApiError } from "@/services/http"

export function PlansPage() {
  const t = useTranslations("plans")
  const [plans, setPlans] = useState<Plan[]>([])
  const [current, setCurrent] = useState<PlanEnrollment | null>(null)
  const [loading, setLoading] = useState(true)
  const [enrolling, setEnrolling] = useState<string>("")

  const token = React.useMemo(
    () => (typeof window !== "undefined" ? localStorage.getItem("access_token") || "" : ""),
    []
  )

  const load = React.useCallback(() => {
    if (!token) { setLoading(false); return }
    Promise.all([
      listPlans(token).then((r) => setPlans(r.data)).catch(() => {}),
      // A 404 here just means the user is on the implicit free tier.
      getCurrentPlan(token).then(setCurrent).catch(() => setCurrent(null)),
    ]).finally(() => setLoading(false))
  }, [token])

  React.useEffect(() => { load() }, [load])

  const handleEnroll = async (plan: Plan) => {
    setEnrolling(plan.id)
    try {
      await enrollPlan(token, plan.id)
      toast.success(t("enrolled", { plan: plan.name }))
      load()
    } catch (err) {
      const msg = err instanceof ApiError ? err.message : t("enrollError")
      toast.error(msg)
    } finally {
      setEnrolling("")
    }
  }

  if (loading) {
    return (
      <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
        {[1, 2, 3].map((i) => (
          <Card key={i}><CardHeader><Skeleton className="h-5 w-24" /></CardHeader><CardContent><Skeleton className="h-8 w-20" /></CardContent></Card>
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
      <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
        {plans.map((plan) => {
          const active = current?.plan?.id === plan.id
          return (
            <Card key={plan.id} className={active ? "border-primary" : undefined}>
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
                {plan.description && (
                  <p className="text-sm text-muted-foreground">{plan.description}</p>
                )}
                <ul className="space-y-1 text-sm">
                  <li className="flex justify-between">
                    <span className="text-muted-foreground">{t("limit5h")}</span>
                    <span className="font-medium tabular-nums">${plan.limit_5h_usd.toFixed(2)}</span>
                  </li>
                  <li className="flex justify-between">
                    <span className="text-muted-foreground">{t("limit7d")}</span>
                    <span className="font-medium tabular-nums">${plan.limit_7d_usd.toFixed(2)}</span>
                  </li>
                </ul>
                <Button
                  className="w-full"
                  variant={active ? "outline" : "default"}
                  disabled={active || enrolling === plan.id}
                  onClick={() => handleEnroll(plan)}
                >
                  {active ? t("currentPlan") : enrolling === plan.id ? t("enrolling") : t("enroll")}
                </Button>
              </CardContent>
            </Card>
          )
        })}
      </div>
    </div>
  )
}

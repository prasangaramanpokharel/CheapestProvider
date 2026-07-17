"use client"

import * as React from "react"
import { useState } from "react"
import { useTranslations } from "next-intl"
import { Card, CardContent, CardHeader } from "@/components/ui/card"
import { Skeleton } from "@/components/ui/skeleton"
import { toast } from "sonner"
import type { Plan, PlanEnrollment } from "@/services/types"
import { enrollPlan, getCurrentPlan, listPlans } from "@/services/plans/plans"
import { ApiError } from "@/services/http"
import { PlanCard } from "./plan-card"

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

  const handleEnroll = React.useCallback(async (plan: Plan) => {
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
  }, [token, t, load])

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
        {plans.map((plan) => (
          <PlanCard
            key={plan.id}
            plan={plan}
            active={current?.plan?.id === plan.id}
            enrolling={enrolling === plan.id}
            onEnroll={handleEnroll}
          />
        ))}
      </div>
    </div>
  )
}

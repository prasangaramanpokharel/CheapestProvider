"use client"

import * as React from "react"
import { useState } from "react"
import { useTranslations } from "next-intl"
import useSWR from "swr"
import { authKey } from "@/hooks/swr-keys"
import { Card, CardContent, CardHeader } from "@/components/ui/card"
import { Skeleton } from "@/components/ui/skeleton"
import { toast } from "sonner"
import type { Plan } from "@/services/types"
import { enrollPlan, getCurrentPlan, listPlans } from "@/services/plans/plans"
import { ApiError } from "@/services/http"
import { PlanCard } from "./plan-card"
import { RedeemCard } from "./redeem-card"

export function PlansPage() {
  const t = useTranslations("plans")
  const [enrolling, setEnrolling] = useState<string>("")

  const token = React.useMemo(
    () => (typeof window !== "undefined" ? localStorage.getItem("access_token") || "" : ""),
    []
  )

  const { data: plansRes, isLoading: loadingPlans, mutate: mutatePlans } = useSWR(
    authKey(token || null, "plans"),
    () => listPlans(token),
  )
  const {
    data: current,
    isLoading: loadingCurrent,
    mutate: mutateCurrent,
  } = useSWR(
    // A 404 here just means the user is on the implicit free tier.
    authKey(token || null, "plans:current"),
    () => getCurrentPlan(token).catch(() => null),
  )
  const plans = plansRes?.data ?? []
  const loading = loadingPlans || loadingCurrent

  const handleEnroll = React.useCallback(async (plan: Plan) => {
    setEnrolling(plan.id)
    try {
      await enrollPlan(token, plan.id)
      toast.success(t("enrolled", { plan: plan.name }))
      await Promise.all([mutatePlans(), mutateCurrent()])
    } catch (err) {
      const msg = err instanceof ApiError ? err.message : t("enrollError")
      toast.error(msg)
    } finally {
      setEnrolling("")
    }
  }, [token, t, mutatePlans, mutateCurrent])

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
      <RedeemCard
        token={token}
        onRedeemed={() => { void Promise.all([mutatePlans(), mutateCurrent()]) }}
      />
    </div>
  )
}

"use client"

import * as React from "react"
import { useState } from "react"
import Image from "next/image"
import { useTranslations } from "next-intl"
import useSWR from "swr"
import { authKey } from "@/hooks/swr-keys"
import { Card, CardContent, CardHeader } from "@/components/ui/card"
import { Skeleton } from "@/components/ui/skeleton"
import { Button } from "@/components/ui/button"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { RadioGroup, RadioGroupItem } from "@/components/ui/radio-group"
import { Label } from "@/components/ui/label"
import { formatMoney } from "@/lib/utils"
import { toast } from "sonner"
import type { Plan } from "@/services/types"
import { enrollPlan, getCurrentPlan, listPlans } from "@/services/plans/plans"
import { createPayment, type PaymentMethod } from "@/services/payments/payments"
import { ApiError } from "@/services/http"
import { PlanCard } from "./plan-card"

export function PlansPage() {
  const t = useTranslations("plans")
  const tb = useTranslations("billing")
  const [enrolling, setEnrolling] = useState<string>("")
  const [checkoutPlan, setCheckoutPlan] = useState<Plan | null>(null)
  const [method, setMethod] = useState<PaymentMethod>("oxapay")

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

  // A free plan enrolls instantly; a paid plan opens the payment-method dialog so
  // the user picks OxaPay or Khalti before being redirected to the gateway.
  const handleEnroll = React.useCallback(async (plan: Plan) => {
    if (plan.price > 0) {
      setMethod("oxapay")
      setCheckoutPlan(plan)
      return
    }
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

  // Buy the selected plan: create a payment carrying the plan id + chosen method,
  // then redirect to the gateway. Settlement credits the wallet and enrolls the plan.
  const handleCheckout = React.useCallback(async () => {
    if (!checkoutPlan) return
    setEnrolling(checkoutPlan.id)
    try {
      const payment = await createPayment(token, checkoutPlan.price, method, undefined, checkoutPlan.id)
      if (payment.payment_url) {
        toast.success(t("redirecting"))
        window.location.href = payment.payment_url
        return
      }
    } catch (err) {
      const msg = err instanceof ApiError ? err.message : t("enrollError")
      toast.error(msg)
    } finally {
      setEnrolling("")
    }
  }, [checkoutPlan, method, token, t])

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

      <Dialog open={checkoutPlan !== null} onOpenChange={(open) => !open && setCheckoutPlan(null)}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>
              {checkoutPlan ? t("checkoutTitle", { plan: checkoutPlan.name }) : ""}
            </DialogTitle>
            <DialogDescription>
              {checkoutPlan
                ? t("checkoutSubtitle", { amount: formatMoney(checkoutPlan.price, "USD") })
                : ""}
            </DialogDescription>
          </DialogHeader>
          <div className="space-y-3">
            <Label id="plan-pay-with" className="text-sm font-medium block">{tb("payWith")}</Label>
            <RadioGroup
              value={method}
              onValueChange={(v) => setMethod(v as PaymentMethod)}
              aria-labelledby="plan-pay-with"
              className="gap-2"
            >
              <Label
                htmlFor="plan-method-oxapay"
                className="flex cursor-pointer items-start gap-3 rounded-md border p-3 has-data-[checked]:border-primary has-data-[checked]:bg-primary/5"
              >
                <RadioGroupItem value="oxapay" id="plan-method-oxapay" className="mt-0.5" />
                <Image src="/images/provider/oxapay.jpg" alt="" width={28} height={28} className="size-7 shrink-0 rounded-full object-cover" />
                <span className="grid gap-0.5">
                  <span className="text-sm font-medium">{tb("methodOxapay")}</span>
                  <span className="text-xs text-muted-foreground">{tb("methodOxapayDesc")}</span>
                </span>
              </Label>
              <Label
                htmlFor="plan-method-khalti"
                className="flex cursor-pointer items-start gap-3 rounded-md border p-3 has-data-[checked]:border-primary has-data-[checked]:bg-primary/5"
              >
                <RadioGroupItem value="khalti" id="plan-method-khalti" className="mt-0.5" />
                <Image src="/images/provider/khalti.webp" alt="" width={28} height={28} className="size-7 shrink-0 rounded-full object-cover" />
                <span className="grid gap-0.5">
                  <span className="text-sm font-medium">{tb("methodKhalti")}</span>
                  <span className="text-xs text-muted-foreground">{tb("methodKhaltiDesc")}</span>
                </span>
              </Label>
            </RadioGroup>
            {method === "khalti" && (
              <p className="text-xs text-muted-foreground">{tb("nprNote")}</p>
            )}
          </div>
          <Button
            className="w-full"
            onClick={handleCheckout}
            disabled={checkoutPlan !== null && enrolling === checkoutPlan.id}
          >
            {checkoutPlan && enrolling === checkoutPlan.id
              ? t("redirecting")
              : t("payAmount", { amount: formatMoney(checkoutPlan?.price ?? 0, "USD") })}
          </Button>
        </DialogContent>
      </Dialog>
    </div>
  )
}

"use client"

import * as React from "react"
import { useEffect, useRef, useState } from "react"
import Link from "next/link"
import { useSearchParams } from "next/navigation"
import { useTranslations } from "next-intl"
import { Card, CardContent } from "@/components/ui/card"
import { Button } from "@/components/ui/button"
import { Skeleton } from "@/components/ui/skeleton"
import { HugeiconsIcon } from "@hugeicons/react"
import {
  Cancel01Icon,
  Clock01Icon,
  Wallet02Icon,
} from "@hugeicons/core-free-icons"
import { AnimatedIllustration } from "@/components/ui/animated-illustration"
import { Confetti } from "@/components/ui/confetti"
import type { Payment } from "@/services/types"
import { getPayment, verifyPayment } from "@/services/payments/payments"
import { invalidate } from "@/services/http"
import { formatMoney } from "@/lib/utils"

type Phase = "loading" | "pending" | "completed" | "failed" | "cancelled" | "error"

const POLL_MS = 3000
const MAX_POLLS = 40 // ~2 minutes

export function PaymentReturnPage() {
  const t = useTranslations("paymentReturn")
  const params = useSearchParams()
  const id = params.get("id") || ""
  // Khalti redirects back with a pidx; its status settles via server-side lookup.
  const pidx = params.get("pidx") || ""
  const [phase, setPhase] = useState<Phase>("loading")
  const [payment, setPayment] = useState<Payment | null>(null)
  const pollsRef = useRef(0)
  const verifiedRef = useRef(false)

  const token = React.useMemo(
    () =>
      typeof window !== "undefined"
        ? localStorage.getItem("access_token") || ""
        : "",
    []
  )

  useEffect(() => {
    if (!token || !id) {
      setPhase("error")
      return
    }
    let active = true
    let timer: ReturnType<typeof setTimeout>

    const tick = async () => {
      try {
        // Khalti has no webhook: confirm once via lookup, using its settled
        // result directly so a completed payment resolves on the first pass.
        let p: Payment
        if (pidx && !verifiedRef.current) {
          verifiedRef.current = true
          p = await verifyPayment(token, id).catch(() => getPayment(token, id))
        } else {
          p = await getPayment(token, id)
        }
        if (!active) return
        setPayment(p)
        if (p.status === "completed") {
          invalidate("wallet")
          invalidate("dashboard")
          return setPhase("completed")
        }
        if (p.status === "failed") return setPhase("failed")
        if (p.status === "cancelled") return setPhase("cancelled")
        setPhase("pending")
        pollsRef.current += 1
        if (pollsRef.current < MAX_POLLS) timer = setTimeout(tick, POLL_MS)
      } catch {
        if (active) setPhase("error")
      }
    }
    tick()
    return () => {
      active = false
      clearTimeout(timer)
    }
  }, [token, id, pidx])

  return (
    <div className="mx-auto flex min-h-[70vh] max-w-lg items-center justify-center">
      <Card className="w-full">
        <CardContent className="flex flex-col items-center gap-4 py-12 text-center">
          {phase === "loading" && (
            <>
              <Skeleton className="size-16 rounded-full" />
              <Skeleton className="h-6 w-48" />
              <Skeleton className="h-4 w-64" />
            </>
          )}

          {phase === "pending" && (
            <>
              <span className="flex size-16 items-center justify-center rounded-full bg-amber-500/10 text-amber-500">
                <HugeiconsIcon icon={Clock01Icon} strokeWidth={2} className="size-8 animate-pulse" />
              </span>
              <h2 className="text-xl font-bold">{t("waitingTitle")}</h2>
              <p className="text-sm text-muted-foreground">
                {t("waitingDesc")}
              </p>
              {payment && (
                <p className="font-mono text-sm text-muted-foreground">
                  {formatMoney(payment.amount, payment.currency)}
                </p>
              )}
            </>
          )}

          {phase === "completed" && (
            <>
              <div className="relative flex justify-center">
                <Confetti />
                <AnimatedIllustration name="success" size="md" motion="pop" />
              </div>
              <h2 className="text-xl font-bold">{t("successTitle")}</h2>
              <p className="text-sm text-muted-foreground">
                {payment
                  ? t("successWithCredits", { credits: payment.credits_awarded })
                  : t("successGeneric")}
              </p>
              <div className="mt-2 flex gap-2">
                <Button render={<Link href="/wallet" />}>
                  <HugeiconsIcon icon={Wallet02Icon} strokeWidth={2} className="mr-2 size-4" />
                  {t("viewWallet")}
                </Button>
                <Button variant="outline" render={<Link href="/billing" />}>{t("billing")}</Button>
              </div>
            </>
          )}

          {(phase === "failed" || phase === "cancelled") && (
            <>
              <span className="flex size-16 items-center justify-center rounded-full bg-destructive/10 text-destructive">
                <HugeiconsIcon icon={Cancel01Icon} strokeWidth={2} className="size-8" />
              </span>
              <h2 className="text-xl font-bold">
                {phase === "cancelled" ? t("cancelledTitle") : t("failedTitle")}
              </h2>
              <p className="text-sm text-muted-foreground">
                {t("failedDesc")}
              </p>
              <Button variant="outline" className="mt-2" render={<Link href="/billing" />}>
                {t("backToBilling")}
              </Button>
            </>
          )}

          {phase === "error" && (
            <>
              <span className="flex size-16 items-center justify-center rounded-full bg-destructive/10 text-destructive">
                <HugeiconsIcon icon={Cancel01Icon} strokeWidth={2} className="size-8" />
              </span>
              <h2 className="text-xl font-bold">{t("notFoundTitle")}</h2>
              <p className="text-sm text-muted-foreground">
                {t("notFoundDesc")}
              </p>
              <Button variant="outline" className="mt-2" render={<Link href="/billing" />}>
                {t("backToBilling")}
              </Button>
            </>
          )}
        </CardContent>
      </Card>
    </div>
  )
}

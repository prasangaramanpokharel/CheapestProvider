"use client"

import * as React from "react"
import { useEffect, useRef, useState, useCallback } from "react"
import Link from "next/link"
import { useSearchParams } from "next/navigation"
import { useTranslations } from "next-intl"
import { Card, CardContent } from "@/components/ui/card"
import { Button } from "@/components/ui/button"
import { Badge } from "@/components/ui/badge"
import { Skeleton } from "@/components/ui/skeleton"
import { HugeiconsIcon } from "@hugeicons/react"
import {
  Cancel01Icon,
  Clock01Icon,
  Wallet02Icon,
  RefreshIcon,
  ExternalLinkIcon,
} from "@hugeicons/core-free-icons"
import { AnimatedIllustration } from "@/components/ui/animated-illustration"
import { Confetti } from "@/components/ui/confetti"
import type { Payment } from "@/services/types"
import { getPayment, verifyPayment } from "@/services/payments/payments"
import { invalidate } from "@/services/http"
import { getToken } from "@/services/token"
import { formatMoney } from "@/lib/utils"

type Phase = "loading" | "pending" | "completed" | "failed" | "cancelled" | "expired" | "error"

const POLL_MS = 3000
const MAX_POLLS = 40 // ~2 minutes

export function PaymentReturnPage() {
  const t = useTranslations("paymentReturn")
  const params = useSearchParams()
  // OxaPay / gateway might pass id or order_id
  const id = params.get("id") || params.get("order_id") || ""
  // Khalti redirects back with a pidx; its status settles via server-side lookup.
  const pidx = params.get("pidx") || ""
  const [phase, setPhase] = useState<Phase>("loading")
  const [payment, setPayment] = useState<Payment | null>(null)
  const [checking, setChecking] = useState(false)
  const pollsRef = useRef(0)
  const verifiedRef = useRef(false)
  const timerRef = useRef<ReturnType<typeof setTimeout> | null>(null)

  const token = getToken()

  const checkStatus = useCallback(async (isManual = false) => {
    if (!token || !id) {
      setPhase("error")
      return
    }
    if (isManual) {
      setChecking(true)
      pollsRef.current = 0
    }
    try {
      let p: Payment
      if (pidx && !verifiedRef.current) {
        verifiedRef.current = true
        p = await verifyPayment(token, id).catch(() => getPayment(token, id))
      } else {
        p = await getPayment(token, id)
      }
      setPayment(p)
      if (p.status === "completed") {
        invalidate("wallet")
        invalidate("dashboard")
        invalidate("payments")
        setPhase("completed")
        return
      }
      if (p.status === "failed") {
        setPhase("failed")
        return
      }
      if (p.status === "cancelled") {
        setPhase("cancelled")
        return
      }
      if (p.status === "expired") {
        setPhase("expired")
        return
      }
      setPhase("pending")
      pollsRef.current += 1
      if (pollsRef.current < MAX_POLLS) {
        timerRef.current = setTimeout(() => {
          checkStatus(false)
        }, POLL_MS)
      }
    } catch {
      setPhase("error")
    } finally {
      if (isManual) setChecking(false)
    }
  }, [token, id, pidx])

  useEffect(() => {
    checkStatus(false)
    return () => {
      if (timerRef.current) clearTimeout(timerRef.current)
    }
  }, [checkStatus])

  return (
    <div className="mx-auto flex min-h-[70vh] max-w-lg items-center justify-center p-4">
      <Card className="w-full shadow-sm">
        <CardContent className="flex flex-col items-center gap-4 py-10 px-6 text-center">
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
              <p className="text-sm text-muted-foreground max-w-sm">
                {t("waitingDesc")}
              </p>
              {payment && (
                <div className="flex flex-col items-center gap-1.5 p-3 rounded-lg bg-muted/40 border text-xs w-full max-w-xs my-1">
                  <div className="flex items-center justify-between w-full">
                    <span className="text-muted-foreground">Amount</span>
                    <span className="font-semibold text-sm">{formatMoney(payment.amount, payment.currency)}</span>
                  </div>
                  <div className="flex items-center justify-between w-full">
                    <span className="text-muted-foreground">Credits</span>
                    <span className="font-medium text-emerald-600 dark:text-emerald-400">+{formatMoney(payment.credits_awarded, "USD")}</span>
                  </div>
                  {payment.external_payment_id && (
                    <div className="flex items-center justify-between w-full">
                      <span className="text-muted-foreground">Track ID</span>
                      <span className="font-mono text-[11px] truncate max-w-[140px]">{payment.external_payment_id}</span>
                    </div>
                  )}
                  <div className="flex items-center justify-between w-full pt-1 border-t">
                    <span className="text-muted-foreground">Status</span>
                    <Badge variant="secondary" className="capitalize text-[10px] py-0">{payment.status}</Badge>
                  </div>
                </div>
              )}
              <div className="mt-2 flex flex-wrap items-center justify-center gap-2">
                <Button
                  variant="default"
                  onClick={() => checkStatus(true)}
                  disabled={checking}
                  size="sm"
                >
                  <HugeiconsIcon
                    icon={RefreshIcon}
                    strokeWidth={2}
                    className={`mr-1.5 size-3.5 ${checking ? "animate-spin" : ""}`}
                  />
                  {checking ? "Checking…" : t("checkAgain")}
                </Button>
                {payment?.payment_url && (
                  <Button
                    variant="outline"
                    size="sm"
                    render={<a href={payment.payment_url} target="_blank" rel="noopener noreferrer" />}
                  >
                    {t("openHostedInvoice")}
                    <HugeiconsIcon icon={ExternalLinkIcon} strokeWidth={2} className="ml-1.5 size-3.5" />
                  </Button>
                )}
                <Button variant="ghost" size="sm" render={<Link href="/billing" />}>
                  {t("backToBilling")}
                </Button>
              </div>
            </>
          )}

          {phase === "completed" && (
            <>
              <div className="relative flex justify-center">
                <Confetti />
                <AnimatedIllustration name="success" size="md" motion="pop" />
              </div>
              <h2 className="text-xl font-bold">{t("successTitle")}</h2>
              <p className="text-sm text-muted-foreground max-w-sm">
                {payment
                  ? t("successWithCredits", { credits: payment.credits_awarded })
                  : t("successGeneric")}
              </p>
              <div className="mt-3 flex gap-2">
                <Button render={<Link href="/wallet" />}>
                  <HugeiconsIcon icon={Wallet02Icon} strokeWidth={2} className="mr-2 size-4" />
                  {t("viewWallet")}
                </Button>
                <Button variant="outline" render={<Link href="/billing" />}>{t("billing")}</Button>
              </div>
            </>
          )}

          {(phase === "failed" || phase === "cancelled" || phase === "expired") && (
            <>
              <span className="flex size-16 items-center justify-center rounded-full bg-destructive/10 text-destructive">
                <HugeiconsIcon icon={Cancel01Icon} strokeWidth={2} className="size-8" />
              </span>
              <h2 className="text-xl font-bold">
                {phase === "cancelled"
                  ? t("cancelledTitle")
                  : phase === "expired"
                    ? t("expiredTitle")
                    : t("failedTitle")}
              </h2>
              <p className="text-sm text-muted-foreground max-w-sm">
                {phase === "expired" ? t("expiredDesc") : t("failedDesc")}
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
              <p className="text-sm text-muted-foreground max-w-sm">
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

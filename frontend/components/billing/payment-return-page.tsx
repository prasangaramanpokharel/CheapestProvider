"use client"

import * as React from "react"
import { useEffect, useRef, useState } from "react"
import Link from "next/link"
import { useSearchParams } from "next/navigation"
import { Card, CardContent } from "@/components/ui/card"
import { Button } from "@/components/ui/button"
import { Skeleton } from "@/components/ui/skeleton"
import { HugeiconsIcon } from "@hugeicons/react"
import {
  CheckmarkCircle02Icon,
  Cancel01Icon,
  Clock01Icon,
  Wallet02Icon,
} from "@hugeicons/core-free-icons"
import type { Payment } from "@/services/types"
import { getPayment } from "@/services/payments/payments"
import { invalidate } from "@/services/http"
import { formatUsd } from "@/lib/utils"

type Phase = "loading" | "pending" | "completed" | "failed" | "cancelled" | "error"

const POLL_MS = 3000
const MAX_POLLS = 40 // ~2 minutes

export function PaymentReturnPage() {
  const params = useSearchParams()
  const id = params.get("id") || ""
  const [phase, setPhase] = useState<Phase>("loading")
  const [payment, setPayment] = useState<Payment | null>(null)
  const pollsRef = useRef(0)

  const token =
    typeof window !== "undefined" ? localStorage.getItem("access_token") || "" : ""

  useEffect(() => {
    if (!token || !id) {
      setPhase("error")
      return
    }
    let active = true
    let timer: ReturnType<typeof setTimeout>

    const tick = async () => {
      try {
        const p = await getPayment(token, id)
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
  }, [token, id])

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
              <h2 className="text-xl font-bold">Waiting for confirmation</h2>
              <p className="text-sm text-muted-foreground">
                Your payment is being confirmed on-chain. This page updates automatically —
                you can safely leave and check the Billing page later.
              </p>
              {payment && (
                <p className="font-mono text-sm text-muted-foreground">
                  ${formatUsd(payment.amount)} · {payment.currency}
                </p>
              )}
            </>
          )}

          {phase === "completed" && (
            <>
              <span className="flex size-16 items-center justify-center rounded-full bg-green-500/10 text-green-600">
                <HugeiconsIcon icon={CheckmarkCircle02Icon} strokeWidth={2} className="size-8" />
              </span>
              <h2 className="text-xl font-bold">Payment successful</h2>
              <p className="text-sm text-muted-foreground">
                {payment
                  ? `${payment.credits_awarded} credits have been added to your wallet.`
                  : "Your credits have been added to your wallet."}
              </p>
              <div className="mt-2 flex gap-2">
                <Button render={<Link href="/wallet" />}>
                  <HugeiconsIcon icon={Wallet02Icon} strokeWidth={2} className="mr-2 size-4" />
                  View wallet
                </Button>
                <Button variant="outline" render={<Link href="/billing" />}>Billing</Button>
              </div>
            </>
          )}

          {(phase === "failed" || phase === "cancelled") && (
            <>
              <span className="flex size-16 items-center justify-center rounded-full bg-destructive/10 text-destructive">
                <HugeiconsIcon icon={Cancel01Icon} strokeWidth={2} className="size-8" />
              </span>
              <h2 className="text-xl font-bold">
                Payment {phase === "cancelled" ? "cancelled" : "failed"}
              </h2>
              <p className="text-sm text-muted-foreground">
                No credits were charged. You can try again from the Billing page.
              </p>
              <Button variant="outline" className="mt-2" render={<Link href="/billing" />}>
                Back to Billing
              </Button>
            </>
          )}

          {phase === "error" && (
            <>
              <span className="flex size-16 items-center justify-center rounded-full bg-destructive/10 text-destructive">
                <HugeiconsIcon icon={Cancel01Icon} strokeWidth={2} className="size-8" />
              </span>
              <h2 className="text-xl font-bold">Payment not found</h2>
              <p className="text-sm text-muted-foreground">
                We couldn&apos;t load this payment. Check the Billing page for its status.
              </p>
              <Button variant="outline" className="mt-2" render={<Link href="/billing" />}>
                Back to Billing
              </Button>
            </>
          )}
        </CardContent>
      </Card>
    </div>
  )
}

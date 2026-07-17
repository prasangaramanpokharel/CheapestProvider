"use client"

import * as React from "react"
import { useState } from "react"
import { useTranslations } from "next-intl"
import { useSWRConfig } from "swr"
import {
  Drawer,
  DrawerClose,
  DrawerContent,
  DrawerDescription,
  DrawerHeader,
  DrawerTitle,
  DrawerTrigger,
} from "@/components/ui/drawer"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { HugeiconsIcon } from "@hugeicons/react"
import { GiftIcon, CheckmarkCircle02Icon } from "@hugeicons/core-free-icons"
import { toast } from "sonner"
import { getToken } from "@/services/token"
import { redeemCode, type RedeemResult } from "@/services/redeem/redeem"
import { ApiError } from "@/services/http"

const REFRESH_KEYS = new Set(["plans", "plans:current", "wallet", "wallet:txns", "dashboard", "me"])

export function RedeemDrawer() {
  const t = useTranslations("redeem")
  const tc = useTranslations("common")
  const { mutate } = useSWRConfig()
  const [open, setOpen] = useState(false)
  const [code, setCode] = useState("")
  const [busy, setBusy] = useState(false)
  const [claimed, setClaimed] = useState<RedeemResult | null>(null)

  function reset(next: boolean) {
    setOpen(next)
    if (!next) {
      setCode("")
      setClaimed(null)
    }
  }

  async function handleRedeem() {
    const trimmed = code.trim()
    const token = getToken()
    if (!trimmed || busy || !token) return
    setBusy(true)
    try {
      const res = await redeemCode(token, trimmed)
      setClaimed(res)
      void mutate((key) => Array.isArray(key) && REFRESH_KEYS.has(key[1] as string))
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : t("error"))
    } finally {
      setBusy(false)
    }
  }

  return (
    <Drawer open={open} onOpenChange={reset} showSwipeHandle>
      <DrawerTrigger
        render={
          <Button variant="ghost" size="sm" className="gap-1.5">
            <HugeiconsIcon icon={GiftIcon} strokeWidth={2} className="size-4" />
            {t("redeem")}
          </Button>
        }
      />
      <DrawerContent className="mx-auto w-full max-w-md">
        {claimed ? (
          <div className="flex flex-col items-center gap-3 px-6 py-10 text-center">
            <HugeiconsIcon icon={CheckmarkCircle02Icon} strokeWidth={2} className="size-12 text-green-500" />
            <p className="text-lg font-semibold">{t("successTitle")}</p>
            <div className="text-sm text-muted-foreground">
              {claimed.plan && <p>{t("planActivated", { plan: claimed.plan.name })}</p>}
              {claimed.credited > 0 && <p>{t("credited", { amount: claimed.credited.toFixed(2) })}</p>}
            </div>
            <DrawerClose render={<Button className="mt-2 w-full" />}>{tc("close")}</DrawerClose>
          </div>
        ) : (
          <>
            <DrawerHeader>
              {/* eslint-disable-next-line @next/next/no-img-element */}
              <img src="/images/redeemcode/1.gif" alt="" className="mx-auto size-24 select-none" />
              <DrawerTitle>{t("title")}</DrawerTitle>
              <DrawerDescription>{t("hint")}</DrawerDescription>
            </DrawerHeader>
            <div className="flex flex-col gap-3 px-4 pb-6">
              <Input
                value={code}
                onChange={(e) => setCode(e.target.value.toUpperCase())}
                placeholder="XXXX-XXXX-XXXX-XXXX"
                className="font-mono tracking-widest"
                maxLength={19}
                autoFocus
                onKeyDown={(e) => e.key === "Enter" && handleRedeem()}
              />
              <Button onClick={handleRedeem} disabled={!code.trim() || busy}>
                {busy ? t("redeeming") : t("redeem")}
              </Button>
            </div>
          </>
        )}
      </DrawerContent>
    </Drawer>
  )
}

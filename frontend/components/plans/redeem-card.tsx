"use client"

import { useState } from "react"
import { useTranslations } from "next-intl"
import { Card, CardContent } from "@/components/ui/card"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { toast } from "sonner"
import { redeemCode } from "@/services/redeem/redeem"
import { ApiError } from "@/services/http"

// "Redeem a card" section: enter a redemption code to add credit and/or
// activate a membership plan.
export function RedeemCard({ token, onRedeemed }: { token: string; onRedeemed?: () => void }) {
  const t = useTranslations("redeem")
  const [code, setCode] = useState("")
  const [busy, setBusy] = useState(false)

  async function handleRedeem() {
    const trimmed = code.trim()
    if (!trimmed || busy) return
    setBusy(true)
    try {
      const res = await redeemCode(token, trimmed)
      if (res.plan) {
        toast.success(t("planActivated", { plan: res.plan.name }))
      }
      if (res.credited > 0) {
        toast.success(t("credited", { amount: res.credited.toFixed(2) }))
      }
      setCode("")
      onRedeemed?.()
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : t("error"))
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="space-y-3">
      <h3 className="text-xl font-bold tracking-tight">{t("title")}</h3>
      <Card>
        <CardContent className="space-y-3 pt-6">
          <p className="text-sm text-muted-foreground">{t("hint")}</p>
          <div className="flex gap-2">
            <Input
              value={code}
              onChange={(e) => setCode(e.target.value.toUpperCase())}
              placeholder="XXXX-XXXX-XXXX-XXXX"
              className="font-mono tracking-widest"
              maxLength={19}
              onKeyDown={(e) => e.key === "Enter" && handleRedeem()}
            />
            <Button onClick={handleRedeem} disabled={!code.trim() || busy}>
              {busy ? t("redeeming") : t("redeem")}
            </Button>
          </div>
        </CardContent>
      </Card>
    </div>
  )
}

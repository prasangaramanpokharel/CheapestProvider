"use client"

import { useState } from "react"
import { useTranslations } from "next-intl"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { Badge } from "@/components/ui/badge"
import { RadioGroup, RadioGroupItem } from "@/components/ui/radio-group"
import { Label } from "@/components/ui/label"
import { Skeleton } from "@/components/ui/skeleton"
import { formatMoney } from "@/lib/utils"
import { toast } from "sonner"
import { HugeiconsIcon } from "@hugeicons/react"
import {
  CreditCardIcon,
  ExternalLinkIcon,
} from "@hugeicons/core-free-icons"
import { createPayment, type PaymentMethod } from "@/services/payments/payments"
import { usePayments } from "@/hooks/use-payments"
import { useCreditPackages } from "@/hooks/use-credit-packages"
import { ApiError } from "@/services/http"

const CUSTOM = "__custom__"

export function BillingPage() {
  const t = useTranslations("billing")
  const { payments, isLoading: loading, refresh: refreshPayments } = usePayments()
  const { packages } = useCreditPackages()
  const [selectedPackage, setSelectedPackage] = useState<string | null>(null)
  const [amount, setAmount] = useState("")
  const [method, setMethod] = useState<PaymentMethod>("oxapay")
  const [creating, setCreating] = useState(false)

  const token = typeof window !== "undefined" ? localStorage.getItem("access_token") || "" : ""

  async function handleCreate() {
    const value = parseFloat(amount)
    if (!token || !Number.isFinite(value) || value < 1) return
    setCreating(true)
    try {
      const payment = await createPayment(token, value, method, selectedPackage ?? undefined)
      if (payment.payment_url) {
        toast.success(t("redirectingToast"))
        window.location.href = payment.payment_url
        return
      }
      toast.success(t("paymentCreated"))
      await refreshPayments()
      setAmount("")
      setSelectedPackage(null)
    } catch (err) {
      if (err instanceof ApiError) toast.error(err.message)
    } finally {
      setCreating(false)
    }
  }

  // Order summary math: bonus applies only when an active package is selected.
  const creditAmount = parseFloat(amount) || 0
  const activePackage = packages.find((p) => p.id === selectedPackage) ?? null
  const bonusPercent = activePackage?.bonus_percent ?? 0
  const bonusCredits = creditAmount * (bonusPercent / 100)
  const totalCredits = creditAmount + bonusCredits

  const statusBadge: Record<string, "default" | "secondary" | "outline" | "destructive"> = {
    pending: "secondary",
    completed: "default",
    failed: "destructive",
    cancelled: "outline",
  }

  return (
    <div className="space-y-6">
      <div>
        <h2 className="text-2xl font-bold tracking-tight">{t("title")}</h2>
        <p className="text-sm text-muted-foreground">{t("subtitle")}</p>
      </div>

      <div className="flex flex-col gap-6 lg:flex-row">
        {/* Add Credits (left) */}
        <Card className="flex-1">
          <CardHeader>
            <CardTitle className="text-lg">{t("addCredits")}</CardTitle>
          </CardHeader>
          <CardContent className="space-y-6">
            <div className="space-y-3">
              <label className="text-sm font-medium block">{t("amountUsd")}</label>
              {packages.length > 0 && (
                <p className="text-xs text-muted-foreground">{t("packagesHint")}</p>
              )}
              <div className="grid grid-cols-2 gap-2 sm:grid-cols-3">
                {packages.map((pkg) => {
                  const active = selectedPackage === pkg.id
                  return (
                    <button
                      key={pkg.id}
                      type="button"
                      onClick={() => { setSelectedPackage(pkg.id); setAmount(String(pkg.price)) }}
                      className={`flex flex-col items-start gap-0.5 rounded-md border p-3 text-left transition-colors ${active ? "border-primary bg-primary/5" : "hover:border-primary/50"}`}
                    >
                      <span className="flex w-full items-center justify-between gap-2">
                        <span className="text-sm font-semibold">{formatMoney(pkg.price, "USD")}</span>
                        {pkg.bonus_percent > 0 && (
                          <Badge variant="secondary">{t("bonusBadge", { percent: pkg.bonus_percent })}</Badge>
                        )}
                      </span>
                      <span className="text-xs text-muted-foreground">{pkg.name}</span>
                    </button>
                  )
                })}
                <button
                  type="button"
                  onClick={() => { setSelectedPackage(CUSTOM); setAmount("") }}
                  className={`flex flex-col items-start gap-0.5 rounded-md border p-3 text-left transition-colors ${selectedPackage === CUSTOM ? "border-primary bg-primary/5" : "hover:border-primary/50"}`}
                >
                  <span className="text-sm font-semibold">{t("customAmount")}</span>
                  <span className="text-xs text-muted-foreground">{t("customAmountDesc")}</span>
                </button>
              </div>
              {selectedPackage === CUSTOM && (
                <Input
                  id="amount-input"
                  type="number"
                  min="1"
                  step="1"
                  placeholder={t("customPlaceholder")}
                  value={amount}
                  onChange={(e) => setAmount(e.target.value)}
                  autoFocus
                />
              )}
            </div>

            <div className="space-y-3">
              <label id="pay-with-label" className="text-sm font-medium block">{t("payWith")}</label>
              <RadioGroup
                value={method}
                onValueChange={(v) => setMethod(v as PaymentMethod)}
                aria-labelledby="pay-with-label"
                className="grid-cols-1 gap-2 sm:grid-cols-2"
              >
                <Label
                  htmlFor="method-oxapay"
                  className="flex cursor-pointer items-start gap-3 rounded-md border p-3 has-data-[checked]:border-primary has-data-[checked]:bg-primary/5"
                >
                  <RadioGroupItem value="oxapay" id="method-oxapay" className="mt-0.5" />
                  <span className="grid gap-0.5">
                    <span className="text-sm font-medium">{t("methodOxapay")}</span>
                    <span className="text-xs text-muted-foreground">{t("methodOxapayDesc")}</span>
                  </span>
                </Label>
                <Label
                  htmlFor="method-khalti"
                  className="flex cursor-pointer items-start gap-3 rounded-md border p-3 has-data-[checked]:border-primary has-data-[checked]:bg-primary/5"
                >
                  <RadioGroupItem value="khalti" id="method-khalti" className="mt-0.5" />
                  <span className="grid gap-0.5">
                    <span className="text-sm font-medium">{t("methodKhalti")}</span>
                    <span className="text-xs text-muted-foreground">{t("methodKhaltiDesc")}</span>
                  </span>
                </Label>
              </RadioGroup>
              {method === "khalti" && (
                <p className="text-xs text-muted-foreground">{t("nprNote")}</p>
              )}
            </div>
          </CardContent>
        </Card>

        {/* Order Summary (right) */}
        <Card className="h-fit bg-primary/5 border-primary/20 lg:w-80 lg:shrink-0">
          <CardHeader>
            <CardTitle className="text-lg">{t("orderSummary")}</CardTitle>
          </CardHeader>
          <CardContent className="space-y-4">
            <div className="space-y-2 text-sm">
              <div className="flex items-center justify-between">
                <span className="text-muted-foreground">{t("summaryCreditAmount")}</span>
                <span className="font-medium">{formatMoney(creditAmount, "USD")}</span>
              </div>
              <div className="flex items-center justify-between">
                <span className="text-muted-foreground">{t("summaryBonusCredits")}</span>
                <span className="font-medium">{formatMoney(bonusCredits, "USD")}</span>
              </div>
              <div className="flex items-center justify-between">
                <span className="text-muted-foreground">{t("summaryProcessingFee")}</span>
                <span className="font-medium">{formatMoney(0, "USD")}</span>
              </div>
              <div className="flex items-center justify-between border-t pt-2">
                <span className="font-medium">{t("summaryTotalCredits")}</span>
                <span className="font-semibold">{formatMoney(totalCredits, "USD")}</span>
              </div>
            </div>
            <Button className="w-full" onClick={handleCreate} disabled={creating || creditAmount < 1}>
              {creating ? t("redirecting") : t("payAmount", { amount: formatMoney(creditAmount, "USD") })}
            </Button>
            <p className="text-xs text-muted-foreground">{t("redirectNote")}</p>
          </CardContent>
        </Card>
      </div>

      {/* Invoice history */}
      <Card>
        <CardHeader>
          <CardTitle className="text-lg">{t("invoice")}</CardTitle>
        </CardHeader>
        <CardContent className="p-0">
          {loading ? (
            <div className="space-y-3 p-6">
              {[1, 2].map((i) => <Skeleton key={i} className="h-12 w-full" />)}
            </div>
          ) : payments.length === 0 ? (
            <div className="flex flex-col items-center justify-center py-12 text-center">
              <HugeiconsIcon icon={CreditCardIcon} strokeWidth={1} className="size-12 text-muted-foreground/30 mb-4" />
              <p className="text-lg font-medium text-muted-foreground">{t("noPayments")}</p>
              <p className="text-sm text-muted-foreground/60 mt-1">{t("noPaymentsHint")}</p>
            </div>
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>{t("colAmount")}</TableHead>
                  <TableHead>{t("colCredits")}</TableHead>
                  <TableHead>{t("colStatus")}</TableHead>
                  <TableHead>{t("colDate")}</TableHead>
                  <TableHead className="text-right"></TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {payments.map((p) => (
                  <TableRow key={p.id}>
                    <TableCell className="font-medium">{formatMoney(p.amount, p.currency)}</TableCell>
                    <TableCell>{p.credits_awarded}</TableCell>
                    <TableCell>
                      <Badge variant={statusBadge[p.status] || "outline"} className="capitalize">{p.status}</Badge>
                    </TableCell>
                    <TableCell className="text-sm text-muted-foreground">{new Date(p.created_at).toLocaleDateString()}</TableCell>
                    <TableCell className="text-right">
                      {p.status === "pending" && p.payment_url && (
                        <Button
                          size="sm"
                          variant="outline"
                          render={<a href={p.payment_url} target="_blank" rel="noopener noreferrer" />}
                        >
                          {t("pay")}
                          <HugeiconsIcon icon={ExternalLinkIcon} strokeWidth={2} className="ml-1 size-3" />
                        </Button>
                      )}
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          )}
        </CardContent>
      </Card>
    </div>
  )
}

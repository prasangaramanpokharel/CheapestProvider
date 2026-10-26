"use client"

import { useState } from "react"
import Image from "next/image"
import Link from "next/link"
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
import { EmptyState } from "@/components/ui/empty-state"
import { formatMoney, humanize } from "@/lib/utils"
import { toast } from "sonner"
import { HugeiconsIcon } from "@hugeicons/react"
import {
  ExternalLinkIcon,
  Download01Icon,
  Layers01Icon,
} from "@hugeicons/core-free-icons"
import { createPayment, downloadReceipt, type PaymentMethod } from "@/services/payments/payments"
import { usePayments } from "@/hooks/use-payments"
import { useCreditPackages } from "@/hooks/use-credit-packages"
import { ApiError } from "@/services/http"

const CUSTOM = "__custom__"

export function BillingPage() {
  const t = useTranslations("billing")
  const { payments, isLoading: loading, refresh: refreshPayments } = usePayments()
  const { packages, minTopUp } = useCreditPackages()
  const [selectedPackage, setSelectedPackage] = useState<string | null>(null)
  const [amount, setAmount] = useState("")
  const [method, setMethod] = useState<PaymentMethod>("oxapay")
  const [creating, setCreating] = useState(false)
  const [downloadingId, setDownloadingId] = useState<string | null>(null)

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
      if (err instanceof ApiError) {
        // Map generic server errors to a friendlier message.
        const msg =
          err.code === "internal_error"
            ? "Something went wrong on our end. Please try again in a moment."
            : err.code === "payments_unavailable"
              ? "Payment service is currently unavailable. Please try again later."
              : err.code === "provider_error"
                ? "Could not connect to the payment provider. Please try again."
                : err.message
        toast.error(msg)
      } else {
        toast.error("Network error. Please check your connection and try again.")
      }
    } finally {
      setCreating(false)
    }
  }

  async function handleReceipt(id: string) {
    if (!token) return
    setDownloadingId(id)
    try {
      await downloadReceipt(token, id)
    } catch (err) {
      if (err instanceof ApiError) toast.error(err.message)
      else toast.error("Failed to download receipt. Please try again.")
    } finally {
      setDownloadingId(null)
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
    expired: "destructive",
  }

  return (
    <div className="space-y-6">
      <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h2 className="text-2xl font-bold tracking-tight">{t("title")}</h2>
          <p className="text-sm text-muted-foreground">{t("subtitle")}</p>
        </div>
        <Button variant="outline" size="sm" render={<Link href="/plans" />}>
          <HugeiconsIcon icon={Layers01Icon} strokeWidth={2} className="mr-1.5 size-4" />
          {t("viewPlans")}
        </Button>
      </div>

      <div className="flex flex-col sm:flex-row items-start sm:items-center justify-between gap-4 rounded-lg border border-primary/20 bg-primary/5 p-4">
        <p className="text-sm text-muted-foreground">
          <strong className="text-foreground">Subscription vs Top-ups:</strong> {t("planVsCreditTip")}
        </p>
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
                <div className="space-y-1.5">
                  <Input
                    id="amount-input"
                    type="number"
                    min={minTopUp > 0 ? minTopUp : 1}
                    step="1"
                    placeholder={t("customPlaceholder")}
                    value={amount}
                    onChange={(e) => setAmount(e.target.value)}
                    autoFocus
                  />
                  {minTopUp > 0 ? (
                    <p className="text-xs text-muted-foreground">
                      {t("minTopUpHint", { amount: formatMoney(minTopUp, "USD") })}
                    </p>
                  ) : null}
                </div>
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
                  <Image src="/images/provider/oxapay.jpg" alt="" width={28} height={28} className="size-7 shrink-0 rounded-full object-cover" />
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
                  <Image src="/images/provider/khalti.webp" alt="" width={28} height={28} className="size-7 shrink-0 rounded-full object-cover" />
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
            <EmptyState illustration="billing" title={t("noPayments")} description={t("noPaymentsHint")} className="py-12" />
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>{t("colInvoice")}</TableHead>
                  <TableHead>{t("colStatus")}</TableHead>
                  <TableHead className="text-right">{t("colAmount")}</TableHead>
                  <TableHead className="text-right">{t("colCredits")}</TableHead>
                  <TableHead>{t("colMethod")}</TableHead>
                  <TableHead>{t("colDate")}</TableHead>
                  <TableHead className="text-right">{t("colReceipt")}</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {payments.map((p) => (
                  <TableRow key={p.id}>
                    <TableCell className="font-mono text-xs text-muted-foreground whitespace-nowrap">
                      {p.external_payment_id || p.id.slice(0, 8)}
                    </TableCell>
                    <TableCell>
                      <Badge variant={statusBadge[p.status] || "outline"} className="capitalize">{p.status}</Badge>
                    </TableCell>
                    <TableCell className="text-right font-medium whitespace-nowrap">
                      {formatMoney(p.amount, p.currency)}
                    </TableCell>
                    <TableCell className="text-right whitespace-nowrap text-emerald-600 dark:text-emerald-400 font-medium">
                      +{formatMoney(p.credits_awarded, "USD")}
                    </TableCell>
                    <TableCell className="whitespace-nowrap">{humanize(p.provider)}</TableCell>
                    <TableCell className="whitespace-nowrap">
                      <span className="block text-sm">{new Date(p.created_at).toLocaleDateString()}</span>
                      <span className="block text-xs text-muted-foreground">
                        {new Date(p.paid_at ?? p.created_at).toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" })}
                      </span>
                    </TableCell>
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
                      {p.status === "completed" && (
                        <Button
                          size="icon"
                          variant="outline"
                          onClick={() => handleReceipt(p.id)}
                          disabled={downloadingId === p.id}
                          aria-label={t("receipt")}
                          title={t("receipt")}
                        >
                          <HugeiconsIcon icon={Download01Icon} strokeWidth={2} className="size-4" />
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

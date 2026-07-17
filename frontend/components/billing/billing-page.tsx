"use client"

import * as React from "react"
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
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog"
import { Badge } from "@/components/ui/badge"
import { RadioGroup, RadioGroupItem } from "@/components/ui/radio-group"
import { Label } from "@/components/ui/label"
import { Skeleton } from "@/components/ui/skeleton"
import { formatMoney } from "@/lib/utils"
import { toast } from "sonner"
import { HugeiconsIcon } from "@hugeicons/react"
import {
  CreditCardIcon,
  Add01Icon,
  ExternalLinkIcon,
} from "@hugeicons/core-free-icons"
import type { Payment } from "@/services/types"
import type { CreditPackage } from "@/services/types"
import { createPayment, listPayments, type PaymentMethod } from "@/services/payments/payments"
import { listCreditPackages } from "@/services/credit-packages/credit-packages"
import { ApiError } from "@/services/http"

export function BillingPage() {
  const t = useTranslations("billing")
  const tc = useTranslations("common")
  const [payments, setPayments] = useState<Payment[]>([])
  const [packages, setPackages] = useState<CreditPackage[]>([])
  const [selectedPackage, setSelectedPackage] = useState<string | null>(null)
  const [loading, setLoading] = useState(true)
  const [amount, setAmount] = useState("")
  const [method, setMethod] = useState<PaymentMethod>("oxapay")
  const [creating, setCreating] = useState(false)
  const [open, setOpen] = useState(false)
  const [paymentUrl, setPaymentUrl] = useState("")

  const token = React.useMemo(
    () =>
      typeof window !== "undefined"
        ? localStorage.getItem("access_token") || ""
        : "",
    []
  )

  React.useEffect(() => {
    if (!token) { setLoading(false); return }
    listPayments(token)
      .then((res) => setPayments(res.data))
      .catch(() => {})
      .finally(() => setLoading(false))
    listCreditPackages(token)
      .then((res) => setPackages(res.data))
      .catch(() => {})
  }, [token])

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
      setPaymentUrl("")
      toast.success(t("paymentCreated"))
      const res = await listPayments(token)
      setPayments(res.data)
      setOpen(false)
      setAmount("")
      setSelectedPackage(null)
    } catch (err) {
      if (err instanceof ApiError) toast.error(err.message)
    } finally {
      setCreating(false)
    }
  }

  const presets = [5, 10, 25, 50, 100]

  const statusBadge: Record<string, "default" | "secondary" | "outline" | "destructive"> = {
    pending: "secondary",
    completed: "default",
    failed: "destructive",
    cancelled: "outline",
  }

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h2 className="text-2xl font-bold tracking-tight">{t("title")}</h2>
          <p className="text-sm text-muted-foreground">{t("subtitle")}</p>
        </div>
        <Dialog open={open} onOpenChange={setOpen}>
          <DialogTrigger render={<Button />}>
            <HugeiconsIcon icon={Add01Icon} strokeWidth={2} className="mr-2 size-4" />
            {t("buyCredits")}
          </DialogTrigger>
          <DialogContent>
            <DialogHeader>
              <DialogTitle>{t("buyCredits")}</DialogTitle>
              <DialogDescription>{t("buyCreditsDesc")}</DialogDescription>
            </DialogHeader>
            <div className="py-4 space-y-3">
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
              <label htmlFor="amount-input" className="text-sm font-medium block">{t("amountUsd")}</label>
              {packages.length > 0 && (
                <div className="space-y-2">
                  <p className="text-xs text-muted-foreground">{t("packagesHint")}</p>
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
                          <span className="text-sm font-semibold">{formatMoney(pkg.price, "USD")}</span>
                          <span className="text-xs text-muted-foreground">{pkg.name}</span>
                          {pkg.bonus_percent > 0 && (
                            <Badge variant="secondary" className="mt-1">{t("bonusBadge", { percent: pkg.bonus_percent })}</Badge>
                          )}
                        </button>
                      )
                    })}
                  </div>
                </div>
              )}
              <div className="flex flex-wrap gap-2">
                {presets.map((v) => (
                  <Button
                    key={v}
                    type="button"
                    size="sm"
                    variant={!selectedPackage && amount === String(v) ? "default" : "outline"}
                    onClick={() => { setSelectedPackage(null); setAmount(String(v)) }}
                  >
                    ${v}
                  </Button>
                ))}
              </div>
              <Input
                id="amount-input"
                type="number"
                min="1"
                step="1"
                placeholder="10"
                value={amount}
                onChange={(e) => { setSelectedPackage(null); setAmount(e.target.value) }}
              />
              <p className="text-xs text-muted-foreground">
                {t("redirectNote")}
              </p>
              {method === "khalti" && (
                <p className="text-xs text-muted-foreground">{t("nprNote")}</p>
              )}
              {paymentUrl && (
                <div className="mt-2 p-3 bg-muted rounded-md">
                  <p className="text-sm font-medium mb-2">{t("payViaOxapay")}</p>
                  <a href={paymentUrl} target="_blank" rel="noopener noreferrer" className="text-sm text-primary underline inline-flex items-center gap-1">
                    {t("openPaymentPage")} <HugeiconsIcon icon={ExternalLinkIcon} strokeWidth={2} className="size-3" />
                  </a>
                </div>
              )}
            </div>
            <DialogFooter>
              <Button variant="outline" onClick={() => { setOpen(false); setPaymentUrl(""); setSelectedPackage(null) }}>{tc("cancel")}</Button>
              <Button onClick={handleCreate} disabled={creating || !amount}>
                {creating ? t("redirecting") : t("continueToPayment")}
              </Button>
            </DialogFooter>
          </DialogContent>
        </Dialog>
      </div>

      <Card>
        <CardHeader>
          <CardTitle className="text-lg">{t("paymentHistory")}</CardTitle>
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

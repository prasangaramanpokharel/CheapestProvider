"use client"

import * as React from "react"
import { useState } from "react"
import { useTranslations } from "next-intl"
import useSWR from "swr"
import { authKey } from "@/hooks/swr-keys"
import { useAdminRedeemCodes } from "@/hooks/use-redeem-codes"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { TablePagination } from "@/components/admin/table-pagination"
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
} from "@/components/ui/dialog"
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
  AlertDialogTrigger,
} from "@/components/ui/alert-dialog"
import { Badge } from "@/components/ui/badge"
import { Skeleton } from "@/components/ui/skeleton"
import { formatMoney } from "@/lib/utils"
import { toast } from "sonner"
import { getToken } from "@/services/token"
import { listPlans } from "@/services/plans/plans"
import {
  adminGenerateRedeemCodes,
  adminSetRedeemCodeStatus,
  adminDeleteRedeemCode,
  type RedeemCode,
} from "@/services/redeem/redeem"
import { ApiError } from "@/services/http"

const statusVariant: Record<RedeemCode["status"], "default" | "secondary" | "outline" | "destructive"> = {
  active: "default",
  claimed: "secondary",
  expired: "outline",
  disabled: "destructive",
}

export function AdminRedeemCodesPage() {
  const t = useTranslations("adminRedeemCodes")
  const tc = useTranslations("common")
  const [statusFilter, setStatusFilter] = useState("")
  const [offset, setOffset] = useState(0)
  const PAGE_SIZE = 50
  const { codes, total, isLoading: loading, refresh } = useAdminRedeemCodes(
    statusFilter || undefined, offset, PAGE_SIZE,
  )
  const [open, setOpen] = useState(false)
  const [saving, setSaving] = useState(false)
  const [credit, setCredit] = useState(5)
  const [planId, setPlanId] = useState("")
  const [count, setCount] = useState(1)
  const [expiresAt, setExpiresAt] = useState("")

  const token = React.useMemo(() => getToken() || "", [])
  const { data: plansRes } = useSWR(
    authKey(token || null, "plans"),
    () => listPlans(token),
  )
  const plans = (plansRes?.data ?? []).filter((p) => p.status === "active")

  async function handleGenerate() {
    if (!token || (credit <= 0 && !planId)) return
    setSaving(true)
    try {
      const res = await adminGenerateRedeemCodes(token, {
        credit,
        plan_id: planId || undefined,
        expires_at: expiresAt ? new Date(expiresAt).toISOString() : undefined,
        count,
      })
      toast.success(t("generated", { count: res.data.length }))
      setOpen(false)
      await refresh()
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : t("generateError"))
    } finally {
      setSaving(false)
    }
  }

  async function handleToggle(c: RedeemCode) {
    try {
      await adminSetRedeemCodeStatus(token, c.id, c.status === "disabled" ? "active" : "disabled")
      await refresh()
    } catch (err) {
      if (err instanceof ApiError) toast.error(err.message)
    }
  }

  async function handleDelete(c: RedeemCode) {
    try {
      await adminDeleteRedeemCode(token, c.id)
      toast.success(t("deleted"))
      await refresh()
    } catch (err) {
      if (err instanceof ApiError) toast.error(err.message)
    }
  }

  function copyCode(code: string) {
    void navigator.clipboard.writeText(code)
    toast.success(t("copied"))
  }

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h2 className="text-2xl font-bold tracking-tight">{t("title")}</h2>
          <p className="text-sm text-muted-foreground">{t("subtitle")}</p>
        </div>
        <Button onClick={() => setOpen(true)}>{t("generate")}</Button>
      </div>

      <Card>
        <CardHeader className="flex flex-row items-center justify-between">
          <CardTitle className="text-lg">{t("codes")}</CardTitle>
          <select
            className="flex h-9 rounded-md border border-input bg-transparent px-3 py-1 text-sm shadow-sm"
            value={statusFilter}
            onChange={(e) => setStatusFilter(e.target.value)}
          >
            <option value="">{t("allStatuses")}</option>
            <option value="active">{t("statusActive")}</option>
            <option value="claimed">{t("statusClaimed")}</option>
            <option value="disabled">{t("statusDisabled")}</option>
          </select>
        </CardHeader>
        <CardContent className="p-0">
          {loading ? (
            <div className="space-y-3 p-6">
              {[1, 2, 3].map((i) => <Skeleton key={i} className="h-12 w-full" />)}
            </div>
          ) : codes.length === 0 ? (
            <div className="flex flex-col items-center justify-center py-12 text-center">
              <p className="text-lg font-medium text-muted-foreground">{t("noCodes")}</p>
              <p className="text-sm text-muted-foreground/60 mt-1">{t("noCodesHint")}</p>
            </div>
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>{t("colCode")}</TableHead>
                  <TableHead>{t("colCredit")}</TableHead>
                  <TableHead>{t("colPlan")}</TableHead>
                  <TableHead>{t("colStatus")}</TableHead>
                  <TableHead>{t("colClaimedBy")}</TableHead>
                  <TableHead className="text-right">{tc("actions")}</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {codes.map((c) => (
                  <TableRow key={c.id}>
                    <TableCell>
                      <button
                        type="button"
                        className="font-mono text-xs hover:underline"
                        onClick={() => copyCode(c.code)}
                        title={t("copyHint")}
                      >
                        {c.code}
                      </button>
                    </TableCell>
                    <TableCell>{c.credit > 0 ? formatMoney(c.credit, "USD") : "—"}</TableCell>
                    <TableCell>{c.plan_name ?? "—"}</TableCell>
                    <TableCell>
                      <Badge variant={statusVariant[c.status]} className="capitalize">{c.status}</Badge>
                    </TableCell>
                    <TableCell className="text-xs text-muted-foreground">{c.claimed_by ?? "—"}</TableCell>
                    <TableCell className="text-right space-x-2">
                      {c.status !== "claimed" && (
                        <>
                          <Button size="sm" variant="outline" onClick={() => handleToggle(c)}>
                            {c.status === "disabled" ? t("enable") : t("disable")}
                          </Button>
                          <AlertDialog>
                            <AlertDialogTrigger render={<Button size="sm" variant="destructive" />}>
                              {tc("delete")}
                            </AlertDialogTrigger>
                            <AlertDialogContent>
                              <AlertDialogHeader>
                                <AlertDialogTitle>{tc("delete")}</AlertDialogTitle>
                                <AlertDialogDescription>{t("confirmDelete", { code: c.code })}</AlertDialogDescription>
                              </AlertDialogHeader>
                              <AlertDialogFooter>
                                <AlertDialogCancel>{tc("cancel")}</AlertDialogCancel>
                                <AlertDialogAction variant="destructive" onClick={() => handleDelete(c)}>
                                  {tc("delete")}
                                </AlertDialogAction>
                              </AlertDialogFooter>
                            </AlertDialogContent>
                          </AlertDialog>
                        </>
                      )}
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          )}
        </CardContent>
      </Card>

      <Dialog open={open} onOpenChange={setOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>{t("generate")}</DialogTitle>
            <DialogDescription>{t("formDesc")}</DialogDescription>
          </DialogHeader>
          <div className="py-4 space-y-4">
            <div className="grid grid-cols-2 gap-3">
              <div className="space-y-2">
                <label htmlFor="rc-credit" className="text-sm font-medium block">{t("creditLabel")}</label>
                <Input
                  id="rc-credit"
                  type="number"
                  min="0"
                  step="0.01"
                  value={credit || ""}
                  onChange={(e) => setCredit(parseFloat(e.target.value) || 0)}
                />
              </div>
              <div className="space-y-2">
                <label htmlFor="rc-count" className="text-sm font-medium block">{t("countLabel")}</label>
                <Input
                  id="rc-count"
                  type="number"
                  min="1"
                  max="100"
                  step="1"
                  value={count}
                  onChange={(e) => setCount(Math.min(100, Math.max(1, parseInt(e.target.value) || 1)))}
                />
              </div>
            </div>
            <div className="space-y-2">
              <label htmlFor="rc-plan" className="text-sm font-medium block">{t("planLabel")}</label>
              <select
                id="rc-plan"
                className="flex h-9 w-full rounded-md border border-input bg-transparent px-3 py-1 text-sm shadow-sm"
                value={planId}
                onChange={(e) => setPlanId(e.target.value)}
              >
                <option value="">{t("noPlan")}</option>
                {plans.map((p) => (
                  <option key={p.id} value={p.id}>
                    {p.name} · {formatMoney(p.price, "USD")} / {p.duration_days}d
                  </option>
                ))}
              </select>
              <p className="text-xs text-muted-foreground">{t("planHint")}</p>
            </div>
            <div className="space-y-2">
              <label htmlFor="rc-expires" className="text-sm font-medium block">{t("expiresLabel")}</label>
              <Input
                id="rc-expires"
                type="date"
                value={expiresAt}
                onChange={(e) => setExpiresAt(e.target.value)}
              />
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setOpen(false)}>{tc("cancel")}</Button>
            <Button onClick={handleGenerate} disabled={saving || (credit <= 0 && !planId)}>
              {saving ? t("generating") : t("generate")}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      <TablePagination
        offset={offset}
        pageSize={PAGE_SIZE}
        total={total}
        onOffsetChange={setOffset}
      />
    </div>
  )
}

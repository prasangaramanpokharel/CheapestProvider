"use client"

import * as React from "react"
import { useState } from "react"
import { useTranslations } from "next-intl"
import { useAdminCreditPackages } from "@/hooks/use-credit-packages"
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
import type { CreditPackage } from "@/services/types"
import {
  createCreditPackage,
  updateCreditPackage,
  deleteCreditPackage,
  type CreditPackageInput,
} from "@/services/credit-packages/credit-packages"
import { ApiError } from "@/services/http"

const emptyForm: CreditPackageInput = {
  name: "",
  price: 0,
  bonus_percent: 0,
  sort_order: 0,
  status: "active",
}

export function AdminCreditPackagesPage() {
  const t = useTranslations("adminCreditPackages")
  const tc = useTranslations("common")
  const { packages, isLoading: loading, refresh } = useAdminCreditPackages()
  const [open, setOpen] = useState(false)
  const [saving, setSaving] = useState(false)
  const [editing, setEditing] = useState<CreditPackage | null>(null)
  const [form, setForm] = useState<CreditPackageInput>(emptyForm)

  const token = React.useMemo(() => getToken() || "", [])

  function openCreate() {
    setEditing(null)
    setForm(emptyForm)
    setOpen(true)
  }

  function openEdit(p: CreditPackage) {
    setEditing(p)
    setForm({
      name: p.name,
      price: p.price,
      bonus_percent: p.bonus_percent,
      sort_order: p.sort_order,
      status: p.status,
    })
    setOpen(true)
  }

  async function handleSave() {
    if (!token || !form.name || form.price <= 0) return
    setSaving(true)
    try {
      if (editing) {
        await updateCreditPackage(token, editing.id, form)
      } else {
        await createCreditPackage(token, form)
      }
      toast.success(t("saved"))
      setOpen(false)
      await refresh()
    } catch (err) {
      if (err instanceof ApiError) toast.error(err.message)
    } finally {
      setSaving(false)
    }
  }

  async function handleDelete(p: CreditPackage) {
    if (!token) return
    try {
      await deleteCreditPackage(token, p.id)
      toast.success(t("deleted"))
      await refresh()
    } catch (err) {
      if (err instanceof ApiError) toast.error(err.message)
    }
  }

  // Credits a buyer receives for this package (before the platform rate).
  function creditsFor(p: CreditPackage) {
    return p.price * (1 + p.bonus_percent / 100)
  }

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h2 className="text-2xl font-bold tracking-tight">{t("title")}</h2>
          <p className="text-sm text-muted-foreground">{t("subtitle")}</p>
        </div>
        <Button onClick={openCreate}>{t("addPackage")}</Button>
      </div>

      <Card>
        <CardHeader>
          <CardTitle className="text-lg">{t("packages")}</CardTitle>
        </CardHeader>
        <CardContent className="p-0">
          {loading ? (
            <div className="space-y-3 p-6">
              {[1, 2, 3].map((i) => <Skeleton key={i} className="h-12 w-full" />)}
            </div>
          ) : packages.length === 0 ? (
            <div className="flex flex-col items-center justify-center py-12 text-center">
              <p className="text-lg font-medium text-muted-foreground">{t("noPackages")}</p>
              <p className="text-sm text-muted-foreground/60 mt-1">{t("noPackagesHint")}</p>
            </div>
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>{t("colName")}</TableHead>
                  <TableHead>{t("colPrice")}</TableHead>
                  <TableHead>{t("colBonus")}</TableHead>
                  <TableHead>{t("colCredits")}</TableHead>
                  <TableHead>{t("colStatus")}</TableHead>
                  <TableHead className="text-right">{tc("actions")}</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {packages.map((p) => (
                  <TableRow key={p.id}>
                    <TableCell className="font-medium">{p.name}</TableCell>
                    <TableCell>{formatMoney(p.price, "USD")}</TableCell>
                    <TableCell>{p.bonus_percent > 0 ? `+${p.bonus_percent}%` : "—"}</TableCell>
                    <TableCell>{creditsFor(p).toLocaleString()}</TableCell>
                    <TableCell>
                      <Badge variant={p.status === "active" ? "default" : "outline"} className="capitalize">
                        {p.status}
                      </Badge>
                    </TableCell>
                    <TableCell className="text-right space-x-2">
                      <Button size="sm" variant="outline" onClick={() => openEdit(p)}>{tc("edit")}</Button>
                      <AlertDialog>
                        <AlertDialogTrigger render={<Button size="sm" variant="destructive" />}>
                          {tc("delete")}
                        </AlertDialogTrigger>
                        <AlertDialogContent>
                          <AlertDialogHeader>
                            <AlertDialogTitle>{tc("delete")}</AlertDialogTitle>
                            <AlertDialogDescription>{t("confirmDelete", { name: p.name })}</AlertDialogDescription>
                          </AlertDialogHeader>
                          <AlertDialogFooter>
                            <AlertDialogCancel>{tc("cancel")}</AlertDialogCancel>
                            <AlertDialogAction variant="destructive" onClick={() => handleDelete(p)}>
                              {tc("delete")}
                            </AlertDialogAction>
                          </AlertDialogFooter>
                        </AlertDialogContent>
                      </AlertDialog>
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
            <DialogTitle>{editing ? t("editPackage") : t("addPackage")}</DialogTitle>
            <DialogDescription>{t("formDesc")}</DialogDescription>
          </DialogHeader>
          <div className="py-4 space-y-4">
            <div className="space-y-2">
              <label htmlFor="pkg-name" className="text-sm font-medium block">{t("colName")}</label>
              <Input
                id="pkg-name"
                value={form.name}
                onChange={(e) => setForm({ ...form, name: e.target.value })}
                placeholder={t("namePlaceholder")}
              />
            </div>
            <div className="grid grid-cols-2 gap-3">
              <div className="space-y-2">
                <label htmlFor="pkg-price" className="text-sm font-medium block">{t("priceLabel")}</label>
                <Input
                  id="pkg-price"
                  type="number"
                  min="0.01"
                  step="0.01"
                  value={form.price || ""}
                  onChange={(e) => setForm({ ...form, price: parseFloat(e.target.value) || 0 })}
                />
              </div>
              <div className="space-y-2">
                <label htmlFor="pkg-bonus" className="text-sm font-medium block">{t("bonusLabel")}</label>
                <Input
                  id="pkg-bonus"
                  type="number"
                  min="0"
                  step="1"
                  value={form.bonus_percent || ""}
                  onChange={(e) => setForm({ ...form, bonus_percent: parseFloat(e.target.value) || 0 })}
                />
              </div>
            </div>
            <p className="text-xs text-muted-foreground">
              {t("creditsPreview", { credits: (form.price * (1 + form.bonus_percent / 100)).toLocaleString() })}
            </p>
            <div className="grid grid-cols-2 gap-3">
              <div className="space-y-2">
                <label htmlFor="pkg-sort" className="text-sm font-medium block">{t("sortLabel")}</label>
                <Input
                  id="pkg-sort"
                  type="number"
                  step="1"
                  value={form.sort_order ?? 0}
                  onChange={(e) => setForm({ ...form, sort_order: parseInt(e.target.value) || 0 })}
                />
              </div>
              <div className="space-y-2">
                <label htmlFor="pkg-status" className="text-sm font-medium block">{t("colStatus")}</label>
                <select
                  id="pkg-status"
                  className="flex h-9 w-full rounded-md border border-input bg-transparent px-3 py-1 text-sm shadow-sm"
                  value={form.status}
                  onChange={(e) => setForm({ ...form, status: e.target.value })}
                >
                  <option value="active">{t("statusActive")}</option>
                  <option value="inactive">{t("statusInactive")}</option>
                </select>
              </div>
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setOpen(false)}>{tc("cancel")}</Button>
            <Button onClick={handleSave} disabled={saving || !form.name || form.price <= 0}>
              {saving ? tc("saving") : tc("save")}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  )
}

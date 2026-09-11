"use client"

import * as React from "react"
import { useState } from "react"
import useSWR from "swr"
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
import { Checkbox } from "@/components/ui/checkbox"
import { Skeleton } from "@/components/ui/skeleton"
import { formatMoney } from "@/lib/utils"
import { toast } from "sonner"
import { getToken } from "@/services/token"
import { authKey } from "@/hooks/swr-keys"
import type { Plan } from "@/services/types"
import { adminListPlans, createPlan, updatePlan, deletePlan, getPlanModels, setPlanModels, type PlanInput } from "@/services/admin/plans"
import { listModels } from "@/services/admin/catalog"
import { ApiError } from "@/services/http"

type AdminModel = { id: string; provider_slug: string; slug: string; display_name: string; enabled: boolean; provider_enabled: boolean }

const emptyForm: PlanInput = {
  name: "",
  price: 0,
  duration_days: 30,
  description: "",
  limit_5h_usd: 0,
  limit_7d_usd: 0,
  bonus_percent: 0,
  status: "active",
}

export function AdminPlansPage() {
  const token = getToken()
  const { data: res, isLoading: loading, mutate } = useSWR(
    authKey(token, "admin:plans"),
    () => adminListPlans(token!),
    { dedupingInterval: 10_000 },
  )
  const plans = res?.data ?? []

  const [open, setOpen] = useState(false)
  const [saving, setSaving] = useState(false)
  const [editing, setEditing] = useState<Plan | null>(null)
  const [form, setForm] = useState<PlanInput>(emptyForm)

  const [modelsPlan, setModelsPlan] = useState<Plan | null>(null)
  const [selected, setSelected] = useState<Set<string>>(new Set())
  const [savingModels, setSavingModels] = useState(false)
  const { data: modelRes } = useSWR(
    modelsPlan ? authKey(token, "admin:models:all") : null,
    () => listModels(token!, 500, 0),
    { dedupingInterval: 60_000, revalidateOnFocus: false },
  )
  const models = ((modelRes?.data ?? []) as AdminModel[]).filter(m => m.enabled && m.provider_enabled)
  const byProvider = models.reduce<Record<string, AdminModel[]>>((acc, m) => {
    (acc[m.provider_slug] ??= []).push(m)
    return acc
  }, {})

  function openCreate() {
    setEditing(null)
    setForm(emptyForm)
    setOpen(true)
  }

  function openEdit(p: Plan) {
    setEditing(p)
    setForm({
      name: p.name,
      price: p.price,
      duration_days: p.duration_days,
      description: p.description ?? "",
      limit_5h_usd: p.limit_5h_usd,
      limit_7d_usd: p.limit_7d_usd,
      bonus_percent: p.bonus_percent,
      status: p.status,
    })
    setOpen(true)
  }

  async function handleSave() {
    if (!token || !form.name) return
    setSaving(true)
    try {
      if (editing) {
        await updatePlan(token, editing.id, form)
      } else {
        await createPlan(token, form)
      }
      toast.success("Plan saved")
      setOpen(false)
      await mutate()
    } catch (err) {
      if (err instanceof ApiError) toast.error(err.message)
    } finally {
      setSaving(false)
    }
  }

  async function handleDelete(p: Plan) {
    if (!token) return
    try {
      await deletePlan(token, p.id)
      toast.success("Plan deleted")
      await mutate()
    } catch (err) {
      if (err instanceof ApiError) toast.error(err.message)
    }
  }

  async function openModels(p: Plan) {
    if (!token) return
    setModelsPlan(p)
    setSelected(new Set())
    try {
      const ids = await getPlanModels(token, p.id)
      setSelected(new Set(ids))
    } catch (err) {
      if (err instanceof ApiError) toast.error(err.message)
    }
  }

  function toggleModel(id: string, on: boolean) {
    setSelected((prev) => {
      const next = new Set(prev)
      if (on) next.add(id)
      else next.delete(id)
      return next
    })
  }

  function toggleProvider(list: AdminModel[], on: boolean) {
    setSelected((prev) => {
      const next = new Set(prev)
      for (const m of list) {
        if (on) next.add(m.id)
        else next.delete(m.id)
      }
      return next
    })
  }

  async function handleSaveModels() {
    if (!token || !modelsPlan) return
    setSavingModels(true)
    try {
      await setPlanModels(token, modelsPlan.id, [...selected])
      toast.success("Plan models saved")
      setModelsPlan(null)
    } catch (err) {
      if (err instanceof ApiError) toast.error(err.message)
    } finally {
      setSavingModels(false)
    }
  }

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h2 className="text-2xl font-bold tracking-tight">Plans</h2>
          <p className="text-sm text-muted-foreground">Subscription plans and their pricing</p>
        </div>
        <Button onClick={openCreate}>Add plan</Button>
      </div>

      <Card>
        <CardHeader>
          <CardTitle className="text-lg">All plans</CardTitle>
        </CardHeader>
        <CardContent className="p-0">
          {loading ? (
            <div className="space-y-3 p-6">
              {[1, 2, 3].map((i) => <Skeleton key={i} className="h-12 w-full" />)}
            </div>
          ) : plans.length === 0 ? (
            <div className="flex flex-col items-center justify-center py-12 text-center">
              <p className="text-lg font-medium text-muted-foreground">No plans yet</p>
              <p className="text-sm text-muted-foreground/60 mt-1">Create a plan to offer subscriptions.</p>
            </div>
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Name</TableHead>
                  <TableHead>Price</TableHead>
                  <TableHead>Duration</TableHead>
                  <TableHead>Bonus</TableHead>
                  <TableHead>Status</TableHead>
                  <TableHead className="text-right">Actions</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {plans.map((p) => (
                  <TableRow key={p.id}>
                    <TableCell className="font-medium capitalize">{p.name}</TableCell>
                    <TableCell>{formatMoney(p.price, "USD")}</TableCell>
                    <TableCell>{p.duration_days} days</TableCell>
                    <TableCell>{p.bonus_percent > 0 ? `+${p.bonus_percent}%` : "—"}</TableCell>
                    <TableCell>
                      <Badge variant={p.status === "active" ? "default" : "outline"} className="capitalize">
                        {p.status}
                      </Badge>
                    </TableCell>
                    <TableCell className="text-right space-x-2">
                      <Button size="sm" variant="outline" onClick={() => openModels(p)}>Models</Button>
                      <Button size="sm" variant="outline" onClick={() => openEdit(p)}>Edit</Button>
                      <AlertDialog>
                        <AlertDialogTrigger render={<Button size="sm" variant="destructive" />}>
                          Delete
                        </AlertDialogTrigger>
                        <AlertDialogContent>
                          <AlertDialogHeader>
                            <AlertDialogTitle>Delete plan</AlertDialogTitle>
                            <AlertDialogDescription>
                              Delete the &quot;{p.name}&quot; plan? This cannot be undone and fails if users are enrolled.
                            </AlertDialogDescription>
                          </AlertDialogHeader>
                          <AlertDialogFooter>
                            <AlertDialogCancel>Cancel</AlertDialogCancel>
                            <AlertDialogAction variant="destructive" onClick={() => handleDelete(p)}>
                              Delete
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
            <DialogTitle>{editing ? "Edit plan" : "Add plan"}</DialogTitle>
            <DialogDescription>Configure the plan name, price and access window.</DialogDescription>
          </DialogHeader>
          <div className="py-4 space-y-4">
            <div className="space-y-2">
              <label htmlFor="plan-name" className="text-sm font-medium block">Name</label>
              <Input
                id="plan-name"
                value={form.name}
                onChange={(e) => setForm({ ...form, name: e.target.value })}
                placeholder="pro"
              />
            </div>
            <div className="grid grid-cols-2 gap-3">
              <div className="space-y-2">
                <label htmlFor="plan-price" className="text-sm font-medium block">Price (USD)</label>
                <Input
                  id="plan-price"
                  type="number"
                  min="0"
                  step="0.01"
                  value={form.price || ""}
                  onChange={(e) => setForm({ ...form, price: parseFloat(e.target.value) || 0 })}
                />
              </div>
              <div className="space-y-2">
                <label htmlFor="plan-duration" className="text-sm font-medium block">Duration (days)</label>
                <Input
                  id="plan-duration"
                  type="number"
                  min="1"
                  step="1"
                  value={form.duration_days || ""}
                  onChange={(e) => setForm({ ...form, duration_days: parseInt(e.target.value) || 0 })}
                />
              </div>
            </div>
            <div className="space-y-2">
              <label htmlFor="plan-bonus" className="text-sm font-medium block">Bonus credit (%)</label>
              <Input
                id="plan-bonus"
                type="number"
                min="0"
                step="1"
                value={form.bonus_percent || ""}
                onChange={(e) => setForm({ ...form, bonus_percent: parseFloat(e.target.value) || 0 })}
                placeholder="0"
              />
              <p className="text-xs text-muted-foreground">
                On purchase the buyer receives {formatMoney(form.price * (1 + form.bonus_percent / 100), "USD")} in wallet credit.
              </p>
            </div>
            <div className="space-y-2">
              <label htmlFor="plan-desc" className="text-sm font-medium block">Description</label>
              <Input
                id="plan-desc"
                value={form.description ?? ""}
                onChange={(e) => setForm({ ...form, description: e.target.value })}
                placeholder="Optional"
              />
            </div>
            <div className="space-y-2">
              <label htmlFor="plan-status" className="text-sm font-medium block">Status</label>
              <select
                id="plan-status"
                className="flex h-9 w-full rounded-md border border-input bg-transparent px-3 py-1 text-sm shadow-sm"
                value={form.status}
                onChange={(e) => setForm({ ...form, status: e.target.value })}
              >
                <option value="active">Active</option>
                <option value="inactive">Inactive</option>
              </select>
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setOpen(false)}>Cancel</Button>
            <Button onClick={handleSave} disabled={saving || !form.name}>
              {saving ? "Saving…" : "Save"}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      <Dialog open={!!modelsPlan} onOpenChange={(o) => { if (!o) setModelsPlan(null) }}>
        <DialogContent className="max-h-[85vh] overflow-hidden flex flex-col">
          <DialogHeader>
            <DialogTitle className="capitalize">{modelsPlan?.name} models</DialogTitle>
            <DialogDescription>
              Pick the models this plan may use. None selected = all models allowed.
            </DialogDescription>
          </DialogHeader>
          <div className="flex-1 overflow-y-auto space-y-4 py-2">
            {Object.entries(byProvider).map(([slug, list]) => {
              const all = list.every((m) => selected.has(m.id))
              return (
                <div key={slug} className="space-y-2">
                  <label className="flex items-center gap-2 cursor-pointer">
                    <Checkbox checked={all} onCheckedChange={(v) => toggleProvider(list, v === true)} />
                    <span className="text-sm font-semibold capitalize">{slug}</span>
                  </label>
                  <div className="pl-6 space-y-1.5">
                    {list.map((m) => (
                      <label key={m.id} className="flex items-center gap-2 cursor-pointer">
                        <Checkbox checked={selected.has(m.id)} onCheckedChange={(v) => toggleModel(m.id, v === true)} />
                        <span className="text-sm">{m.display_name || m.slug}</span>
                      </label>
                    ))}
                  </div>
                </div>
              )
            })}
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setModelsPlan(null)}>Cancel</Button>
            <Button onClick={handleSaveModels} disabled={savingModels}>
              {savingModels ? "Saving…" : "Save"}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  )
}

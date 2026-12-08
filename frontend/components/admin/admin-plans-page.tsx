"use client"

import * as React from "react"
import { useState, useMemo } from "react"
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
  Drawer,
  DrawerClose,
  DrawerContent,
  DrawerDescription,
  DrawerFooter,
  DrawerHeader,
  DrawerTitle,
} from "@/components/ui/drawer"
import { HugeiconsIcon } from "@hugeicons/react"
import { Cancel01Icon, Search01Icon } from "@hugeicons/core-free-icons"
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
import { Switch } from "@/components/ui/switch"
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
  const [modelSearch, setModelSearch] = useState("")
  const [onlyActive, setOnlyActive] = useState(false)
  const [providerFilter, setProviderFilter] = useState("all")

  const { data: modelRes, isLoading: loadingModels } = useSWR(
    modelsPlan ? authKey(token, "admin:models:all") : null,
    () => listModels(token!, 500, 0),
    { dedupingInterval: 60_000, revalidateOnFocus: false },
  )
  const allModels = useMemo(
    () => (modelRes?.data ?? []) as AdminModel[],
    [modelRes?.data],
  )

  const availableProviders = useMemo(() => {
    const set = new Set<string>()
    for (const m of allModels) {
      if (m.provider_slug) set.add(m.provider_slug)
    }
    return Array.from(set).sort()
  }, [allModels])

  const filteredModels = useMemo(() => {
    return allModels.filter((m) => {
      if (providerFilter !== "all" && m.provider_slug !== providerFilter) return false
      if (onlyActive && (!m.enabled || !m.provider_enabled)) return false
      if (!modelSearch.trim()) return true
      const q = modelSearch.trim().toLowerCase()
      return (
        m.slug.toLowerCase().includes(q) ||
        (m.display_name && m.display_name.toLowerCase().includes(q)) ||
        m.provider_slug.toLowerCase().includes(q)
      )
    })
  }, [allModels, modelSearch, onlyActive, providerFilter])

  const byProvider = useMemo(() => {
    return filteredModels.reduce<Record<string, AdminModel[]>>((acc, m) => {
      (acc[m.provider_slug] ??= []).push(m)
      return acc
    }, {})
  }, [filteredModels])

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
    setModelSearch("")
    setOnlyActive(false)
    setProviderFilter("all")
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

  function selectAllFiltered() {
    setSelected((prev) => {
      const next = new Set(prev)
      for (const m of filteredModels) {
        next.add(m.id)
      }
      return next
    })
  }

  function deselectAll() {
    setSelected(new Set())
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

      <Drawer open={!!modelsPlan} onOpenChange={(o) => { if (!o) setModelsPlan(null) }} showSwipeHandle>
        <DrawerContent className="mx-auto w-full max-w-6xl h-[88vh] max-h-[88vh] [--drawer-height:88vh] data-[swipe-direction=down]:rounded-t-2xl border-t border-x border-border bg-background shadow-2xl flex flex-col overflow-hidden outline-none">
          <DrawerHeader className="px-6 pt-3 pb-3 border-b bg-card/60 shrink-0 space-y-3 text-left">
            <div className="flex items-start justify-between gap-4">
              <div className="space-y-1">
                <div className="flex items-center gap-2.5">
                  <DrawerTitle className="text-xl font-bold tracking-tight capitalize">
                    {modelsPlan?.name} Models Assignment
                  </DrawerTitle>
                  <Badge
                    variant={selected.size === 0 ? "outline" : "default"}
                    className="text-xs px-2.5 py-0.5"
                  >
                    {selected.size === 0
                      ? "All Allowed (Default)"
                      : `${selected.size} model${selected.size === 1 ? "" : "s"} selected`}
                  </Badge>
                </div>
                <DrawerDescription className="text-xs text-muted-foreground">
                  Pick the models allowed for this plan. When no models are selected, all models across all providers are allowed by default.
                </DrawerDescription>
              </div>
              <DrawerClose
                render={
                  <Button
                    variant="ghost"
                    size="icon-sm"
                    className="shrink-0 -mr-2 text-muted-foreground hover:text-foreground rounded-full"
                  />
                }
              >
                <HugeiconsIcon icon={Cancel01Icon} strokeWidth={2} className="size-4" />
                <span className="sr-only">Close</span>
              </DrawerClose>
            </div>

            {/* Search & Active filter */}
            <div className="pt-1 space-y-3">
              <div className="flex flex-col sm:flex-row sm:items-center gap-3">
                <div className="relative flex-1">
                  <HugeiconsIcon
                    icon={Search01Icon}
                    strokeWidth={2}
                    className="absolute left-3 top-1/2 -translate-y-1/2 size-4 text-muted-foreground pointer-events-none"
                  />
                  <Input
                    placeholder="Search model name, slug, or provider…"
                    value={modelSearch}
                    onChange={(e) => setModelSearch(e.target.value)}
                    className="h-9 pl-9 pr-8 text-xs bg-background/60"
                  />
                  {modelSearch && (
                    <button
                      type="button"
                      onClick={() => setModelSearch("")}
                      className="absolute right-2.5 top-1/2 -translate-y-1/2 text-muted-foreground hover:text-foreground cursor-pointer p-0.5 rounded-full hover:bg-muted"
                      aria-label="Clear search"
                    >
                      <HugeiconsIcon icon={Cancel01Icon} strokeWidth={2} className="size-3.5" />
                    </button>
                  )}
                </div>
                <div className="flex items-center gap-2 border rounded-md px-3 py-1.5 text-xs shrink-0 bg-muted/20">
                  <Switch
                    id="active-only-toggle"
                    size="sm"
                    checked={onlyActive}
                    onCheckedChange={(c) => setOnlyActive(Boolean(c))}
                  />
                  <label htmlFor="active-only-toggle" className="text-xs font-medium cursor-pointer select-none">
                    Active only
                  </label>
                </div>
              </div>

              {/* Provider filter tabs/pills */}
              {availableProviders.length > 1 && (
                <div className="flex items-center gap-1.5 overflow-x-auto pb-1 text-xs no-scrollbar">
                  <button
                    type="button"
                    onClick={() => setProviderFilter("all")}
                    className={`px-3 py-1 rounded-full border text-xs font-medium shrink-0 transition-colors cursor-pointer ${
                      providerFilter === "all"
                        ? "bg-primary text-primary-foreground border-primary"
                        : "bg-muted/30 hover:bg-muted/60 text-muted-foreground"
                    }`}
                  >
                    All Providers ({allModels.length})
                  </button>
                  {availableProviders.map((p) => {
                    const countInProvider = allModels.filter((m) => m.provider_slug === p).length
                    const selectedCount = allModels.filter((m) => m.provider_slug === p && selected.has(m.id)).length
                    const isSelected = providerFilter === p

                    return (
                      <button
                        key={p}
                        type="button"
                        onClick={() => setProviderFilter(p)}
                        className={`flex items-center gap-1.5 px-3 py-1 rounded-full border text-xs font-medium shrink-0 transition-colors cursor-pointer capitalize ${
                          isSelected
                            ? "bg-primary text-primary-foreground border-primary"
                            : "bg-muted/30 hover:bg-muted/60 text-muted-foreground"
                        }`}
                      >
                        <span>{p}</span>
                        <span className={`text-[10px] px-1.5 py-0.2 rounded-full ${isSelected ? "bg-primary-foreground/20 text-primary-foreground" : "bg-muted text-foreground"}`}>
                          {selectedCount > 0 ? `${selectedCount}/${countInProvider}` : countInProvider}
                        </span>
                      </button>
                    )
                  })}
                </div>
              )}

              <div className="flex items-center justify-between text-xs text-muted-foreground pt-0.5">
                <div className="flex items-center gap-2">
                  <Button
                    type="button"
                    variant="outline"
                    size="xs"
                    className="h-7 text-xs"
                    onClick={selectAllFiltered}
                    disabled={filteredModels.length === 0}
                  >
                    Select All {filteredModels.length < allModels.length ? "Filtered" : ""} ({filteredModels.length})
                  </Button>
                  {selected.size > 0 && (
                    <Button
                      type="button"
                      variant="ghost"
                      size="xs"
                      className="h-7 text-xs text-muted-foreground hover:text-foreground"
                      onClick={deselectAll}
                    >
                      Clear All ({selected.size})
                    </Button>
                  )}
                </div>
                <span>
                  Showing {filteredModels.length} of {allModels.length} models
                </span>
              </div>
            </div>
          </DrawerHeader>

          <div className="flex-1 overflow-y-auto min-h-0 p-6 space-y-4">
            {loadingModels && (
              <div className="space-y-4">
                <Skeleton className="h-8 w-48" />
                <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-3">
                  {[1, 2, 3, 4, 5, 6].map((i) => (
                    <Skeleton key={i} className="h-20 w-full rounded-lg" />
                  ))}
                </div>
              </div>
            )}

            {!loadingModels && Object.keys(byProvider).length === 0 && (
              <div className="text-center py-20 text-muted-foreground text-sm">
                No models found matching &quot;{modelSearch}&quot;{onlyActive ? " with active status" : ""}.
              </div>
            )}

            {!loadingModels &&
              Object.entries(byProvider).map(([slug, list]) => {
                const selectedInProvider = list.filter((m) => selected.has(m.id)).length
                const allSelected = list.length > 0 && selectedInProvider === list.length
                const isProviderActive = list.some((m) => m.provider_enabled)

                return (
                  <div key={slug} className="rounded-xl border bg-card/60 p-4 space-y-3.5 shadow-xs">
                    <div className="flex items-center justify-between pb-2.5 border-b">
                      <label className="flex items-center gap-2.5 cursor-pointer select-none">
                        <Checkbox
                          checked={allSelected}
                          onCheckedChange={(v) => toggleProvider(list, v === true)}
                        />
                        <span className="text-base font-bold capitalize tracking-tight">{slug}</span>
                      </label>
                      <div className="flex items-center gap-2 text-xs">
                        {!isProviderActive && (
                          <Badge variant="secondary" className="text-[10px] text-amber-600 dark:text-amber-400 bg-amber-500/10 border-amber-500/20">
                            Provider Inactive
                          </Badge>
                        )}
                        <Badge variant="outline" className="text-xs font-normal">
                          {selectedInProvider}/{list.length} selected
                        </Badge>
                      </div>
                    </div>

                    <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-3">
                      {list.map((m) => {
                        const isChecked = selected.has(m.id)
                        const isInactive = !m.enabled || !m.provider_enabled

                        return (
                          <label
                            key={m.id}
                            className={`group relative flex items-start gap-3 p-3.5 rounded-lg border cursor-pointer transition-all text-xs select-none ${
                              isChecked
                                ? "bg-primary/10 border-primary/50 shadow-xs ring-1 ring-primary/30"
                                : "bg-card/40 hover:bg-muted/40 border-border/70 hover:border-border"
                            }`}
                          >
                            <Checkbox
                              checked={isChecked}
                              onCheckedChange={(v) => toggleModel(m.id, v === true)}
                              className="mt-0.5"
                            />
                            <div className="flex-1 min-w-0 space-y-1">
                              <div className="flex items-center justify-between gap-1.5">
                                <span className="font-semibold text-foreground text-[13px] leading-tight truncate">
                                  {m.display_name || m.slug}
                                </span>
                                {isChecked && (
                                  <span className="shrink-0 size-1.5 rounded-full bg-primary" />
                                )}
                              </div>
                              <div className="text-[11px] text-muted-foreground font-mono truncate">
                                {m.slug}
                              </div>
                              <div className="flex items-center gap-1.5 pt-1 flex-wrap">
                                {!isInactive ? (
                                  <Badge
                                    variant="outline"
                                    className="text-[9px] px-1.5 py-0 h-4 font-normal text-emerald-600 dark:text-emerald-400 border-emerald-500/30 bg-emerald-500/5"
                                  >
                                    Active
                                  </Badge>
                                ) : (
                                  <>
                                    {!m.enabled && (
                                      <Badge
                                        variant="destructive"
                                        className="text-[9px] px-1.5 py-0 h-4 font-normal"
                                      >
                                        Model Disabled
                                      </Badge>
                                    )}
                                    {!m.provider_enabled && (
                                      <Badge
                                        variant="secondary"
                                        className="text-[9px] px-1.5 py-0 h-4 font-normal text-amber-600 dark:text-amber-400 bg-amber-500/10 border-amber-500/20"
                                      >
                                        Provider Inactive
                                      </Badge>
                                    )}
                                  </>
                                )}
                              </div>
                            </div>
                          </label>
                        )
                      })}
                    </div>
                  </div>
                )
              })}
          </div>

          <DrawerFooter className="p-4 px-6 border-t bg-card/80 shrink-0 flex-row items-center justify-between gap-3">
            <div className="text-xs text-muted-foreground">
              {selected.size === 0
                ? "No restrictions configured: all models are allowed by default"
                : `${selected.size} of ${allModels.length} models selected`}
            </div>
            <div className="flex items-center gap-2">
              <DrawerClose render={<Button variant="outline" size="sm" />}>
                Cancel
              </DrawerClose>
              <Button size="sm" onClick={handleSaveModels} disabled={savingModels}>
                {savingModels ? "Saving…" : "Save Assignments"}
              </Button>
            </div>
          </DrawerFooter>
        </DrawerContent>
      </Drawer>
    </div>
  )
}

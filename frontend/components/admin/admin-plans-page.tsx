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
import { Skeleton } from "@/components/ui/skeleton"
import { formatMoney } from "@/lib/utils"
import { toast } from "sonner"
import { getToken } from "@/services/token"
import { authKey } from "@/hooks/swr-keys"
import type { Plan } from "@/services/types"
import { adminListPlans, createPlan, updatePlan, deletePlan, type PlanInput } from "@/services/admin/plans"
import { ApiError } from "@/services/http"

const emptyForm: PlanInput = {
  name: "",
  price: 0,
  duration_days: 30,
  description: "",
  limit_5h_usd: 0,
  limit_7d_usd: 0,
  status: "active",
}

export function AdminPlansPage() {
  const token = React.useMemo(() => getToken() || "", [])
  const { data: res, isLoading: loading, mutate } = useSWR(
    authKey(token || null, "admin:plans"),
    () => adminListPlans(token),
  )
  const plans = res?.data ?? []

  const [open, setOpen] = useState(false)
  const [saving, setSaving] = useState(false)
  const [editing, setEditing] = useState<Plan | null>(null)
  const [form, setForm] = useState<PlanInput>(emptyForm)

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
    </div>
  )
}

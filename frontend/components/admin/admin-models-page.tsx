"use client"

import { useState } from "react"
import useSWR from "swr"
import { authKey } from "@/hooks/swr-keys"
import { Card, CardContent } from "@/components/ui/card"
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
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from "@/components/ui/tooltip"
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select"
import { Switch } from "@/components/ui/switch"
import { Badge } from "@/components/ui/badge"
import { Skeleton } from "@/components/ui/skeleton"
import { toast } from "sonner"
import { HugeiconsIcon } from "@hugeicons/react"
import {
  RefreshIcon,
  Database01Icon,
  CpuIcon,
  Add01Icon,
} from "@hugeicons/core-free-icons"
import { listModels, updateModel, updateModelPricing, createModel, listProviders } from "@/services/admin/catalog"
import { ApiError } from "@/services/http"
import { formatCost } from "@/lib/utils"

interface Model {
  id: string
  slug?: string
  provider_slug?: string
  display_name?: string
  enabled?: boolean
  provider_enabled?: boolean
  input_cost?: number
  output_cost?: number
}

interface Provider {
  id: string
  slug: string
  display_name?: string
}

export function AdminModelsPage() {
  const [offset, setOffset] = useState(0)
  const [pricingOpen, setPricingOpen] = useState(false)
  const [selectedModel, setSelectedModel] = useState<Model | null>(null)
  const [inputCost, setInputCost] = useState("")
  const [outputCost, setOutputCost] = useState("")

  const [createOpen, setCreateOpen] = useState(false)
  const [form, setForm] = useState({
    provider_slug: "",
    slug: "",
    display_name: "",
    upstream_model_id: "",
    input_cost: "",
    output_cost: "",
    enabled: true,
  })
  const [creating, setCreating] = useState(false)

  const PAGE_SIZE = 50
  const token = typeof window !== "undefined" ? localStorage.getItem("access_token") || "" : ""

  const { data: res, isLoading: loading, mutate } = useSWR(
    authKey(token || null, "admin:models", offset),
    () => listModels(token, PAGE_SIZE, offset),
  )
  const models = (res?.data as Model[]) ?? []
  const total = res?.total ?? 0

  const { data: provRes } = useSWR(
    token ? authKey(token, "admin:providers", "all") : null,
    () => listProviders(token, 100, 0),
  )
  const providers = (provRes?.data as Provider[]) ?? []

  async function handleToggle(modelId: string, enabled: boolean) {
    if (!token) return
    try {
      await updateModel(token, modelId, { enabled })
      toast.success(enabled ? "Model enabled" : "Model disabled")
      await mutate()
    } catch (err) {
      if (err instanceof ApiError) toast.error(err.message)
    }
  }

  async function handleUpdatePricing() {
    if (!token || !selectedModel) return
    try {
      await updateModelPricing(token, selectedModel.id, parseFloat(inputCost), parseFloat(outputCost))
      toast.success("Pricing updated")
      setPricingOpen(false)
    } catch (err) {
      if (err instanceof ApiError) toast.error(err.message)
    }
  }

  async function handleCreate() {
    if (!token) return
    setCreating(true)
    try {
      await createModel(token, {
        provider_slug: form.provider_slug,
        slug: form.slug,
        display_name: form.display_name,
        upstream_model_id: form.upstream_model_id || undefined,
        input_cost: parseFloat(form.input_cost) || 0,
        output_cost: parseFloat(form.output_cost) || 0,
        enabled: form.enabled,
      })
      toast.success("Model created")
      setCreateOpen(false)
      setForm({ provider_slug: "", slug: "", display_name: "", upstream_model_id: "", input_cost: "", output_cost: "", enabled: true })
      await mutate()
    } catch (err) {
      if (err instanceof ApiError) toast.error(err.message)
    } finally {
      setCreating(false)
    }
  }

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h2 className="text-2xl font-bold tracking-tight">Models</h2>
          <p className="text-sm text-muted-foreground">Manage AI model catalog and pricing</p>
        </div>
        <div className="flex items-center gap-2">
          <Button variant="outline" onClick={() => mutate()}>
            <HugeiconsIcon icon={RefreshIcon} strokeWidth={2} className="mr-2 size-4" />
            Refresh
          </Button>
          <Button onClick={() => setCreateOpen(true)}>
            <HugeiconsIcon icon={Add01Icon} strokeWidth={2} className="mr-2 size-4" />
            Add model
          </Button>
        </div>
      </div>

      <Card>
        <CardContent className="p-0">
          {loading ? (
            <div className="space-y-3 p-6">
              {[1, 2, 3, 4, 5].map((i) => <Skeleton key={i} className="h-12 w-full" />)}
            </div>
          ) : models.length === 0 ? (
            <div className="flex flex-col items-center justify-center py-12 text-center">
              <HugeiconsIcon icon={CpuIcon} strokeWidth={1} className="size-12 text-muted-foreground/30 mb-4" />
              <p className="text-lg font-medium text-muted-foreground">No models</p>
            </div>
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Model</TableHead>
                  <TableHead>Display Name</TableHead>
                  <TableHead>Provider</TableHead>
                  <TableHead className="text-right">Input / 1M</TableHead>
                  <TableHead className="text-right">Output / 1M</TableHead>
                  <TableHead>Enabled</TableHead>
                  <TableHead>Actions</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {models.map((m) => {
                  // A model can only serve traffic when its provider is enabled.
                  // If the provider is off, force the switch off + disabled and
                  // explain why, instead of showing a misleading "on" toggle.
                  const providerOff = m.provider_enabled === false
                  return (
                  <TableRow key={m.id}>
                    <TableCell className="font-mono text-sm">{m.slug || m.id}</TableCell>
                    <TableCell>{m.display_name || m.id}</TableCell>
                    <TableCell className="text-sm text-muted-foreground">{m.provider_slug || "—"}</TableCell>
                    <TableCell className="text-right font-mono text-sm tabular-nums">
                      {m.input_cost != null ? `$${formatCost(m.input_cost)}` : <span className="text-muted-foreground">—</span>}
                    </TableCell>
                    <TableCell className="text-right font-mono text-sm tabular-nums">
                      {m.output_cost != null ? `$${formatCost(m.output_cost)}` : <span className="text-muted-foreground">—</span>}
                    </TableCell>
                    <TableCell>
                      <div className="flex items-center gap-2">
                        <Switch
                          checked={!!m.enabled && !providerOff}
                          disabled={providerOff}
                          onCheckedChange={(checked) => handleToggle(m.id, checked)}
                        />
                        {providerOff ? (
                          <Badge variant="secondary" className="text-xs font-normal text-muted-foreground">
                            Provider disabled
                          </Badge>
                        ) : null}
                      </div>
                    </TableCell>
                    <TableCell>
                      <Tooltip>
                        <TooltipTrigger
                          render={
                            <Button variant="ghost" size="icon-sm" onClick={() => {
                              setSelectedModel(m)
                              setInputCost("")
                              setOutputCost("")
                              setPricingOpen(true)
                            }} />
                          }
                        >
                          <HugeiconsIcon icon={Database01Icon} strokeWidth={2} className="size-4" />
                        </TooltipTrigger>
                        <TooltipContent>Set pricing</TooltipContent>
                      </Tooltip>
                    </TableCell>
                  </TableRow>
                  )
                })}
              </TableBody>
            </Table>
          )}
        </CardContent>
      </Card>

      {total > PAGE_SIZE && (
        <div className="flex items-center justify-between text-sm text-muted-foreground">
          <span>
            {offset + 1}–{Math.min(offset + PAGE_SIZE, total)} of {total}
          </span>
          <div className="flex gap-2">
            <Button
              variant="outline"
              size="sm"
              disabled={offset === 0}
              onClick={() => setOffset(Math.max(0, offset - PAGE_SIZE))}
            >
              Previous
            </Button>
            <Button
              variant="outline"
              size="sm"
              disabled={offset + PAGE_SIZE >= total}
              onClick={() => setOffset(offset + PAGE_SIZE)}
            >
              Next
            </Button>
          </div>
        </div>
      )}

      <Dialog open={pricingOpen} onOpenChange={setPricingOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Model Pricing</DialogTitle>
            <DialogDescription>Set per-token pricing (credits per 1M tokens)</DialogDescription>
          </DialogHeader>
          <div className="space-y-4 py-4">
            <div className="space-y-2">
              <label className="text-sm font-medium">Input Cost (per 1M tokens)</label>
              <Input type="number" step="0.01" value={inputCost} onChange={(e) => setInputCost(e.target.value)} placeholder="0.00" />
            </div>
            <div className="space-y-2">
              <label className="text-sm font-medium">Output Cost (per 1M tokens)</label>
              <Input type="number" step="0.01" value={outputCost} onChange={(e) => setOutputCost(e.target.value)} placeholder="0.00" />
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setPricingOpen(false)}>Cancel</Button>
            <Button onClick={handleUpdatePricing}>Save</Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      <Dialog open={createOpen} onOpenChange={setCreateOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Add model</DialogTitle>
            <DialogDescription>Register a model under a provider with its initial pricing.</DialogDescription>
          </DialogHeader>
          <div className="space-y-4 py-4">
            <div className="space-y-2">
              <label className="text-sm font-medium">Provider</label>
              <NativeSelect
                value={form.provider_slug}
                onChange={(e) => setForm({ ...form, provider_slug: e.target.value })}
                className="w-full"
              >
                <NativeSelectOption value="">Select a provider…</NativeSelectOption>
                {providers.map((p) => (
                  <NativeSelectOption key={p.id} value={p.slug}>{p.display_name || p.slug}</NativeSelectOption>
                ))}
              </NativeSelect>
            </div>
            <div className="space-y-2">
              <label className="text-sm font-medium">Model slug</label>
              <Input placeholder="deepseek-v4-flash" value={form.slug} onChange={(e) => setForm({ ...form, slug: e.target.value })} />
              <p className="text-xs text-muted-foreground">What users request and what billing keys off.</p>
            </div>
            <div className="space-y-2">
              <label className="text-sm font-medium">Display name</label>
              <Input placeholder="DeepSeek V4 Flash" value={form.display_name} onChange={(e) => setForm({ ...form, display_name: e.target.value })} />
            </div>
            <div className="space-y-2">
              <label className="text-sm font-medium">Upstream model id <span className="text-muted-foreground">(optional)</span></label>
              <Input placeholder="deepseek-chat — blank = same as slug" value={form.upstream_model_id} onChange={(e) => setForm({ ...form, upstream_model_id: e.target.value })} />
              <p className="text-xs text-muted-foreground">The wire name sent to the provider when it differs from the slug.</p>
            </div>
            <div className="grid grid-cols-2 gap-3">
              <div className="space-y-2">
                <label className="text-sm font-medium">Input / 1M</label>
                <Input type="number" step="0.01" placeholder="0.00" value={form.input_cost} onChange={(e) => setForm({ ...form, input_cost: e.target.value })} />
              </div>
              <div className="space-y-2">
                <label className="text-sm font-medium">Output / 1M</label>
                <Input type="number" step="0.01" placeholder="0.00" value={form.output_cost} onChange={(e) => setForm({ ...form, output_cost: e.target.value })} />
              </div>
            </div>
            <div className="flex items-center justify-between">
              <label className="text-sm font-medium">Enabled</label>
              <Switch checked={form.enabled} onCheckedChange={(v) => setForm({ ...form, enabled: v })} />
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setCreateOpen(false)}>Cancel</Button>
            <Button
              onClick={handleCreate}
              disabled={creating || !form.provider_slug || !form.slug || !form.display_name}
            >
              {creating ? "Creating…" : "Create"}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  )
}

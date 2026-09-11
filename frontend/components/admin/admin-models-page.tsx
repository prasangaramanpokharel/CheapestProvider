"use client"

import { useState } from "react"
import useSWR from "swr"
import { authKey } from "@/hooks/swr-keys"
import { Card, CardContent } from "@/components/ui/card"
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
  Edit02Icon,
} from "@hugeicons/core-free-icons"
import { listModels, updateModel, updateModelPricing, createModel, listProviders } from "@/services/admin/catalog"
import { ApiError } from "@/services/http"
import { formatCost } from "@/lib/utils"
import { getToken } from "@/services/token"

interface Model {
  id: string
  slug?: string
  provider_slug?: string
  display_name?: string
  upstream_model_id?: string | null
  enabled?: boolean
  provider_enabled?: boolean
  input_cost?: number
  output_cost?: number
  cache_read_cost?: number
  context_window?: number | null
  supports_stream?: boolean
  supports_tools?: boolean
  supports_images?: boolean
  supports_reasoning?: boolean
  fallback_vision?: string | null
}

interface Provider {
  id: string
  slug: string
  display_name?: string
}

export function AdminModelsPage() {
  const [offset, setOffset] = useState(0)
  const [providerFilter, setProviderFilter] = useState("")
  const [sortBy, setSortBy] = useState("provider")
  const [pricingOpen, setPricingOpen] = useState(false)
  const [selectedModel, setSelectedModel] = useState<Model | null>(null)
  const [inputCost, setInputCost] = useState("")
  const [outputCost, setOutputCost] = useState("")

  const [editOpen, setEditOpen] = useState(false)
  const [saving, setSaving] = useState(false)
  const [edit, setEdit] = useState({
    display_name: "",
    upstream_model_id: "",
    context_window: "",
    supports_stream: true,
    supports_tools: true,
    supports_images: false,
    supports_reasoning: false,
    fallback_vision: "",
  })

  const [createOpen, setCreateOpen] = useState(false)
  const [form, setForm] = useState({
    provider_slug: "",
    slug: "",
    display_name: "",
    upstream_model_id: "",
    input_cost: "",
    output_cost: "",
    cache_read_cost: "",
    context_window: "",
    enabled: true,
    supports_stream: true,
    supports_tools: true,
    supports_images: false,
    supports_reasoning: false,
    fallback_vision: "",
  })
  const [creating, setCreating] = useState(false)

  const PAGE_SIZE = 50
  const token = getToken()

  const { data: res, isLoading: loading, mutate } = useSWR(
    authKey(token, "admin:models", offset),
    () => listModels(token!, PAGE_SIZE, offset),
    {
      keepPreviousData: true,
      dedupingInterval: 10_000,
    },
  )
  const allModels = (res?.data as Model[]) ?? []
  const models = allModels
    .filter((m) => !providerFilter || m.provider_slug === providerFilter)
    .slice()
    .sort((a, b) => {
      switch (sortBy) {
        case "input_asc":
          return (a.input_cost ?? 0) - (b.input_cost ?? 0)
        case "input_desc":
          return (b.input_cost ?? 0) - (a.input_cost ?? 0)
        case "output_asc":
          return (a.output_cost ?? 0) - (b.output_cost ?? 0)
        case "output_desc":
          return (b.output_cost ?? 0) - (a.output_cost ?? 0)
        case "slug":
          return (a.slug ?? "").localeCompare(b.slug ?? "")
        default:
          return (a.provider_slug ?? "").localeCompare(b.provider_slug ?? "") ||
            (a.slug ?? "").localeCompare(b.slug ?? "")
      }
    })
  const total = res?.total ?? 0

  const { data: provRes } = useSWR(
    authKey(token, "admin:providers", "all"),
    () => listProviders(token!, 100, 0),
    { dedupingInterval: 60_000, revalidateOnFocus: false },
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

  function openEdit(m: Model) {
    setSelectedModel(m)
    setEdit({
      display_name: m.display_name ?? "",
      upstream_model_id: m.upstream_model_id ?? "",
      context_window: m.context_window != null ? String(m.context_window) : "",
      supports_stream: m.supports_stream ?? true,
      supports_tools: m.supports_tools ?? true,
      supports_images: m.supports_images ?? false,
      supports_reasoning: m.supports_reasoning ?? false,
      fallback_vision: m.fallback_vision ?? "",
    })
    setEditOpen(true)
  }

  async function handleSaveEdit() {
    if (!token || !selectedModel) return
    setSaving(true)
    try {
      await updateModel(token, selectedModel.id, {
        display_name: edit.display_name || undefined,
        upstream_model_id: edit.upstream_model_id || undefined,
        context_window: edit.context_window === "" ? null : parseInt(edit.context_window, 10),
        supports_stream: edit.supports_stream,
        supports_tools: edit.supports_tools,
        supports_images: edit.supports_images,
        supports_reasoning: edit.supports_reasoning,
        fallback_vision: edit.fallback_vision || undefined,
      })
      toast.success("Model updated")
      setEditOpen(false)
      await mutate()
    } catch (err) {
      if (err instanceof ApiError) toast.error(err.message)
    } finally {
      setSaving(false)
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
        cache_read_cost: form.cache_read_cost === "" ? null : parseFloat(form.cache_read_cost),
        context_window: form.context_window === "" ? null : parseInt(form.context_window, 10),
        enabled: form.enabled,
        supports_stream: form.supports_stream,
        supports_tools: form.supports_tools,
        supports_images: form.supports_images,
        supports_reasoning: form.supports_reasoning,
        fallback_vision: form.fallback_vision || undefined,
      })
      toast.success("Model created")
      setCreateOpen(false)
      setForm({
        provider_slug: "", slug: "", display_name: "", upstream_model_id: "",
        input_cost: "", output_cost: "", cache_read_cost: "", context_window: "",
        enabled: true, supports_stream: true, supports_tools: true,
        supports_images: false, supports_reasoning: false, fallback_vision: "",
      })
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

      <div className="flex flex-wrap items-center gap-3">
        <div className="flex items-center gap-2">
          <label className="text-sm text-muted-foreground">Provider</label>
          <NativeSelect
            className="h-9 w-44"
            value={providerFilter}
            onChange={(e) => setProviderFilter(e.target.value)}
          >
            <NativeSelectOption value="">All providers</NativeSelectOption>
            {providers.map((p) => (
              <NativeSelectOption key={p.id} value={p.slug}>{p.display_name || p.slug}</NativeSelectOption>
            ))}
          </NativeSelect>
        </div>
        <div className="flex items-center gap-2">
          <label className="text-sm text-muted-foreground">Sort by</label>
          <NativeSelect
            className="h-9 w-52"
            value={sortBy}
            onChange={(e) => setSortBy(e.target.value)}
          >
            <NativeSelectOption value="provider">Provider, then model</NativeSelectOption>
            <NativeSelectOption value="slug">Model name (A–Z)</NativeSelectOption>
            <NativeSelectOption value="input_asc">Input price (low → high)</NativeSelectOption>
            <NativeSelectOption value="input_desc">Input price (high → low)</NativeSelectOption>
            <NativeSelectOption value="output_asc">Output price (low → high)</NativeSelectOption>
            <NativeSelectOption value="output_desc">Output price (high → low)</NativeSelectOption>
          </NativeSelect>
        </div>
        <span className="text-xs text-muted-foreground">
          {models.length} of {allModels.length} on this page
        </span>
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
                      <div className="flex items-center gap-1">
                      <Tooltip>
                        <TooltipTrigger
                          render={<Button variant="ghost" size="icon-sm" onClick={() => openEdit(m)} />}
                        >
                          <HugeiconsIcon icon={Edit02Icon} strokeWidth={2} className="size-4" />
                        </TooltipTrigger>
                        <TooltipContent>Edit model & capabilities</TooltipContent>
                      </Tooltip>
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
                      </div>
                    </TableCell>
                  </TableRow>
                  )
                })}
              </TableBody>
            </Table>
          )}
        </CardContent>
      </Card>

      {/* shared pager */}
      <TablePagination
        offset={offset}
        pageSize={PAGE_SIZE}
        total={total}
        onOffsetChange={setOffset}
      />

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

      <Dialog open={editOpen} onOpenChange={setEditOpen}>
        <DialogContent className="max-h-[85vh] overflow-y-auto">
          <DialogHeader>
            <DialogTitle>Edit {selectedModel?.slug}</DialogTitle>
            <DialogDescription>
              Update the display name, wire name, and what this model supports. Pricing is set separately.
            </DialogDescription>
          </DialogHeader>
          <div className="space-y-4 py-2">
            <div className="space-y-2">
              <label className="text-sm font-medium">Display name</label>
              <Input value={edit.display_name} onChange={(e) => setEdit({ ...edit, display_name: e.target.value })} />
            </div>
            <div className="space-y-2">
              <label className="text-sm font-medium">Upstream model id <span className="text-muted-foreground">(optional)</span></label>
              <Input placeholder="blank = same as slug" value={edit.upstream_model_id} onChange={(e) => setEdit({ ...edit, upstream_model_id: e.target.value })} />
              <p className="text-xs text-muted-foreground">The wire name sent to the provider when it differs from the slug.</p>
            </div>
            <div className="space-y-2">
              <label className="text-sm font-medium">Context window <span className="text-muted-foreground">(optional)</span></label>
              <Input type="number" step="1" placeholder="131072" value={edit.context_window} onChange={(e) => setEdit({ ...edit, context_window: e.target.value })} />
            </div>
            <div className="space-y-3 rounded-md border p-3">
              <p className="text-sm font-medium">Capabilities</p>
              <div className="flex items-center justify-between">
                <label className="text-sm">Tool / function calling</label>
                <Switch checked={edit.supports_tools} onCheckedChange={(v) => setEdit({ ...edit, supports_tools: v })} />
              </div>
              <div className="flex items-center justify-between">
                <label className="text-sm">Streaming</label>
                <Switch checked={edit.supports_stream} onCheckedChange={(v) => setEdit({ ...edit, supports_stream: v })} />
              </div>
              <div className="flex items-center justify-between">
                <label className="text-sm">Vision / images</label>
                <Switch checked={edit.supports_images} onCheckedChange={(v) => setEdit({ ...edit, supports_images: v })} />
              </div>
              {!edit.supports_images && (
                <div className="flex items-center gap-3 pl-4">
                  <Input
                    placeholder="qwen-vl-max"
                    value={edit.fallback_vision}
                    onChange={(e) => setEdit({ ...edit, fallback_vision: e.target.value })}
                    className="h-8 text-sm"
                  />
                  <span className="text-xs text-muted-foreground shrink-0">Fallback engine</span>
                </div>
              )}
              <div className="flex items-center justify-between">
                <label className="text-sm">Reasoning</label>
                <Switch checked={edit.supports_reasoning} onCheckedChange={(v) => setEdit({ ...edit, supports_reasoning: v })} />
              </div>
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setEditOpen(false)}>Cancel</Button>
            <Button onClick={handleSaveEdit} disabled={saving}>{saving ? "Saving…" : "Save"}</Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      <Dialog open={createOpen} onOpenChange={setCreateOpen}>
        <DialogContent className="max-h-[85vh] overflow-y-auto">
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
            <div className="grid grid-cols-2 gap-3">
              <div className="space-y-2">
                <label className="text-sm font-medium">Cached input / 1M <span className="text-muted-foreground">(optional)</span></label>
                <Input type="number" step="0.0001" placeholder="blank = no discount" value={form.cache_read_cost} onChange={(e) => setForm({ ...form, cache_read_cost: e.target.value })} />
              </div>
              <div className="space-y-2">
                <label className="text-sm font-medium">Context window <span className="text-muted-foreground">(optional)</span></label>
                <Input type="number" step="1" placeholder="131072" value={form.context_window} onChange={(e) => setForm({ ...form, context_window: e.target.value })} />
              </div>
            </div>
            <p className="text-xs text-muted-foreground">
              Set cached input only if the provider discounts cache hits — the user still pays the full input rate, so the difference becomes margin.
            </p>
            <div className="space-y-3 rounded-md border p-3">
              <p className="text-sm font-medium">Capabilities</p>
              <div className="flex items-center justify-between">
                <label className="text-sm">Tool / function calling</label>
                <Switch checked={form.supports_tools} onCheckedChange={(v) => setForm({ ...form, supports_tools: v })} />
              </div>
              <div className="flex items-center justify-between">
                <label className="text-sm">Streaming</label>
                <Switch checked={form.supports_stream} onCheckedChange={(v) => setForm({ ...form, supports_stream: v })} />
              </div>
              <div className="flex items-center justify-between">
                <label className="text-sm">Vision / images</label>
                <Switch checked={form.supports_images} onCheckedChange={(v) => setForm({ ...form, supports_images: v })} />
              </div>
              {!form.supports_images && (
                <div className="flex items-center gap-3 pl-4">
                  <Input
                    placeholder="qwen-vl-max"
                    value={form.fallback_vision}
                    onChange={(e) => setForm({ ...form, fallback_vision: e.target.value })}
                    className="h-8 text-sm"
                  />
                  <span className="text-xs text-muted-foreground shrink-0">Fallback engine</span>
                </div>
              )}
              <div className="flex items-center justify-between">
                <label className="text-sm">Reasoning</label>
                <Switch checked={form.supports_reasoning} onCheckedChange={(v) => setForm({ ...form, supports_reasoning: v })} />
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

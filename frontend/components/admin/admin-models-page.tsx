"use client"

import * as React from "react"
import { useState } from "react"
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
import { Switch } from "@base-ui/react/switch"
import { Skeleton } from "@/components/ui/skeleton"
import { toast } from "sonner"
import { HugeiconsIcon } from "@hugeicons/react"
import {
  RefreshIcon,
  Database01Icon,
  CpuIcon,
} from "@hugeicons/core-free-icons"
import { listModels, updateModel, updateModelPricing } from "@/services/admin/catalog"
import { ApiError } from "@/services/http"

interface Model {
  id: string
  display_name?: string
  enabled?: boolean
}

export function AdminModelsPage() {
  const [models, setModels] = useState<Model[]>([])
  const [loading, setLoading] = useState(true)
  const [pricingOpen, setPricingOpen] = useState(false)
  const [selectedModel, setSelectedModel] = useState<Model | null>(null)
  const [inputCost, setInputCost] = useState("")
  const [outputCost, setOutputCost] = useState("")

  const token = typeof window !== "undefined" ? localStorage.getItem("access_token") || "" : ""

  React.useEffect(() => {
    if (!token) { setLoading(false); return }
    // eslint-disable-next-line react-hooks/set-state-in-effect
    setLoading(true)
    listModels(token)
      .then((res) => setModels(res.data as Model[]))
      .catch(() => {})
      .finally(() => setLoading(false))
  }, [token])

  async function handleToggle(modelId: string, enabled: boolean) {
    if (!token) { setLoading(false); return }
    try {
      await updateModel(token, modelId, { enabled })
      toast.success(enabled ? "Model enabled" : "Model disabled")
      const res = await listModels(token)
      setModels(res.data as Model[])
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

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h2 className="text-2xl font-bold tracking-tight">Models</h2>
          <p className="text-sm text-muted-foreground">Manage AI model catalog and pricing</p>
        </div>
        <Button variant="outline" onClick={() => {
          if (!token) { setLoading(false); return }
          setLoading(true)
          listModels(token)
            .then((res) => setModels(res.data as Model[]))
            .catch(() => {})
            .finally(() => setLoading(false))
        }}>
          <HugeiconsIcon icon={RefreshIcon} strokeWidth={2} className="mr-2 size-4" />
          Refresh
        </Button>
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
                  <TableHead>Enabled</TableHead>
                  <TableHead>Actions</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {models.map((m) => (
                  <TableRow key={m.id}>
                    <TableCell className="font-mono text-sm">{m.id}</TableCell>
                    <TableCell>{m.display_name || m.id}</TableCell>
                    <TableCell>
                      <Switch.Root checked={m.enabled} onCheckedChange={(checked) => handleToggle(m.id, checked)}>
                        <Switch.Thumb />
                      </Switch.Root>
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
                ))}
              </TableBody>
            </Table>
          )}
        </CardContent>
      </Card>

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
    </div>
  )
}

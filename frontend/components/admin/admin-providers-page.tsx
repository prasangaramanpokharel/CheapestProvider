"use client"

import * as React from "react"
import { useState } from "react"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table"
import { Button } from "@/components/ui/button"
import { Badge } from "@/components/ui/badge"
import { Skeleton } from "@/components/ui/skeleton"
import { Switch } from "@/components/ui/switch"
import { toast } from "sonner"
import { HugeiconsIcon } from "@hugeicons/react"
import { CpuIcon, RefreshIcon, CloudLightningIcon } from "@hugeicons/core-free-icons"
import { listProviders, updateProvider, syncProviders } from "@/services/admin/catalog"
import { ApiError } from "@/services/http"

// healthVariant maps a provider health status to a badge tone. "unknown" is
// neutral (no health check has run yet), not an error.
function healthVariant(status: string): "default" | "secondary" | "destructive" {
  switch (status) {
    case "healthy":
      return "default"
    case "degraded":
    case "down":
    case "unhealthy":
      return "destructive"
    default:
      return "secondary"
  }
}

export function AdminProvidersPage() {
  const [providers, setProviders] = useState<Array<{ id: string; slug: string; display_name: string; enabled: boolean; priority: number; health_status: string; region?: string }>>([])
  const [total, setTotal] = useState(0)
  const [offset, setOffset] = useState(0)
  const [loading, setLoading] = useState(true)
  const [syncing, setSyncing] = useState(false)

  const PAGE_SIZE = 50
  const token = typeof window !== "undefined" ? localStorage.getItem("access_token") || "" : ""

  React.useEffect(() => {
    if (!token) { setLoading(false); return }
    setLoading(true)
    listProviders(token, PAGE_SIZE, offset)
      .then((res) => { setProviders((res.data || []) as typeof providers); setTotal(res.total ?? 0) })
      .catch(() => toast.error("Failed to load providers"))
      .finally(() => setLoading(false))
  }, [token, offset])

  async function handleToggle(id: string, enabled: boolean) {
    if (!token) { setLoading(false); return }
    try {
      await updateProvider(token, id, { enabled })
      setProviders((prev) => prev.map((p) => (p.id === id ? { ...p, enabled } : p)))
      toast.success(`Provider ${enabled ? "enabled" : "disabled"}`)
    } catch (err) {
      if (err instanceof ApiError) toast.error(err.message)
    }
  }

  async function handleSync() {
    if (!token) { setLoading(false); return }
    setSyncing(true)
    try {
      await syncProviders(token)
      toast.success("Providers synced")
      const res = await listProviders(token, PAGE_SIZE, offset)
      setProviders((res.data || []) as typeof providers)
      setTotal(res.total ?? 0)
    } catch (err) {
      if (err instanceof ApiError) toast.error(err.message)
    } finally {
      setSyncing(false)
    }
  }

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h2 className="text-2xl font-bold tracking-tight">Providers</h2>
          <p className="text-sm text-muted-foreground">Manage AI providers</p>
        </div>
        <Button onClick={handleSync} disabled={syncing}>
          <HugeiconsIcon icon={RefreshIcon} strokeWidth={2} className="size-4 mr-2" />
          {syncing ? "Syncing..." : "Sync Providers"}
        </Button>
      </div>

      <Card>
        <CardHeader>
          <CardTitle className="text-sm font-medium text-muted-foreground flex items-center gap-2">
            <HugeiconsIcon icon={CloudLightningIcon} strokeWidth={1.5} className="size-4" />
            All Providers
          </CardTitle>
        </CardHeader>
        <CardContent className="p-0">
          {loading ? (
            <div className="space-y-3 p-6">
              {[1, 2, 3].map((i) => <Skeleton key={i} className="h-14 w-full" />)}
            </div>
          ) : providers.length === 0 ? (
            <div className="flex flex-col items-center justify-center py-12 text-center">
              <HugeiconsIcon icon={CpuIcon} strokeWidth={1} className="size-12 text-muted-foreground/30 mb-4" />
              <p className="text-lg font-medium text-muted-foreground">No providers found</p>
              <p className="text-sm text-muted-foreground">Click Sync to discover providers</p>
            </div>
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Name</TableHead>
                  <TableHead>Status</TableHead>
                  <TableHead>Priority</TableHead>
                  <TableHead>Region</TableHead>
                  <TableHead>Enabled</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {providers.map((p) => (
                  <TableRow key={p.id}>
                    <TableCell className="font-medium capitalize">{p.display_name || p.slug}</TableCell>
                    <TableCell>
                      <Badge variant={healthVariant(p.health_status)} className="capitalize">
                        {p.health_status || "unknown"}
                      </Badge>
                    </TableCell>
                    <TableCell>{p.priority}</TableCell>
                    <TableCell className="text-sm text-muted-foreground">{p.region || "—"}</TableCell>
                    <TableCell>
                      <Switch checked={p.enabled} onCheckedChange={(v) => handleToggle(p.id, v)} />
                    </TableCell>
                  </TableRow>
                ))}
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
    </div>
  )
}

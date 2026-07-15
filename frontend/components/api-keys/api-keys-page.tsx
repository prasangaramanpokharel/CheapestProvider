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
  DialogTrigger,
} from "@/components/ui/dialog"

import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from "@/components/ui/tooltip"
import { Badge } from "@/components/ui/badge"
import { Skeleton } from "@/components/ui/skeleton"
import { toast } from "sonner"
import { HugeiconsIcon } from "@hugeicons/react"
import {
  KeyIcon,
  Add01Icon,
  RefreshIcon,
  Delete02Icon,
  LockIcon,
  Copy01Icon,
  CheckmarkCircle01Icon,
} from "@hugeicons/core-free-icons"
import type { ApiKey } from "@/services/types"
import { listKeys, createKey, deleteKey, rotateKey, disableKey } from "@/services/api-keys/api-keys"
import { ApiError } from "@/services/http"

export function ApiKeysPage() {
  const [keys, setKeys] = useState<ApiKey[]>([])
  const [loading, setLoading] = useState(true)
  const [creating, setCreating] = useState(false)
  const [newKeyName, setNewKeyName] = useState("")
  const [newKeyType, setNewKeyType] = useState<string>("personal")
  const [newKeyResult, setNewKeyResult] = useState<ApiKey | null>(null)
  const [open, setOpen] = useState(false)
  const [revealKey, setRevealKey] = useState<{ plain: string; rotated: boolean } | null>(null)

  const token = typeof window !== "undefined" ? localStorage.getItem("access_token") || "" : ""

  React.useEffect(() => {
    if (!token) { setLoading(false); return }
    // eslint-disable-next-line react-hooks/set-state-in-effect
    setLoading(true)
    listKeys(token)
      .then((res) => setKeys(res.data))
      .catch(() => {})
      .finally(() => setLoading(false))
  }, [token])

  async function handleCreate() {
    if (!token) { setLoading(false); return }
    setCreating(true)
    try {
      const key = await createKey(token, newKeyName || undefined, newKeyType)
      setNewKeyResult(key)
      toast.success("API key created")
      const res = await listKeys(token)
      setKeys(res.data)
    } catch (err) {
      if (err instanceof ApiError) toast.error(err.message)
    } finally {
      setCreating(false)
    }
  }

  async function handleDelete(id: string) {
    if (!token) { setLoading(false); return }
    try {
      await deleteKey(token, id)
      toast.success("Key deleted")
      const res = await listKeys(token)
      setKeys(res.data)
    } catch (err) {
      if (err instanceof ApiError) toast.error(err.message)
    }
  }

  async function handleRotate(id: string) {
    if (!token) { setLoading(false); return }
    try {
      const key = await rotateKey(token, id)
      if (key.plain) setRevealKey({ plain: key.plain, rotated: true })
      const res = await listKeys(token)
      setKeys(res.data)
    } catch (err) {
      if (err instanceof ApiError) toast.error(err.message)
    }
  }

  async function handleDisable(id: string) {
    if (!token) { setLoading(false); return }
    try {
      await disableKey(token, id)
      toast.success("Key disabled")
      const res = await listKeys(token)
      setKeys(res.data)
    } catch (err) {
      if (err instanceof ApiError) toast.error(err.message)
    }
  }

  const typeColors: Record<string, "default" | "secondary" | "outline" | "destructive"> = {
    personal: "default",
    project: "secondary",
    temporary: "outline",
    read_only: "secondary",
    admin: "destructive",
  }

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h2 className="text-2xl font-bold tracking-tight">API Keys</h2>
          <p className="text-sm text-muted-foreground">Manage your gateway API keys</p>
        </div>
        <Dialog open={open} onOpenChange={setOpen}>
          <DialogTrigger render={<Button />}>
            <HugeiconsIcon icon={Add01Icon} strokeWidth={2} className="mr-2 size-4" />
            Create Key
          </DialogTrigger>
          <DialogContent>
            {newKeyResult ? (
              <>
                <DialogHeader>
                  <DialogTitle>Key Created</DialogTitle>
                  <DialogDescription>
                    Copy this key now — you won&apos;t be able to see it again.
                  </DialogDescription>
                </DialogHeader>
                <div className="flex items-center gap-2 p-3 bg-muted rounded-md">
                  <code className="text-xs flex-1 break-all">{newKeyResult.plain}</code>
                  <Button
                    variant="ghost"
                    size="icon-sm"
                    onClick={() => {
                      navigator.clipboard?.writeText(newKeyResult.plain || "")
                      toast.success("Copied to clipboard")
                    }}
                  >
                    <HugeiconsIcon icon={Copy01Icon} strokeWidth={2} className="size-4" />
                  </Button>
                </div>
                <DialogFooter>
                  <Button onClick={() => { setNewKeyResult(null); setOpen(false); setNewKeyName("") }}>
                    Done
                  </Button>
                </DialogFooter>
              </>
            ) : (
              <>
                <DialogHeader>
                  <DialogTitle>Create API Key</DialogTitle>
                  <DialogDescription>Give your key a name and type</DialogDescription>
                </DialogHeader>
                <div className="space-y-4 py-4">
                  <div className="space-y-2">
                    <label className="text-sm font-medium">Name</label>
                    <Input
                      placeholder="My Key"
                      value={newKeyName}
                      onChange={(e) => setNewKeyName(e.target.value)}
                    />
                  </div>
                  <div className="space-y-2">
                    <label className="text-sm font-medium">Type</label>
                    <Select value={newKeyType} onValueChange={(v) => { if (v) setNewKeyType(v) }}>
                      <SelectTrigger>
                        <SelectValue />
                      </SelectTrigger>
                      <SelectContent>
                        <SelectItem value="personal">Personal</SelectItem>
                        <SelectItem value="project">Project</SelectItem>
                        <SelectItem value="temporary">Temporary</SelectItem>
                        <SelectItem value="read_only">Read Only</SelectItem>
                        <SelectItem value="admin">Admin</SelectItem>
                      </SelectContent>
                    </Select>
                  </div>
                </div>
                <DialogFooter>
                  <Button variant="outline" onClick={() => setOpen(false)}>Cancel</Button>
                  <Button onClick={handleCreate} disabled={creating}>
                    {creating ? "Creating..." : "Create"}
                  </Button>
                </DialogFooter>
              </>
            )}
          </DialogContent>
        </Dialog>
      </div>

      <Card>
        <CardContent className="p-0">
          {loading ? (
            <div className="space-y-3 p-6">
              {[1, 2, 3].map((i) => (
                <Skeleton key={i} className="h-12 w-full" />
              ))}
            </div>
          ) : keys.length === 0 ? (
            <div className="flex flex-col items-center justify-center py-12 text-center">
              <HugeiconsIcon icon={KeyIcon} strokeWidth={1} className="size-12 text-muted-foreground/30 mb-4" />
              <p className="text-lg font-medium text-muted-foreground">No API keys</p>
              <p className="text-sm text-muted-foreground/60 mt-1">Create your first key to get started</p>
            </div>
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Name</TableHead>
                  <TableHead>Key Prefix</TableHead>
                  <TableHead>Type</TableHead>
                  <TableHead>Created</TableHead>
                  <TableHead className="w-[140px]">Actions</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {keys.map((key) => (
                  <TableRow key={key.id}>
                    <TableCell className="font-medium">{key.name || "Unnamed"}</TableCell>
                    <TableCell>
                      <code className="text-xs bg-muted px-1.5 py-0.5 rounded">{key.key_prefix}...</code>
                    </TableCell>
                    <TableCell>
                      <Badge variant={typeColors[key.type] || "outline"} className="capitalize">
                        {key.type}
                      </Badge>
                    </TableCell>
                    <TableCell className="text-sm text-muted-foreground">
                      {new Date(key.created_at).toLocaleDateString()}
                    </TableCell>
                    <TableCell>
                      <div className="flex items-center gap-1">
                        <Tooltip>
                          <TooltipTrigger>
                            <Button variant="ghost" size="icon-sm" onClick={() => handleDisable(key.id)}>
                              <HugeiconsIcon icon={LockIcon} strokeWidth={2} className="size-4" />
                            </Button>
                          </TooltipTrigger>
                          <TooltipContent>Disable key</TooltipContent>
                        </Tooltip>
                        <Tooltip>
                          <TooltipTrigger>
                            <Button variant="ghost" size="icon-sm" onClick={() => handleRotate(key.id)}>
                              <HugeiconsIcon icon={RefreshIcon} strokeWidth={2} className="size-4" />
                            </Button>
                          </TooltipTrigger>
                          <TooltipContent>Rotate key</TooltipContent>
                        </Tooltip>
                        <Tooltip>
                          <TooltipTrigger>
                            <Button variant="ghost" size="icon-sm" onClick={() => handleDelete(key.id)}>
                              <HugeiconsIcon icon={Delete02Icon} strokeWidth={2} className="size-4 text-destructive" />
                            </Button>
                          </TooltipTrigger>
                          <TooltipContent>Delete key</TooltipContent>
                        </Tooltip>
                      </div>
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          )}
        </CardContent>
      </Card>

      <Dialog open={!!revealKey} onOpenChange={(o) => { if (!o) setRevealKey(null) }}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>{revealKey?.rotated ? "Key Rotated" : "New Key"}</DialogTitle>
            <DialogDescription>
              Copy this key now — for security you won&apos;t be able to see it again.
              {revealKey?.rotated ? " The old key is now revoked." : ""}
            </DialogDescription>
          </DialogHeader>
          <KeyReveal plain={revealKey?.plain || ""} />
          <DialogFooter>
            <Button onClick={() => setRevealKey(null)}>Done</Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  )
}

function KeyReveal({ plain }: { plain: string }) {
  const [copied, setCopied] = useState(false)
  return (
    <div className="flex items-center gap-2 rounded-md bg-muted p-3">
      <code className="flex-1 break-all font-mono text-xs">{plain}</code>
      <Button
        variant={copied ? "default" : "outline"}
        size="icon-sm"
        onClick={() => {
          navigator.clipboard?.writeText(plain)
          setCopied(true)
          toast.success("Copied to clipboard")
          setTimeout(() => setCopied(false), 2000)
        }}
      >
        <HugeiconsIcon
          icon={copied ? CheckmarkCircle01Icon : Copy01Icon}
          strokeWidth={2}
          className="size-4"
        />
      </Button>
    </div>
  )
}

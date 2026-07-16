"use client"

import * as React from "react"
import { useState } from "react"
import { useTranslations } from "next-intl"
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
  LockKeyIcon,
  SquareUnlock01Icon,
  Copy01Icon,
  CheckmarkCircle01Icon,
} from "@hugeicons/core-free-icons"
import type { ApiKey } from "@/services/types"
import { listKeys, createKey, deleteKey, rotateKey, disableKey, enableKey } from "@/services/api-keys/api-keys"
import { ApiError } from "@/services/http"

export function ApiKeysPage() {
  const t = useTranslations("apiKeys")
  const tc = useTranslations("common")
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
      toast.success(t("keyCreatedToast"))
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
      toast.success(t("keyDeleted"))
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
      toast.success(t("keyDisabled"))
      const res = await listKeys(token)
      setKeys(res.data)
    } catch (err) {
      if (err instanceof ApiError) toast.error(err.message)
    }
  }

  async function handleEnable(id: string) {
    if (!token) { setLoading(false); return }
    try {
      await enableKey(token, id)
      toast.success(t("keyEnabled"))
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
          <h2 className="text-2xl font-bold tracking-tight">{t("title")}</h2>
          <p className="text-sm text-muted-foreground">{t("subtitle")}</p>
        </div>
        <Dialog open={open} onOpenChange={setOpen}>
          <DialogTrigger render={<Button />}>
            <HugeiconsIcon icon={Add01Icon} strokeWidth={2} className="mr-2 size-4" />
            {t("createKey")}
          </DialogTrigger>
          <DialogContent>
            {newKeyResult ? (
              <>
                <DialogHeader>
                  <DialogTitle>{t("keyCreated")}</DialogTitle>
                  <DialogDescription>
                    {t("keyCreatedDesc")}
                  </DialogDescription>
                </DialogHeader>
                <div className="flex items-center gap-2 p-3 bg-muted rounded-md">
                  <code className="text-xs flex-1 break-all">{newKeyResult.plain}</code>
                  <Button
                    variant="ghost"
                    size="icon-sm"
                    onClick={() => {
                      navigator.clipboard?.writeText(newKeyResult.plain || "")
                      toast.success(t("copied"))
                    }}
                  >
                    <HugeiconsIcon icon={Copy01Icon} strokeWidth={2} className="size-4" />
                  </Button>
                </div>
                <DialogFooter>
                  <Button onClick={() => { setNewKeyResult(null); setOpen(false); setNewKeyName("") }}>
                    {t("done")}
                  </Button>
                </DialogFooter>
              </>
            ) : (
              <>
                <DialogHeader>
                  <DialogTitle>{t("createApiKey")}</DialogTitle>
                  <DialogDescription>{t("createApiKeyDesc")}</DialogDescription>
                </DialogHeader>
                <div className="space-y-4 py-4">
                  <div className="space-y-2">
                    <label className="text-sm font-medium">{t("name")}</label>
                    <Input
                      placeholder={t("namePlaceholder")}
                      value={newKeyName}
                      onChange={(e) => setNewKeyName(e.target.value)}
                    />
                  </div>
                  <div className="space-y-2">
                    <label className="text-sm font-medium">{t("type")}</label>
                    <Select value={newKeyType} onValueChange={(v) => { if (v) setNewKeyType(v) }}>
                      <SelectTrigger>
                        <SelectValue />
                      </SelectTrigger>
                      <SelectContent>
                        <SelectItem value="personal">{t("typePersonal")}</SelectItem>
                        <SelectItem value="project">{t("typeProject")}</SelectItem>
                        <SelectItem value="temporary">{t("typeTemporary")}</SelectItem>
                        <SelectItem value="read_only">{t("typeReadOnly")}</SelectItem>
                        <SelectItem value="admin">{t("typeAdmin")}</SelectItem>
                      </SelectContent>
                    </Select>
                  </div>
                </div>
                <DialogFooter>
                  <Button variant="outline" onClick={() => setOpen(false)}>{tc("cancel")}</Button>
                  <Button onClick={handleCreate} disabled={creating}>
                    {creating ? t("creating") : t("create")}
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
              <p className="text-lg font-medium text-muted-foreground">{t("noKeys")}</p>
              <p className="text-sm text-muted-foreground/60 mt-1">{t("noKeysHint")}</p>
            </div>
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>{t("colName")}</TableHead>
                  <TableHead>{t("colPrefix")}</TableHead>
                  <TableHead>{t("colType")}</TableHead>
                  <TableHead>{t("colStatus")}</TableHead>
                  <TableHead>{t("colCreated")}</TableHead>
                  <TableHead className="w-[140px]">{t("colActions")}</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {keys.map((key) => {
                  const disabled = !!key.revoked_at
                  return (
                  <TableRow key={key.id} data-disabled={disabled} className="data-[disabled=true]:opacity-60">
                    <TableCell className="font-medium">{key.name || t("unnamed")}</TableCell>
                    <TableCell>
                      <code className="text-xs bg-muted px-1.5 py-0.5 rounded">{key.key_prefix}...</code>
                    </TableCell>
                    <TableCell>
                      <Badge variant={typeColors[key.type] || "outline"} className="capitalize">
                        {key.type}
                      </Badge>
                    </TableCell>
                    <TableCell>
                      <Badge variant={disabled ? "destructive" : "secondary"} className="gap-1">
                        <HugeiconsIcon
                          icon={disabled ? LockKeyIcon : CheckmarkCircle01Icon}
                          strokeWidth={2}
                          className="size-3"
                        />
                        {disabled ? t("statusDisabled") : t("statusActive")}
                      </Badge>
                    </TableCell>
                    <TableCell className="text-sm text-muted-foreground">
                      {new Date(key.created_at).toLocaleDateString()}
                    </TableCell>
                    <TableCell>
                      <div className="flex items-center gap-1">
                        <Tooltip>
                          <TooltipTrigger
                            render={
                              <Button
                                variant="ghost"
                                size="icon-sm"
                                onClick={() => (disabled ? handleEnable(key.id) : handleDisable(key.id))}
                              />
                            }
                          >
                            <HugeiconsIcon
                              icon={disabled ? SquareUnlock01Icon : LockKeyIcon}
                              strokeWidth={2}
                              className={disabled ? "size-4 text-emerald-600" : "size-4"}
                            />
                          </TooltipTrigger>
                          <TooltipContent>{disabled ? t("enableKey") : t("disableKey")}</TooltipContent>
                        </Tooltip>

                        <AlertDialog>
                          <Tooltip>
                            <TooltipTrigger
                              render={
                                <AlertDialogTrigger render={<Button variant="ghost" size="icon-sm" />} />
                              }
                            >
                              <HugeiconsIcon icon={RefreshIcon} strokeWidth={2} className="size-4" />
                            </TooltipTrigger>
                            <TooltipContent>{t("rotateKey")}</TooltipContent>
                          </Tooltip>
                          <AlertDialogContent>
                            <AlertDialogHeader>
                              <AlertDialogTitle>{t("rotateConfirmTitle")}</AlertDialogTitle>
                              <AlertDialogDescription>{t("rotateConfirmDesc")}</AlertDialogDescription>
                            </AlertDialogHeader>
                            <AlertDialogFooter>
                              <AlertDialogCancel>{tc("cancel")}</AlertDialogCancel>
                              <AlertDialogAction onClick={() => handleRotate(key.id)}>
                                {t("rotateConfirm")}
                              </AlertDialogAction>
                            </AlertDialogFooter>
                          </AlertDialogContent>
                        </AlertDialog>

                        <AlertDialog>
                          <Tooltip>
                            <TooltipTrigger
                              render={
                                <AlertDialogTrigger render={<Button variant="ghost" size="icon-sm" />} />
                              }
                            >
                              <HugeiconsIcon icon={Delete02Icon} strokeWidth={2} className="size-4 text-destructive" />
                            </TooltipTrigger>
                            <TooltipContent>{t("deleteKey")}</TooltipContent>
                          </Tooltip>
                          <AlertDialogContent>
                            <AlertDialogHeader>
                              <AlertDialogTitle>{t("deleteConfirmTitle")}</AlertDialogTitle>
                              <AlertDialogDescription>{t("deleteConfirmDesc")}</AlertDialogDescription>
                            </AlertDialogHeader>
                            <AlertDialogFooter>
                              <AlertDialogCancel>{tc("cancel")}</AlertDialogCancel>
                              <AlertDialogAction
                                variant="destructive"
                                onClick={() => handleDelete(key.id)}
                              >
                                {t("deleteConfirm")}
                              </AlertDialogAction>
                            </AlertDialogFooter>
                          </AlertDialogContent>
                        </AlertDialog>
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

      <Dialog open={!!revealKey} onOpenChange={(o) => { if (!o) setRevealKey(null) }}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>{revealKey?.rotated ? t("keyRotated") : t("newKey")}</DialogTitle>
            <DialogDescription>
              {t("revealDesc")}
              {revealKey?.rotated ? t("oldKeyRevoked") : ""}
            </DialogDescription>
          </DialogHeader>
          <KeyReveal plain={revealKey?.plain || ""} copiedLabel={t("copied")} />
          <DialogFooter>
            <Button onClick={() => setRevealKey(null)}>{t("done")}</Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  )
}

function KeyReveal({ plain, copiedLabel }: { plain: string; copiedLabel: string }) {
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
          toast.success(copiedLabel)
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

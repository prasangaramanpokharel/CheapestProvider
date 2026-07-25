"use client"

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
import { EmptyState } from "@/components/ui/empty-state"
import Image from "next/image"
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
  Edit02Icon,
} from "@hugeicons/core-free-icons"
import type { ApiKey } from "@/services/types"
import { createKey, updateKey, deleteKey, rotateKey, disableKey, enableKey } from "@/services/api-keys/api-keys"
import { useApiKeys } from "@/hooks/use-api-keys"
import { ApiError } from "@/services/http"
import { formatMoney, formatCost } from "@/lib/utils"

export function ApiKeysPage() {
  const t = useTranslations("apiKeys")
  const tc = useTranslations("common")
  const { keys, isLoading: loading, refresh } = useApiKeys()
  const [creating, setCreating] = useState(false)
  const [newKeyName, setNewKeyName] = useState("")
  const [newKeyType, setNewKeyType] = useState<string>("personal")
  const [newKeySpendLimit, setNewKeySpendLimit] = useState("")
  const [newKeyExpiry, setNewKeyExpiry] = useState("")
  const [newKeyResult, setNewKeyResult] = useState<ApiKey | null>(null)
  const [open, setOpen] = useState(false)
  const [revealKey, setRevealKey] = useState<{ plain: string; rotated: boolean } | null>(null)
  // Key currently being edited for its spend limit, plus the draft value.
  const [editKey, setEditKey] = useState<ApiKey | null>(null)
  const [editLimit, setEditLimit] = useState("")
  const [savingLimit, setSavingLimit] = useState(false)

  const token = typeof window !== "undefined" ? localStorage.getItem("access_token") || "" : ""

  async function handleCreate() {
    if (!token) return
    setCreating(true)
    try {
      const limit = parseFloat(newKeySpendLimit)
      const spendLimit = newKeySpendLimit.trim() !== "" && !isNaN(limit) && limit > 0 ? limit : undefined
      // A date-only input yields YYYY-MM-DD; expire at end of that day, sent as RFC3339 UTC.
      const expiresAt = newKeyExpiry.trim() !== "" ? new Date(`${newKeyExpiry}T23:59:59`).toISOString() : undefined
      const key = await createKey(token, newKeyName || undefined, newKeyType, spendLimit, expiresAt)
      setNewKeyResult(key)
      toast.success(t("keyCreatedToast"))
      await refresh()
    } catch (err) {
      if (err instanceof ApiError) toast.error(err.message)
    } finally {
      setCreating(false)
    }
  }

  async function handleSaveLimit() {
    if (!token || !editKey) return
    setSavingLimit(true)
    try {
      const raw = editLimit.trim()
      const parsed = parseFloat(raw)
      // Blank clears the cap (null); a positive number sets it.
      const spend_limit = raw === "" ? null : parsed
      if (raw !== "" && (isNaN(parsed) || parsed < 0)) {
        toast.error(t("spendLimitInvalid"))
        setSavingLimit(false)
        return
      }
      await updateKey(token, editKey.id, { spend_limit })
      toast.success(t("spendLimitSaved"))
      setEditKey(null)
      await refresh()
    } catch (err) {
      if (err instanceof ApiError) toast.error(err.message)
    } finally {
      setSavingLimit(false)
    }
  }

  async function handleDelete(id: string) {
    if (!token) return
    try {
      await deleteKey(token, id)
      toast.success(t("keyDeleted"))
      await refresh()
    } catch (err) {
      if (err instanceof ApiError) toast.error(err.message)
    }
  }

  async function handleRotate(id: string) {
    if (!token) return
    try {
      const key = await rotateKey(token, id)
      if (key.plain) setRevealKey({ plain: key.plain, rotated: true })
      await refresh()
    } catch (err) {
      if (err instanceof ApiError) toast.error(err.message)
    }
  }

  async function handleDisable(id: string) {
    if (!token) return
    try {
      await disableKey(token, id)
      toast.success(t("keyDisabled"))
      await refresh()
    } catch (err) {
      if (err instanceof ApiError) toast.error(err.message)
    }
  }

  async function handleEnable(id: string) {
    if (!token) return
    try {
      await enableKey(token, id)
      toast.success(t("keyEnabled"))
      await refresh()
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
        <Dialog open={open} onOpenChange={(o) => { setOpen(o); if (o) setNewKeyResult(null) }}>
          <DialogTrigger render={<Button />}>
            <HugeiconsIcon icon={Add01Icon} strokeWidth={2} className="mr-2 size-4" />
            {t("createKey")}
          </DialogTrigger>
          <DialogContent>
            {newKeyResult ? (
              <>
                <div className="flex justify-center pt-2">
                  <Image src="/images/api/sucess.png" alt="Success" width={96} height={96} className="size-24 object-contain" />
                </div>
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
                  <Button onClick={() => { setNewKeyResult(null); setOpen(false); setNewKeyName(""); setNewKeySpendLimit(""); setNewKeyExpiry("") }}>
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
                  <div className="space-y-2">
                    <label className="text-sm font-medium">{t("spendLimit")}</label>
                    <Input
                      type="number"
                      min="0"
                      step="0.01"
                      inputMode="decimal"
                      placeholder={t("spendLimitPlaceholder")}
                      value={newKeySpendLimit}
                      onChange={(e) => setNewKeySpendLimit(e.target.value)}
                    />
                    <p className="text-xs text-muted-foreground">{t("spendLimitHint")}</p>
                  </div>
                  <div className="space-y-2">
                    <label className="text-sm font-medium">{t("expiresAt")}</label>
                    <Input
                      type="date"
                      value={newKeyExpiry}
                      onChange={(e) => setNewKeyExpiry(e.target.value)}
                    />
                    <p className="text-xs text-muted-foreground">{t("expiresAtHint")}</p>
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
            <EmptyState
              illustration="apiKeys"
              title={t("noKeys")}
              description={t("noKeysHint")}
              className="py-12"
              action={
                <Button onClick={() => setOpen(true)}>
                  <HugeiconsIcon icon={Add01Icon} strokeWidth={2} className="mr-2 size-4" />
                  {t("createKey")}
                </Button>
              }
            />
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>{t("colName")}</TableHead>
                  <TableHead>{t("colPrefix")}</TableHead>
                  <TableHead>{t("colType")}</TableHead>
                  <TableHead className="text-right">{t("colSpend")}</TableHead>
                  <TableHead>{t("colStatus")}</TableHead>
                  <TableHead>{t("colExpires")}</TableHead>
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
                    <TableCell className="text-right font-mono text-xs tabular-nums whitespace-nowrap">
                      <span>${formatCost(key.spent ?? 0)}</span>
                      {key.spend_limit != null ? (
                        <span className="text-muted-foreground"> / {formatMoney(key.spend_limit, "USD")}</span>
                      ) : (
                        <span className="text-muted-foreground"> / {t("unlimited")}</span>
                      )}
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
                      {key.expires_at ? (
                        <span className={new Date(key.expires_at) < new Date() ? "text-destructive" : undefined}>
                          {new Date(key.expires_at).toLocaleDateString()}
                        </span>
                      ) : (
                        t("noExpiry")
                      )}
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
                                onClick={() => {
                                  setEditKey(key)
                                  setEditLimit(key.spend_limit != null ? String(key.spend_limit) : "")
                                }}
                              />
                            }
                          >
                            <HugeiconsIcon icon={Edit02Icon} strokeWidth={2} className="size-4" />
                          </TooltipTrigger>
                          <TooltipContent>{t("editLimit")}</TooltipContent>
                        </Tooltip>

                        {disabled ? (
                          <Tooltip>
                            <TooltipTrigger
                              render={
                                <Button
                                  variant="ghost"
                                  size="icon-sm"
                                  onClick={() => handleEnable(key.id)}
                                />
                              }
                            >
                              <HugeiconsIcon
                                icon={SquareUnlock01Icon}
                                strokeWidth={2}
                                className="size-4 text-primary"
                              />
                            </TooltipTrigger>
                            <TooltipContent>{t("enableKey")}</TooltipContent>
                          </Tooltip>
                        ) : (
                          <AlertDialog>
                            <Tooltip>
                              <TooltipTrigger
                                render={
                                  <AlertDialogTrigger render={<Button variant="ghost" size="icon-sm" />} />
                                }
                              >
                                <HugeiconsIcon icon={LockKeyIcon} strokeWidth={2} className="size-4" />
                              </TooltipTrigger>
                              <TooltipContent>{t("disableKey")}</TooltipContent>
                            </Tooltip>
                            <AlertDialogContent>
                              <AlertDialogHeader>
                                <AlertDialogTitle>{t("disableConfirmTitle")}</AlertDialogTitle>
                                <AlertDialogDescription>{t("disableConfirmDesc")}</AlertDialogDescription>
                              </AlertDialogHeader>
                              <AlertDialogFooter>
                                <AlertDialogCancel>{tc("cancel")}</AlertDialogCancel>
                                <AlertDialogAction variant="destructive" onClick={() => handleDisable(key.id)}>
                                  {t("disableConfirm")}
                                </AlertDialogAction>
                              </AlertDialogFooter>
                            </AlertDialogContent>
                          </AlertDialog>
                        )}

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

      <Dialog open={!!editKey} onOpenChange={(o) => { if (!o) setEditKey(null) }}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>{t("editLimit")}</DialogTitle>
            <DialogDescription>{t("spendLimitHint")}</DialogDescription>
          </DialogHeader>
          <div className="space-y-2 py-2">
            <label className="text-sm font-medium">{t("spendLimit")}</label>
            <Input
              type="number"
              min="0"
              step="0.01"
              inputMode="decimal"
              placeholder={t("spendLimitPlaceholder")}
              value={editLimit}
              onChange={(e) => setEditLimit(e.target.value)}
            />
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setEditKey(null)}>{tc("cancel")}</Button>
            <Button onClick={handleSaveLimit} disabled={savingLimit}>
              {savingLimit ? tc("saving") : tc("save")}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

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

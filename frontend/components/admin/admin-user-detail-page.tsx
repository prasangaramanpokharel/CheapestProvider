"use client"

import * as React from "react"
import { useState } from "react"
import useSWR from "swr"
import { authKey } from "@/hooks/swr-keys"
import Link from "next/link"
import { useParams, useRouter } from "next/navigation"
import { useTranslations } from "next-intl"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { Input } from "@/components/ui/input"
import { Button } from "@/components/ui/button"
import { ButtonGroup } from "@/components/ui/button-group"
import { Badge } from "@/components/ui/badge"
import { Skeleton } from "@/components/ui/skeleton"
import { Avatar, AvatarFallback } from "@/components/ui/avatar"
import { toast } from "sonner"
import { HugeiconsIcon } from "@hugeicons/react"
import {
  ArrowLeft01Icon,
  ShieldIcon,
  Wallet02Icon,
  ChartBarLineIcon,
  ApiIcon,
  Clock01Icon,
  UserBlock01Icon,
  CheckmarkCircle02Icon,
} from "@hugeicons/core-free-icons"
import type { UsageLog } from "@/services/types"
import {
  getUser,
  getUserTransactions,
  updateUser,
  assignRole,
  revokeRole,
  grantCredit,
} from "@/services/admin/users"
import { ApiError } from "@/services/http"
import {
  formatBalance,
  formatCost,
  formatTokens,
  formatLatency,
  formatTime,
} from "@/lib/utils"

import { getToken } from "@/services/token"

export function AdminUserDetailPage() {
  const params = useParams<{ id: string }>()
  const router = useRouter()
  const t = useTranslations("admin.userDetail")
  const tc = useTranslations("common")
  const tt = useTranslations("table")
  const id = params.id
  const [amount, setAmount] = useState("")
  const [granting, setGranting] = useState(false)

  const token = getToken()

  const { data: detail, isLoading: detailLoading, mutate: mutateDetail } = useSWR(
    authKey(token, "admin:user", id),
    () => getUser(token!, id),
    { dedupingInterval: 5_000 },
  )
  const { data: txRes, isLoading: txnsLoading, mutate: mutateTxns } = useSWR(
    authKey(token, "admin:user", id, "txns"),
    () => getUserTransactions(token!, id, 20),
    { dedupingInterval: 5_000, keepPreviousData: true },
  )
  const txns = txRes?.data ?? []
  const loading = detailLoading || txnsLoading

  async function reload() {
    await Promise.all([mutateDetail(), mutateTxns()])
  }

  async function handleGrant() {
    const num = Number(amount)
    if (!token || !num) {
      toast.error(t("enterAmount"))
      return
    }
    setGranting(true)
    try {
      await grantCredit(token, id, num)
      toast.success(num > 0 ? t("granted", { n: num }) : t("debited", { n: -num }))
      setAmount("")
      await reload()
    } catch (err) {
      if (err instanceof ApiError) toast.error(err.message)
    } finally {
      setGranting(false)
    }
  }

  async function toggleAdmin(isAdmin: boolean) {
    if (!token) return
    try {
      if (isAdmin) await revokeRole(token, id, "admin")
      else await assignRole(token, id, "admin")
      toast.success(isAdmin ? t("adminRevoked") : t("adminGranted"))
      await reload()
    } catch (err) {
      if (err instanceof ApiError) toast.error(err.message)
    }
  }

  async function toggleStatus(active: boolean) {
    if (!token) return
    try {
      await updateUser(token, id, active ? "suspended" : "active")
      toast.success(active ? t("userSuspended") : t("userActivated"))
      await reload()
    } catch (err) {
      if (err instanceof ApiError) toast.error(err.message)
    }
  }

  if (loading) {
    return (
      <div className="space-y-6">
        <Skeleton className="h-8 w-48" />
        <div className="grid gap-4 md:grid-cols-4">
          {[1, 2, 3, 4].map((i) => (
            <Skeleton key={i} className="h-24 w-full" />
          ))}
        </div>
        <Skeleton className="h-64 w-full" />
      </div>
    )
  }

  if (!detail) {
    return (
      <div className="flex flex-col items-center justify-center py-16 text-center">
        <p className="text-lg font-medium text-muted-foreground">{t("userNotFound")}</p>
        <Button variant="outline" className="mt-4" onClick={() => router.push("/admin/users")}>
          {t("backToUsers")}
        </Button>
      </div>
    )
  }

  const u = detail.user
  const isAdmin = u.roles?.includes("admin") ?? false
  const active = u.status === "active"

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center gap-3">
        <Button variant="ghost" size="icon-sm" nativeButton={false} render={<Link href="/admin/users" />}>
          <HugeiconsIcon icon={ArrowLeft01Icon} strokeWidth={2} className="size-4" />
        </Button>
        <Avatar className="size-12">
          <AvatarFallback className="text-lg">
            {u.name?.charAt(0)?.toUpperCase() || u.email.charAt(0).toUpperCase()}
          </AvatarFallback>
        </Avatar>
        <div className="min-w-0 flex-1">
          <div className="flex items-center gap-2">
            <h2 className="truncate text-2xl font-bold tracking-tight">{u.name || t("unnamed")}</h2>
            <Badge variant={active ? "default" : "destructive"} className="capitalize">
              {u.status}
            </Badge>
            {isAdmin && (
              <Badge variant="secondary" className="flex items-center gap-1">
                <HugeiconsIcon icon={ShieldIcon} strokeWidth={2} className="size-3" />
                admin
              </Badge>
            )}
          </div>
          <p className="truncate text-sm text-muted-foreground">{u.email}</p>
        </div>
        {/* Primary account actions live at the top-right as a single grouped
            control, so admins act on the user without scrolling to a card. */}
        <ButtonGroup>
          <Button variant="outline" onClick={() => toggleAdmin(isAdmin)}>
            <HugeiconsIcon icon={ShieldIcon} strokeWidth={2} className="size-4" />
            {isAdmin ? t("revokeAdmin") : t("grantAdmin")}
          </Button>
          <Button
            variant="outline"
            className={active ? "text-destructive hover:text-destructive" : ""}
            onClick={() => toggleStatus(active)}
          >
            <HugeiconsIcon icon={active ? UserBlock01Icon : CheckmarkCircle02Icon} strokeWidth={2} className="size-4" />
            {active ? t("suspend") : t("activate")}
          </Button>
        </ButtonGroup>
      </div>

      <div className="grid gap-4 md:grid-cols-4">
        <StatCard
          label={t("balance")}
          value={`$${formatBalance(detail.wallet?.balance)}`}
          icon={Wallet02Icon}
          mono
        />
        <StatCard
          label={t("requests")}
          value={formatTokens(detail.usage?.requests)}
          icon={ChartBarLineIcon}
        />
        <StatCard
          label={t("spent")}
          value={`$${formatCost(detail.usage?.credits_spent)}`}
          icon={Wallet02Icon}
          mono
        />
        <StatCard
          label={t("activeKeys")}
          value={String(detail.active_api_keys ?? 0)}
          icon={ApiIcon}
        />
      </div>

      <Card>
        <CardHeader>
          <CardTitle className="text-lg">{t("accountReferrals")}</CardTitle>
        </CardHeader>
        <CardContent className="grid gap-x-4 gap-y-3 text-sm sm:grid-cols-2 lg:grid-cols-4">
          <InfoRow label={t("userId")} value={u.id} mono />
          <InfoRow label={t("joined")} value={formatTime(u.created_at)} />
          <InfoRow label={t("referralCode")} value={u.referral_code || "—"} mono />
          <InfoRow
            label={t("referredBy")}
            value={detail.referral?.referred_by_email || t("organic")}
          />
          <InfoRow
            label={t("friendsReferred")}
            value={String(detail.referral?.friends_referred ?? 0)}
          />
          <InfoRow
            label={t("referralCredits")}
            value={`$${formatCost(detail.referral?.credits_earned)}`}
            mono
          />
          <InfoRow
            label={t("lifetimeEarned")}
            value={`$${formatCost(detail.wallet?.lifetime_earned)}`}
            mono
          />
          <InfoRow
            label={t("lifetimeSpent")}
            value={`$${formatCost(detail.wallet?.lifetime_spent)}`}
            mono
          />
        </CardContent>
      </Card>

      <div className="grid gap-6 lg:grid-cols-2">
        <Card>
          <CardHeader>
            <CardTitle className="text-lg">{t("controls")}</CardTitle>
          </CardHeader>
          <CardContent className="space-y-4">
            <div>
              <p className="mb-2 text-sm font-medium">{t("adjustCredits")}</p>
              <div className="flex items-center gap-2">
                <Input
                  type="number"
                  placeholder={t("amountPlaceholder")}
                  value={amount}
                  onChange={(e) => setAmount(e.target.value)}
                  className="flex-1"
                />
                <Button onClick={handleGrant} disabled={granting}>
                  {granting ? "…" : t("apply")}
                </Button>
              </div>
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle className="text-lg">{t("recentTransactions")}</CardTitle>
          </CardHeader>
          <CardContent className="p-0">
            {txns.length === 0 ? (
              <p className="px-6 py-8 text-center text-sm text-muted-foreground">
                {t("noTransactions")}
              </p>
            ) : (
              <div className="max-h-80 overflow-auto">
                <Table>
                  <TableHeader>
                    <TableRow>
                      <TableHead>{tc("type")}</TableHead>
                      <TableHead className="text-right">{tc("amount")}</TableHead>
                      <TableHead className="text-right">{tt("balance")}</TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {txns.map((tx) => (
                      <TableRow key={tx.id}>
                        <TableCell className="capitalize">
                          {tx.transaction_type.replace("_", " ")}
                        </TableCell>
                        <TableCell
                          className={`text-right font-mono tabular-nums ${tx.amount < 0 ? "text-destructive" : "text-primary"}`}
                        >
                          {tx.amount > 0 ? "+" : ""}
                          {formatCost(tx.amount)}
                        </TableCell>
                        <TableCell className="text-right font-mono tabular-nums text-muted-foreground">
                          ${formatCost(tx.balance_after)}
                        </TableCell>
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>
              </div>
            )}
          </CardContent>
        </Card>
      </div>

      <Card>
        <CardHeader>
          <CardTitle className="text-lg">{t("recentRequests")}</CardTitle>
        </CardHeader>
        <CardContent className="p-0">
          {detail.recent_requests.length === 0 ? (
            <p className="px-6 py-8 text-center text-sm text-muted-foreground">{t("noRequests")}</p>
          ) : (
            <div className="overflow-x-auto">
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead>{tt("time")}</TableHead>
                    <TableHead>{tt("model")}</TableHead>
                    <TableHead className="text-right">{tt("tokens")}</TableHead>
                    <TableHead className="text-right">{tt("cost")}</TableHead>
                    <TableHead className="text-right">{tt("latency")}</TableHead>
                    <TableHead className="text-right">{tc("status")}</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {detail.recent_requests.map((r: UsageLog) => (
                    <TableRow key={r.id}>
                      <TableCell className="font-mono text-xs text-muted-foreground">
                        <span className="flex items-center gap-1.5">
                          <HugeiconsIcon icon={Clock01Icon} strokeWidth={2} className="size-3.5" />
                          {formatTime(r.created_at)}
                        </span>
                      </TableCell>
                      <TableCell className="font-medium">{r.model ?? tt("unknown")}</TableCell>
                      <TableCell className="text-right font-mono text-xs tabular-nums">
                        {formatTokens(r.total_tokens)}
                      </TableCell>
                      <TableCell className="text-right font-mono text-xs tabular-nums">
                        ${formatCost(r.credits_charged)}
                      </TableCell>
                      <TableCell className="text-right font-mono text-xs tabular-nums text-muted-foreground">
                        {r.latency_ms ? formatLatency(r.latency_ms) : "—"}
                      </TableCell>
                      <TableCell className="text-right">
                        <Badge
                          variant={r.request_status === "success" ? "default" : "destructive"}
                          className="text-[10px]"
                        >
                          {r.request_status}
                        </Badge>
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            </div>
          )}
        </CardContent>
      </Card>
    </div>
  )
}

function InfoRow({
  label,
  value,
  mono,
}: {
  label: string
  value: string
  mono?: boolean
}) {
  return (
    <div className="flex flex-col gap-0.5">
      <span className="text-xs text-muted-foreground">{label}</span>
      <span className={`truncate font-medium ${mono ? "font-mono text-xs tabular-nums" : ""}`}>
        {value}
      </span>
    </div>
  )
}

function StatCard({
  label,
  value,
  icon,
  mono,
}: {
  label: string
  value: string
  icon: React.ComponentProps<typeof HugeiconsIcon>["icon"]
  mono?: boolean
}) {
  return (
    <Card>
      <CardHeader className="flex flex-row items-center justify-between pb-2">
        <CardTitle className="text-sm font-medium text-muted-foreground">{label}</CardTitle>
        <HugeiconsIcon icon={icon} strokeWidth={1.5} className="size-4 text-muted-foreground/80" />
      </CardHeader>
      <CardContent>
        <div className={`text-2xl font-bold ${mono ? "font-mono tabular-nums" : ""}`}>{value}</div>
      </CardContent>
    </Card>
  )
}

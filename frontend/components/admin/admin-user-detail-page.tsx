"use client"

import * as React from "react"
import { useCallback, useEffect, useState } from "react"
import Link from "next/link"
import { useParams, useRouter } from "next/navigation"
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
} from "@hugeicons/core-free-icons"
import type {
  AdminUserDetail,
  Transaction,
  UsageLog,
} from "@/services/types"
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

export function AdminUserDetailPage() {
  const params = useParams<{ id: string }>()
  const router = useRouter()
  const id = params.id
  const [detail, setDetail] = useState<AdminUserDetail | null>(null)
  const [txns, setTxns] = useState<Transaction[]>([])
  const [loading, setLoading] = useState(true)
  const [amount, setAmount] = useState("")
  const [granting, setGranting] = useState(false)

  const token =
    typeof window !== "undefined" ? localStorage.getItem("access_token") || "" : ""

  const load = useCallback(() => {
    if (!token || !id) {
      setLoading(false)
      return
    }
    Promise.all([getUser(token, id), getUserTransactions(token, id, 20)])
      .then(([d, t]) => {
        setDetail(d)
        setTxns(t.data)
      })
      .catch(() => {})
      .finally(() => setLoading(false))
  }, [token, id])

  useEffect(() => {
    load()
  }, [load])

  async function handleGrant() {
    const num = Number(amount)
    if (!num) {
      toast.error("Enter a non-zero amount")
      return
    }
    setGranting(true)
    try {
      await grantCredit(token, id, num)
      toast.success(num > 0 ? `Granted ${num} credits` : `Debited ${-num} credits`)
      setAmount("")
      load()
    } catch (err) {
      if (err instanceof ApiError) toast.error(err.message)
    } finally {
      setGranting(false)
    }
  }

  async function toggleAdmin(isAdmin: boolean) {
    try {
      if (isAdmin) await revokeRole(token, id, "admin")
      else await assignRole(token, id, "admin")
      toast.success(isAdmin ? "Admin revoked" : "Admin granted")
      load()
    } catch (err) {
      if (err instanceof ApiError) toast.error(err.message)
    }
  }

  async function toggleStatus(active: boolean) {
    try {
      await updateUser(token, id, active ? "suspended" : "active")
      toast.success(active ? "User suspended" : "User activated")
      load()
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
        <p className="text-lg font-medium text-muted-foreground">User not found</p>
        <Button variant="outline" className="mt-4" onClick={() => router.push("/admin/users")}>
          Back to users
        </Button>
      </div>
    )
  }

  const u = detail.user
  const isAdmin = u.roles?.includes("admin") ?? false
  const active = u.status === "active"

  return (
    <div className="space-y-6">
      <div className="flex items-center gap-3">
        <Button variant="ghost" size="icon-sm" render={<Link href="/admin/users" />}>
          <HugeiconsIcon icon={ArrowLeft01Icon} strokeWidth={2} className="size-4" />
        </Button>
        <Avatar className="size-12">
          <AvatarFallback className="text-lg">
            {u.name?.charAt(0)?.toUpperCase() || u.email.charAt(0).toUpperCase()}
          </AvatarFallback>
        </Avatar>
        <div className="flex-1">
          <div className="flex items-center gap-2">
            <h2 className="text-2xl font-bold tracking-tight">{u.name || "Unnamed"}</h2>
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
          <p className="text-sm text-muted-foreground">{u.email}</p>
        </div>
      </div>

      <div className="grid gap-4 md:grid-cols-4">
        <StatCard
          label="Balance"
          value={`$${formatBalance(detail.wallet?.balance)}`}
          icon={Wallet02Icon}
          mono
        />
        <StatCard
          label="Requests"
          value={formatTokens(detail.usage?.requests)}
          icon={ChartBarLineIcon}
        />
        <StatCard
          label="Spent"
          value={`$${formatCost(detail.usage?.credits_spent)}`}
          icon={Wallet02Icon}
          mono
        />
        <StatCard
          label="Active Keys"
          value={String(detail.active_api_keys ?? 0)}
          icon={ApiIcon}
        />
      </div>

      <Card>
        <CardHeader>
          <CardTitle className="text-lg">Account & Referrals</CardTitle>
        </CardHeader>
        <CardContent className="grid gap-x-4 gap-y-3 text-sm sm:grid-cols-2 lg:grid-cols-4">
          <InfoRow label="User ID" value={u.id} mono />
          <InfoRow label="Joined" value={formatTime(u.created_at)} />
          <InfoRow label="Referral code" value={u.referral_code || "—"} mono />
          <InfoRow
            label="Referred by"
            value={detail.referral?.referred_by_email || "Organic signup"}
          />
          <InfoRow
            label="Friends referred"
            value={String(detail.referral?.friends_referred ?? 0)}
          />
          <InfoRow
            label="Referral credits"
            value={`$${formatCost(detail.referral?.credits_earned)}`}
            mono
          />
          <InfoRow
            label="Lifetime earned"
            value={`$${formatCost(detail.wallet?.lifetime_earned)}`}
            mono
          />
          <InfoRow
            label="Lifetime spent"
            value={`$${formatCost(detail.wallet?.lifetime_spent)}`}
            mono
          />
        </CardContent>
      </Card>

      <div className="grid gap-6 lg:grid-cols-2">
        <Card>
          <CardHeader>
            <CardTitle className="text-lg">Controls</CardTitle>
          </CardHeader>
          <CardContent className="space-y-4">
            <div>
              <p className="mb-2 text-sm font-medium">Adjust credits</p>
              <div className="flex items-center gap-2">
                <Input
                  type="number"
                  placeholder="Amount (negative to debit)"
                  value={amount}
                  onChange={(e) => setAmount(e.target.value)}
                  className="flex-1"
                />
                <Button onClick={handleGrant} disabled={granting}>
                  {granting ? "…" : "Apply"}
                </Button>
              </div>
            </div>
            <div className="flex flex-wrap gap-2 border-t pt-4">
              <Button size="sm" variant={isAdmin ? "outline" : "default"} onClick={() => toggleAdmin(isAdmin)}>
                {isAdmin ? "Revoke Admin" : "Grant Admin"}
              </Button>
              <Button
                size="sm"
                variant={active ? "destructive" : "default"}
                onClick={() => toggleStatus(active)}
              >
                {active ? "Suspend" : "Activate"}
              </Button>
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle className="text-lg">Recent Transactions</CardTitle>
          </CardHeader>
          <CardContent className="p-0">
            {txns.length === 0 ? (
              <p className="px-6 py-8 text-center text-sm text-muted-foreground">
                No transactions
              </p>
            ) : (
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead>Type</TableHead>
                    <TableHead className="text-right">Amount</TableHead>
                    <TableHead className="text-right">Balance</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {txns.map((t) => (
                    <TableRow key={t.id}>
                      <TableCell className="capitalize">
                        {t.transaction_type.replace("_", " ")}
                      </TableCell>
                      <TableCell
                        className={`text-right font-mono tabular-nums ${t.amount < 0 ? "text-destructive" : "text-green-600"}`}
                      >
                        {t.amount > 0 ? "+" : ""}
                        {formatCost(t.amount)}
                      </TableCell>
                      <TableCell className="text-right font-mono tabular-nums text-muted-foreground">
                        ${formatCost(t.balance_after)}
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            )}
          </CardContent>
        </Card>
      </div>

      <Card>
        <CardHeader>
          <CardTitle className="text-lg">Recent Requests</CardTitle>
        </CardHeader>
        <CardContent className="p-0">
          {detail.recent_requests.length === 0 ? (
            <p className="px-6 py-8 text-center text-sm text-muted-foreground">No requests yet</p>
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Time</TableHead>
                  <TableHead>Model</TableHead>
                  <TableHead className="text-right">Tokens</TableHead>
                  <TableHead className="text-right">Cost</TableHead>
                  <TableHead className="text-right">Latency</TableHead>
                  <TableHead className="text-right">Status</TableHead>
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
                    <TableCell className="font-medium">{r.model ?? "unknown"}</TableCell>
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

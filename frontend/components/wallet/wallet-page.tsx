"use client"

import * as React from "react"
import { useState } from "react"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from "@/components/ui/tooltip"
import { Badge } from "@/components/ui/badge"
import { Skeleton } from "@/components/ui/skeleton"
import { HugeiconsIcon } from "@hugeicons/react"
import {
  Wallet02Icon,
  Coins01Icon,
  ArrowDown02Icon,
  InformationCircleIcon,
} from "@hugeicons/core-free-icons"
import type { Wallet, Transaction } from "@/services/types"
import { getWallet, getTransactions } from "@/services/wallet/wallet"
import { formatBalance, formatUsd, formatCost } from "@/lib/utils"

const typeLabels: Record<string, { label: string; variant: "default" | "secondary" | "outline" | "destructive" }> = {
  deposit: { label: "Deposit", variant: "default" },
  usage: { label: "Usage", variant: "secondary" },
  refund: { label: "Refund", variant: "outline" },
  promotion: { label: "Promotion", variant: "default" },
  adjustment: { label: "Adjustment", variant: "outline" },
  admin_credit: { label: "Admin Credit", variant: "default" },
  admin_debit: { label: "Admin Debit", variant: "destructive" },
  purchase: { label: "Purchase", variant: "default" },
}

export function WalletPage() {
  const [wallet, setWallet] = useState<Wallet | null>(null)
  const [transactions, setTransactions] = useState<Transaction[]>([])
  const [loading, setLoading] = useState(true)

  const token = typeof window !== "undefined" ? localStorage.getItem("access_token") || "" : ""

  React.useEffect(() => {
    if (!token) { setLoading(false); return }
    Promise.all([
      getWallet(token),
      getTransactions(token, 50),
    ])
      .then(([w, t]) => {
        setWallet(w)
        setTransactions(t.data)
      })
      .catch(() => {})
      .finally(() => setLoading(false))
  }, [token])

  if (loading) {
    return (
      <div className="space-y-6">
        <Card>
          <CardHeader><Skeleton className="h-5 w-32" /></CardHeader>
          <CardContent><Skeleton className="h-10 w-40" /></CardContent>
        </Card>
        <Card>
          <CardHeader><Skeleton className="h-5 w-40" /></CardHeader>
          <CardContent><Skeleton className="h-40 w-full" /></CardContent>
        </Card>
      </div>
    )
  }

  return (
    <div className="space-y-6">
      <div>
        <h2 className="text-2xl font-bold tracking-tight">Wallet</h2>
        <p className="text-sm text-muted-foreground">Your credit balance and transaction history</p>
      </div>

      <Card className="overflow-hidden">
        <CardContent className="flex flex-col items-center justify-center gap-2 py-10">
          <div className="flex items-center gap-1.5 text-sm font-medium text-muted-foreground">
            <HugeiconsIcon icon={Wallet02Icon} strokeWidth={2} className="size-4" />
            Available Balance
            <Tooltip>
              <TooltipTrigger>
                <span className="cursor-help"><HugeiconsIcon icon={InformationCircleIcon} strokeWidth={2} className="size-3.5" /></span>
              </TooltipTrigger>
              <TooltipContent>Available credits for API usage. 1 credit = 1 USD. Shown to 8 decimals so per-request costs stay visible.</TooltipContent>
            </Tooltip>
          </div>
          <div className="font-mono text-4xl font-bold tracking-tight tabular-nums sm:text-5xl">
            <span className="text-muted-foreground">$</span>
            {formatBalance(wallet?.balance)}
          </div>
          <p className="text-xs text-muted-foreground">≈ ${formatUsd(wallet?.balance)} USD</p>
        </CardContent>
      </Card>

      <div className="grid gap-4 md:grid-cols-2">
        <Card>
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <CardTitle className="text-sm font-medium text-muted-foreground">Lifetime Earned</CardTitle>
            <HugeiconsIcon icon={Coins01Icon} strokeWidth={1.5} className="size-4 text-muted-foreground/80" />
          </CardHeader>
          <CardContent>
            <div className="font-mono text-2xl font-bold tabular-nums text-green-600">+${formatBalance(wallet?.lifetime_earned)}</div>
          </CardContent>
        </Card>
        <Card>
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <CardTitle className="text-sm font-medium text-muted-foreground">Lifetime Spent</CardTitle>
            <HugeiconsIcon icon={ArrowDown02Icon} strokeWidth={1.5} className="size-4 text-muted-foreground/80" />
          </CardHeader>
          <CardContent>
            <div className="font-mono text-2xl font-bold tabular-nums text-destructive">-${formatBalance(wallet?.lifetime_spent)}</div>
          </CardContent>
        </Card>
      </div>

      <Card>
        <CardHeader>
          <CardTitle className="text-lg">Transaction History</CardTitle>
        </CardHeader>
        <CardContent className="p-0">
          {transactions.length === 0 ? (
            <div className="flex flex-col items-center justify-center py-12 text-center">
              <HugeiconsIcon icon={Coins01Icon} strokeWidth={1} className="size-12 text-muted-foreground/30 mb-4" />
              <p className="text-lg font-medium text-muted-foreground">No transactions yet</p>
            </div>
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Type</TableHead>
                  <TableHead>Description</TableHead>
                  <TableHead>Amount</TableHead>
                  <TableHead>Balance After</TableHead>
                  <TableHead>Date</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {transactions.map((t) => {
                  const info = typeLabels[t.transaction_type] || { label: t.transaction_type, variant: "outline" as const }
                  return (
                    <TableRow key={t.id}>
                      <TableCell>
                        <Badge variant={info.variant} className="capitalize">{info.label}</Badge>
                      </TableCell>
                      <TableCell className="text-sm">{t.description}</TableCell>
                      <TableCell className={`font-mono text-sm font-medium tabular-nums ${t.amount < 0 ? "text-destructive" : "text-green-600"}`}>
                        {t.amount > 0 ? "+" : ""}{formatCost(t.amount)}
                      </TableCell>
                      <TableCell className="font-mono text-sm tabular-nums text-muted-foreground">${formatCost(t.balance_after)}</TableCell>
                      <TableCell className="text-sm text-muted-foreground">{new Date(t.created_at).toLocaleString()}</TableCell>
                    </TableRow>
                  )
                })}
              </TableBody>
            </Table>
          )}
        </CardContent>
      </Card>
    </div>
  )
}

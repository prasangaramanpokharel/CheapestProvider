"use client"

import * as React from "react"
import { useState } from "react"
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
import { cn, formatBalance, formatCost, formatUsd } from "@/lib/utils"

const typeMeta: Record<
  string,
  {
    labelKey: string
    variant: "default" | "secondary" | "outline" | "destructive"
  }
> = {
  deposit: { labelKey: "typeDeposit", variant: "default" },
  usage: { labelKey: "typeUsage", variant: "secondary" },
  refund: { labelKey: "typeRefund", variant: "outline" },
  promotion: { labelKey: "typePromotion", variant: "default" },
  adjustment: { labelKey: "typeAdjustment", variant: "outline" },
  admin_credit: { labelKey: "typeAdminCredit", variant: "default" },
  admin_debit: { labelKey: "typeAdminDebit", variant: "destructive" },
  purchase: { labelKey: "typePurchase", variant: "default" },
}

export function WalletPage() {
  const t = useTranslations("wallet")
  const [wallet, setWallet] = useState<Wallet | null>(null)
  const [transactions, setTransactions] = useState<Transaction[]>([])
  const token = React.useMemo(
    () =>
      typeof window !== "undefined"
        ? localStorage.getItem("access_token") || ""
        : "",
    []
  )
  const [loading, setLoading] = useState(Boolean(token))

  React.useEffect(() => {
    if (!token) return
    Promise.all([getWallet(token), getTransactions(token, 50)])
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
          <CardHeader>
            <Skeleton className="h-5 w-32" />
          </CardHeader>
          <CardContent>
            <Skeleton className="h-10 w-40" />
          </CardContent>
        </Card>
        <Card>
          <CardHeader>
            <Skeleton className="h-5 w-40" />
          </CardHeader>
          <CardContent>
            <Skeleton className="h-40 w-full" />
          </CardContent>
        </Card>
      </div>
    )
  }

  return (
    <div className="space-y-6">
      <div>
        <h2 className="text-2xl font-bold tracking-tight">{t("title")}</h2>
        <p className="text-sm text-muted-foreground">
          {t("subtitle")}
        </p>
      </div>

      <Card className={cn("border border-border shadow-sm")}>
        <CardContent className="flex flex-col items-center justify-center gap-2 py-10 text-center">
          <div className="flex items-center gap-1.5 text-sm font-medium text-muted-foreground">
            <HugeiconsIcon
              icon={Wallet02Icon}
              strokeWidth={2}
              className="size-4"
            />
            {t("availableBalance")}
            <Tooltip>
              <TooltipTrigger>
                <span className="cursor-help">
                  <HugeiconsIcon
                    icon={InformationCircleIcon}
                    strokeWidth={2}
                    className="size-3.5"
                  />
                </span>
              </TooltipTrigger>
              <TooltipContent>
                {t("availableBalanceHint")}
              </TooltipContent>
            </Tooltip>
          </div>
          <div className="font-mono text-4xl font-bold tracking-tight text-primary tabular-nums sm:text-5xl">
            <span className="text-muted-foreground">$</span>
            {formatBalance(wallet?.balance)}
          </div>
          <p className="text-xs text-muted-foreground">
            ≈ ${formatUsd(wallet?.balance)} USD
          </p>
        </CardContent>
      </Card>

      <div className="grid gap-4 md:grid-cols-2">
        <Card className={cn("border border-border shadow-sm")}>
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <CardTitle className="text-sm font-medium text-muted-foreground">
              {t("lifetimeEarned")}
            </CardTitle>
            <HugeiconsIcon
              icon={Coins01Icon}
              strokeWidth={1.5}
              className="size-4 text-muted-foreground/80"
            />
          </CardHeader>
          <CardContent>
            <div className="font-mono text-2xl font-bold text-green-600 tabular-nums dark:text-green-400">
              +${formatBalance(wallet?.lifetime_earned)}
            </div>
          </CardContent>
        </Card>
        <Card className={cn("border border-border shadow-sm")}>
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <CardTitle className="text-sm font-medium text-muted-foreground">
              {t("lifetimeSpent")}
            </CardTitle>
            <HugeiconsIcon
              icon={ArrowDown02Icon}
              strokeWidth={1.5}
              className="size-4 text-muted-foreground/80"
            />
          </CardHeader>
          <CardContent>
            <div className="font-mono text-2xl font-bold text-destructive tabular-nums">
              -${formatBalance(wallet?.lifetime_spent)}
            </div>
          </CardContent>
        </Card>
      </div>

      <Card className={cn("border border-border shadow-sm")}>
        <CardHeader>
          <CardTitle className="text-lg">{t("transactionHistory")}</CardTitle>
        </CardHeader>
        <CardContent className="p-0">
          {transactions.length === 0 ? (
            <div className="flex flex-col items-center justify-center py-12 text-center">
              <HugeiconsIcon
                icon={Coins01Icon}
                strokeWidth={1}
                className="mb-4 size-12 text-muted-foreground/30"
              />
              <p className="text-lg font-medium text-muted-foreground">
                {t("noTransactions")}
              </p>
            </div>
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead className="text-xs tracking-wide text-muted-foreground uppercase">
                    {t("colType")}
                  </TableHead>
                  <TableHead className="text-xs tracking-wide text-muted-foreground uppercase">
                    {t("colDescription")}
                  </TableHead>
                  <TableHead className="text-right text-xs tracking-wide text-muted-foreground uppercase">
                    {t("colAmount")}
                  </TableHead>
                  <TableHead className="text-right text-xs tracking-wide text-muted-foreground uppercase">
                    {t("colBalanceAfter")}
                  </TableHead>
                  <TableHead className="text-right text-xs tracking-wide text-muted-foreground uppercase">
                    {t("colDate")}
                  </TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {transactions.map((tx) => {
                  const info = typeMeta[tx.transaction_type]
                  const label = info ? t(info.labelKey) : tx.transaction_type
                  const variant = info?.variant ?? ("outline" as const)
                  return (
                    <TableRow key={tx.id}>
                      <TableCell>
                        <Badge variant={variant} className="capitalize">
                          {label}
                        </Badge>
                      </TableCell>
                      <TableCell
                        className="max-w-72 truncate text-sm text-foreground"
                        title={tx.description}
                      >
                        {tx.description}
                      </TableCell>
                      <TableCell
                        className={cn(
                          "text-right font-mono text-sm font-medium tabular-nums",
                          tx.amount < 0
                            ? "text-destructive"
                            : "text-green-600 dark:text-green-400"
                        )}
                      >
                        {tx.amount > 0 ? "+" : ""}
                        {formatCost(tx.amount)}
                      </TableCell>
                      <TableCell className="text-right font-mono text-sm text-foreground tabular-nums">
                        ${formatCost(tx.balance_after)}
                      </TableCell>
                      <TableCell className="text-right text-sm text-muted-foreground">
                        {new Date(tx.created_at).toLocaleString()}
                      </TableCell>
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

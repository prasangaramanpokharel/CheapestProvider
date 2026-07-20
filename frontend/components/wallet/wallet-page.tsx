"use client"

import * as React from "react"
import { useTranslations } from "next-intl"
import useSWR from "swr"
import { authKey } from "@/hooks/swr-keys"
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
import { EmptyState } from "@/components/ui/empty-state"
import { HugeiconsIcon } from "@hugeicons/react"
import {
  Wallet02Icon,
  Coins01Icon,
  ArrowDown02Icon,
  InformationCircleIcon,
} from "@hugeicons/core-free-icons"
import { getWallet, getTransactions } from "@/services/wallet/wallet"
import { cn, formatBalance, formatCost, formatUsd, humanize } from "@/lib/utils"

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
  redeem_code: { labelKey: "typeRedeemCode", variant: "default" },
  referral_bonus: { labelKey: "typeReferralBonus", variant: "default" },
}

export function WalletPage() {
  const t = useTranslations("wallet")
  const token = React.useMemo(
    () =>
      typeof window !== "undefined"
        ? localStorage.getItem("access_token") || ""
        : "",
    []
  )

  const { data: wallet, isLoading: loadingWallet } = useSWR(
    authKey(token || null, "wallet"),
    () => getWallet(token),
  )
  const { data: txns, isLoading: loadingTxns } = useSWR(
    authKey(token || null, "wallet:txns"),
    () => getTransactions(token, 20),
  )
  const transactions = txns?.data ?? []
  const loading = loadingWallet || loadingTxns

  if (loading) {
    return (
      <div className="space-y-6">
        <div className="grid gap-4 md:grid-cols-3">
          {[1, 2, 3].map((i) => (
            <Card key={i}>
              <CardHeader className="pb-2">
                <Skeleton className="h-4 w-28" />
              </CardHeader>
              <CardContent>
                <Skeleton className="h-8 w-32" />
              </CardContent>
            </Card>
          ))}
        </div>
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

      <div className="grid gap-4 md:grid-cols-3">
        <Card className="border-primary/30 bg-primary/5">
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <CardTitle className="flex items-center gap-1.5 text-sm font-medium text-muted-foreground">
              {t("availableBalance")}
              <Tooltip>
                <TooltipTrigger className="cursor-help">
                  <HugeiconsIcon icon={InformationCircleIcon} strokeWidth={2} className="size-3.5" />
                </TooltipTrigger>
                <TooltipContent>{t("availableBalanceHint")}</TooltipContent>
              </Tooltip>
            </CardTitle>
            <HugeiconsIcon icon={Wallet02Icon} strokeWidth={1.5} className="size-4 text-primary" />
          </CardHeader>
          <CardContent>
            <Tooltip>
              <TooltipTrigger className="cursor-help font-mono text-2xl font-bold tracking-tight tabular-nums">
                <span className="text-muted-foreground">$</span>
                {formatUsd(wallet?.balance)}
              </TooltipTrigger>
              <TooltipContent>${formatBalance(wallet?.balance)}</TooltipContent>
            </Tooltip>
          </CardContent>
        </Card>
        <Card>
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <CardTitle className="text-sm font-medium text-muted-foreground">
              {t("lifetimeEarned")}
            </CardTitle>
            <HugeiconsIcon icon={Coins01Icon} strokeWidth={1.5} className="size-4 text-muted-foreground/80" />
          </CardHeader>
          <CardContent>
            <Tooltip>
              <TooltipTrigger className="cursor-help font-mono text-2xl font-bold tabular-nums text-primary">
                +${formatUsd(wallet?.lifetime_earned)}
              </TooltipTrigger>
              <TooltipContent>${formatBalance(wallet?.lifetime_earned)}</TooltipContent>
            </Tooltip>
          </CardContent>
        </Card>
        <Card>
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <CardTitle className="text-sm font-medium text-muted-foreground">
              {t("lifetimeSpent")}
            </CardTitle>
            <HugeiconsIcon icon={ArrowDown02Icon} strokeWidth={1.5} className="size-4 text-muted-foreground/80" />
          </CardHeader>
          <CardContent>
            <Tooltip>
              <TooltipTrigger className="cursor-help font-mono text-2xl font-bold tabular-nums text-muted-foreground">
                -${formatUsd(wallet?.lifetime_spent)}
              </TooltipTrigger>
              <TooltipContent>${formatBalance(wallet?.lifetime_spent)}</TooltipContent>
            </Tooltip>
          </CardContent>
        </Card>
      </div>

      <Card>
        <CardHeader>
          <CardTitle className="text-lg">{t("transactionHistory")}</CardTitle>
        </CardHeader>
        <CardContent className="p-0">
          {transactions.length === 0 ? (
            <EmptyState illustration="wallet" title={t("noTransactions")} className="py-12" />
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
                  <TableHead className="text-right text-xs tracking-wide text-muted-foreground uppercase whitespace-nowrap">
                    {t("colAmount")}
                  </TableHead>
                  <TableHead className="text-right text-xs tracking-wide text-muted-foreground uppercase whitespace-nowrap">
                    {t("colBalanceAfter")}
                  </TableHead>
                  <TableHead className="text-right text-xs tracking-wide text-muted-foreground uppercase whitespace-nowrap">
                    {t("colDate")}
                  </TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {transactions.map((tx) => {
                  const info = typeMeta[tx.transaction_type]
                  const label = info ? t(info.labelKey) : humanize(tx.transaction_type)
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
                        {humanize(tx.description)}
                      </TableCell>
                      <TableCell
                        className={cn(
                          "text-right font-mono text-sm font-medium tabular-nums whitespace-nowrap",
                          tx.amount < 0
                            ? "text-muted-foreground"
                            : "text-primary"
                        )}
                      >
                        {tx.amount > 0 ? "+" : ""}
                        {formatCost(tx.amount)}
                      </TableCell>
                      <TableCell className="text-right font-mono text-sm text-foreground tabular-nums whitespace-nowrap">
                        ${formatCost(tx.balance_after)}
                      </TableCell>
                      <TableCell className="text-right text-sm text-muted-foreground whitespace-nowrap">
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

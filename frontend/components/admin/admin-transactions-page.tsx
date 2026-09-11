"use client"

import { useState } from "react"
import useSWR from "swr"
import { Card, CardContent } from "@/components/ui/card"
import { TablePagination } from "@/components/admin/table-pagination"
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table"
import { Badge } from "@/components/ui/badge"
import { Skeleton } from "@/components/ui/skeleton"
import { HugeiconsIcon } from "@hugeicons/react"
import { WalletIcon } from "@hugeicons/core-free-icons"
import { adminListTransactions } from "@/services/admin/records"
import { formatMoney } from "@/lib/utils"
import { authKey } from "@/hooks/swr-keys"
import { getToken } from "@/services/token"
import { useTranslations } from "next-intl"

export function AdminTransactionsPage() {
  const t = useTranslations("admin")
  const token = getToken()
  const [type, setType] = useState("")
  const [offset, setOffset] = useState(0)

  const { data: res, isLoading: loading } = useSWR(
    authKey(token, "admin:transactions", type, offset),
    () => adminListTransactions(token!, { type, offset }),
    {
      keepPreviousData: true,
      dedupingInterval: 5_000,
    },
  )
  const txns = res?.data ?? []
  const total = res?.total ?? 0

  return (
    <div className="space-y-6">
      <div>
        <h2 className="text-2xl font-bold tracking-tight">{t("transactions")}</h2>
        <p className="text-sm text-muted-foreground">{t("transactionsSubtitle")}</p>
      </div>

      <select
        value={type}
        onChange={(e) => { setType(e.target.value); setOffset(0) }}
        className="h-9 w-full max-w-xs rounded-md border bg-transparent px-3 text-sm"
      >
        <option value="">{t("allTypes")}</option>
        {["deposit", "usage", "refund", "adjustment", "referral_bonus", "admin_credit", "admin_debit", "redeem_code"].map((tp) => (
          <option key={tp} value={tp}>{tp}</option>
        ))}
      </select>

      <Card>
        <CardContent className="p-0">
          {loading ? (
            <div className="space-y-3 p-6">
              {[1, 2, 3, 4].map((i) => <Skeleton key={i} className="h-12 w-full" />)}
            </div>
          ) : txns.length === 0 ? (
            <div className="flex flex-col items-center justify-center py-12 text-center">
              <HugeiconsIcon icon={WalletIcon} strokeWidth={1} className="size-12 text-muted-foreground/30 mb-4" />
              <p className="text-lg font-medium text-muted-foreground">{t("noTransactions")}</p>
            </div>
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>{t("colUser")}</TableHead>
                  <TableHead>{t("colType")}</TableHead>
                  <TableHead className="text-right">{t("colAmount")}</TableHead>
                  <TableHead className="text-right">{t("colBalance")}</TableHead>
                  <TableHead>{t("colDescription")}</TableHead>
                  <TableHead>{t("colDate")}</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {txns.map((tx) => (
                  <TableRow key={tx.id}>
                    <TableCell className="text-sm">{tx.user_email}</TableCell>
                    <TableCell><Badge variant="secondary" className="capitalize">{tx.transaction_type.replace(/_/g, " ")}</Badge></TableCell>
                    <TableCell className={`text-right font-medium ${tx.amount < 0 ? "text-destructive" : "text-emerald-600 dark:text-emerald-400"}`}>
                      {tx.amount >= 0 ? "+" : ""}{formatMoney(tx.amount, "USD")}
                    </TableCell>
                    <TableCell className="text-right text-muted-foreground">{formatMoney(tx.balance_after, "USD")}</TableCell>
                    <TableCell className="text-sm text-muted-foreground max-w-xs truncate">{tx.description || "—"}</TableCell>
                    <TableCell className="text-sm text-muted-foreground whitespace-nowrap">{new Date(tx.created_at).toLocaleString()}</TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          )}
        </CardContent>
      </Card>

      <TablePagination
        offset={offset}
        pageSize={50}
        total={total}
        onOffsetChange={setOffset}
        summary={t("totalCount", { count: total })}
        prevLabel={t("prev")}
        nextLabel={t("next")}
      />
    </div>
  )
}

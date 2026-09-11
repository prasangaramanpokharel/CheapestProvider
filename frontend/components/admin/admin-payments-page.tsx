"use client"

import { useState } from "react"
import useSWR from "swr"
import { Card, CardContent } from "@/components/ui/card"
import { TablePagination } from "@/components/admin/table-pagination"
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table"
import { Badge } from "@/components/ui/badge"
import { Skeleton } from "@/components/ui/skeleton"
import { HugeiconsIcon } from "@hugeicons/react"
import { CreditCardIcon } from "@hugeicons/core-free-icons"
import { adminListPayments } from "@/services/admin/payments"
import { formatMoney } from "@/lib/utils"
import { authKey } from "@/hooks/swr-keys"
import { getToken } from "@/services/token"

export function AdminPaymentsPage() {
  const token = getToken()

  const [offset, setOffset] = useState(0)
  const PAGE_SIZE = 50

  const { data: res, isLoading: loading } = useSWR(
    authKey(token, "admin:payments", offset),
    () => adminListPayments(token!, offset, PAGE_SIZE),
    {
      keepPreviousData: true,
      dedupingInterval: 5_000,
    },
  )
  const total = res?.total ?? 0
  const payments = res?.data ?? []

  return (
    <div className="space-y-6">
      <div>
        <h2 className="text-2xl font-bold tracking-tight">Payments</h2>
        <p className="text-sm text-muted-foreground">All platform payments</p>
      </div>

      <Card>
        <CardContent className="p-0">
          {loading ? (
            <div className="space-y-3 p-6">
              {[1, 2, 3, 4].map((i) => <Skeleton key={i} className="h-14 w-full" />)}
            </div>
          ) : payments.length === 0 ? (
            <div className="flex flex-col items-center justify-center py-12 text-center">
              <HugeiconsIcon icon={CreditCardIcon} strokeWidth={1} className="size-12 text-muted-foreground/30 mb-4" />
              <p className="text-lg font-medium text-muted-foreground">No payments found</p>
            </div>
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>User ID</TableHead>
                  <TableHead>Amount</TableHead>
                  <TableHead>Currency</TableHead>
                  <TableHead>Credits</TableHead>
                  <TableHead>Provider</TableHead>
                  <TableHead>Status</TableHead>
                  <TableHead>Date</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {payments.map((p) => (
                  <TableRow key={p.id}>
                    <TableCell className="font-mono text-xs">{p.user_id.slice(0, 8)}…</TableCell>
                    <TableCell className="font-medium">{formatMoney(p.amount, p.currency)}</TableCell>
                    <TableCell className="text-sm text-muted-foreground">{p.currency}</TableCell>
                    <TableCell>{p.credits_awarded}</TableCell>
                    <TableCell className="text-sm text-muted-foreground">{p.provider}</TableCell>
                    <TableCell>
                      <Badge variant={p.status === "completed" ? "default" : p.status === "failed" ? "destructive" : "secondary"} className="capitalize">
                        {p.status}
                      </Badge>
                    </TableCell>
                    <TableCell className="text-sm text-muted-foreground">{new Date(p.created_at).toLocaleDateString()}</TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          )}
        </CardContent>
      </Card>

      <TablePagination
        offset={offset}
        pageSize={PAGE_SIZE}
        total={total}
        onOffsetChange={setOffset}
      />
    </div>
  )
}

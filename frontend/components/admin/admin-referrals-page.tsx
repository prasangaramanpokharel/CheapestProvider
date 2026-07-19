"use client"

import { useState } from "react"
import useSWR from "swr"
import { Card, CardContent } from "@/components/ui/card"
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Skeleton } from "@/components/ui/skeleton"
import { HugeiconsIcon } from "@hugeicons/react"
import { Share08Icon } from "@hugeicons/core-free-icons"
import { adminListReferrals } from "@/services/admin/records"
import { formatMoney } from "@/lib/utils"
import { authKey } from "@/hooks/swr-keys"
import { useTranslations } from "next-intl"

export function AdminReferralsPage() {
  const t = useTranslations("admin")
  const token = typeof window !== "undefined" ? localStorage.getItem("access_token") || "" : ""
  const [offset, setOffset] = useState(0)

  const { data: res, isLoading: loading } = useSWR(
    authKey(token || null, `admin:referrals:${offset}`),
    () => adminListReferrals(token, { offset }),
  )
  const refs = res?.data ?? []
  const total = res?.total ?? 0

  return (
    <div className="space-y-6">
      <div>
        <h2 className="text-2xl font-bold tracking-tight">{t("referrals")}</h2>
        <p className="text-sm text-muted-foreground">{t("referralsSubtitle")}</p>
      </div>

      <Card>
        <CardContent className="p-0">
          {loading ? (
            <div className="space-y-3 p-6">
              {[1, 2, 3, 4].map((i) => <Skeleton key={i} className="h-12 w-full" />)}
            </div>
          ) : refs.length === 0 ? (
            <div className="flex flex-col items-center justify-center py-12 text-center">
              <HugeiconsIcon icon={Share08Icon} strokeWidth={1} className="size-12 text-muted-foreground/30 mb-4" />
              <p className="text-lg font-medium text-muted-foreground">{t("noReferrals")}</p>
            </div>
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>{t("colReferrer")}</TableHead>
                  <TableHead>{t("colReferred")}</TableHead>
                  <TableHead>{t("colStatus")}</TableHead>
                  <TableHead className="text-right">{t("colReward")}</TableHead>
                  <TableHead>{t("colDate")}</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {refs.map((r) => (
                  <TableRow key={r.id}>
                    <TableCell className="text-sm">{r.referrer_email}</TableCell>
                    <TableCell className="text-sm">{r.referred_email}</TableCell>
                    <TableCell>
                      <Badge variant={r.status === "rewarded" ? "default" : "secondary"} className="capitalize">{r.status}</Badge>
                    </TableCell>
                    <TableCell className="text-right">{r.reward_credits > 0 ? formatMoney(r.reward_credits, "USD") : "—"}</TableCell>
                    <TableCell className="text-sm text-muted-foreground whitespace-nowrap">{new Date(r.created_at).toLocaleDateString()}</TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          )}
        </CardContent>
      </Card>

      <div className="flex items-center justify-between text-sm text-muted-foreground">
        <span>{t("totalCount", { count: total })}</span>
        <div className="flex gap-2">
          <Button variant="outline" size="sm" disabled={offset === 0} onClick={() => setOffset(Math.max(0, offset - 50))}>{t("prev")}</Button>
          <Button variant="outline" size="sm" disabled={offset + 50 >= total} onClick={() => setOffset(offset + 50)}>{t("next")}</Button>
        </div>
      </div>
    </div>
  )
}

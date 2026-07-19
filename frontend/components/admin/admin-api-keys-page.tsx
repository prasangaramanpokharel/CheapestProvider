"use client"

import { useState } from "react"
import useSWR from "swr"
import { Card, CardContent } from "@/components/ui/card"
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table"
import { Badge } from "@/components/ui/badge"
import { Input } from "@/components/ui/input"
import { Button } from "@/components/ui/button"
import { Skeleton } from "@/components/ui/skeleton"
import { HugeiconsIcon } from "@hugeicons/react"
import { KeyframeIcon } from "@hugeicons/core-free-icons"
import { adminListApiKeys } from "@/services/admin/records"
import { authKey } from "@/hooks/swr-keys"
import { useTranslations } from "next-intl"

export function AdminApiKeysPage() {
  const t = useTranslations("admin")
  const token = typeof window !== "undefined" ? localStorage.getItem("access_token") || "" : ""
  const [search, setSearch] = useState("")
  const [offset, setOffset] = useState(0)

  const { data: res, isLoading: loading } = useSWR(
    authKey(token || null, `admin:apikeys:${search}:${offset}`),
    () => adminListApiKeys(token, { search, offset }),
  )
  const keys = res?.data ?? []
  const total = res?.total ?? 0

  return (
    <div className="space-y-6">
      <div>
        <h2 className="text-2xl font-bold tracking-tight">{t("apiKeys")}</h2>
        <p className="text-sm text-muted-foreground">{t("apiKeysSubtitle")}</p>
      </div>

      <Input
        placeholder={t("searchKeys")}
        value={search}
        onChange={(e) => { setSearch(e.target.value); setOffset(0) }}
        className="max-w-xs"
      />

      <Card>
        <CardContent className="p-0">
          {loading ? (
            <div className="space-y-3 p-6">
              {[1, 2, 3, 4].map((i) => <Skeleton key={i} className="h-12 w-full" />)}
            </div>
          ) : keys.length === 0 ? (
            <div className="flex flex-col items-center justify-center py-12 text-center">
              <HugeiconsIcon icon={KeyframeIcon} strokeWidth={1} className="size-12 text-muted-foreground/30 mb-4" />
              <p className="text-lg font-medium text-muted-foreground">{t("noKeys")}</p>
            </div>
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>{t("colUser")}</TableHead>
                  <TableHead>{t("colKeyName")}</TableHead>
                  <TableHead>{t("colKeyPrefix")}</TableHead>
                  <TableHead>{t("colType")}</TableHead>
                  <TableHead>{t("colStatus")}</TableHead>
                  <TableHead>{t("colLastUsed")}</TableHead>
                  <TableHead>{t("colDate")}</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {keys.map((k) => (
                  <TableRow key={k.id}>
                    <TableCell className="text-sm">{k.user_email}</TableCell>
                    <TableCell>{k.name || "—"}</TableCell>
                    <TableCell className="font-mono text-xs">{k.key_prefix}…</TableCell>
                    <TableCell className="text-sm text-muted-foreground">{k.type}</TableCell>
                    <TableCell>
                      <Badge variant={k.revoked_at ? "destructive" : "default"}>
                        {k.revoked_at ? t("revoked") : t("active")}
                      </Badge>
                    </TableCell>
                    <TableCell className="text-sm text-muted-foreground whitespace-nowrap">{k.last_used_at ? new Date(k.last_used_at).toLocaleDateString() : "—"}</TableCell>
                    <TableCell className="text-sm text-muted-foreground whitespace-nowrap">{new Date(k.created_at).toLocaleDateString()}</TableCell>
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

"use client"

import useSWR from "swr"
import { Card, CardContent } from "@/components/ui/card"
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table"
import { Badge } from "@/components/ui/badge"
import { Skeleton } from "@/components/ui/skeleton"
import { HugeiconsIcon } from "@hugeicons/react"
import { UserMultipleIcon } from "@hugeicons/core-free-icons"
import { adminListAdmins } from "@/services/admin/records"
import { authKey } from "@/hooks/swr-keys"
import { getToken } from "@/services/token"
import { useTranslations } from "next-intl"

export function AdminAdminsPage() {
  const t = useTranslations("admin")
  const token = getToken()

  const { data: res, isLoading: loading } = useSWR(
    authKey(token, "admin:admins"),
    () => adminListAdmins(token!),
    { dedupingInterval: 10_000 },
  )
  const members = res?.data ?? []

  return (
    <div className="space-y-6">
      <div>
        <h2 className="text-2xl font-bold tracking-tight">{t("admins")}</h2>
        <p className="text-sm text-muted-foreground">{t("adminsSubtitle")}</p>
      </div>

      <Card>
        <CardContent className="p-0">
          {loading ? (
            <div className="space-y-3 p-6">
              {[1, 2, 3].map((i) => <Skeleton key={i} className="h-12 w-full" />)}
            </div>
          ) : members.length === 0 ? (
            <div className="flex flex-col items-center justify-center py-12 text-center">
              <HugeiconsIcon icon={UserMultipleIcon} strokeWidth={1} className="size-12 text-muted-foreground/30 mb-4" />
              <p className="text-lg font-medium text-muted-foreground">{t("noAdmins")}</p>
            </div>
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>{t("colUser")}</TableHead>
                  <TableHead>{t("colName")}</TableHead>
                  <TableHead>{t("colRoles")}</TableHead>
                  <TableHead>{t("colDate")}</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {members.map((m) => (
                  <TableRow key={m.user_id}>
                    <TableCell className="text-sm">{m.email}</TableCell>
                    <TableCell>{m.name || "—"}</TableCell>
                    <TableCell className="flex gap-1">
                      {m.roles.map((r) => <Badge key={r} variant="secondary" className="capitalize">{r}</Badge>)}
                    </TableCell>
                    <TableCell className="text-sm text-muted-foreground whitespace-nowrap">{new Date(m.created_at).toLocaleDateString()}</TableCell>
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

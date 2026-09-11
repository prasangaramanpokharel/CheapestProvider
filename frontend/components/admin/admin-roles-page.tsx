"use client"

import useSWR from "swr"
import { Card, CardContent } from "@/components/ui/card"
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table"
import { Badge } from "@/components/ui/badge"
import { Skeleton } from "@/components/ui/skeleton"
import { HugeiconsIcon } from "@hugeicons/react"
import { ShieldIcon } from "@hugeicons/core-free-icons"
import { adminListRoles } from "@/services/admin/records"
import { authKey } from "@/hooks/swr-keys"
import { getToken } from "@/services/token"
import { useTranslations } from "next-intl"

export function AdminRolesPage() {
  const t = useTranslations("admin")
  const token = getToken()

  const { data: res, isLoading: loading } = useSWR(
    authKey(token, "admin:roles"),
    () => adminListRoles(token!),
    { dedupingInterval: 10_000 },
  )
  const roles = res?.data ?? []

  return (
    <div className="space-y-6">
      <div>
        <h2 className="text-2xl font-bold tracking-tight">{t("roles")}</h2>
        <p className="text-sm text-muted-foreground">{t("rolesSubtitle")}</p>
      </div>

      <Card>
        <CardContent className="p-0">
          {loading ? (
            <div className="space-y-3 p-6">
              {[1, 2].map((i) => <Skeleton key={i} className="h-12 w-full" />)}
            </div>
          ) : roles.length === 0 ? (
            <div className="flex flex-col items-center justify-center py-12 text-center">
              <HugeiconsIcon icon={ShieldIcon} strokeWidth={1} className="size-12 text-muted-foreground/30 mb-4" />
              <p className="text-lg font-medium text-muted-foreground">{t("noRoles")}</p>
            </div>
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>{t("colRole")}</TableHead>
                  <TableHead>{t("colSlug")}</TableHead>
                  <TableHead className="text-right">{t("colMembers")}</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {roles.map((r) => (
                  <TableRow key={r.id || r.slug}>
                    <TableCell className="font-medium capitalize">{r.name}</TableCell>
                    <TableCell><Badge variant="outline" className="font-mono">{r.slug}</Badge></TableCell>
                    <TableCell className="text-right">{r.users}</TableCell>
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

"use client"

import * as React from "react"
import useSWR from "swr"
import { Card, CardContent } from "@/components/ui/card"
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table"
import { Badge } from "@/components/ui/badge"
import { Skeleton } from "@/components/ui/skeleton"
import { HugeiconsIcon } from "@hugeicons/react"
import { CpuIcon, InformationCircleIcon } from "@hugeicons/core-free-icons"
import { getToken } from "@/services/token"
import { authKey } from "@/hooks/swr-keys"
import { adminListProviderSettings } from "@/services/admin/provider-settings"
import { useTranslations } from "next-intl"

export function AdminProviderSettingsPage() {
  const t = useTranslations("admin")
  const token = React.useMemo(() => getToken() || "", [])
  const { data: res, isLoading: loading } = useSWR(
    authKey(token || null, "admin:provider-settings"),
    () => adminListProviderSettings(token),
  )
  const settings = res?.data ?? []

  const kindVariant = (k: string): "default" | "secondary" | "outline" =>
    k === "llm" ? "default" : k === "payment" ? "secondary" : "outline"

  return (
    <div className="space-y-6">
      <div>
        <h2 className="text-2xl font-bold tracking-tight">{t("providerSettings")}</h2>
        <p className="text-sm text-muted-foreground">{t("providerSettingsSubtitle")}</p>
      </div>

      <div className="flex items-start gap-2 rounded-md border border-amber-500/30 bg-amber-500/5 p-3 text-sm">
        <HugeiconsIcon icon={InformationCircleIcon} className="mt-0.5 size-4 shrink-0 text-amber-600 dark:text-amber-400" />
        <p className="text-muted-foreground">{t("providerSettingsNote")}</p>
      </div>

      <Card>
        <CardContent className="p-0">
          {loading ? (
            <div className="space-y-3 p-6">
              {[1, 2, 3, 4].map((i) => <Skeleton key={i} className="h-12 w-full" />)}
            </div>
          ) : settings.length === 0 ? (
            <div className="flex flex-col items-center justify-center py-12 text-center">
              <HugeiconsIcon icon={CpuIcon} strokeWidth={1} className="size-12 text-muted-foreground/30 mb-4" />
              <p className="text-lg font-medium text-muted-foreground">{t("noProviders")}</p>
            </div>
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>{t("colProviderName")}</TableHead>
                  <TableHead>{t("colKind")}</TableHead>
                  <TableHead>{t("colEnvVar")}</TableHead>
                  <TableHead>{t("colKeyPreview")}</TableHead>
                  <TableHead>{t("colConfigured")}</TableHead>
                  <TableHead>{t("colActive")}</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {settings.map((s) => (
                  <TableRow key={`${s.kind}-${s.slug}`}>
                    <TableCell className="font-medium capitalize">{s.name}</TableCell>
                    <TableCell><Badge variant={kindVariant(s.kind)} className="uppercase text-[10px]">{s.kind}</Badge></TableCell>
                    <TableCell className="font-mono text-xs text-muted-foreground">{s.env_var}</TableCell>
                    <TableCell className="font-mono text-xs">{s.key_preview || "—"}</TableCell>
                    <TableCell>
                      <Badge variant={s.configured ? "default" : "outline"}>
                        {s.configured ? t("configuredYes") : t("configuredNo")}
                      </Badge>
                    </TableCell>
                    <TableCell>
                      {s.kind === "llm"
                        ? <span className={s.registered ? "text-emerald-600 dark:text-emerald-400" : "text-muted-foreground"}>
                            {s.registered ? t("registeredYes") : t("registeredNo")}
                          </span>
                        : <span className="text-muted-foreground">—</span>}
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

"use client"

import * as React from "react"
import { useState } from "react"
import useSWR from "swr"
import { useTranslations } from "next-intl"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Button } from "@/components/ui/button"
import { toast } from "sonner"
import { listSettings, updateSettings } from "@/services/admin/settings"
import { ApiError } from "@/services/http"
import { authKey } from "@/hooks/swr-keys"
import { getToken } from "@/services/token"

export function AdminSettingsPage() {
  const t = useTranslations("admin.settingsPage")
  const [settings, setSettings] = useState<Array<{ key: string; value: string; description: string }>>([])
  const [saving, setSaving] = useState(false)
  const token = getToken()

  const { data: res, isLoading: loading } = useSWR(
    authKey(token, "admin:settings"),
    () => listSettings(token!),
    { dedupingInterval: 10_000 },
  )

  React.useEffect(() => {
    // Seed the editable form from the fetched settings.
    // eslint-disable-next-line react-hooks/set-state-in-effect
    if (res?.data) setSettings(res.data)
  }, [res])

  function handleChange(key: string, value: string) {
    setSettings(prev => prev.map(s => s.key === key ? { ...s, value } : s))
  }

  async function handleSave() {
    if (!token) return
    setSaving(true)
    try {
      const data: Record<string, unknown> = {}
      settings.forEach(s => { data[s.key] = s.value })
      await updateSettings(token, data)
      toast.success(t("saved"))
    } catch (err) {
      if (err instanceof ApiError) toast.error(err.message)
    } finally {
      setSaving(false)
    }
  }

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h2 className="text-2xl font-bold tracking-tight">{t("title")}</h2>
          <p className="text-sm text-muted-foreground">{t("subtitle")}</p>
        </div>
        <Button onClick={handleSave} disabled={saving}>
          {saving ? t("saving") : t("save")}
        </Button>
      </div>

      <Card>
        <CardHeader>
          <CardTitle className="text-lg">{t("configuration")}</CardTitle>
        </CardHeader>
        <CardContent>
          {loading ? (
            <div className="space-y-4">
              {[1, 2, 3].map((i) => (
                <div key={i} className="space-y-2">
                  <div className="h-4 w-32 bg-muted rounded animate-pulse" />
                  <div className="h-9 w-full bg-muted rounded animate-pulse" />
                </div>
              ))}
            </div>
          ) : settings.length === 0 ? (
            <p className="text-sm text-muted-foreground text-center py-8">{t("empty")}</p>
          ) : (
            <div className="space-y-6">
              {settings.map((s) => (
                <div key={s.key} className="space-y-2">
                  <Label htmlFor={s.key} className="capitalize">
                    {s.key.replace(/_/g, " ")}
                  </Label>
                  <Input
                    id={s.key}
                    value={s.value}
                    onChange={(e) => handleChange(s.key, e.target.value)}
                  />
                  {s.description && (
                    <p className="text-xs text-muted-foreground">{s.description}</p>
                  )}
                </div>
              ))}
            </div>
          )}
        </CardContent>
      </Card>
    </div>
  )
}

"use client"

import * as React from "react"
import { useState } from "react"
import { useRouter } from "next/navigation"
import { useTranslations } from "next-intl"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Field, FieldGroup, FieldLabel } from "@/components/ui/field"
import { Skeleton } from "@/components/ui/skeleton"
import { Alert, AlertDescription } from "@/components/ui/alert"
import { toast } from "sonner"
import { me, updateProfile, deleteAccount } from "@/services/auth/auth"
import { getReferralOverview } from "@/services/referrals/referrals"
import { ApiError } from "@/services/http"
import type { User } from "@/services/types"

export function ProfilePage() {
  const t = useTranslations("profile")
  const router = useRouter()
  const [user, setUser] = useState<User | null>(null)
  const [referralCode, setReferralCode] = useState("")
  const [loading, setLoading] = useState(true)
  const [saving, setSaving] = useState(false)
  const [name, setName] = useState("")

  const token = typeof window !== "undefined" ? localStorage.getItem("access_token") || "" : ""

  React.useEffect(() => {
    if (!token) { setLoading(false); return }
    Promise.all([
      me(token),
      getReferralOverview(token).catch(() => null),
    ])
      .then(([u, r]) => {
        setUser(u)
        setName(u.name || "")
        if (r) setReferralCode(r.code)
      })
      .catch(() => {})
      .finally(() => setLoading(false))
  }, [token])

  async function handleSave() {
    if (!token) { setLoading(false); return }
    setSaving(true)
    try {
      const updated = await updateProfile(token, name)
      setUser(updated)
      toast.success(t("profileUpdated"))
    } catch (err) {
      if (err instanceof ApiError) toast.error(err.message)
    } finally {
      setSaving(false)
    }
  }

  async function handleDelete() {
    if (!token) { setLoading(false); return }
    if (!window.confirm(t("deleteConfirm"))) return
    try {
      await deleteAccount(token)
      localStorage.removeItem("access_token")
      localStorage.removeItem("refresh_token")
      toast.success(t("accountDeleted"))
      router.push("/login")
    } catch (err) {
      if (err instanceof ApiError) toast.error(err.message)
    }
  }

  if (loading) {
    return (
      <div className="space-y-6">
        <Skeleton className="h-8 w-48" />
        <Skeleton className="h-48 w-full" />
      </div>
    )
  }

  if (!user) {
    return (
      <Alert variant="destructive">
        <AlertDescription>{t("signInRequired")}</AlertDescription>
      </Alert>
    )
  }

  return (
    <div className="space-y-6">
      <div>
        <h2 className="text-2xl font-bold tracking-tight">{t("title")}</h2>
        <p className="text-sm text-muted-foreground">{t("subtitle")}</p>
      </div>

      <Card>
        <CardHeader>
          <CardTitle>{t("accountInfo")}</CardTitle>
          <CardDescription>{t("accountInfoDesc")}</CardDescription>
        </CardHeader>
        <CardContent>
          <FieldGroup className="max-w-md space-y-4">
            <Field>
              <FieldLabel htmlFor="email">{t("email")}</FieldLabel>
              <Input id="email" value={user.email} disabled />
            </Field>
            <Field>
              <FieldLabel htmlFor="name">{t("name")}</FieldLabel>
              <Input
                id="name"
                value={name}
                onChange={(e) => setName(e.target.value)}
                placeholder={t("namePlaceholder")}
              />
            </Field>
            <Field>
              <FieldLabel htmlFor="status">{t("status")}</FieldLabel>
              <Input id="status" value={user.status} disabled />
            </Field>
            {referralCode && (
              <Field>
                <FieldLabel htmlFor="referral">{t("referralCode")}</FieldLabel>
                <Input id="referral" value={referralCode} disabled />
              </Field>
            )}
            <Button onClick={handleSave} disabled={saving}>
              {saving ? t("saving") : t("saveChanges")}
            </Button>
          </FieldGroup>
        </CardContent>
      </Card>

      <Card className="border-destructive">
        <CardHeader>
          <CardTitle className="text-destructive">{t("dangerZone")}</CardTitle>
          <CardDescription>{t("dangerZoneDesc")}</CardDescription>
        </CardHeader>
        <CardContent>
          <Button variant="destructive" onClick={handleDelete}>
            {t("deleteAccount")}
          </Button>
        </CardContent>
      </Card>
    </div>
  )
}

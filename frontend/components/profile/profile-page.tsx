"use client"

import * as React from "react"
import { useState } from "react"
import { useRouter } from "next/navigation"
import { useTranslations } from "next-intl"
import useSWR from "swr"
import { authKey } from "@/hooks/swr-keys"
import { useMe } from "@/hooks/use-me"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Field, FieldGroup, FieldLabel } from "@/components/ui/field"
import { Skeleton } from "@/components/ui/skeleton"
import { Alert, AlertDescription } from "@/components/ui/alert"
import {
  Item,
  ItemContent,
  ItemMedia,
  ItemTitle,
} from "@/components/ui/item"
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
  AlertDialogTrigger,
} from "@/components/ui/alert-dialog"
import { HugeiconsIcon } from "@hugeicons/react"
import { CheckmarkBadge01Icon } from "@hugeicons/core-free-icons"
import { toast } from "sonner"
import { updateProfile, deleteAccount } from "@/services/auth/auth"
import { getReferralOverview } from "@/services/referrals/referrals"
import { ApiError } from "@/services/http"

export function ProfilePage() {
  const t = useTranslations("profile")
  const router = useRouter()
  const { user, isLoading: loadingUser, refresh } = useMe()
  const [saving, setSaving] = useState(false)
  const [name, setName] = useState("")
  const [justSaved, setJustSaved] = useState(false)

  const token = typeof window !== "undefined" ? localStorage.getItem("access_token") || "" : ""

  const { data: referral, isLoading: loadingReferral } = useSWR(
    authKey(token || null, "referrals"),
    () => getReferralOverview(token).catch(() => null),
  )
  const referralCode = referral?.code ?? ""
  const loading = loadingUser || loadingReferral

  // Seed the editable name field from the current user once it loads.
  React.useEffect(() => {
    // eslint-disable-next-line react-hooks/set-state-in-effect
    if (user) setName(user.name || "")
  }, [user])

  async function handleSave() {
    if (!token) return
    setSaving(true)
    try {
      await updateProfile(token, name)
      await refresh()
      setJustSaved(true)
      toast.success(t("profileUpdated"))
    } catch (err) {
      if (err instanceof ApiError) toast.error(err.message)
    } finally {
      setSaving(false)
    }
  }

  async function handleDelete() {
    if (!token) return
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
                onChange={(e) => { setName(e.target.value); setJustSaved(false) }}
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
            {justSaved && (
              <Item variant="outline" size="sm" className="border-primary/30">
                <ItemMedia>
                  <HugeiconsIcon icon={CheckmarkBadge01Icon} strokeWidth={2} className="size-5 text-primary" />
                </ItemMedia>
                <ItemContent>
                  <ItemTitle>{t("profileVerified")}</ItemTitle>
                </ItemContent>
              </Item>
            )}
          </FieldGroup>
        </CardContent>
      </Card>

      <Card className="border-destructive">
        <CardHeader>
          <CardTitle className="text-destructive">{t("dangerZone")}</CardTitle>
          <CardDescription>{t("dangerZoneDesc")}</CardDescription>
        </CardHeader>
        <CardContent>
          <AlertDialog>
            <AlertDialogTrigger render={<Button variant="destructive" />}>
              {t("deleteAccount")}
            </AlertDialogTrigger>
            <AlertDialogContent>
              <AlertDialogHeader>
                <AlertDialogTitle>{t("deleteConfirmTitle")}</AlertDialogTitle>
                <AlertDialogDescription>{t("deleteConfirmDesc")}</AlertDialogDescription>
              </AlertDialogHeader>
              <AlertDialogFooter>
                <AlertDialogCancel>{t("cancel")}</AlertDialogCancel>
                <AlertDialogAction variant="destructive" onClick={handleDelete}>
                  {t("deleteAccount")}
                </AlertDialogAction>
              </AlertDialogFooter>
            </AlertDialogContent>
          </AlertDialog>
        </CardContent>
      </Card>
    </div>
  )
}

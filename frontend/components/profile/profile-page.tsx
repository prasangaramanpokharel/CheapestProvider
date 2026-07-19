"use client"

import * as React from "react"
import { useState } from "react"
import { useRouter } from "next/navigation"
import { useTranslations } from "next-intl"
import useSWR from "swr"
import { authKey } from "@/hooks/swr-keys"
import { useMe } from "@/hooks/use-me"
import { AspectRatio } from "@/components/ui/aspect-ratio"
import { PlanBadge } from "@/components/plan-badge"
import { Badge } from "@/components/ui/badge"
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
      <div className="flex flex-col gap-6">
        <Skeleton className="h-24 w-full" />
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

  const avatar = `https://api.dicebear.com/9.x/personas/svg?seed=${encodeURIComponent(user.email)}`

  return (
    <div className="flex flex-col gap-6">
      <Card>
        <CardContent className="flex items-center gap-4">
          <div className="w-16 shrink-0 sm:w-20">
            <AspectRatio ratio={1}>
              {/* dicebear SVGs are remote-generated; next/image gains nothing here */}
              {/* eslint-disable-next-line @next/next/no-img-element */}
              <img src={avatar} alt="" className="size-full rounded-full bg-muted" />
            </AspectRatio>
          </div>
          <div className="flex min-w-0 flex-1 flex-col gap-1">
            <div className="flex items-center gap-1.5">
              <h2 className="truncate text-xl font-bold tracking-tight">
                {user.name || user.email}
              </h2>
              <PlanBadge plan={user.plan} className="size-4" />
            </div>
            <p className="truncate text-sm text-muted-foreground">{user.email}</p>
            <div className="flex items-center gap-2">
              <Badge variant="outline" className="capitalize">{user.plan || "free"}</Badge>
              <Badge variant="outline" className="capitalize">{user.status}</Badge>
            </div>
          </div>
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>{t("accountInfo")}</CardTitle>
          <CardDescription>{t("accountInfoDesc")}</CardDescription>
        </CardHeader>
        <CardContent>
          <FieldGroup className="flex max-w-md flex-col gap-4">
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
            {referralCode && (
              <Field>
                <FieldLabel htmlFor="referral">{t("referralCode")}</FieldLabel>
                <Input id="referral" value={referralCode} disabled />
              </Field>
            )}
            <AlertDialog>
              <AlertDialogTrigger render={<Button disabled={saving} />}>
                {saving ? t("saving") : t("saveChanges")}
              </AlertDialogTrigger>
              <AlertDialogContent>
                <AlertDialogHeader>
                  <AlertDialogTitle>{t("saveConfirmTitle")}</AlertDialogTitle>
                  <AlertDialogDescription>{t("saveConfirmDesc")}</AlertDialogDescription>
                </AlertDialogHeader>
                <AlertDialogFooter>
                  <AlertDialogCancel>{t("cancel")}</AlertDialogCancel>
                  <AlertDialogAction onClick={handleSave}>
                    {t("saveChanges")}
                  </AlertDialogAction>
                </AlertDialogFooter>
              </AlertDialogContent>
            </AlertDialog>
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

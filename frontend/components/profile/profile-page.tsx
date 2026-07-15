"use client"

import * as React from "react"
import { useState } from "react"
import { useRouter } from "next/navigation"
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
      toast.success("Profile updated")
    } catch (err) {
      if (err instanceof ApiError) toast.error(err.message)
    } finally {
      setSaving(false)
    }
  }

  async function handleDelete() {
    if (!token) { setLoading(false); return }
    if (!window.confirm("Are you sure you want to delete your account? This action cannot be undone.")) return
    try {
      await deleteAccount(token)
      localStorage.removeItem("access_token")
      localStorage.removeItem("refresh_token")
      toast.success("Account deleted")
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
        <AlertDescription>Please sign in to view your profile.</AlertDescription>
      </Alert>
    )
  }

  return (
    <div className="space-y-6">
      <div>
        <h2 className="text-2xl font-bold tracking-tight">Profile</h2>
        <p className="text-sm text-muted-foreground">Manage your account settings</p>
      </div>

      <Card>
        <CardHeader>
          <CardTitle>Account Information</CardTitle>
          <CardDescription>Update your name and view your account details</CardDescription>
        </CardHeader>
        <CardContent>
          <FieldGroup className="max-w-md space-y-4">
            <Field>
              <FieldLabel htmlFor="email">Email</FieldLabel>
              <Input id="email" value={user.email} disabled />
            </Field>
            <Field>
              <FieldLabel htmlFor="name">Name</FieldLabel>
              <Input
                id="name"
                value={name}
                onChange={(e) => setName(e.target.value)}
                placeholder="Your name"
              />
            </Field>
            <Field>
              <FieldLabel htmlFor="status">Status</FieldLabel>
              <Input id="status" value={user.status} disabled />
            </Field>
            {referralCode && (
              <Field>
                <FieldLabel htmlFor="referral">Referral Code</FieldLabel>
                <Input id="referral" value={referralCode} disabled />
              </Field>
            )}
            <Button onClick={handleSave} disabled={saving}>
              {saving ? "Saving..." : "Save Changes"}
            </Button>
          </FieldGroup>
        </CardContent>
      </Card>

      <Card className="border-destructive">
        <CardHeader>
          <CardTitle className="text-destructive">Danger Zone</CardTitle>
          <CardDescription>Permanently delete your account and all associated data</CardDescription>
        </CardHeader>
        <CardContent>
          <Button variant="destructive" onClick={handleDelete}>
            Delete Account
          </Button>
        </CardContent>
      </Card>
    </div>
  )
}

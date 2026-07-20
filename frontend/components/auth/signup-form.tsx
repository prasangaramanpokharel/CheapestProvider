"use client"

import { useState } from "react"
import { useRouter, useSearchParams } from "next/navigation"
import { useTranslations } from "next-intl"
import { toast } from "sonner"
import { HugeiconsIcon } from "@hugeicons/react"
import { ViewIcon, ViewOffIcon } from "@hugeicons/core-free-icons"

import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import {
  Field,
  FieldDescription,
  FieldGroup,
  FieldLabel,
} from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { Checkbox } from "@/components/ui/checkbox"
import { Spinner } from "@/components/ui/spinner"
import { register } from "@/services/auth/auth"
import { neonSignUp } from "@/services/auth/neon"
import { SocialButtons } from "@/components/auth/social-buttons"
import { ApiError } from "@/services/http"

export function SignupForm({ ...props }: React.ComponentProps<"div">) {
  const t = useTranslations("auth")
  const tc = useTranslations("common")
  const router = useRouter()
  const refCode = useSearchParams().get("ref") ?? ""
  const [loading, setLoading] = useState(false)
  const [showPassword, setShowPassword] = useState(false)
  const [showReferral, setShowReferral] = useState(false)
  const [agreed, setAgreed] = useState(false)

  async function onSubmit(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault()
    if (loading) return
    setLoading(true)

    const formData = new FormData(e.currentTarget)
    const email = formData.get("email") as string
    const password = formData.get("password") as string
    const referral_code = formData.get("referral_code") as string
    // Display name is derived from the email local-part (before @); no separate
    // name field to fill in.
    const name = email.split("@")[0]

    try {
      // Neon (Managed Better Auth) owns new credentials; the exchange creates
      // the gateway user + wallet. Falls back to legacy register if Neon is
      // unconfigured or unreachable.
      const res = await neonSignUp(email, password, name, referral_code || undefined)
        .catch((neonErr) =>
          register(email, password, name, referral_code || undefined)
            .catch(() => { throw neonErr })
        )
      localStorage.setItem("access_token", res.access_token)
      localStorage.setItem("refresh_token", res.refresh_token)
      router.push("/")
    } catch (err) {
      if (err instanceof ApiError) {
        toast.error(err.message)
      } else {
        toast.error(tc("error"))
      }
      setLoading(false)
    }
  }

  return (
    <div className="flex flex-col gap-6" {...props}>
      <Card>
        <CardHeader>
          <CardTitle>{t("signupTitle")}</CardTitle>
          <CardDescription>
            {t("signupDesc")}
          </CardDescription>
        </CardHeader>
        <CardContent>
          <form onSubmit={onSubmit}>
            <FieldGroup>
              <Field>
                <FieldLabel htmlFor="email">{t("email")}</FieldLabel>
                <Input
                  id="email"
                  name="email"
                  type="email"
                  placeholder="m@example.com"
                  required
                />
              </Field>
              <Field>
                <FieldLabel htmlFor="password">{t("password")}</FieldLabel>
                <div className="relative">
                  <Input
                    id="password"
                    name="password"
                    type={showPassword ? "text" : "password"}
                    className="pr-10"
                    required
                  />
                  <button
                    type="button"
                    onClick={() => setShowPassword((v) => !v)}
                    aria-label={showPassword ? t("hidePassword") : t("showPassword")}
                    className="absolute inset-y-0 right-0 flex items-center px-3 text-muted-foreground hover:text-foreground"
                  >
                    <HugeiconsIcon icon={showPassword ? ViewOffIcon : ViewIcon} className="size-4" />
                  </button>
                </div>
                <FieldDescription>
                  {t("passwordHint")}
                </FieldDescription>
              </Field>

              <Field>
                <label className="flex items-start gap-2 text-sm">
                  <Checkbox
                    checked={agreed}
                    onCheckedChange={(v) => setAgreed(v === true)}
                    className="mt-0.5"
                    aria-label={t("agreeTerms")}
                  />
                  <span className="text-muted-foreground">
                    {t.rich("agreeTermsRich", {
                      terms: (chunks) => (
                        <a href="/terms" target="_blank" className="underline underline-offset-2 hover:text-foreground">{chunks}</a>
                      ),
                      privacy: (chunks) => (
                        <a href="/privacy" target="_blank" className="underline underline-offset-2 hover:text-foreground">{chunks}</a>
                      ),
                    })}
                  </span>
                </label>
              </Field>

              <Field>
                <Button type="submit" disabled={loading || !agreed} className="w-full">
                  {loading && <Spinner className="size-4" />}
                  {loading ? t("creatingAccount") : t("createAccount")}
                </Button>
                <SocialButtons />

                {refCode !== "" ? (
                  <>
                    {/* Invited via a referral link: apply the code silently — never
                        render it, so it isn't leaked to the invitee. */}
                    <input type="hidden" name="referral_code" value={refCode} />
                    <FieldDescription className="text-center text-emerald-600 dark:text-emerald-400">
                      {t("referralApplied")}
                    </FieldDescription>
                  </>
                ) : showReferral ? (
                  <div>
                    <FieldLabel htmlFor="referral_code">{t("referralCode")}</FieldLabel>
                    <Input id="referral_code" name="referral_code" type="text" placeholder="FRE-..." />
                    <FieldDescription>
                      {t("referralHint")}
                    </FieldDescription>
                  </div>
                ) : (
                  <button
                    type="button"
                    onClick={() => setShowReferral(true)}
                    className="text-center text-sm text-muted-foreground underline underline-offset-2 hover:text-foreground"
                  >
                    {t("haveReferral")}
                  </button>
                )}

                <FieldDescription className="text-center">
                  {t("haveAccount")}{" "}
                  <a href="/login" className="underline underline-offset-2">
                    {t("signIn")}
                  </a>
                </FieldDescription>
              </Field>
            </FieldGroup>
          </form>
        </CardContent>
      </Card>
    </div>
  )
}

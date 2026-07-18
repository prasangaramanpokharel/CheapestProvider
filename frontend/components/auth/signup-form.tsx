"use client"

import { useState } from "react"
import { useRouter, useSearchParams } from "next/navigation"
import { useTranslations } from "next-intl"
import { toast } from "sonner"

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

  async function onSubmit(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault()
    setLoading(true)

    const formData = new FormData(e.currentTarget)
    const name = formData.get("name") as string
    const email = formData.get("email") as string
    const password = formData.get("password") as string
    const referral_code = formData.get("referral_code") as string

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
    } finally {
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
                <FieldLabel htmlFor="name">{t("fullName")}</FieldLabel>
                <Input id="name" name="name" type="text" placeholder="John Doe" required />
              </Field>
              <Field>
                <FieldLabel htmlFor="email">{t("email")}</FieldLabel>
                <Input
                  id="email"
                  name="email"
                  type="email"
                  placeholder="m@example.com"
                  required
                />
                <FieldDescription>
                  {t("emailHint")}
                </FieldDescription>
              </Field>
              <Field>
                <FieldLabel htmlFor="password">{t("password")}</FieldLabel>
                <Input id="password" name="password" type="password" required />
                <FieldDescription>
                  {t("passwordHint")}
                </FieldDescription>
              </Field>
              <Field>
                <FieldLabel htmlFor="referral_code">{t("referralCode")}</FieldLabel>
                <Input id="referral_code" name="referral_code" type="text" placeholder="FRE-..." defaultValue={refCode} />
                <FieldDescription>
                  {t("referralHint")}
                </FieldDescription>
              </Field>
              <Field>
                <Button type="submit" disabled={loading} className="w-full">
                  {loading ? t("creatingAccount") : t("createAccount")}
                </Button>
                <SocialButtons />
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

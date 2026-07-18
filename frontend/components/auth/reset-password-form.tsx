"use client"

import { useState } from "react"
import { useRouter, useSearchParams } from "next/navigation"
import { useTranslations } from "next-intl"
import { toast } from "sonner"

import { cn } from "@/lib/utils"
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
import { resetPassword } from "@/services/auth/auth"
import { ApiError } from "@/services/http"

export function ResetPasswordForm({
  className,
  ...props
}: React.ComponentProps<"div">) {
  const t = useTranslations("auth")
  const tc = useTranslations("common")
  const router = useRouter()
  const token = useSearchParams().get("token") ?? ""
  const [loading, setLoading] = useState(false)

  async function onSubmit(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault()

    const formData = new FormData(e.currentTarget)
    const password = formData.get("password") as string
    const confirm = formData.get("confirm") as string

    if (password !== confirm) {
      toast.error(t("passwordsDontMatch"))
      return
    }

    setLoading(true)
    try {
      await resetPassword(token, password)
      toast.success(t("passwordResetDone"))
      router.push("/login")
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
    <div className={cn("flex flex-col gap-6", className)} {...props}>
      <Card>
        <CardHeader>
          <CardTitle>{t("resetTitle")}</CardTitle>
          <CardDescription>{t("resetDesc")}</CardDescription>
        </CardHeader>
        <CardContent>
          {token ? (
            <form onSubmit={onSubmit}>
              <FieldGroup>
                <Field>
                  <FieldLabel htmlFor="password">{t("newPassword")}</FieldLabel>
                  <Input id="password" name="password" type="password" required />
                  <FieldDescription>{t("passwordHint")}</FieldDescription>
                </Field>
                <Field>
                  <FieldLabel htmlFor="confirm">{t("confirmPassword")}</FieldLabel>
                  <Input id="confirm" name="confirm" type="password" required />
                </Field>
                <Field>
                  <Button type="submit" disabled={loading} className="w-full">
                    {loading ? t("resetting") : t("resetPassword")}
                  </Button>
                </Field>
              </FieldGroup>
            </form>
          ) : (
            <FieldDescription className="text-center">
              {t("resetInvalidLink")}{" "}
              <a href="/forgot-password" className="underline underline-offset-2">
                {t("requestNewLink")}
              </a>
            </FieldDescription>
          )}
        </CardContent>
      </Card>
    </div>
  )
}

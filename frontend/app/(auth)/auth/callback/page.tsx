"use client"

import { useEffect, useRef, useState } from "react"
import { useRouter } from "next/navigation"
import { useTranslations } from "next-intl"
import { Spinner } from "@/components/ui/spinner"
import { Alert, AlertDescription } from "@/components/ui/alert"
import { neonExchange } from "@/services/auth/neon"

// OAuth landing: Neon has set its session cookie by the time we arrive here,
// so mint a Neon JWT and exchange it for gateway tokens.
export default function AuthCallbackPage() {
  const t = useTranslations("auth")
  const router = useRouter()
  const [error, setError] = useState("")
  const ran = useRef(false)

  useEffect(() => {
    if (ran.current) return
    ran.current = true
    neonExchange()
      .then((res) => {
        localStorage.setItem("access_token", res.access_token)
        localStorage.setItem("refresh_token", res.refresh_token)
        router.replace("/")
      })
      .catch((err) => {
        console.error("neon exchange failed:", err)
        setError(err instanceof Error ? err.message : t("googleError"))
      })
  }, [router, t])

  return (
    <div className="flex min-h-svh items-center justify-center p-6">
      {error ? (
        <Alert variant="destructive" className="max-w-sm">
          <AlertDescription>{error}</AlertDescription>
        </Alert>
      ) : (
        <div className="flex items-center gap-3 text-sm text-muted-foreground">
          <Spinner className="size-5" />
          {t("finishingSignIn")}
        </div>
      )}
    </div>
  )
}

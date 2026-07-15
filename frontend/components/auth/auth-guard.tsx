"use client"

import { useEffect, useState } from "react"
import { useRouter } from "next/navigation"

import { getToken } from "@/services/token"
import { me } from "@/services/auth/auth"
import { ApiError } from "@/services/http"
import { Spinner } from "@/components/ui/spinner"

/**
 * Gates protected pages. Without a token → redirect to /login. With `requireAdmin`,
 * it verifies the session via /auth/me and redirects non-admins to /. Renders a
 * spinner until the check resolves, so protected content never flashes.
 */
export function AuthGuard({
  children,
  requireAdmin = false,
}: {
  children: React.ReactNode
  requireAdmin?: boolean
}) {
  const router = useRouter()
  const [ready, setReady] = useState(false)

  useEffect(() => {
    const token = getToken()
    if (!token) {
      router.replace("/login")
      return
    }
    if (!requireAdmin) {
      setReady(true)
      return
    }
    // Admin routes: confirm the session is valid AND has the admin role.
    me(token)
      .then((u) => {
        if (u.roles?.includes("admin")) {
          setReady(true)
        } else {
          router.replace("/")
        }
      })
      .catch((e) => {
        // 401 = stale/invalid token → login; anything else → home.
        router.replace(e instanceof ApiError && e.status === 401 ? "/login" : "/")
      })
  }, [router, requireAdmin])

  if (!ready) {
    return (
      <div className="flex min-h-svh items-center justify-center">
        <Spinner className="size-6" />
      </div>
    )
  }

  return <>{children}</>
}

"use client"

import { authClient } from "@/lib/auth/client"
import { api, invalidate } from "@/services/http"
import type { TokenResponse } from "@/services/types"

// Neon (Managed Better Auth) sign-in flow: authenticate against Neon, mint a
// short-lived Neon JWT, and exchange it for gateway tokens. The gateway
// remains the source of truth for wallets, keys, and roles.
export async function neonExchange(referral_code?: string): Promise<TokenResponse> {
  // On the OAuth return the session cookie isn't set until getSession consumes
  // the neon_auth_session_verifier query param; skipping it makes /token fail.
  const session = await authClient.getSession()
  if (session.error || !session.data?.user) {
    throw new Error(session.error?.message || "No active session after sign-in")
  }
  // Right after an OAuth redirect the JWT endpoint can lag the session cookie by
  // a moment, so retry a few times before giving up.
  const token = await mintToken()
  const res = await api<TokenResponse>("/auth/neon", {
    method: "POST",
    body: JSON.stringify({ token, ...(referral_code ? { referral_code } : {}) }),
  })
  invalidate()
  return res
}

// mintToken fetches the Neon JWT. It first tries the SDK's token() helper, then
// falls back to hitting the same-origin proxy route directly (which forwards the
// session cookie server-side) — retrying briefly to absorb the post-OAuth lag
// between the session cookie landing and the token endpoint being ready.
async function mintToken(): Promise<string> {
  let lastErr = ""
  for (let attempt = 0; attempt < 5; attempt++) {
    const res = await authClient.token()
    if (res.data?.token) return res.data.token
    lastErr = res.error?.message || "Could not fetch auth token"

    // Direct same-origin fetch as a fallback: the proxy attaches the httpOnly
    // session cookie and returns { token } from the upstream Neon endpoint.
    try {
      const r = await fetch("/api/auth/token", { credentials: "include", cache: "no-store" })
      if (r.ok) {
        const body = await r.json().catch(() => null)
        if (body?.token) return body.token as string
        lastErr = `token endpoint ${r.status} with no token`
      } else {
        lastErr = `token endpoint returned ${r.status}`
      }
    } catch (e) {
      lastErr = e instanceof Error ? e.message : lastErr
    }

    console.warn("neon token() attempt failed", { attempt, error: res.error, lastErr })
    await new Promise((resolve) => setTimeout(resolve, 400 * (attempt + 1)))
    await authClient.getSession()
  }
  throw new Error(lastErr)
}

export async function neonSignUp(email: string, password: string, name: string, referral_code?: string) {
  const { error } = await authClient.signUp.email({ email, name, password })
  if (error) throw new Error(error.message || "Could not create account")
  return neonExchange(referral_code)
}

export async function neonSignIn(email: string, password: string) {
  const { error } = await authClient.signIn.email({ email, password })
  if (error) throw new Error(error.message || "Invalid email or password")
  return neonExchange()
}

export async function neonSocial(provider: "google" | "github", callbackURL: string) {
  const { error } = await authClient.signIn.social({ provider, callbackURL })
  if (error) throw new Error(error.message || "Sign-in failed")
}

export function neonSignOut() {
  void authClient.signOut().catch(() => {})
}

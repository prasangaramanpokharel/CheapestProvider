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
  const { data, error } = await authClient.token()
  if (error || !data?.token) {
    throw new Error(error?.message || "Could not fetch auth token")
  }
  const res = await api<TokenResponse>("/auth/neon", {
    method: "POST",
    body: JSON.stringify({ token: data.token, ...(referral_code ? { referral_code } : {}) }),
  })
  invalidate()
  return res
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

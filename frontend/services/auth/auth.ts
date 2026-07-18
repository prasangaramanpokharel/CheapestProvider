import { api, cachedGet, invalidate } from "@/services/http"
import type { TokenResponse, User } from "@/services/types"

export const register = async (email: string, password: string, name?: string, referral_code?: string) => {
  const res = await api<TokenResponse>("/auth/register", {
    method: "POST",
    body: JSON.stringify({ email, password, name, ...(referral_code ? { referral_code } : {}) }),
  })
  invalidate() // new user context: drop every cached response
  return res
}

export const login = async (email: string, password: string) => {
  const res = await api<TokenResponse>("/auth/login", {
    method: "POST",
    body: JSON.stringify({ email, password }),
  })
  invalidate()
  return res
}

export const refresh = (refresh_token: string) =>
  api<TokenResponse>("/auth/refresh", {
    method: "POST",
    body: JSON.stringify({ refresh_token }),
  })

export const forgotPassword = (email: string) =>
  api<{ status: string; detail: string }>("/auth/forgot-password", {
    method: "POST",
    body: JSON.stringify({ email }),
  })

export const resetPassword = (token: string, password: string) =>
  api<{ status: string }>("/auth/reset-password", {
    method: "POST",
    body: JSON.stringify({ token, password }),
  })

export const logout = async (refresh_token: string) => {
  const res = await api<{ status: string }>("/auth/logout", {
    method: "POST",
    body: JSON.stringify({ refresh_token }),
  })
  invalidate()
  return res
}

// Cached + de-duped: the guard, sidebar, and header all ask for the current
// user on every navigation — one network call serves them all.
export const me = (token: string) =>
  cachedGet("me", () => api<User>("/auth/me", { token }), 60_000)

export const updateProfile = async (token: string, name: string) => {
  const user = await api<User>("/auth/profile", {
    method: "PATCH",
    token,
    body: JSON.stringify({ name }),
  })
  invalidate("me")
  return user
}

export const deleteAccount = async (token: string) => {
  const res = await api<{ status: string }>("/auth/account", {
    method: "DELETE",
    token,
  })
  invalidate()
  return res
}

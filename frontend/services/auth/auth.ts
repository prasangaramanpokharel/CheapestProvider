import { api } from "@/services/http"
import type { TokenResponse, User } from "@/services/types"

export const register = (email: string, password: string, name?: string, referral_code?: string) =>
  api<TokenResponse>("/auth/register", {
    method: "POST",
    body: JSON.stringify({ email, password, name, ...(referral_code ? { referral_code } : {}) }),
  })

export const login = (email: string, password: string) =>
  api<TokenResponse>("/auth/login", {
    method: "POST",
    body: JSON.stringify({ email, password }),
  })

export const refresh = (refresh_token: string) =>
  api<TokenResponse>("/auth/refresh", {
    method: "POST",
    body: JSON.stringify({ refresh_token }),
  })

export const logout = (refresh_token: string) =>
  api<{ status: string }>("/auth/logout", {
    method: "POST",
    body: JSON.stringify({ refresh_token }),
  })

export const me = (token: string) => api<User>("/auth/me", { token })

export const updateProfile = (token: string, name: string) =>
  api<User>("/auth/profile", {
    method: "PATCH",
    token,
    body: JSON.stringify({ name }),
  })

export const deleteAccount = (token: string) =>
  api<{ status: string }>("/auth/account", {
    method: "DELETE",
    token,
  })

export const getUser = (token: string) =>
  api<User>("/user", { token })

export const updateUserResource = (token: string, name: string) =>
  api<User>("/user", {
    method: "PATCH",
    token,
    body: JSON.stringify({ name }),
  })

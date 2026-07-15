// Browser access/refresh token store. All services read the token via getToken().

import { invalidate } from "@/services/http"

const ACCESS = "access_token"
const REFRESH = "refresh_token"

export function getToken(): string | null {
  if (typeof window === "undefined") return null
  return window.localStorage.getItem(ACCESS)
}

export function getRefreshToken(): string | null {
  if (typeof window === "undefined") return null
  return window.localStorage.getItem(REFRESH)
}

export function setTokens(access: string, refresh: string): void {
  window.localStorage.setItem(ACCESS, access)
  window.localStorage.setItem(REFRESH, refresh)
}

export function clearTokens(): void {
  window.localStorage.removeItem(ACCESS)
  window.localStorage.removeItem(REFRESH)
  invalidate() // drop all cached per-user data on logout
}

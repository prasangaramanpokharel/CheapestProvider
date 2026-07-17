import { api, cachedGet, invalidate } from "@/services/http"
import type { ApiKey } from "@/services/types"

export const listKeys = (token: string) =>
  cachedGet("api-keys", () => api<{ data: ApiKey[] }>("/api-keys", { token }), 15_000)

export const getKey = (token: string, id: string) =>
  api<ApiKey>(`/api-keys/${id}`, { token })

// mutate wraps a key mutation and drops the cached list so the next
// listKeys() reflects the change.
async function mutate<T>(call: Promise<T>): Promise<T> {
  const res = await call
  invalidate("api-keys")
  return res
}

export const createKey = (token: string, name?: string, type?: string) =>
  mutate(api<ApiKey>("/api-keys", {
    method: "POST",
    token,
    body: JSON.stringify({ name, type }),
  }))

export const updateKey = (token: string, id: string, name: string) =>
  mutate(api<ApiKey>(`/api-keys/${id}`, {
    method: "PATCH",
    token,
    body: JSON.stringify({ name }),
  }))

export const deleteKey = (token: string, id: string) =>
  mutate(api<{ status: string }>(`/api-keys/${id}`, {
    method: "DELETE",
    token,
  }))

export const rotateKey = (token: string, id: string) =>
  mutate(api<ApiKey>(`/api-keys/${id}/rotate`, {
    method: "POST",
    token,
  }))

export const disableKey = (token: string, id: string) =>
  mutate(api<ApiKey>(`/api-keys/${id}/disable`, {
    method: "POST",
    token,
  }))

export const enableKey = (token: string, id: string) =>
  mutate(api<ApiKey>(`/api-keys/${id}/enable`, {
    method: "POST",
    token,
  }))

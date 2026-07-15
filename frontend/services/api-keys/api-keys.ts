import { api } from "@/services/http"
import type { ApiKey } from "@/services/types"

export const listKeys = (token: string) =>
  api<{ data: ApiKey[] }>("/api-keys", { token })

export const getKey = (token: string, id: string) =>
  api<ApiKey>(`/api-keys/${id}`, { token })

export const createKey = (token: string, name?: string, type?: string) =>
  api<ApiKey>("/api-keys", {
    method: "POST",
    token,
    body: JSON.stringify({ name, type }),
  })

export const updateKey = (token: string, id: string, name: string) =>
  api<ApiKey>(`/api-keys/${id}`, {
    method: "PATCH",
    token,
    body: JSON.stringify({ name }),
  })

export const deleteKey = (token: string, id: string) =>
  api<{ status: string }>(`/api-keys/${id}`, {
    method: "DELETE",
    token,
  })

export const rotateKey = (token: string, id: string) =>
  api<ApiKey>(`/api-keys/${id}/rotate`, {
    method: "POST",
    token,
  })

export const disableKey = (token: string, id: string) =>
  api<ApiKey>(`/api-keys/${id}/disable`, {
    method: "POST",
    token,
  })

export const enableKey = (token: string, id: string) =>
  api<ApiKey>(`/api-keys/${id}/enable`, {
    method: "POST",
    token,
  })

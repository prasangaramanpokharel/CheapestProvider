import { api, cachedGet, invalidate } from "@/services/http"

export const listProviders = (token: string, limit?: number, offset?: number) => {
  const params = new URLSearchParams()
  if (limit) params.set("limit", String(limit))
  if (offset) params.set("offset", String(offset))
  const qs = params.toString()
  return cachedGet(`admin:providers:${qs}`, () =>
    api<{ data: unknown[]; total: number }>(`/admin/providers${qs ? `?${qs}` : ""}`, { token }), 15_000)
}

export const updateProvider = async (
  token: string,
  id: string,
  data: { enabled?: boolean; priority?: number; health_status?: string; region?: string },
) => {
  const res = await api<unknown>(`/admin/providers/${id}`, {
    method: "PATCH",
    token,
    body: JSON.stringify(data),
  })
  invalidate("admin:providers")
  return res
}

export const syncProviders = async (token: string) => {
  const res = await api<{ status: string; providers: Record<string, string> }>("/admin/providers/sync", {
    method: "POST",
    token,
  })
  invalidate("admin:providers")
  invalidate("admin:models")
  return res
}

export const listModels = (token: string, limit?: number, offset?: number) => {
  const params = new URLSearchParams()
  if (limit) params.set("limit", String(limit))
  if (offset) params.set("offset", String(offset))
  const qs = params.toString()
  return cachedGet(`admin:models:${qs}`, () =>
    api<{ data: unknown[]; total: number }>(`/admin/models${qs ? `?${qs}` : ""}`, { token }), 15_000)
}

export const createModel = async (
  token: string,
  data: {
    provider_slug: string
    slug: string
    display_name: string
    upstream_model_id?: string
    input_cost: number
    output_cost: number
    cache_read_cost?: number | null
    enabled?: boolean
    supports_stream?: boolean
    supports_tools?: boolean
    supports_images?: boolean
    supports_reasoning?: boolean
    fallback_vision?: string | null
    context_window?: number | null
  },
) => {
  const res = await api<{ id: string; status: string }>("/admin/models", {
    method: "POST",
    token,
    body: JSON.stringify(data),
  })
  invalidate("admin:models")
  return res
}

export const updateModel = async (
  token: string,
  id: string,
  data: {
    enabled?: boolean
    display_name?: string
    upstream_model_id?: string
    supports_stream?: boolean
    supports_tools?: boolean
    supports_images?: boolean
    supports_reasoning?: boolean
    fallback_vision?: string | null
    context_window?: number | null
  },
) => {
  const res = await api<unknown>(`/admin/models/${id}`, {
    method: "PATCH",
    token,
    body: JSON.stringify(data),
  })
  invalidate("admin:models")
  return res
}

export const updateModelPricing = async (
  token: string,
  id: string,
  input_cost: number,
  output_cost: number,
) => {
  const res = await api<unknown>(`/admin/models/${id}/pricing`, {
    method: "PUT",
    token,
    body: JSON.stringify({ input_cost, output_cost }),
  })
  invalidate("admin:models")
  return res
}

import { api, cachedGet, invalidate } from "@/services/http"

export const listProviders = (token: string) =>
  cachedGet("admin:providers", () => api<{ data: unknown[] }>("/admin/providers", { token }), 15_000)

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
  const res = await api<{ status: string }>("/admin/providers/sync", {
    method: "POST",
    token,
  })
  invalidate("admin:providers")
  invalidate("admin:models")
  return res
}

export const listModels = (token: string) =>
  cachedGet("admin:models", () => api<{ data: unknown[] }>("/admin/models", { token }), 15_000)

export const updateModel = async (
  token: string,
  id: string,
  data: { enabled?: boolean; display_name?: string },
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

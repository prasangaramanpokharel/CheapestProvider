import { api } from "@/services/http"

export const listProviders = (token: string) =>
  api<{ data: unknown[] }>("/admin/providers", { token })

export const updateProvider = (
  token: string,
  id: string,
  data: { enabled?: boolean; priority?: number; health_status?: string; region?: string },
) =>
  api<unknown>(`/admin/providers/${id}`, {
    method: "PATCH",
    token,
    body: JSON.stringify(data),
  })

export const syncProviders = (token: string) =>
  api<{ status: string }>("/admin/providers/sync", {
    method: "POST",
    token,
  })

export const listModels = (token: string) =>
  api<{ data: unknown[] }>("/admin/models", { token })

export const updateModel = (
  token: string,
  id: string,
  data: { enabled?: boolean; display_name?: string },
) =>
  api<unknown>(`/admin/models/${id}`, {
    method: "PATCH",
    token,
    body: JSON.stringify(data),
  })

export const updateModelPricing = (
  token: string,
  id: string,
  input_cost: number,
  output_cost: number,
) =>
  api<unknown>(`/admin/models/${id}/pricing`, {
    method: "PUT",
    token,
    body: JSON.stringify({ input_cost, output_cost }),
  })

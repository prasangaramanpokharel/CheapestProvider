import { api } from "@/services/http"

export const listSettings = (token: string) =>
  api<{ data: Array<{ key: string; value: string; description: string; updated_at: string }> }>(
    "/admin/settings",
    { token },
  )

export const updateSettings = (token: string, settings: Record<string, unknown>) =>
  api<{ status: string }>("/admin/settings", {
    method: "PATCH",
    token,
    body: JSON.stringify(settings),
  })

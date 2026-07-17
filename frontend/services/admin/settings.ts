import { api, cachedGet, invalidate } from "@/services/http"

export const listSettings = (token: string) =>
  cachedGet("admin:settings", () =>
    api<{ data: Array<{ key: string; value: string; description: string; updated_at: string }> }>(
      "/admin/settings",
      { token },
    ), 15_000)

export const updateSettings = async (token: string, settings: Record<string, unknown>) => {
  const res = await api<{ status: string }>("/admin/settings", {
    method: "PATCH",
    token,
    body: JSON.stringify(settings),
  })
  invalidate("admin:settings")
  return res
}

import { api, cachedGet } from "@/services/http"

export interface ProviderSetting {
  slug: string
  name: string
  kind: "llm" | "payment" | "email"
  env_var: string
  configured: boolean
  key_preview: string
  base_url?: string
  registered: boolean
}

export const adminListProviderSettings = (token: string) =>
  cachedGet(
    "admin:provider-settings",
    () => api<{ data: ProviderSetting[]; readonly: boolean; note: string }>("/admin/provider-settings", { token }),
    15_000,
  )

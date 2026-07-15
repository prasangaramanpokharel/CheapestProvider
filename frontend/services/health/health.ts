import { api } from "@/services/http"

export const checkHealth = () =>
  api<{ status: string; providers: string[] }>("/health")

export const checkReady = () =>
  api<{ status: string }>("/ready")

export const checkLive = () =>
  api<{ status: string }>("/live")

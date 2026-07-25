import { clsx, type ClassValue } from "clsx"
import { twMerge } from "tailwind-merge"

export function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs))
}

export function formatBalance(n: number | null | undefined): string {
  if (n == null) return "0.00"
  return n.toLocaleString("en-US", { minimumFractionDigits: 2, maximumFractionDigits: 6 })
}

export function formatCost(n: number | null | undefined): string {
  if (n == null) return "0.00"
  if (n === 0) return "0.00"
  if (n < 0.0001) return n.toFixed(8)
  if (n < 0.01) return n.toFixed(6)
  if (n < 1) return n.toFixed(4)
  return n.toLocaleString("en-US", { minimumFractionDigits: 2, maximumFractionDigits: 4 })
}

export function formatTokens(n: number | null | undefined): string {
  if (n == null) return "0"
  if (n >= 1_000_000_000) return (n / 1_000_000_000).toFixed(1) + "B"
  if (n >= 1_000_000) return (n / 1_000_000).toFixed(1) + "M"
  if (n >= 1_000) return (n / 1_000).toFixed(1) + "K"
  return n.toLocaleString("en-US")
}

export function formatLatency(ms: number | null | undefined): string {
  if (ms == null) return "—"
  if (ms >= 1000) return (ms / 1000).toFixed(1) + "s"
  return Math.round(ms) + "ms"
}

export function formatTime(dateStr: string | null | undefined): string {
  if (!dateStr) return "—"
  const d = new Date(dateStr)
  if (isNaN(d.getTime())) return "—"
  return d.toLocaleDateString("en-US", { month: "short", day: "numeric", hour: "2-digit", minute: "2-digit" })
}

export function formatUsd(n: number | null | undefined): string {
  if (n == null) return "$0.00"
  return "$" + formatBalance(n)
}

export function formatMoney(n: number | null | undefined, currency: string): string {
  if (n == null) return "$0.00"
  try {
    return new Intl.NumberFormat("en-US", { style: "currency", currency }).format(n)
  } catch {
    return `${currency} ${n.toLocaleString("en-US", { minimumFractionDigits: 2 })}`
  }
}

export function humanize(str: string | null | undefined): string {
  if (!str) return ""
  return str
    .replace(/[_-]/g, " ")
    .replace(/\s+/g, " ")
    .replace(/\b\w/g, (c) => c.toUpperCase())
}

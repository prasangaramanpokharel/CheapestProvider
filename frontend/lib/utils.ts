import { clsx, type ClassValue } from "clsx"
import { twMerge } from "tailwind-merge"

export function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs))
}

// formatBalance renders a credit/USD value with full 8-decimal precision, so
// tiny per-request costs (e.g. 0.00003835) stay visible instead of rounding to 0.00.
export function formatBalance(v: number | null | undefined): string {
  return (v ?? 0).toFixed(8)
}

// formatUsd renders a rounded 2-decimal dollar value for headline summaries.
export function formatUsd(v: number | null | undefined): string {
  return (v ?? 0).toFixed(2)
}

// Currency symbols for the payment providers we support. USD (crypto/oxapay)
// uses "$"; NPR (Khalti) uses "Rs" so a NPR 1520 charge never reads as $1520.
const CURRENCY_SYMBOLS: Record<string, string> = {
  USD: "$",
  NPR: "Rs ",
}

// formatMoney renders an amount with the symbol for its own currency, falling
// back to "<CODE> <amount>" for anything we don't have a symbol for.
export function formatMoney(v: number | null | undefined, currency?: string | null): string {
  const amount = (v ?? 0).toFixed(2)
  const code = (currency || "USD").toUpperCase()
  const symbol = CURRENCY_SYMBOLS[code]
  return symbol ? `${symbol}${amount}` : `${code} ${amount}`
}

// formatCost picks precision by magnitude: sub-cent values show up to 8 decimals
// with trailing zeros trimmed (0.0009, not 0.00090000) so micro-costs stay
// compact and don't wrap; larger totals show a steady 2 decimals.
export function formatCost(v: number | null | undefined): string {
  const n = v ?? 0
  if (n !== 0 && Math.abs(n) < 0.01) {
    return n.toFixed(8).replace(/(\.\d*?)0+$/, "$1").replace(/\.$/, "")
  }
  return n.toFixed(2)
}

// formatTokens adds thousands separators (e.g. 24,270).
export function formatTokens(v: number | null | undefined): string {
  return (v ?? 0).toLocaleString()
}

// humanize turns a snake_case DB token (e.g. "redeem_code") into title case
// ("Redeem Code") for display, so raw enum values never leak into the UI.
export function humanize(s: string | null | undefined): string {
  if (!s) return ""
  return s
    .replace(/_/g, " ")
    .replace(/\b\w/g, (c) => c.toUpperCase())
}

// formatLatency renders ms as seconds with one decimal when >= 1s.
export function formatLatency(ms: number | null | undefined): string {
  const n = ms ?? 0
  if (n >= 1000) return `${(n / 1000).toFixed(1)}s`
  return `${Math.round(n)}ms`
}

// formatTime renders a wall-clock time like "09:45:33 PM".
export function formatTime(iso: string): string {
  return new Date(iso).toLocaleTimeString(undefined, {
    hour: "2-digit",
    minute: "2-digit",
    second: "2-digit",
  })
}

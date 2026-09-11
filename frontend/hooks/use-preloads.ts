"use client"

import { preload } from "swr"
import { getToken } from "@/services/token"
import { authKey } from "./swr-keys"
import { listPlans, getCurrentPlan } from "@/services/plans/plans"
import { listModels } from "@/services/admin/catalog"
import { listKeys } from "@/services/api-keys/api-keys"
import { getWallet, getTransactions } from "@/services/wallet/wallet"
import { getUsageSummary, getUsageLimits } from "@/services/usage/usage"
import { listCreditPackages } from "@/services/credit-packages/credit-packages"
import { listPayments } from "@/services/payments/payments"
import { getDashboard } from "@/services/dashboard/dashboard"
import { getLogs } from "@/services/logs/logs"
import { listTickets } from "@/services/support/tickets"
import { getReferralOverview } from "@/services/referrals/referrals"

export function preloadDashboard() {
  const token = getToken()
  if (!token) return
  const dashKey = authKey(token, "dashboard")
  if (dashKey) preload(dashKey, () => getDashboard(token))
  const limitsKey = authKey(token, "usage:limits")
  if (limitsKey) preload(limitsKey, () => getUsageLimits(token))
  const planKey = authKey(token, "plans:current")
  if (planKey) preload(planKey, () => getCurrentPlan(token).catch(() => null))
}

export function preloadApiKeys() {
  const token = getToken()
  if (!token) return
  const key = authKey(token, "api-keys")
  if (key) preload(key, () => listKeys(token))
}

export function preloadPlans() {
  const token = getToken()
  if (!token) return
  const plansKey = authKey(token, "plans")
  if (plansKey) preload(plansKey, () => listPlans(token))
  const currentKey = authKey(token, "plans:current")
  if (currentKey) preload(currentKey, () => getCurrentPlan(token).catch(() => null))
  const modelsKey = authKey(token, "models")
  if (modelsKey) preload(modelsKey, () => listModels(token))
}

export function preloadWallet() {
  const token = getToken()
  if (!token) return
  const walletKey = authKey(token, "wallet")
  if (walletKey) preload(walletKey, () => getWallet(token))
  const txnsKey = authKey(token, "wallet:txns", 20)
  if (txnsKey) preload(txnsKey, () => getTransactions(token, 20))
}

export function preloadUsage() {
  const token = getToken()
  if (!token) return
  const summaryKey = authKey(token, "usage:summary")
  if (summaryKey) preload(summaryKey, () => getUsageSummary(token))
  const limitsKey = authKey(token, "usage:limits")
  if (limitsKey) preload(limitsKey, () => getUsageLimits(token))
}

export function preloadBilling() {
  const token = getToken()
  if (!token) return
  const pkgsKey = authKey(token, "credit-packages")
  if (pkgsKey) preload(pkgsKey, () => listCreditPackages(token))
  const paymentsKey = authKey(token, "payments")
  if (paymentsKey) preload(paymentsKey, () => listPayments(token))
}

export function preloadLogs() {
  const token = getToken()
  if (!token) return
  const logsKey = authKey(token, "logs", "", "", "", 25, 0)
  if (logsKey) preload(logsKey, () => getLogs(token, { limit: 25, offset: 0 }))
}

export function preloadSupport() {
  const token = getToken()
  if (!token) return
  const key = authKey(token, "support:tickets")
  if (key) preload(key, () => listTickets(token))
}

export function preloadReferrals() {
  const token = getToken()
  if (!token) return
  const key = authKey(token, "referrals")
  if (key) preload(key, () => getReferralOverview(token).catch(() => null))
}

// Routes to the appropriate preloader on hover or focus for instant navigation.
export function preloadRoute(url: string) {
  switch (url) {
    case "/":
      preloadDashboard()
      break
    case "/api-keys":
      preloadApiKeys()
      break
    case "/plans":
      preloadPlans()
      break
    case "/wallet":
      preloadWallet()
      break
    case "/usage":
      preloadUsage()
      break
    case "/billing":
      preloadBilling()
      break
    case "/logs":
      preloadLogs()
      break
    case "/support":
      preloadSupport()
      break
    case "/refer":
    case "/profile":
      preloadReferrals()
      break
    default:
      break
  }
}

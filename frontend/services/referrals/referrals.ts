import { api } from "@/services/http"

export interface ReferralEntry {
  friend: string
  status: "pending" | "rewarded"
  credit: number
  created_at: string
}

export interface ReferralOverview {
  code: string
  invite_link: string
  friends_signed_up: number
  credits_earned: number
  pending: number
  reward_each: number
  recent: ReferralEntry[]
}

export const getReferralOverview = (token: string) =>
  api<ReferralOverview>("/referrals", { token })

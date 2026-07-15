export interface User {
  id: string
  email: string
  name: string
  status: "active" | "suspended" | "deleted"
  roles?: string[]
  created_at: string
  updated_at: string
}

export interface TokenResponse {
  user: User
  access_token: string
  refresh_token: string
  expires_at: string
}

export interface ApiKey {
  id: string
  user_id: string
  name: string
  key_prefix: string
  type: "personal" | "project" | "temporary" | "read_only" | "admin"
  created_at: string
  updated_at: string
  plain?: string
}

export interface Wallet {
  id: string
  user_id: string
  balance: number
  lifetime_earned: number
  lifetime_spent: number
  created_at: string
  updated_at: string
}

export interface Transaction {
  id: string
  wallet_id: string
  transaction_type: string
  amount: number
  balance_after: number
  reference_type: string
  description: string
  created_at: string
}

export interface UsageSummary {
  requests: number
  prompt_tokens: number
  completion_tokens: number
  total_tokens: number
  cache_read_tokens: number
  cache_write_tokens: number
  credits_spent: number
  estimated_cost: number
  avg_latency_ms: number
  success_count: number
  error_count: number
}

// UsageLog is one request row for the Logs view.
export interface UsageLog {
  id: string
  model?: string
  provider?: string
  prompt_tokens: number
  completion_tokens: number
  total_tokens: number
  cache_read_tokens: number
  cache_write_tokens: number
  estimated_cost: number
  credits_charged: number
  latency_ms?: number
  request_status: string
  request_method?: string
  request_path?: string
  request_ref?: string
  created_at: string
}

export interface LogsPage {
  data: UsageLog[]
  total: number
  limit: number
  offset: number
}

export interface DashboardData {
  wallet: Wallet
  usage: UsageSummary
  active_api_keys: number
  top_models: Array<{
    model: string
    requests: number
    tokens: number
    credits: number
  }>
  recent_requests: UsageLog[]
}

export interface Payment {
  id: string
  user_id: string
  provider: string
  external_payment_id: string
  amount: number
  currency: string
  credits_awarded: number
  status: "pending" | "completed" | "failed" | "cancelled"
  payment_url?: string
  created_at: string
}

export interface Ticket {
  id: string
  user_id: string
  subject: string
  status: "open" | "pending" | "resolved" | "closed"
  messages: TicketMessage[]
  created_at: string
  updated_at: string
}

export interface TicketMessage {
  id: string
  body: string
  is_staff: boolean
  created_at: string
}

export interface AdminUser extends User {
  balance: number
  roles: string[]
}

// AdminUserDetail is the enriched per-user admin drill-down.
export interface AdminUserDetail {
  user: User & { balance?: number; referral_code?: string }
  wallet: Wallet
  usage: UsageSummary
  active_api_keys: number
  recent_requests: UsageLog[]
  referral?: {
    referred_by_email?: string
    referred_by_code?: string
    friends_referred: number
    credits_earned: number
  }
}

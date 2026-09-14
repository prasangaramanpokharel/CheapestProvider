export interface User {
  id: string
  email: string
  name: string
  status: "active" | "suspended" | "deleted"
  roles?: string[]
  plan?: string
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
  revoked_at?: string | null
  expires_at?: string | null
  spend_limit?: number | null
  spent?: number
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

// UsageWindow is spend vs. the plan cap for one rolling window (5h / 7d).
export interface UsageWindow {
  window: string
  spent_usd: number
  limit_usd: number
  remaining: number
}

// UsageLimits reports the caller's spend windows against their active plan.
export interface UsageLimits {
  plan: string
  windows: UsageWindow[]
}

// Plan is one subscription tier in the catalog.
export interface Plan {
  id: string
  name: string
  price: number
  duration_days: number
  description?: string
  limit_5h_usd: number
  limit_7d_usd: number
  bonus_percent: number
  status: string
  created_at: string
  updated_at: string
}

// CreditPackage is an admin-defined top-up bundle granting bonus credits.
export interface CreditPackage {
  id: string
  name: string
  price: number
  bonus_percent: number
  sort_order: number
  status: string
  created_at: string
  updated_at: string
}

// PlanEnrollment is the caller's active subscription with its plan joined.
export interface PlanEnrollment {
  id: string
  user_id: string
  plan_id: string
  started_at: string
  expiry_date: string
  status: string
  plan?: Plan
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

export interface ModelUsage {
  model: string
  requests: number
  tokens: number
  credits: number
}

export interface DailyUsage {
  date: string
  requests: number
  prompt_tokens: number
  completion_tokens: number
  total_tokens: number
  cache_read_tokens: number
  cache_write_tokens: number
  credits_spent: number
  estimated_cost: number
  success_count: number
  error_count: number
}

export interface DashboardData {
  wallet: Wallet
  usage: UsageSummary
  active_api_keys: number
  top_models: ModelUsage[]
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
  status: "pending" | "completed" | "failed" | "cancelled" | "expired"
  payment_url?: string
  paid_at?: string
  created_at: string
}

export interface Ticket {
  id: string
  user_id: string
  subject: string
  status: "open" | "pending" | "resolved" | "closed"
  messages: TicketMessage[]
  message_count?: number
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

// --- platform-wide admin record views ---

export interface AdminUsageLog extends UsageLog {
  user_id: string
  user_email: string
}

export interface AdminTransaction {
  id: string
  user_id: string
  user_email: string
  transaction_type: string
  amount: number
  balance_after: number
  reference_type?: string
  reference_id?: string
  description?: string
  created_at: string
}

export interface AdminAPIKey {
  id: string
  user_id: string
  user_email: string
  name?: string
  key_prefix: string
  type: string
  expires_at?: string
  last_used_at?: string
  revoked_at?: string
  created_at: string
}

export interface AdminReferral {
  id: string
  referrer_email: string
  referred_email: string
  status: string
  reward_credits: number
  rewarded_at?: string
  created_at: string
}

export interface AdminWebhookEvent {
  id: string
  payment_id: string
  provider: string
  provider_event_id: string
  event_type: string
  processed: boolean
  created_at: string
}

export interface AdminRole {
  id: string
  slug: string
  name: string
  users: number
}

export interface AdminMember {
  user_id: string
  email: string
  name?: string
  roles: string[]
  created_at: string
}

export interface Paginated<T> {
  data: T[]
  total: number
  limit: number
  offset: number
}


// Model represents an AI model in the gateway catalog.
export interface Model {
  id: string
  slug: string
  provider_slug: string
  display_name: string
  upstream_model_id?: string | null
  enabled: boolean
  provider_enabled?: boolean
  input_cost: number
  output_cost: number
  cache_read_cost?: number
  context_window?: number | null
  supports_stream?: boolean
  supports_tools?: boolean
  supports_images?: boolean
  supports_reasoning?: boolean
  fallback_vision?: string | null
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

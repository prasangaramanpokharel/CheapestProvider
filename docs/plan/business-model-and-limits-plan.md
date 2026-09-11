# AI Gateway Business Model, Subscriptions & Limits Architecture Plan

## 1. Executive Summary & Diagnostic

### The Core Problem
In the current system, users experience cognitive friction around two intertwined concepts:
1. **Wallet Balance (Credits)**: "I paid $10, why did my request fail?"
2. **Plan Limits (Rolling 5h / 7d Spend Windows)**: "What is a 5-hour limit? When does it reset?"
3. **Plan vs. Top-up Confusion**: "Should I buy a Credit Package on the Billing page or a Plan on the Plans page?"

### The Underlying Gateway Reality
The backend architecture is actually exceptionally well-engineered as a **Tiered Throughput + Metered Credit System**:
- **Paying for a Plan** (e.g. Pro $8/mo) performs two actions atomically:
  1. Grants **$8.00 + 4% bonus ($8.32) in wallet credits** (so users never "waste" their subscription fee; every dollar is spendable on tokens).
  2. Enrolls the user in the **Pro tier for 30 days**, unlocking:
     - **Higher 5-Hour Burst Limit**: $8.00 / 5h (vs. $0.50 on Free).
     - **Higher 7-Day Sustained Limit**: $50.00 / 7d (vs. $2.00 on Free).
     - **Full Flagship Model Access**: Unlocks Claude 3.7 Sonnet, GPT-5/o1, DeepSeek-V3/R1 without auto-downgrades.
- **Top-ups (Credit Packages)**:
  - Add credits to wallet balance without extending subscription tier duration or raising spend caps.

---

## 2. Comprehensive Comparison: Backend Reality vs. Current Frontend

| Feature / Concept | Backend Implementation | Current Frontend Status | Lag / Gap | Recommended Fix |
|---|---|---|---|---|
| **Active Plan Display** | `EffectivePlan()` returns current enrollment or falls back to `free`. | Only shown on `/plans` page; missing on Dashboard header/sidebar. | User does not see their tier at a glance on the main dashboard. | Add persistent **Tier Badge (Free / Pro / Max)** on Dashboard Header & Sidebar with an instant "Upgrade" trigger. |
| **5-Hour & 7-Day Spend Limits** | `WindowSpendUSD(ctx, window)` checks rolling 5h and 7d usage. If exceeded $\rightarrow$ HTTP 429 `usage_limit_reached`. | Hidden at the bottom of `/usage` page inside a basic progress bar. | No explanation of "rolling window"; no reset countdown; no warning when reaching 80%+. | Add **Live Limits Widget** on Dashboard Overview with color-coded gauge (Green $\rightarrow$ Yellow $\rightarrow$ Red) and "Resets in X hrs" indicator. |
| **Model Access by Plan** | `plan_models` join table and `is_open` flags determine allowed models per plan. | Plan cards list static bullet points; no interactive model compatibility list. | Users don't know if their favorite model (e.g. Claude 3.7 Sonnet) requires Pro or works on Free. | Embed an interactive **"Included Models" accordion / modal** on each Plan Card with search and provider badges. |
| **Plan Purchase vs. Add Credits** | Purchasing a plan adds credits + upgrades tier. Add Credits only adds credits. | `/billing` has Add Credits grid; `/plans` has Plan cards with separate payment modals. | Users are confused about whether buying a plan replaces credits or gives credits. | Add explicit visual callout: **"Includes $X in API Credits + Tier Boost"** on every Plan card. |
| **Rate Limit / 429 & 402 Error Feedback** | Backend returns `402 Payment Required` (balance $\le 0$) or `429 Too Many Requests` (window cap hit). | Basic toast notifications on web; CLI clients get JSON errors. | When 429 happens, user thinks the whole system is down rather than understanding their 5-hour limit was reached. | Return precise remaining reset time in HTTP headers (`Retry-After`, `X-RateLimit-Reset-5h`) and show friendly dashboard notification banner. |

---

## 3. Recommended Business & Pricing Model Architecture

### The "Power-Tiered Hybrid" Model (Recommended)

To achieve maximum clarity, transparency, and high conversion, we recommend structuring the tiers as follows:

```
┌────────────────────────────────────────────────────────────────────────────────────────┐
│                                 AI GATEWAY TIERS                                       │
├──────────────────────────┬──────────────────────────┬──────────────────────────────────┤
│        FREE TIER         │         PRO TIER         │             MAX TIER             │
│        $0 / month        │        $8 / month        │           $25 / month            │
├──────────────────────────┼──────────────────────────┼──────────────────────────────────┤
│ • $0.50 starter credit   │ • $8.00 + $0.32 bonus    │ • $25.00 + $1.00 bonus           │
│ • 5h Burst Cap: $0.50    │ • 5h Burst Cap: $8.00    │ • 5h Burst Cap: $25.00           │
│ • 7d Sustained: $2.00    │ • 7d Sustained: $50.00   │ • 7d Sustained: $150.00          │
│ • Open Pool Models:      │ • Flagship Access:       │ • Heavy Agentic Workloads:       │
│   DeepSeek-V3, Qwen-2.5, │   Claude 3.7 Sonnet,     │   Codex, Claude Code multi-agent,│
│   Llama-3.3, Kimi-K2     │   GPT-4o, DeepSeek-R1    │   Highest priority routing       │
│ • Standard Routing       │ • Priority Failover Pool │ • Dedicated Fast-Path Routing    │
└──────────────────────────┴──────────────────────────┴──────────────────────────────────┘
```

### Why this model wins:
1. **Zero Wasted Subscription**: Every cent paid for a Plan becomes usable API credit at the lowest wholesale rate.
2. **Protects Gateway from Free-Tier Abuse**: The 5-hour ($0.50) and 7-day ($2.00) caps ensure no free user can drain infrastructure.
3. **Clear Upsell Path**: Heavy coding agents (Cursor, Claude Code) naturally hit the $0.50 5h burst limit within 15 minutes of intensive coding, triggering a seamless 1-click upgrade to Pro.

---

## 4. Frontend UI/UX Redesign & Improvement Plan

### 1. Dashboard Overview (`/`)
- **Top Bar**: Add **Current Tier Card** next to Wallet Balance:
  - Display: `Plan: Pro` (with active expiry countdown: `Renews in 18 days`).
  - Quick action: `Upgrade / Extend`.
- **Throughput & Limits Card**:
  - Show two circular / linear gauges:
    1. **5-Hour Burst**: `$1.24 / $8.00` (15% used) — `Rolling window active`.
    2. **7-Day Sustained**: `$14.50 / $50.00` (29% used).
  - Status badge: `Healthy / Normal` (turns orange at 80%, red at 100%).

### 2. Plans Page (`/plans`)
- **Plan Cards Redesign**:
  - Highlight the exact value proposition:
    - **Header**: Price (`$8 / 30 days`).
    - **Instant Value**: `★ Includes $8.32 spendable API credits`.
    - **Burst Speed**: `High Speed (Up to $8.00 every 5 hours)`.
    - **Supported Models**: Interactive dropdown previewing all included models with tags (`Reasoning`, `Vision`, `Tools`).
  - Current Active Plan marked with glowing badge: `Current Active Plan`.

### 3. Usage Page (`/usage`)
- **Limit Breakdown Section**:
  - Replace static progress bar with detailed breakdown cards for each window (5h and 7d).
  - Add explanatory tooltip: *"Spend limits protect your account and ensure high throughput. Limits recover continuously as earlier requests age past 5 hours."*
  - Add a **"Need Higher Throughput?"** CTA linking directly to `/plans`.

### 4. Billing Page (`/billing`)
- **Distinction between Plans & Credits**:
  - Add a top banner:
    *"Tip: Upgrading your Plan automatically adds credits to your wallet AND raises your hourly throughput limits. If you only need additional credit on your current plan, use the top-up packages below."*

---

## 5. Step-by-Step Implementation Roadmap

### Phase 1: Dashboard Limits & Active Plan Widget
- [ ] Connect `getCurrentPlan` and `getUsageLimits` directly to `DashboardOverview` component.
- [ ] Implement responsive Limit Progress Bars with warning thresholds ($>80\%$).

### Phase 2: Plan Value Clarification
- [ ] Update `PlanCard` component to prominently display included credits and throughput limits.
- [ ] Add "Included Models" modal to inspect all accessible models per tier.

### Phase 3: Backend Header & Reset Transparency
- [ ] Add `X-RateLimit-5h-Limit`, `X-RateLimit-5h-Remaining`, and `X-RateLimit-7d-Remaining` headers to API responses.
- [ ] On 429 response, include exact `retry_after_seconds` so IDE clients (Cursor, Claude Code) display when the window clears.

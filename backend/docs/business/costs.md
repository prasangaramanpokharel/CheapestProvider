# Cost & Revenue Model — Cheapest-Models AI Gateway

*Year-1 running costs, LLM provider credit float, and the revenue/break-even math,
grounded in the deployed stack (`.env.example`) and the live billing config
(`margin_multiplier = 1.30`, `usd_to_credit_rate = 1`). All third-party prices are
2026 published rates — verify against each vendor before quoting, since usage tiers
shift. Read alongside [profit.md](./profit.md), which explains the per-request
economics.*

---

## 1. What the project actually runs

From `.env.example` the deployed surface is:

- **Backend** — Go gateway (Render).
- **Frontend** — Next.js 16 app (Vercel).
- **Postgres + Auth** — Neon (serverless Postgres + Managed Better Auth).
- **Redis** — Upstash (response cache; optional, gateway boots without it).
- **Object storage** — S3-compatible (`STORAGE_*`) for receipts/assets.
- **Email** — Resend (verify / reset / receipts).
- **Payments** — OxaPay (crypto/USD) + Khalti (wallet/NPR).
- **LLM providers** — OpenAI, Anthropic, DeepSeek, Kimi, Qwen, Llama (Groq),
  MiniMax, GLM, Comet (aggregator/fallback), Gemini, Grok.

Costs split into three buckets: **(2) fixed infrastructure**, **(3) LLM credit
float** (recycles — not a sunk cost), and **(4) payment fees** (a % of top-up volume).

---

## 2. Infrastructure — fixed Year-1 costs

| Service | Runs | Plan | Monthly | **Year 1** |
|---|---|---|---|---|
| Render | Go backend | Pro workspace $19 + Standard web service $25 (2 GB, always-on) | ~$44 | **$528** |
| Vercel | Next.js frontend, 1 seat | Pro $20 (incl. $20 usage credit + 1 TB bandwidth) | ~$20–35 | **$240–420** |
| Neon | Postgres + Auth | Launch, usage-based ($0.106/CU-hr + $0.35/GB-mo) | ~$15–78 | **$180–940** |
| Upstash | Redis cache | Pay-as-you-go (256 MB + 500k cmd/mo free) | ~$0–10 | **$0–120** |
| S3 storage | receipts/assets | Cloudflare R2 / Backblaze (~10–50 GB) | ~$1–5 | **$12–60** |
| Resend | transactional email | Free (3k/mo, 100/day) → Pro $20 (50k/mo) | $0–20 | **$0–240** |
| Domain + TLS | DNS (TLS free) | registrar | ~$1–2 | **$15–25** |

### Infra scenarios

| Scenario | Setup | **Monthly** | **Year 1** |
|---|---|---|---|
| **Lean MVP** | Neon scale-to-zero, free Redis + email, Render Starter | ~$85–110 | **~$1,000–1,300** |
| **Recommended launch** ⭐ | Render Standard, Vercel Pro, Neon always-on ~1 CU, Resend Free→Pro | ~$180–210 | **~$2,200–2,500** |
| **Growing (real traffic)** | Render Pro instance ($85), busier Neon, Vercel overage | ~$350–450 | **~$4,200–5,400** |

**Cost-savers**
- *Neon scale-to-zero* drops the DB from ~$78 → ~$15–40/mo for bursty traffic, at
  the price of cold-start latency. Switch to always-on once traffic is steady.
- *Render Starter* ($7 instance) or Fly.io/Railway (~$5–10/mo) work at MVP scale;
  Render Standard is the cleanest "just works" pick for the rebuild+restart deploy
  ritual this project uses.

---

## 3. LLM provider credit float (COGS, recycles)

This is prepaid inventory at each provider, **not overhead**: the 1.30× margin resells
every dollar of provider spend, so the float refills from user top-ups. Size it to
expected traffic and enable providers as needed.

| Provider | Role | Initial credit load |
|---|---|---|
| OpenAI (GPT) | premium (paid tier) | $50–100 |
| Anthropic (Claude) | premium (paid tier) | $50–100 |
| DeepSeek | open pool (cheap workhorse) | $20–50 |
| Kimi / Moonshot | open pool | $20–50 |
| GLM (Zhipu) | open pool | $20–50 |
| Comet | aggregator / fallback | $30–75 |
| Qwen · Llama(Groq) · MiniMax · Gemini · Grok | open pool (opt-in) | $10–30 each |

- **Minimum viable float (2–3 providers):** **$150–250**
- **Recommended (full open pool + premium):** **$400–600 initial**, refilled from revenue.
- Annual "cost" ≈ net = provider spend − markup ≈ **~23% of gross usage revenue stays
  as margin**; the remaining ~77% cycles back to providers.

---

## 4. Payment rails (variable, deducted from margin)

| Provider | Fee | Fixed cost |
|---|---|---|
| OxaPay (crypto) | ~0.4–1% per settlement | none |
| Khalti (NPR) | ~2–3% per transaction | none |

Budget **~1–3% of top-up volume**. Not prepaid — it comes off the margin at settlement.

---

## 5. Year-1 all-in

| Scenario | Infra/yr | Initial LLM float | **Year-1 cash outlay** |
|---|---|---|---|
| Lean MVP | ~$1,100 | ~$200 | **≈ $1,300** |
| **Recommended launch** ⭐ | ~$2,300 | ~$500 | **≈ $2,800** |
| Growing | ~$4,800 | ~$800 (recycles) | **≈ $5,600** |

Recommended launch stack: Render Standard (~$44/mo), Vercel Pro (~$20/mo), Neon Launch
always-on (~$78/mo), Upstash PAYG (~free), Resend Free until 3k/mo, **+ $500 LLM float**
→ **~$190/mo infra + $500 one-time ≈ $2,800 first year**, with the float self-refilling.

---

## 6. Revenue — how much you make per user

The wallet model: user pays cash **$X** → gets **X·(1+bonus)** credits → usage debits
at **1.30× provider cost**. Real provider cost to serve = `credits ÷ 1.30`.

```
Profit per user = X − X·(1+bonus)/1.30 = X · [1 − (1+bonus)/1.30]
```

At margin 1.30 and the live bonus rates this is a **fixed profit % of everything a user
spends**:

| Product | Bonus | **Profit margin** | Profit per $ |
|---|---|---|---|
| Custom top-up / Starter / Plus / Pro package | 0% | **23.1%** | $0.231 |
| pro / max plan | 4% | **20.0%** | $0.200 |
| Business package | 2% | 21.5% | $0.215 |
| Enterprise package | 5% | 19.2% | $0.192 |

**Profit is booked as credits are *spent* on real API calls, not at top-up.** A top-up
is cash-in but a wallet liability until consumed.

### Per-user, concrete

| User type | Spends/mo | Bonus | **Profit/mo** | Provider cost (COGS) |
|---|---|---|---|---|
| Free-tier light (open pool) | $5 | 0% | **$1.15** | $3.85 |
| Pro plan | $8 | 4% | **$1.60** | $6.40 |
| Max plan | $25 | 4% | **$5.00** | $20.00 |
| Heavy pay-as-you-go | $100 | 0% | **$23.08** | $76.92 |
| Business package | $500 | 2% | **$107.70** | $392.30 |

---

## 7. Revenue at scale

Blended assumption: avg paying user spends **~$15/mo**, blended margin **~22%** →
**~$3.30 profit/user/month**.

| Paying users | Monthly gross spend | **Monthly profit** | **Annual profit** |
|---|---|---|---|
| 25 | $375 | $82 | ~$990 |
| 100 | $1,500 | $330 | ~$3,960 |
| 500 | $7,500 | $1,650 | ~$19,800 |
| 2,000 | $30,000 | $6,600 | ~$79,200 |
| 10,000 | $150,000 | $33,000 | ~$396,000 |

---

## 8. Break-even

Against the recommended infra tier (~$190/mo ≈ $2,300/yr):

```
Break-even = fixed infra ÷ profit-per-user-per-month
           = $190 ÷ $3.30 ≈ 58 active paying users
```

- **~58 paying users** covers all infrastructure.
- **~30 Max-plan subscribers** ($5 profit each = $150/mo) nearly covers it alone.
- Above break-even every request is ~net profit — marginal cost beyond the provider
  bill (which the user already funded) is near zero.

---

## 9. Levers (both admin-editable, no redeploy)

1. **Margin knob** `margin_multiplier` 1.30 → 1.50 lifts profit from 23% → **33%** of
   spend; break-even drops to ~40 users. Ceiling: users can go direct to
   OpenAI/Anthropic, so stay under ~40% markup (see profit.md §5).
2. **Cache hits + cheapest-provider routing** (already in code): the user pays the full
   metered price while your provider cost drops on cache-reads and cheaper routes — pure
   extra margin on top of the base 23% (see profit.md R1/R2).

---

## 10. Bottom line

- **Year-1 outlay:** ~$2,800 recommended (~$1,300 lean), of which ~$500 is recycling
  LLM float.
- **You earn ~20–23¢ per dollar a user spends**, booked on consumption.
- **~58 paying users** break even; **500 ≈ $20k/yr**, **2,000 ≈ $79k/yr** profit —
  before margin tuning or cache gains.

*Swap in your live blended spend, margin, and provider rates; the ratios hold.*

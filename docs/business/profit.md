# Profit Model — Cheapest-Models AI Gateway

*How the gateway makes money, and how much, grounded in the actual billing code and
seeded catalog. All figures are illustrative — swap in your real provider rates and
volume before quoting anyone.*

---

## 1. How a dollar flows through the system

The gateway is a **reseller / metered proxy**. It buys tokens from upstream providers
(OpenAI, Anthropic) at wholesale and resells them to users at a markup, settled from a
prepaid credit wallet.

```
user pays USD ──► OxaPay (crypto) ──► credits added to wallet (1 USD = 1 credit)
                                              │
   API request ──► provider call ($ cost) ──► charge = provider_cost × margin_multiplier
                                              │
                              revenue = charge − provider_cost  (drawn from wallet)
```

Two admin-editable knobs, both stored in `platform_settings` (never hardcoded):

| Setting              | Seed default | Meaning                                             |
|----------------------|--------------|-----------------------------------------------------|
| `margin_multiplier`  | **1.30**     | Users are charged `provider_cost × 1.30` (30% markup). |
| `usd_to_credit_rate` | **1.0**      | 1 USD top-up = 1 credit. Margin is applied to *usage*, not to the top-up. |
| `min_topup_usd`      | 5            | Minimum wallet top-up.                              |

The billing line is literally one multiply in `internal/api/v1/chat/chat.go`:

```go
charged := providerCost * d.Margin(ctx)   // Margin() = margin_multiplier, cached
```

So **gross margin on usage = `margin_multiplier − 1`**. At the seeded 1.30 that is a
**23.1% gross margin** on revenue (`0.30 / 1.30`), or **30% markup** on cost.

---

## 2. Per-request economics (seeded GPT-5.x pricing)

Provider prices per 1M tokens are seeded in migration `000016`. A typical request is
roughly 70% input / 30% output. Take a representative **1,540-token** request
(1,200 in / 340 out) at a 30% margin:

| Model         | In $/1M | Out $/1M | Provider cost | User charged (×1.30) | **Profit** |
|---------------|---------|----------|---------------|----------------------|------------|
| gpt-5.4-mini  | 0.25    | 2.00     | $0.000980     | $0.001274            | $0.000294  |
| gpt-5.5       | 1.25    | 10.00    | $0.004900     | $0.006370            | $0.001470  |
| gpt-5.6-sol   | 2.50    | 20.00    | $0.009800     | $0.012740            | $0.002940  |

Tiny per call — this is a **volume business**. The profit per request scales linearly
with token count and with the margin knob. Cache reads are billed at `input/10`, which
*widens* margin on cache-heavy (agentic) traffic since the upstream cache discount is
larger than the resale discount.

---

## 3. Scaling scenarios

Assume an average **blended provider cost of $0.005 per request** (mix of mini + mid
models, ~1.5k tokens) and the seeded **30% margin**. Profit ≈ `$0.005 × 0.30 =
$0.0015` per request.

| Tier         | Requests / mo | Provider cost | User revenue | **Gross profit / mo** |
|--------------|---------------|---------------|--------------|-----------------------|
| Hobby        | 100,000       | $500          | $650         | **$150**              |
| Side-project | 1,000,000     | $5,000        | $6,500       | **$1,500**            |
| Growing      | 10,000,000    | $50,000       | $65,000      | **$15,000**           |
| Scale        | 100,000,000   | $500,000      | $650,000     | **$150,000**          |

Rule of thumb: **gross profit ≈ 30% of provider spend** at the default margin. Double
the margin to 1.6 and you roughly double the profit per request — but you also raise
your price vs. going direct to the provider, so there is a competitive ceiling (see §5).

---

## 4. Costs that eat the margin (net vs. gross)

The table above is **gross** (revenue − provider cost). Net profit must also cover:

- **Payment fees.** OxaPay crypto settlement (~0.4–1%) on each top-up. On $650 of
  revenue that is ~$3–7.
- **Infra.** Gateway is a thin Go proxy — a $20–100/mo box + Neon Postgres + Redis
  handles the Hobby→Growing tiers comfortably. Bandwidth is negligible (JSON).
- **Failed/refunded requests.** Billing fails *closed* (wallet errors → 402, logged as
  `error`), so you don't pay provider cost on rejected calls. Provider errors after a
  successful call are the main leakage — keep them low with retries/timeouts.
- **Free credits / referrals.** The referral system grants ~5 credits on first top-up
  to both sides (migration `000015`). That's a customer-acquisition cost: model it as
  ~$10 CAC per referred, converted user.

**Net margin** at the Growing tier: ~$15,000 gross − ~$650 fees − ~$200 infra −
referral grants ≈ **$13,000–14,000/mo**, i.e. most of the gross survives because fixed
costs are tiny. This is the appeal of the reseller model: **near-zero marginal cost per
request beyond the provider bill.**

---

## 5. Levers to increase profit

1. **Margin knob.** The single biggest lever — `margin_multiplier` is live-editable.
   1.30 → 1.50 lifts gross margin from 23% to 33% of revenue instantly. Ceiling: users
   can always go direct to OpenAI/Anthropic, so stay below the friction cost of doing
   that (billing, multiple keys, no unified logs). ~20–40% markup is defensible.
2. **Cheap-model routing.** The product name is *Cheapest-Models*: route to the lowest-
   cost model that meets quality, keep the margin %, and win on absolute price while
   holding margin. Cache-heavy agent traffic is the sweet spot (cache billed at 1/10).
3. **Volume tiers / prepaid commitments.** Discount margin slightly for large prepaid
   balances — improves cash flow and lock-in.
4. **Spread across providers.** Negotiated/committed-use discounts upstream drop your
   cost while the user-facing price is unchanged → pure margin expansion.
5. **Value-adds that justify markup.** Unified logs (the rich `/logs` view), one key for
   every model, spend caps, and analytics are the reasons a user pays 30% over direct.
   The richer these are, the more margin the market tolerates.

---

## 6. Break-even

Fixed monthly cost is ~$120 (box + managed Postgres/Redis). At 30% margin and $0.0015
profit/request, break-even is:

```
$120 / $0.0015 ≈ 80,000 requests / month  ≈ 2,700 requests / day
```

Below that you're subsidizing infra; above it every request is ~net profit. A handful of
active agentic users (Claude Code / Codex sessions burn 100k–1M tokens/day each) clears
this easily.

---

## 7. Bottom line

- **Model:** metered reseller; profit = `provider_cost × (margin − 1)` per request.
- **Default margin:** 30% markup (23% gross margin), fully admin-tunable, no redeploy.
- **Cost structure:** near-zero marginal cost, tiny fixed cost → gross ≈ net at scale.
- **Realistic outcomes:** ~$1.5k/mo at 1M requests, ~$15k/mo at 10M, ~$150k/mo at 100M.
- **Growth levers:** margin knob, cheap-model routing, upstream volume discounts, and
  value-adds (unified billing/logs) that keep the markup defensible.

*Update the blended cost and margin with your live numbers; the ratios hold.*

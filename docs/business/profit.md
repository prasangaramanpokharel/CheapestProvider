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
user pays USD ──► OxaPay / Khalti ──► credits added to wallet (1 USD = 1 credit)
                                              │
   API request ──► provider call ($ cost) ──► charge = metered_cost × margin
                                              │
                              revenue = charge − provider_cost  (drawn from wallet)
```

The user is always charged the **metered** price (the full published input/output
rate for the tokens used) times the margin. Our **recorded provider cost** is what we
actually spend upstream — and it can be *lower* than the metered price when the
provider serves tokens from its own prompt cache (see §5, R2). The gap between metered
and recorded cost is extra margin the user never sees.

Two admin-editable knobs, both stored in `platform_settings` (never hardcoded):

| Setting              | Seed default | Meaning                                             |
|----------------------|--------------|-----------------------------------------------------|
| `margin_multiplier`  | **1.30**     | Users are charged `metered_cost × 1.30` (30% markup). |
| `usd_to_credit_rate` | **1.0**      | 1 USD top-up = 1 credit. Margin is applied to *usage*, not to the top-up. |
| `min_topup_usd`      | 5            | Minimum wallet top-up.                              |

A model may also carry a **per-model margin override** (`models.margin_override`,
migration `000021`). When set, it replaces `margin_multiplier` for that model only;
`NULL` (the default) means "use the platform-wide margin" (see §5, R4).

The billing line is essentially one multiply in `internal/api/v1/chat/chat.go`:

```go
margin := d.Margin(ctx)                    // margin_multiplier, cached
if rt.marginOverride != nil { margin = *rt.marginOverride }
charged := meteredCost * margin
```

So **gross margin on usage = `margin − 1`**. At the seeded 1.30 that is a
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
with token count and with the margin knob. When the provider serves input tokens from
its own prompt cache, the user still pays the full input rate but our recorded cost
drops (R2, §5), so cache-heavy (agentic) traffic carries a *wider* margin.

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

Levers 1–3 are **implemented in code**; the rest are operational/strategic.

1. **Margin knob.** The single biggest lever — `margin_multiplier` is live-editable.
   1.30 → 1.50 lifts gross margin from 23% to 33% of revenue instantly. Ceiling: users
   can always go direct to OpenAI/Anthropic, so stay below the friction cost of doing
   that (billing, multiple keys, no unified logs). ~20–40% markup is defensible.

2. **R1 — Cheapest-provider routing** *(`internal/store/catalog.go`)*. When the same
   model slug is served by more than one provider, `GetModelBySlug` resolves to the
   **cheapest routable option**: enabled provider+model with active pricing first, then
   lowest blended (input+output) cost, then lowest `providers.priority`. The user-facing
   price is unchanged, so every cent shaved off the upstream bill is pure margin. For a
   single-provider slug the result is byte-identical to before — zero behaviour change
   until you actually add a second provider for a model.

3. **R2 — Capture the provider's prompt-cache discount** *(`billLatency` in
   `chat.go`)*. Providers bill cache-read input tokens at a fraction of the normal input
   rate (Anthropic ~1/10, OpenAI ~1/2). We already send the system prompt with a cache
   breakpoint. When the provider reports `cache_read` tokens, we lower **only our
   recorded provider cost** by `cache_read_tokens × (input_cost − cache_read_cost)`; the
   user still pays the full metered input rate. The discount becomes margin:

   ```
   metered   = prompt/1e6·input + completion/1e6·output   ← user pays × margin
   recorded  = metered − cache_read/1e6·(input − cache_read_cost)   ← our real spend
   extra margin = metered − recorded
   ```

   `cache_read_cost` per model lives in `model_pricing.cache_read_cost`. Cache-heavy
   agentic traffic (Claude Code / Codex, long stable prefixes) is the sweet spot — the
   more the provider caches, the wider the spread.

4. **R4 — Per-model margin override** *(`models.margin_override`, migration `000021`)*.
   Set a different markup on a single model without touching the global knob. Charge a
   higher margin on cheap high-volume models (users barely notice a few cents) while
   keeping flagship models at a competitive markup. `NULL` = use the global margin, so
   existing models are unaffected.

5. **R5 — `model="auto"` routing to the open pool** *(`internal/api/v1/core/auto.go`,
   migration `000022`)*. A caller sending `model="auto"` lets the gateway pick the model.
   **Free-tier** callers are routed to the cheapest **open-weight** model (DeepSeek, GLM,
   Qwen, MiniMax, Kimi, Llama — flagged `providers.is_open`); **paid** callers may also
   route to premium models. The open models cost a fraction of the flagships but are still
   billed at the platform margin, so *every free `auto` call earns margin on a near-zero
   provider cost* — the open pool converts free-tier volume into revenue while a single
   OpenAI-compatible adapter (`NewCompatible`) keeps all of them in one code path. Combines
   with R1 (cheapest provider among the eligible set) and the global margin knob.

6. **Payment rails.** Both **OxaPay** (crypto/USD) and **Khalti** (wallet/NPR) settle
   top-ups; offering the local rail (Khalti) lowers top-up friction for NPR users and
   widens the funnel.

7. **Volume tiers / prepaid commitments.** Discount margin slightly for large prepaid
   balances — improves cash flow and lock-in.

8. **Upstream committed-use discounts.** Negotiated provider discounts drop your cost
   while the user-facing price is unchanged → pure margin expansion (compounds with R1).

9. **Value-adds that justify markup.** Unified logs (the rich `/logs` view), one key for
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

- **Model:** metered reseller; profit = `metered_cost × margin − provider_cost` per
  request, where `provider_cost` is lowered by cheapest routing (R1) and captured
  cache discounts (R2).
- **Default margin:** 30% markup (23% gross margin), fully admin-tunable, no redeploy;
  overridable per model (R4).
- **Cost structure:** near-zero marginal cost, tiny fixed cost → gross ≈ net at scale.
- **Realistic outcomes:** ~$1.5k/mo at 1M requests, ~$15k/mo at 10M, ~$150k/mo at 100M.
- **Growth levers:** margin knob, cheapest-provider routing (R1), captured cache
  discount (R2), per-model margin (R4), `model="auto"` open-pool routing (R5),
  upstream volume discounts, and value-adds
  (unified billing/logs) that keep the markup defensible.

*Update the blended cost and margin with your live numbers; the ratios hold.*

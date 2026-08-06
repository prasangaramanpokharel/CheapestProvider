# Cache-Hit Revenue & Max Credit Discount — Cheapest-Models AI Gateway

*How the response cache turns requests into near-100% margin, and the safe ceiling
for credit-discount campaigns. Grounded in the live billing code
(`internal/api/v1/chat/billing.go`) and the platform constants documented in
[costs.md](./costs.md) (`margin_multiplier = 1.30`, `usd_to_credit_rate = 1`).
All third-party prices are 2026 published list rates — **verify against each
provider before quoting**, since usage tiers and discounts shift. Retired /
Google-Cloud-only variants are excluded. Read alongside [profit.md](./profit.md),
which defines R2 (provider prompt-cache capture) that this model builds on.*

---

## 1. One number decides the economics: does the request come from our cache?

Every request settles through one billing formula (`billLatency`,
`internal/api/v1/chat/billing.go:48`):

```
charged       = meteredCost × margin        // what the user always pays
providerCost  = meteredCost × [0 if cache hit  |  1 − cache_read_discount otherwise]
profit        = charged − providerCost
```

Two distinct "cache" mechanisms fold into the same line, and it helps to keep them
apart:

| Kind | Where it lives | Effect on our cost | Typical discount |
|---|---|---|---|
| **Response cache (ours)** | Upstash Redis, **exact match + TTL** | `in.cached = true → providerCost = 0` | **100%** of upstream spend |
| **Provider prompt cache (theirs)** | Upstream (Anthropic/OpenAI) | lowers `providers.cache_read_cost` while user pays full metered rate (R2) | ~1/10 input (Claude), ~1/2 (OpenAI) |

This doc is about the **response cache** — the one we fully control (exact match,
`CACHE_TTL` defaulted 5m → **1h** now), and streams now participate in it too, so
agentic traffic replays at full margin.

---

## 2. Real provider costs per 1M tokens (current lineup, no retired models)

Input cache-read is the price the provider charges when it serves a cached prompt
(our R2 discount). Output is never cached.

| Provider / model       | Input $ | Cache read $ | Output $ |
|------------------------|--------:|-------------:|---------:|
| **Claude Haiku 4.5**   | 1.00    | 0.10         | 5.00     |
| **Claude Sonnet 4.6**  | 3.00    | 0.30         | 15.00    |
| **Claude Sonnet 5**    | 3.00    | 0.30         | 15.00    |
| **Claude Opus 4.6**    | 5.00    | 0.50         | 25.00    |
| **Claude Fable 5**     | 10.00   | 1.00         | 50.00    |
| **DeepSeek** (top)     | ~0.27   | ~0.07        | ~1.10    |
| **OpenAI** (GPT-5.x mid) | ~1.25 | ~0.40        | ~10.00   |
| **Kimi** (Moonshot top)| ~0.60   | ~0.15        | ~2.50    |

A typical agentic turn is ~70% input / 30% output. On a **response-cache hit** our
input+output cost is **$0 regardless of model** — the entire metered charge is
profit. (The provider's own cache-read discount, R2, trims the *miss* side further —
see the note in §3.)

---

## 3. Cost per 1,000 turns as cache-hit % rises (response cache)

Baseline per 1,000 turns: **4M input + 1M output**, Sonnet 4.6 rates.
`metered = 4×$3 + 1×$15 = $27.00`; user pays `$27.00 × 1.30 = $35.10`.
A response-cache hit zeroes the full cost of that turn; a miss incurs the full
metered cost (the provider's own prompt-cache read on top trims the miss side
further — an *additional* R2 margin we model separately, so the 0% row lands exactly
on the documented 23.1% base margin).

| Cache hit % | Cost / 1k | User pay / 1k (×1.30) | **Margin** | **Profit / 1k** |
|------------:|----------:|----------------------:|-----------:|----------------:|
| 0%          | $27.00    | $35.10                | 23.1%      | $8.10           |
| 10%         | $24.30    | $35.10                | 30.8%      | $10.80          |
| 25%         | $20.25    | $35.10                | 42.3%      | $14.85          |
| 50%         | $13.50    | $35.10                | 61.5%      | $21.60          |
| 75%         | $6.75     | $35.10                | 80.8%      | $28.35          |
| 100%        | $0.00     | $35.10                | **100%**   | $35.10          |

**Every +10 points of response-cache hit adds roughly +$2.70 profit per 1,000
Sonnet turns** — pure margin the user never sees, because the metered price and the
charged amount are unchanged. The 5m→1h TTL (and stream caching) is what moves
traffic right along this row.

---

## 4. Revenue at 1,000 / 10,000 users across models

Assumption: each active user burns **200 turns/mo** (so 1,000 users → 800M input +
200M output) at a **50% response-cache hit rate** — realistic for agentic/client
traffic with stable system prompts. Revenue shown is **gross margin (profit)**.

| Provider / model     | Metered / 1k users/mo | Cost (50% hit) /1k | **Profit 1k** | **Profit 10k** |
|----------------------|----------------------:|-------------------:|--------------:|---------------:|
| **Claude Haiku 4.5** | $1,800                | $900               | **$1,440**    | **$14,400**    |
| **Claude Sonnet 4.6**| $5,400                | $2,700             | **$4,320**    | **$43,200**    |
| **Claude Opus 4.6**  | $9,000                | $4,500             | **$7,200**    | **$72,000**    |
| **DeepSeek**         | $436                  | $218               | **$349**      | **$3,488**     |
| **OpenAI GPT-5.x**   | $3,000                | $1,500             | **$2,400**    | **$24,000**    |
| **Kimi**             | $980                  | $490               | **$784**      | **$7,840**     |

At **0% hit** the same rows are ~23% of the charged amount (the base margin). Cache
is a **multiplier on margin**, not a different business — it compounds on top of the
23.1% base margin from §3.

---

## 5. Max credit discount you can give (and still profit)

**Constraint:** a discount on what the user pays must never make the charge fall
below our *real* cost of serving, else every use loses money.

```
max discount % = 1 − (provider_cost + opex) / user_pay
```

- **On a response-cache hit** (`provider_cost = 0`), the floor approaches zero, so
  you could discount up to **~90–95% of the metered price** and still break even —
  and up to **~70%** while keeping a healthy ~30% margin.
- **On a cache miss** at the 1.30 multiplier, headroom is only the 23.1% margin: you
  can offer a **~20% discount** on misses before margin disappears (and ~15% if you
  want to keep ≥10% net after opex).

**Practical play (fund the discount *from* the cache margin):**

| Request type | Full margin | Max discount to stay net-positive | Max discount to keep ≥30% margin |
|--------------|------------:|----------------------------------:|---------------------------------:|
| Cache hit (100%) | 100% | ~90% | ~70% |
| Cache miss (23.1%) | 23.1% | ~20% | ~15% |

So a credit-campaign that gives **e.g. ~50% credit "rewards" but only honors them on
cache-assisted traffic** is funded almost entirely by margin that would otherwise be
wasted — users get dramatically cheaper, gross profit still grows with hit rate.
Guardrails:

- Anchor an explicit **cache-hit assumption** (e.g. "≥50%") before committing a
  discount %; below that, per-request profitability drops fast (§4).
- Keep the **miss** rate profitable independently (≤~15% discount) so a flash-crowd
  of cold requests can't turn a campaign net-negative.
- Never discount below break-even on flagships (Fable/Opus) where the miss cost per
  turn is highest — a single warm vs. cold Opus turn is a $0 vs. $25+ server cost.

---

## 6. Levers to raise both hit rate and margin (in priority order)

1. **Longer cache TTL (done):** `CACHE_TTL` default 5m → **1h** (`config.go` +
   `ResponseCacheTTL()`). More within-window repeats replay at 100% margin.
2. **Cache streams (done):** streams now share the response cache — completed streams
   replay as honest SSE; truncated streams are never cached (only `FinishReason != ""`
   is persisted, so a partial answer can't poison future hits).
3. **Stable, cacheable keys:** exact-match key so identical payloads hit. Anything
   that injects randomness (timestamps, non-deterministic system prompts) breaks hits —
   keep client prefixes stable.
4. **Prompt-cache breakpoints (R2):** the provider's own cache-read discount trims the
   *miss* side; more stable prompt prefixes = more provider cache_read = wider spread.
5. **Direct memory of hot prompts:** for truly repeated calls (agent scaffolds), a user
   sends the same prefix → same key → replay. Fewer unique high-volume keys is the target.

---

## 7. Bottom line

- **A response-cache hit moves a request to ~100% margin** (user pays full metered ×
  1.30, our recorded cost = $0); hits are a pure profit multiplier on top of the base
  23.1% margin.
- **Revenue scales linearly with hit rate** — ~+$2.70 profit per 1,000 Sonnet turns
  per +10% of hit rate; at 50% hit, 10,000 users ≈ **$43k/mo gross** on Sonnet, more
  on Opus (≈$72k).
- **Max discount:** ~90% on cache hits, ~20% on misses at the default 1.30 margin;
  to keep ≥30% margin, ~70% on hits and ~15% on misses. Fund aggressive credit
  campaigns with cache margin, and keep cold misses independently profitable.
- The exact TTL and stream-cache behaviour this doc depends on are **implemented and
  unit-tested** (cache replay + non-stream→stream sharing).

*Swap in your live hit rate, blended model mix, and margin; the ratios hold.*

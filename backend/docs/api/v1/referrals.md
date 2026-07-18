# Referrals (Refer & Earn)

Credit-only referral program. Each user has an invite code/link; when a referred friend makes
their **first successful top-up**, **both** sides are credited a configurable bonus
(`referral_reward_credits`, default 5, admin-editable). JWT-authenticated.

## Signing up with a referral
`POST /api/v1/auth/register` accepts an optional `referral_code`:
```json
{ "email": "...", "password": "...", "name": "...", "referral_code": "FRE-a1b2c3d4e5" }
```
An unknown/self/duplicate code is ignored — it never blocks registration. This creates a
**pending** referral linking the referrer → the new user.

## GET /api/v1/referrals
The Refer & Earn overview for the caller.
**200 →**
```json
{
  "code": "FRE-a1b2c3d4e5",
  "invite_link": "http://localhost:8080/invite/FRE-a1b2c3d4e5",
  "friends_signed_up": 7,
  "credits_earned": 20,
  "pending": 3,
  "reward_each": 5,
  "recent": [
    { "friend": "nu*******@gmail.com", "status": "rewarded", "credit": 5, "created_at": "…" },
    { "friend": "jo*******@spike.lat", "status": "pending",  "credit": 0, "created_at": "…" }
  ]
}
```
- `friends_signed_up` — total referrals. `pending` — not yet topped up. `credits_earned` — Σ of
  rewarded bonuses. `reward_each` — bonus per side. `recent` — last 20, friend email **masked**.

## Reward release
Automatic: the referral stays **pending** until the friend's **first successful payment**
(handled in the payment webhook). Then both wallets receive a `referral_bonus` ledger credit and
the referral becomes `rewarded`. Idempotent — never double-credits.

## Notes
- The bonus amount is a platform setting; admins change it via `PATCH /admin/settings`
  (`{ "referral_reward_credits": 20 }`).
- Not built (follow-ups): credit reversal for never-topped-up friends, partner/affiliate program.

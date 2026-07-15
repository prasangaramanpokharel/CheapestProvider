# Usage

JWT-authenticated.

## GET /api/v1/usage/summary
Aggregate usage for the caller.
**200 →**
```json
{ "requests": 12, "prompt_tokens": 1200, "completion_tokens": 600,
  "total_tokens": 1800, "credits_spent": 0.26 }
```

## Stubbed (501)
`GET /api/v1/usage`, `/usage/daily`, `/usage/monthly` — registered, return `501`.
(Per-request history is available today via [`GET /wallet/transactions`](wallet.md) and the
[dashboard](dashboard.md) `recent_requests`.)

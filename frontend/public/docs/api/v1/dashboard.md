# Dashboard

JWT-authenticated. The user's home overview (wallet, usage, top models, recent requests, keys).

## GET /api/v1/dashboard
**200 →**
```json
{
  "wallet": { "balance":49.74,"lifetime_earned":50,"lifetime_spent":0.26, "…":"…" },
  "usage":  { "requests":1,"prompt_tokens":100,"completion_tokens":50,
              "total_tokens":150,"cache_read_tokens":0,"cache_write_tokens":0,
              "credits_spent":0.26,"estimated_cost":0.20,
              "avg_latency_ms":1320,"success_count":1,"error_count":0 },
  "active_api_keys": 1,
  "top_models": [ { "model":"gpt-4o-mini","requests":1,"tokens":150,"credits":0.26 } ],
  "recent_requests": [
    { "id":"uuid","model":"gpt-4o-mini","prompt_tokens":100,"completion_tokens":50,
      "total_tokens":150,"cache_read_tokens":0,"cache_write_tokens":0,
      "estimated_cost":0.20,"credits_charged":0.26,"latency_ms":1320,
      "request_status":"success","created_at":"…" }
  ]
}
```

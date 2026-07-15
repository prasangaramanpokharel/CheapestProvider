# Logs

JWT-authenticated. Rich, paginated request logs for the signed-in user — one row per
AI request with tokens, cache usage, cost, latency, and status.

## GET /api/v1/logs

**Query params**

| param    | type   | default | notes                                            |
|----------|--------|---------|--------------------------------------------------|
| `limit`  | int    | 50      | page size, max 200                               |
| `offset` | int    | 0       | rows to skip                                     |
| `status` | string | —       | filter: `success`, `error`, `timeout`, `cancelled` |
| `model`  | string | —       | filter by model slug                             |
| `search` | string | —       | case-insensitive match on model / ref / path     |

**200 →**
```json
{
  "data": [
    { "id":"uuid","model":"gpt-5.5","provider":"openai",
      "prompt_tokens":1200,"completion_tokens":340,"total_tokens":1540,
      "cache_read_tokens":800,"cache_write_tokens":0,
      "estimated_cost":0.0021,"credits_charged":0.0026,"latency_ms":1830,
      "request_status":"success","request_method":"POST",
      "request_path":"/v1/chat/completions","request_ref":"chat","created_at":"…" }
  ],
  "total": 128,
  "limit": 25,
  "offset": 0
}
```

Pagination is server-side: fetch pages with `limit`/`offset`; `total` drives the page count.

# API Reference

The gateway exposes an **Anthropic Messages API**-compatible surface. Clients
configure only a Base URL and an API Key.

## Base URL

```
https://<your-gateway-host>/v1
```

## Authentication

Send your gateway API key using the Anthropic-style header:

```
x-api-key: <YOUR_GATEWAY_API_KEY>
anthropic-version: 2023-06-01
```

## Create a Message

```
POST /v1/messages
```

Request and response bodies follow the Anthropic Messages API, including:

- Streaming responses via SSE (`"stream": true`)
- Vision/image content blocks
- Tool/function calling
- Prompt caching

### Example

```bash
curl https://<your-gateway-host>/v1/messages \
  -H "x-api-key: $GATEWAY_API_KEY" \
  -H "anthropic-version: 2023-06-01" \
  -H "content-type: application/json" \
  -d '{
    "model": "claude-3-5-sonnet",
    "max_tokens": 1024,
    "messages": [{"role": "user", "content": "Hello"}]
  }'
```

The `model` field is resolved by the gateway router to the optimal available
provider based on cost, latency, availability, and feature support. Clients do
not need to know which provider ultimately serves the request.

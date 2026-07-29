-- +goose Up
-- 000051_set_opencodezen_fallback_vision (up)
-- Configure vision fallback for text-only OpenCode Zen models so image requests
-- are routed through the vision engine instead of failing. Gemini 3.5 Flash Lite
-- already has native vision support (supports_images=true) and is excluded.
UPDATE models m
SET supports_images = false,
    fallback_vision = 'qwen-vl-flash'
WHERE m.slug IN (
    'ling-3.0-flash-free',
    'laguna-s-2.1-free',
    'north-mini-code-free',
    'nemotron-3-ultra-free',
    'deepseek-v4-flash-free',
    'mimo-v2.5-free',
    'big-pickle-free'
)
  AND m.provider_id = (SELECT id FROM providers WHERE slug = 'opencodezen');

-- +goose Down
-- 000051_set_opencodezen_fallback_vision (down)
UPDATE models m
SET supports_images = false,
    fallback_vision = NULL
WHERE m.slug IN (
    'ling-3.0-flash-free',
    'laguna-s-2.1-free',
    'north-mini-code-free',
    'nemotron-3-ultra-free',
    'deepseek-v4-flash-free',
    'mimo-v2.5-free',
    'big-pickle-free'
)
  AND m.provider_id = (SELECT id FROM providers WHERE slug = 'opencodezen');

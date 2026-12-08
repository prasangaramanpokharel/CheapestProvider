-- +goose Up
-- 000053_audit_providers_and_models (up)
-- Disable providers with invalid/expired keys or zero quota (kimi, glm, llama, openai, opencodezen).
-- Fix OpenRouter model wire slugs via upstream_model_id and add working free models.
-- Assign verified working models to plans.

-- 1. Disable non-working providers and their models
UPDATE providers SET enabled = false WHERE slug IN ('kimi', 'glm', 'llama', 'openai', 'opencodezen');
UPDATE models SET enabled = false WHERE provider_id IN (SELECT id FROM providers WHERE slug IN ('kimi', 'glm', 'llama', 'openai', 'opencodezen'));

-- Disable Comet models with exhausted balance
UPDATE models SET enabled = false WHERE slug = 'claude-haiku-4-5-20251001' AND provider_id = (SELECT id FROM providers WHERE slug = 'comet');

-- 2. Update OpenRouter models with exact official upstream slugs
UPDATE models
SET upstream_model_id = 'nvidia/nemotron-3-nano-omni-30b-a3b-reasoning:free',
    supports_stream = true,
    supports_tools = true,
    enabled = true
WHERE slug = 'nemotron-nano' AND provider_id = (SELECT id FROM providers WHERE slug = 'openrouter');

UPDATE models
SET upstream_model_id = 'nvidia/nemotron-3.5-super-vl:free',
    supports_stream = true,
    supports_tools = true,
    supports_images = true,
    enabled = true
WHERE slug = 'nemotron-super' AND provider_id = (SELECT id FROM providers WHERE slug = 'openrouter');

UPDATE models
SET upstream_model_id = 'google/gemma-4-31b-it:free',
    enabled = false
WHERE slug = 'gemma-4-31b' AND provider_id = (SELECT id FROM providers WHERE slug = 'openrouter');

-- Insert additional verified free OpenRouter models
INSERT INTO models (provider_id, slug, display_name, upstream_model_id, supports_stream, supports_tools, supports_images, supports_reasoning, supports_thinking, context_window, enabled)
SELECT p.id, 'ling-3.2-flash', 'Ling 3.2 Flash (free)', 'inclusionai/ling-3.2-flash:free', true, true, true, false, false, 32768, true
FROM providers p WHERE p.slug = 'openrouter'
ON CONFLICT (provider_id, slug) DO UPDATE
SET upstream_model_id = EXCLUDED.upstream_model_id,
    supports_stream = true,
    supports_images = true,
    enabled = true;

INSERT INTO models (provider_id, slug, display_name, upstream_model_id, supports_stream, supports_tools, supports_images, supports_reasoning, supports_thinking, context_window, enabled)
SELECT p.id, 'particle-1', 'Particle 1 (free)', 'particle-ai/particle-1:free', true, true, true, false, false, 32768, true
FROM providers p WHERE p.slug = 'openrouter'
ON CONFLICT (provider_id, slug) DO UPDATE
SET upstream_model_id = EXCLUDED.upstream_model_id,
    supports_stream = true,
    supports_images = true,
    enabled = true;

-- 3. Connect verified working models to free and Aniversary plans
INSERT INTO plan_models (plan_id, model_id)
SELECT pl.id, m.id
FROM plans pl
CROSS JOIN models m
WHERE pl.name IN ('free', 'Aniversary')
  AND m.slug IN ('nemotron-nano', 'nemotron-super', 'ling-3.2-flash')
  AND m.provider_id = (SELECT id FROM providers WHERE slug = 'openrouter')
ON CONFLICT DO NOTHING;

-- +goose Down
-- 000053_audit_providers_and_models (down)
UPDATE providers SET enabled = true WHERE slug IN ('kimi', 'glm', 'llama', 'openai', 'opencodezen');
UPDATE models SET enabled = true WHERE provider_id IN (SELECT id FROM providers WHERE slug IN ('kimi', 'glm', 'llama', 'openai', 'opencodezen'));

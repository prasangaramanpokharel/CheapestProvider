-- +goose Up
-- 000022_auto_pool (up)
-- Open-model pool for model="auto" routing. Flags which providers serve
-- open-weight models (the free-tier auto pool) and seeds the remaining pool
-- providers (GLM, MiniMax, Llama) with representative models and pricing.
-- Idempotent (safe to re-run), mirroring 000009's seed pattern. Costs are
-- credits per 1,000,000 tokens (1 credit = 1 USD).

-- is_open marks open-weight providers. auto routing offers these to every user;
-- premium (closed) providers are offered only to paid callers.
ALTER TABLE providers
    ADD COLUMN IF NOT EXISTS is_open boolean NOT NULL DEFAULT false;

-- Mark the already-seeded open providers.
UPDATE providers SET is_open = true WHERE slug IN ('deepseek', 'qwen', 'kimi');

-- New open providers (priority continues the 000009 sequence).
INSERT INTO providers (slug, display_name, priority, enabled, is_open) VALUES
    ('glm',     'Zhipu GLM',   80, true, true),
    ('minimax', 'MiniMax',     90, true, true),
    ('llama',   'Llama (Groq)', 100, true, true)
ON CONFLICT (slug) DO NOTHING;

-- Models. (provider_slug, model_slug, display_name, stream, tools, images, reasoning, thinking, context_window)
INSERT INTO models (provider_id, slug, display_name, supports_stream, supports_tools, supports_images, supports_reasoning, supports_thinking, context_window)
SELECT p.id, v.slug, v.display_name, v.stream, v.tools, v.images, v.reasoning, v.thinking, v.ctx
FROM (VALUES
    ('glm',     'glm-4-flash',   'GLM-4 Flash',   true, true, false, false, false, 128000),
    ('minimax', 'minimax-text-01', 'MiniMax Text 01', true, true, false, false, false, 245760),
    ('llama',   'llama-3.3-70b', 'Llama 3.3 70B', true, true, false, false, false, 131072)
) AS v(provider_slug, slug, display_name, stream, tools, images, reasoning, thinking, ctx)
JOIN providers p ON p.slug = v.provider_slug
ON CONFLICT (provider_id, slug) DO NOTHING;

-- Active pricing (input_cost / output_cost per 1M tokens). Insert only if the
-- model has no open pricing row yet.
INSERT INTO model_pricing (model_id, input_cost, output_cost, cache_read_cost, cache_write_cost, image_cost)
SELECT m.id, v.input_cost, v.output_cost, v.cache_read, v.cache_write, v.image
FROM (VALUES
    ('glm-4-flash',     0.10, 0.10, 0, 0, 0),
    ('minimax-text-01', 0.20, 1.10, 0, 0, 0),
    ('llama-3.3-70b',   0.59, 0.79, 0, 0, 0)
) AS v(slug, input_cost, output_cost, cache_read, cache_write, image)
JOIN models m ON m.slug = v.slug
WHERE NOT EXISTS (
    SELECT 1 FROM model_pricing pr WHERE pr.model_id = m.id AND pr.effective_to IS NULL
);

-- +goose Down
-- 000022_auto_pool (down)
-- Remove the seeded pool pricing/models/providers, then drop is_open. Pricing
-- and models cascade from provider removal, but we delete explicitly so a
-- partial up (is_open added, seeds applied) reverts cleanly either way.
DELETE FROM model_pricing pr USING models m
 WHERE pr.model_id = m.id
   AND m.slug IN ('glm-4-flash', 'minimax-text-01', 'llama-3.3-70b');

DELETE FROM models m USING providers p
 WHERE m.provider_id = p.id
   AND p.slug IN ('glm', 'minimax', 'llama');

DELETE FROM providers WHERE slug IN ('glm', 'minimax', 'llama');

ALTER TABLE providers DROP COLUMN IF EXISTS is_open;


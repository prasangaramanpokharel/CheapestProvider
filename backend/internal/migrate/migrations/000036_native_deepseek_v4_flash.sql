-- +goose Up
-- 000036_native_deepseek_v4_flash (up)
-- Add a per-model upstream (wire) name so a catalog slug can differ from the
-- model id sent to the provider, then serve deepseek-v4-flash natively.
--
-- The catalog slug is what a user requests and what billing/cache key off; the
-- upstream_model_id is what we put in the provider request "model" field. Null
-- means "same as slug" (unchanged for every existing row). DeepSeek's native API
-- only accepts deepseek-chat/deepseek-reasoner, so the branded slug maps there.
--
-- Routing: GetModelBySlug prefers the cheapest route, then lowest provider
-- priority. Pricing the native row identically to Comet's (0.12/0.24) makes the
-- native deepseek provider (priority 40) win the tie over comet (priority 110),
-- so deepseek-v4-flash serves natively first and falls back to Comet on failure.
-- Costs are credits per 1,000,000 tokens (1 credit = 1 USD).

ALTER TABLE models ADD COLUMN IF NOT EXISTS upstream_model_id text;

INSERT INTO models (provider_id, slug, display_name, upstream_model_id, supports_stream, supports_tools, supports_images, supports_reasoning, supports_thinking, context_window)
SELECT p.id, v.slug, v.display_name, v.upstream, v.stream, v.tools, v.images, v.reasoning, v.thinking, v.ctx
FROM (VALUES
    ('deepseek', 'deepseek-v4-flash', 'DeepSeek V4 Flash', 'deepseek-chat', true, true, false, false, false, 64000)
) AS v(provider_slug, slug, display_name, upstream, stream, tools, images, reasoning, thinking, ctx)
JOIN providers p ON p.slug = v.provider_slug
ON CONFLICT (provider_id, slug) DO NOTHING;

INSERT INTO model_pricing (model_id, input_cost, output_cost, cache_read_cost, cache_write_cost, image_cost)
SELECT m.id, v.input_cost, v.output_cost, v.cache_read, v.cache_write, v.image
FROM (VALUES
    ('deepseek-v4-flash', 0.12, 0.24, 0.07, 0, 0)
) AS v(slug, input_cost, output_cost, cache_read, cache_write, image)
JOIN models m ON m.slug = v.slug AND m.provider_id = (SELECT id FROM providers WHERE slug = 'deepseek')
WHERE NOT EXISTS (
    SELECT 1 FROM model_pricing pr WHERE pr.model_id = m.id AND pr.effective_to IS NULL
);

-- +goose Down
-- 000036_native_deepseek_v4_flash (down)
DELETE FROM model_pricing pr USING models m
 WHERE pr.model_id = m.id AND m.slug = 'deepseek-v4-flash'
   AND m.provider_id = (SELECT id FROM providers WHERE slug = 'deepseek');
DELETE FROM models
 WHERE slug = 'deepseek-v4-flash' AND provider_id = (SELECT id FROM providers WHERE slug = 'deepseek');
ALTER TABLE models DROP COLUMN IF EXISTS upstream_model_id;


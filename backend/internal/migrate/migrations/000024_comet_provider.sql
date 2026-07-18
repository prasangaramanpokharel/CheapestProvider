-- +goose Up
-- 000024_comet_provider (up)
-- CometAPI: an OpenAI-compatible aggregator serving premium models (GPT, Claude).
-- Registered through the shared NewCompatible adapter (POST /v1/chat/completions,
-- Bearer auth). Marked closed (is_open=false) so it is offered to paid callers on
-- model="auto" and via direct model slug. Idempotent, mirroring 000009's pattern.
-- Costs are credits per 1,000,000 tokens (1 credit = 1 USD).

INSERT INTO providers (slug, display_name, priority, enabled, is_open) VALUES
    ('comet', 'CometAPI', 110, true, false)
ON CONFLICT (slug) DO NOTHING;

-- Models. (provider_slug, model_slug, display_name, stream, tools, images, reasoning, thinking, context_window)
INSERT INTO models (provider_id, slug, display_name, supports_stream, supports_tools, supports_images, supports_reasoning, supports_thinking, context_window)
SELECT p.id, v.slug, v.display_name, v.stream, v.tools, v.images, v.reasoning, v.thinking, v.ctx
FROM (VALUES
    ('comet', 'gpt-5.6-sol',    'GPT-5.6 Sol (Comet)',   true, true, true, true,  false, 400000),
    ('comet', 'claude-sonnet-5', 'Claude Sonnet 5 (Comet)', true, true, true, false, true,  200000)
) AS v(provider_slug, slug, display_name, stream, tools, images, reasoning, thinking, ctx)
JOIN providers p ON p.slug = v.provider_slug
ON CONFLICT (provider_id, slug) DO NOTHING;

-- Active pricing (input_cost / output_cost per 1M tokens).
INSERT INTO model_pricing (model_id, input_cost, output_cost, cache_read_cost, cache_write_cost, image_cost)
SELECT m.id, v.input_cost, v.output_cost, v.cache_read, v.cache_write, v.image
FROM (VALUES
    ('gpt-5.6-sol',    2.50, 20.00, 0.25, 0, 0),
    ('claude-sonnet-5', 3.00, 15.00, 0.30, 0, 0)
) AS v(slug, input_cost, output_cost, cache_read, cache_write, image)
JOIN models m ON m.slug = v.slug
WHERE NOT EXISTS (
    SELECT 1 FROM model_pricing pr WHERE pr.model_id = m.id AND pr.effective_to IS NULL
);

-- +goose Down
-- 000024_comet_provider (down)
-- Remove the CometAPI provider, its models, and pricing.
DELETE FROM model_pricing pr USING models m
 WHERE pr.model_id = m.id
   AND m.slug IN ('gpt-5.6-sol', 'claude-sonnet-5');

DELETE FROM models m USING providers p
 WHERE m.provider_id = p.id
   AND p.slug = 'comet';

DELETE FROM providers WHERE slug = 'comet';


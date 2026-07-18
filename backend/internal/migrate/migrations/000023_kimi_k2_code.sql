-- +goose Up
-- 000023_kimi_k2_code (up)
-- Route the free-tier auto pool to a cheap, tool-capable Kimi model for Claude
-- Code. Adds kimi-k2.7-code (262K ctx, function calling) and retires the legacy
-- moonshot-v1-8k from the pool so auto selects the K2 code model. Idempotent,
-- mirroring 000009's seed pattern. Costs are credits per 1,000,000 tokens.

-- New tool-capable Kimi model. Pricing per Kimi platform: $0.95 cache-miss input,
-- $0.19 cache-hit input (captured as margin via cache_read_cost), $4.00 output.
INSERT INTO models (provider_id, slug, display_name, supports_stream, supports_tools, supports_images, supports_reasoning, supports_thinking, context_window)
SELECT p.id, v.slug, v.display_name, v.stream, v.tools, v.images, v.reasoning, v.thinking, v.ctx
FROM (VALUES
    ('kimi', 'kimi-k2.7-code', 'Kimi K2.7 Code', true, true, false, false, false, 262144)
) AS v(provider_slug, slug, display_name, stream, tools, images, reasoning, thinking, ctx)
JOIN providers p ON p.slug = v.provider_slug
ON CONFLICT (provider_id, slug) DO NOTHING;

INSERT INTO model_pricing (model_id, input_cost, output_cost, cache_read_cost, cache_write_cost, image_cost)
SELECT m.id, v.input_cost, v.output_cost, v.cache_read, v.cache_write, v.image
FROM (VALUES
    ('kimi-k2.7-code', 0.95, 4.00, 0.19, 0, 0)
) AS v(slug, input_cost, output_cost, cache_read, cache_write, image)
JOIN models m ON m.slug = v.slug
WHERE NOT EXISTS (
    SELECT 1 FROM model_pricing pr WHERE pr.model_id = m.id AND pr.effective_to IS NULL
);

-- Retire the legacy moonshot-v1-8k so auto routing lands on kimi-k2.7-code.
UPDATE models SET enabled = false WHERE slug = 'moonshot-v1-8k';

-- +goose Down
-- 000023_kimi_k2_code (down)
-- Re-enable the legacy Kimi model and drop the K2 code model + its pricing.
UPDATE models SET enabled = true WHERE slug = 'moonshot-v1-8k';

DELETE FROM model_pricing pr USING models m
 WHERE pr.model_id = m.id
   AND m.slug = 'kimi-k2.7-code';

DELETE FROM models WHERE slug = 'kimi-k2.7-code';


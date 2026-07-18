-- +goose Up
-- 000037_kimi_flagship_models (up)
-- Add officially-priced Kimi flagship + coding models so users (paid callers in
-- particular) can request them by slug. Kimi is an is_open provider that speaks
-- OpenAI-compatible and forwards the model name on the wire, so this is a pure
-- data seed — no code change. Idempotent, mirroring 000023. Costs are credits
-- per 1,000,000 tokens (1 credit = 1 USD). Pricing is Moonshot's published rate:
-- input_cost = cache-miss input, cache_read_cost = cache-hit input.
-- Only models with official published pricing are included; preview/unpriced
-- SKUs are intentionally omitted.

INSERT INTO models (provider_id, slug, display_name, supports_stream, supports_tools, supports_images, supports_reasoning, supports_thinking, context_window)
SELECT p.id, v.slug, v.display_name, v.stream, v.tools, v.images, v.reasoning, v.thinking, v.ctx
FROM (VALUES
    ('kimi', 'kimi-k3',                   'Kimi K3',                    true, true, false, true, true,  1048576),
    ('kimi', 'kimi-k2.6',                 'Kimi K2.6',                  true, true, true,  true, true,  262144),
    ('kimi', 'kimi-k2.5',                 'Kimi K2.5',                  true, true, true,  true, true,  262144),
    ('kimi', 'kimi-k2.7-code-highspeed', 'Kimi K2.7 Code HighSpeed',   true, true, false, false, false, 262144)
) AS v(provider_slug, slug, display_name, stream, tools, images, reasoning, thinking, ctx)
JOIN providers p ON p.slug = v.provider_slug
ON CONFLICT (provider_id, slug) DO NOTHING;

INSERT INTO model_pricing (model_id, input_cost, output_cost, cache_read_cost, cache_write_cost, image_cost)
SELECT m.id, v.input_cost, v.output_cost, v.cache_read, v.cache_write, v.image
FROM (VALUES
    ('kimi-k3',                   3.00, 15.00, 0.30, 0, 0),
    ('kimi-k2.6',                 0.95,  4.00, 0.16, 0, 0),
    ('kimi-k2.5',                 0.60,  3.00, 0.10, 0, 0),
    ('kimi-k2.7-code-highspeed', 1.90,  8.00, 0.38, 0, 0)
) AS v(slug, input_cost, output_cost, cache_read, cache_write, image)
JOIN models m ON m.slug = v.slug
WHERE NOT EXISTS (
    SELECT 1 FROM model_pricing pr WHERE pr.model_id = m.id AND pr.effective_to IS NULL
);

-- +goose Down
-- 000037_kimi_flagship_models (down)
-- Drop the seeded Kimi flagship + coding models and their pricing.
DELETE FROM model_pricing pr USING models m
 WHERE pr.model_id = m.id
   AND m.slug IN ('kimi-k3', 'kimi-k2.6', 'kimi-k2.5', 'kimi-k2.7-code-highspeed');

DELETE FROM models
 WHERE slug IN ('kimi-k3', 'kimi-k2.6', 'kimi-k2.5', 'kimi-k2.7-code-highspeed');


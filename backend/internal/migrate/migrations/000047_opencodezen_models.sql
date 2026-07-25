-- +goose Up
-- 000047_opencodezen_models (up)
-- Seed the OpenCode Zen provider and its free model catalog. OpenCode Zen is an
-- OpenAI-compatible free provider that exposes several open-weight models.
-- Idempotent (safe to re-run).

INSERT INTO providers (slug, display_name, priority, enabled, is_open)
VALUES ('opencodezen', 'OpenCode Zen', 5, true, true)
ON CONFLICT (slug) DO NOTHING;

INSERT INTO models (provider_id, slug, display_name, upstream_model_id, supports_stream, supports_tools, supports_images, supports_reasoning, supports_thinking, context_window)
SELECT p.id, v.slug, v.display_name, v.upstream, v.stream, v.tools, v.images, v.reasoning, v.thinking, v.ctx
FROM (VALUES
    ('ling-3.0-flash',      'Ling 3.0 Flash',     NULL, true,  false, false, true,  false, 131072),
    ('laguna-s-2.1',        'Laguna S 2.1',       NULL, true,  false, false, true,  false, 131072),
    ('north-mini-code',     'North Mini Code',     NULL, true,  true,  false, true,  false, 131072),
    ('nemotron-3-ultra',    'Nemotron 3 Ultra',    NULL, true,  true,  false, true,  false, 131072),
    ('deepseek-v4-flash',   'DeepSeek V4 Flash',   NULL, true,  true,  false, true,  false, 131072),
    ('mimo-v2.5',           'MiMo V2.5',           NULL, true,  false, false, true,  false, 131072),
    ('big-pickle',          'Big Pickle',          NULL, true,  false, false, false, false, 8192),
    ('gemini-3.5-flash-lite', 'Gemini 3.5 Flash Lite', NULL, true, true, true, true, false, 131072)
) AS v(slug, display_name, upstream, stream, tools, images, reasoning, thinking, ctx)
JOIN providers p ON p.slug = 'opencodezen'
ON CONFLICT (provider_id, slug) DO NOTHING;

INSERT INTO model_pricing (model_id, input_cost, output_cost, cache_read_cost, cache_write_cost, image_cost)
SELECT m.id, v.input_cost, v.output_cost, v.cache_read, v.cache_write, v.image
FROM (VALUES
    ('ling-3.0-flash',        0.05, 0.15, 0, 0, 0),
    ('laguna-s-2.1',          0.05, 0.15, 0, 0, 0),
    ('north-mini-code',       0.10, 0.30, 0, 0, 0),
    ('nemotron-3-ultra',      0.10, 0.30, 0, 0, 0),
    ('deepseek-v4-flash',     0.05, 0.15, 0, 0, 0),
    ('mimo-v2.5',             0.05, 0.15, 0, 0, 0),
    ('big-pickle',            0.02, 0.05, 0, 0, 0),
    ('gemini-3.5-flash-lite', 0.05, 0.15, 0, 0, 0)
) AS v(slug, input_cost, output_cost, cache_read, cache_write, image)
JOIN models m ON m.slug = v.slug
JOIN providers p ON p.id = m.provider_id AND p.slug = 'opencodezen'
WHERE NOT EXISTS (
    SELECT 1 FROM model_pricing pr WHERE pr.model_id = m.id AND pr.effective_to IS NULL
);

-- +goose Down
-- 000047_opencodezen_models (down)
DELETE FROM model_pricing pr USING models m, providers p
 WHERE pr.model_id = m.id AND m.provider_id = p.id AND p.slug = 'opencodezen';

DELETE FROM models m USING providers p
 WHERE m.provider_id = p.id AND p.slug = 'opencodezen';

DELETE FROM providers WHERE slug = 'opencodezen';

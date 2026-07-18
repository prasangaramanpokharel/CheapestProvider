-- +goose Up
-- 000016_seed_gpt5_models (up)
-- Seed the GPT-5.x generation so passthrough requests are priced.

INSERT INTO models (provider_id, slug, display_name, supports_stream, supports_tools, supports_images, supports_reasoning, supports_thinking, context_window)
SELECT p.id, v.slug, v.display_name, true, true, true, true, false, 400000
FROM (VALUES
    ('gpt-5.6-sol',   'GPT-5.6 Sol'),
    ('gpt-5.6-terra', 'GPT-5.6 Terra'),
    ('gpt-5.6-luna',  'GPT-5.6 Luna'),
    ('gpt-5.5',       'GPT-5.5'),
    ('gpt-5.4',       'GPT-5.4'),
    ('gpt-5.4-mini',  'GPT-5.4 mini'),
    ('gpt-5.2',       'GPT-5.2')
) AS v(slug, display_name)
JOIN providers p ON p.slug = 'openai'
ON CONFLICT (provider_id, slug) DO NOTHING;

-- Pricing per 1M tokens (input, output).
INSERT INTO model_pricing (model_id, input_cost, output_cost, cache_read_cost, cache_write_cost, image_cost)
SELECT m.id, v.input_cost, v.output_cost, v.input_cost / 10, 0, 0
FROM (VALUES
    ('gpt-5.6-sol',   2.50, 20.00),
    ('gpt-5.6-terra', 1.25, 10.00),
    ('gpt-5.6-luna',  0.25,  2.00),
    ('gpt-5.5',       1.25, 10.00),
    ('gpt-5.4',       1.25, 10.00),
    ('gpt-5.4-mini',  0.25,  2.00),
    ('gpt-5.2',       1.75, 14.00)
) AS v(slug, input_cost, output_cost)
JOIN models m ON m.slug = v.slug
WHERE NOT EXISTS (
    SELECT 1 FROM model_pricing pr WHERE pr.model_id = m.id AND pr.effective_to IS NULL
);

-- +goose Down
-- 000016_seed_gpt5_models (down)
DELETE FROM model_pricing WHERE model_id IN (
    SELECT id FROM models WHERE slug IN (
        'gpt-5.6-sol','gpt-5.6-terra','gpt-5.6-luna','gpt-5.5','gpt-5.4','gpt-5.4-mini','gpt-5.2'
    )
);
DELETE FROM models WHERE slug IN (
    'gpt-5.6-sol','gpt-5.6-terra','gpt-5.6-luna','gpt-5.5','gpt-5.4','gpt-5.4-mini','gpt-5.2'
);


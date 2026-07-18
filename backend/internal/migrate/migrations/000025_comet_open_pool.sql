-- +goose Up
-- 000025_comet_open_pool (up)
-- Make CometAPI part of the free-tier auto pool and correct the 000024 seed.
-- CometAPI aggregates many providers behind one OpenAI-compatible endpoint and
-- serves cheap, tool-capable open-weight models (DeepSeek V4, GPT-4.1 nano), so
-- it belongs in the open pool alongside GLM/Kimi. The 000024 seed guessed a
-- non-existent model (gpt-5.6-sol) and mispriced claude-sonnet-5; both are fixed
-- here against the live /api/models catalog. Idempotent. Costs are credits per
-- 1,000,000 tokens (1 credit = 1 USD).

-- CometAPI is now open (free-tier auto may route to it).
UPDATE providers SET is_open = true WHERE slug = 'comet';

-- Drop the bogus 000024 model (gpt-5.6-sol is not in Comet's catalog).
DELETE FROM model_pricing pr USING models m
 WHERE pr.model_id = m.id AND m.slug = 'gpt-5.6-sol' AND m.provider_id = (SELECT id FROM providers WHERE slug = 'comet');
DELETE FROM models
 WHERE slug = 'gpt-5.6-sol' AND provider_id = (SELECT id FROM providers WHERE slug = 'comet');

-- Cheap, tool-capable open-weight models served by CometAPI.
INSERT INTO models (provider_id, slug, display_name, supports_stream, supports_tools, supports_images, supports_reasoning, supports_thinking, context_window)
SELECT p.id, v.slug, v.display_name, v.stream, v.tools, v.images, v.reasoning, v.thinking, v.ctx
FROM (VALUES
    ('comet', 'deepseek-v4-flash',        'DeepSeek V4 Flash (Comet)', true, true, false, false, false, 128000),
    ('comet', 'deepseek-v3.2',            'DeepSeek V3.2 (Comet)',     true, true, false, false, false, 128000),
    ('comet', 'gpt-4.1-nano-2025-04-14',  'GPT-4.1 nano (Comet)',      true, true, true,  false, false, 1000000)
) AS v(provider_slug, slug, display_name, stream, tools, images, reasoning, thinking, ctx)
JOIN providers p ON p.slug = v.provider_slug
ON CONFLICT (provider_id, slug) DO NOTHING;

INSERT INTO model_pricing (model_id, input_cost, output_cost, cache_read_cost, cache_write_cost, image_cost)
SELECT m.id, v.input_cost, v.output_cost, v.cache_read, v.cache_write, v.image
FROM (VALUES
    ('deepseek-v4-flash',       0.12,  0.24,  0, 0, 0),
    ('deepseek-v3.2',           0.216, 0.346, 0, 0, 0),
    ('gpt-4.1-nano-2025-04-14', 0.08,  0.32,  0, 0, 0)
) AS v(slug, input_cost, output_cost, cache_read, cache_write, image)
JOIN models m ON m.slug = v.slug AND m.provider_id = (SELECT id FROM providers WHERE slug = 'comet')
WHERE NOT EXISTS (
    SELECT 1 FROM model_pricing pr WHERE pr.model_id = m.id AND pr.effective_to IS NULL
);

-- Correct claude-sonnet-5 pricing to Comet's live rate (1.60 in / 8.00 out).
UPDATE model_pricing pr SET input_cost = 1.60, output_cost = 8.00
  FROM models m
 WHERE pr.model_id = m.id AND pr.effective_to IS NULL
   AND m.slug = 'claude-sonnet-5' AND m.provider_id = (SELECT id FROM providers WHERE slug = 'comet');

-- +goose Down
-- 000025_comet_open_pool (down)
-- Revert CometAPI to a closed provider, remove the added open models, restore
-- the original claude-sonnet-5 seed price, and re-add the placeholder model.
UPDATE model_pricing pr SET input_cost = 3.00, output_cost = 15.00
  FROM models m
 WHERE pr.model_id = m.id AND pr.effective_to IS NULL
   AND m.slug = 'claude-sonnet-5' AND m.provider_id = (SELECT id FROM providers WHERE slug = 'comet');

DELETE FROM model_pricing pr USING models m
 WHERE pr.model_id = m.id
   AND m.provider_id = (SELECT id FROM providers WHERE slug = 'comet')
   AND m.slug IN ('deepseek-v4-flash', 'deepseek-v3.2', 'gpt-4.1-nano-2025-04-14');

DELETE FROM models
 WHERE provider_id = (SELECT id FROM providers WHERE slug = 'comet')
   AND slug IN ('deepseek-v4-flash', 'deepseek-v3.2', 'gpt-4.1-nano-2025-04-14');

UPDATE providers SET is_open = false WHERE slug = 'comet';


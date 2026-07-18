-- +goose Up
-- 000026_fix_glm_and_claude_fallback (up)
-- Two fixes surfaced by live testing:
--   1. The GLM free model was seeded with a non-existent code (glm-4-flash).
--      Zhipu's real free, tool-capable model is glm-4.5-flash.
--   2. Claude Code sends current Claude model names (claude-opus-4-8,
--      claude-sonnet-4-6, claude-haiku-4-5). With no ANTHROPIC_API_KEY set, these
--      must fall back to CometAPI (which serves the same names) instead of the
--      openai default provider. Seeding them under the comet provider makes
--      GetModelBySlug resolve them to CometAPI automatically.
-- Idempotent. Costs are credits per 1,000,000 tokens (1 credit = 1 USD).

-- Fix 1: correct the GLM model slug in place (keeps its pricing row).
UPDATE models
   SET slug = 'glm-4.5-flash', display_name = 'GLM-4.5 Flash'
 WHERE slug = 'glm-4-flash'
   AND provider_id = (SELECT id FROM providers WHERE slug = 'glm');

-- Fix 2: Claude models served by CometAPI so Claude Code works without an
-- Anthropic key. Prices match Comet's live catalog.
INSERT INTO models (provider_id, slug, display_name, supports_stream, supports_tools, supports_images, supports_reasoning, supports_thinking, context_window)
SELECT p.id, v.slug, v.display_name, v.stream, v.tools, v.images, v.reasoning, v.thinking, v.ctx
FROM (VALUES
    ('comet', 'claude-opus-4-8',              'Claude Opus 4.8 (Comet)',   true, true, true, false, true, 200000),
    ('comet', 'claude-sonnet-4-6',            'Claude Sonnet 4.6 (Comet)', true, true, true, false, true, 200000),
    ('comet', 'claude-haiku-4-5-20251001',    'Claude Haiku 4.5 (Comet)',  true, true, true, false, true, 200000)
) AS v(provider_slug, slug, display_name, stream, tools, images, reasoning, thinking, ctx)
JOIN providers p ON p.slug = v.provider_slug
ON CONFLICT (provider_id, slug) DO NOTHING;

INSERT INTO model_pricing (model_id, input_cost, output_cost, cache_read_cost, cache_write_cost, image_cost)
SELECT m.id, v.input_cost, v.output_cost, v.cache_read, v.cache_write, v.image
FROM (VALUES
    ('claude-opus-4-8',           4.00, 20.00, 0, 0, 0),
    ('claude-sonnet-4-6',         2.40, 12.00, 0, 0, 0),
    ('claude-haiku-4-5-20251001', 0.80,  4.00, 0, 0, 0)
) AS v(slug, input_cost, output_cost, cache_read, cache_write, image)
JOIN models m ON m.slug = v.slug AND m.provider_id = (SELECT id FROM providers WHERE slug = 'comet')
WHERE NOT EXISTS (
    SELECT 1 FROM model_pricing pr WHERE pr.model_id = m.id AND pr.effective_to IS NULL
);

-- +goose Down
-- 000026_fix_glm_and_claude_fallback (down)
-- Revert the GLM slug fix and remove the Comet-served Claude fallback models.
UPDATE models
   SET slug = 'glm-4-flash', display_name = 'GLM-4 Flash'
 WHERE slug = 'glm-4.5-flash'
   AND provider_id = (SELECT id FROM providers WHERE slug = 'glm');

DELETE FROM model_pricing pr USING models m
 WHERE pr.model_id = m.id
   AND m.provider_id = (SELECT id FROM providers WHERE slug = 'comet')
   AND m.slug IN ('claude-opus-4-8', 'claude-sonnet-4-6', 'claude-haiku-4-5-20251001');

DELETE FROM models
 WHERE provider_id = (SELECT id FROM providers WHERE slug = 'comet')
   AND slug IN ('claude-opus-4-8', 'claude-sonnet-4-6', 'claude-haiku-4-5-20251001');


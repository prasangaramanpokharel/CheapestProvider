-- +goose Up
-- 000052_anthropic_main_models (up)
-- Seed the current Anthropic lineup under the native `anthropic` provider so the
-- main provider is ready once ANTHROPIC_API_KEY is wired. Every slug is exactly
-- Anthropic's real API model id (the anthropic adapter sends req.Model verbatim).
--
-- Retired/deprecated models are intentionally NOT seeded: Opus 4 and Opus 4.1
-- (deprecated, $15/$75), Sonnet 4 (retired, Bedrock/GCloud only), Haiku 3.5
-- (retired). Claude Sonnet 5 is seeded at the standard rate ($3/$15) effective
-- Sep 1, 2026, not the intro rate ($2/$10) that ends Aug 31, 2026.
--
-- Cache costs: cache_write uses Anthropic's 5-minute write rate because the
-- adapter marks the system prompt `cache_control: ephemeral` (5m TTL). cache_read
-- is Anthropic's 1/10-of-input read rate. Costs are credits per 1,000,000 tokens
-- (1 credit = 1 USD).
--
-- The anthropic provider stays DISABLED (000045) until an API key is set. The
-- adapter is only registered when ANTHROPIC_API_KEY is present (cmd/gateway), and
-- routing requires p.enabled, so until then Claude requests resolve to comet /
-- default fallback. Re-enabling is one toggle once the key is configured.

INSERT INTO models (provider_id, slug, display_name, supports_stream, supports_tools, supports_images, supports_reasoning, supports_thinking, context_window)
SELECT p.id, v.slug, v.display_name, v.stream, v.tools, v.images, v.reasoning, v.thinking, v.ctx
FROM (VALUES
    ('anthropic', 'claude-fable-5',      'Claude Fable 5',      true, true, true, false, true, 200000),
    ('anthropic', 'claude-mythos-5',     'Claude Mythos 5',     true, true, true, false, true, 200000),
    ('anthropic', 'claude-opus-5',       'Claude Opus 5',       true, true, true, false, true, 200000),
    ('anthropic', 'claude-opus-4-8',     'Claude Opus 4.8',     true, true, true, false, true, 200000),
    ('anthropic', 'claude-opus-4-7',     'Claude Opus 4.7',     true, true, true, false, true, 200000),
    ('anthropic', 'claude-opus-4-6',     'Claude Opus 4.6',     true, true, true, false, true, 200000),
    ('anthropic', 'claude-opus-4-5',     'Claude Opus 4.5',     true, true, true, false, true, 200000),
    ('anthropic', 'claude-sonnet-5',     'Claude Sonnet 5',     true, true, true, false, true, 200000),
    ('anthropic', 'claude-sonnet-4-6',   'Claude Sonnet 4.6',   true, true, true, false, true, 200000),
    ('anthropic', 'claude-sonnet-4-5',   'Claude Sonnet 4.5',   true, true, true, false, true, 200000),
    ('anthropic', 'claude-haiku-4-5',    'Claude Haiku 4.5',    true, true, true, false, true, 200000)
) AS v(provider_slug, slug, display_name, stream, tools, images, reasoning, thinking, ctx)
JOIN providers p ON p.slug = v.provider_slug
ON CONFLICT (provider_id, slug) DO NOTHING;

INSERT INTO model_pricing (model_id, input_cost, output_cost, cache_read_cost, cache_write_cost, image_cost)
SELECT m.id, v.input_cost, v.output_cost, v.cache_read, v.cache_write, v.image
FROM (VALUES
    ('claude-fable-5',   10.00, 50.00, 1.00, 12.50, 0),
    ('claude-mythos-5',  10.00, 50.00, 1.00, 12.50, 0),
    ('claude-opus-5',     5.00, 25.00, 0.50,  6.25, 0),
    ('claude-opus-4-8',   5.00, 25.00, 0.50,  6.25, 0),
    ('claude-opus-4-7',   5.00, 25.00, 0.50,  6.25, 0),
    ('claude-opus-4-6',   5.00, 25.00, 0.50,  6.25, 0),
    ('claude-opus-4-5',   5.00, 25.00, 0.50,  6.25, 0),
    ('claude-sonnet-5',   3.00, 15.00, 0.30,  3.75, 0),
    ('claude-sonnet-4-6', 3.00, 15.00, 0.30,  3.75, 0),
    ('claude-sonnet-4-5', 3.00, 15.00, 0.30,  3.75, 0),
    ('claude-haiku-4-5',  1.00,  5.00, 0.10,  1.25, 0)
) AS v(slug, input_cost, output_cost, cache_read, cache_write, image)
JOIN models m ON m.slug = v.slug AND m.provider_id = (SELECT id FROM providers WHERE slug = 'anthropic')
WHERE NOT EXISTS (
    SELECT 1 FROM model_pricing pr WHERE pr.model_id = m.id AND pr.effective_to IS NULL
);

-- +goose Down
-- 000052_anthropic_main_models (down)
DELETE FROM model_pricing pr USING models m
 WHERE pr.model_id = m.id
   AND m.provider_id = (SELECT id FROM providers WHERE slug = 'anthropic')
   AND m.slug IN ('claude-fable-5','claude-mythos-5','claude-opus-5','claude-opus-4-8',
                  'claude-opus-4-7','claude-opus-4-6','claude-opus-4-5','claude-sonnet-5',
                  'claude-sonnet-4-6','claude-sonnet-4-5','claude-haiku-4-5');

DELETE FROM models
 WHERE provider_id = (SELECT id FROM providers WHERE slug = 'anthropic')
   AND slug IN ('claude-fable-5','claude-mythos-5','claude-opus-5','claude-opus-4-8',
                'claude-opus-4-7','claude-opus-4-6','claude-opus-4-5','claude-sonnet-5',
                'claude-sonnet-4-6','claude-sonnet-4-5','claude-haiku-4-5');

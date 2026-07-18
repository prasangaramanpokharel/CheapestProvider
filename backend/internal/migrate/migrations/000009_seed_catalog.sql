-- +goose Up
-- 000009_seed_catalog (up)
-- Seed the AI provider catalog: providers, representative models, and active
-- pricing. Idempotent (safe to re-run). Costs are credits per 1,000,000 tokens
-- (1 credit = 1 USD). Only "openai" has a wired provider implementation today;
-- the rest are catalog entries ready for their adapters.

-- Providers (lower priority = preferred).
INSERT INTO providers (slug, display_name, priority, enabled) VALUES
    ('openai',    'OpenAI',    10, true),
    ('anthropic', 'Anthropic', 20, true),
    ('gemini',    'Google Gemini', 30, true),
    ('deepseek',  'DeepSeek',  40, true),
    ('qwen',      'Qwen',      50, true),
    ('grok',      'xAI Grok',  60, true),
    ('kimi',      'Moonshot Kimi', 70, true)
ON CONFLICT (slug) DO NOTHING;

-- Models. (provider_slug, model_slug, display_name, stream, tools, images, reasoning, thinking, context_window)
INSERT INTO models (provider_id, slug, display_name, supports_stream, supports_tools, supports_images, supports_reasoning, supports_thinking, context_window)
SELECT p.id, v.slug, v.display_name, v.stream, v.tools, v.images, v.reasoning, v.thinking, v.ctx
FROM (VALUES
    ('openai',    'gpt-4o',              'GPT-4o',              true, true, true,  false, false, 128000),
    ('openai',    'gpt-4o-mini',         'GPT-4o mini',         true, true, true,  false, false, 128000),
    ('anthropic', 'claude-3-5-sonnet',   'Claude 3.5 Sonnet',   true, true, true,  false, true,  200000),
    ('anthropic', 'claude-3-5-haiku',    'Claude 3.5 Haiku',    true, true, true,  false, true,  200000),
    ('gemini',    'gemini-1.5-pro',      'Gemini 1.5 Pro',      true, true, true,  false, false, 2000000),
    ('gemini',    'gemini-1.5-flash',    'Gemini 1.5 Flash',    true, true, true,  false, false, 1000000),
    ('deepseek',  'deepseek-chat',       'DeepSeek Chat',       true, true, false, false, false, 64000),
    ('deepseek',  'deepseek-reasoner',   'DeepSeek Reasoner',   true, true, false, true,  true,  64000),
    ('qwen',      'qwen-max',            'Qwen Max',            true, true, false, false, false, 32000),
    ('grok',      'grok-2',              'Grok 2',              true, true, true,  false, false, 131072),
    ('kimi',      'moonshot-v1-8k',      'Moonshot v1 8k',      true, true, false, false, false, 8000)
) AS v(provider_slug, slug, display_name, stream, tools, images, reasoning, thinking, ctx)
JOIN providers p ON p.slug = v.provider_slug
ON CONFLICT (provider_id, slug) DO NOTHING;

-- Active pricing (input_cost / output_cost per 1M tokens). Insert only if the
-- model has no open pricing row yet.
INSERT INTO model_pricing (model_id, input_cost, output_cost, cache_read_cost, cache_write_cost, image_cost)
SELECT m.id, v.input_cost, v.output_cost, v.cache_read, v.cache_write, v.image
FROM (VALUES
    ('gpt-4o',            2.50,  10.00, 1.25,  3.125, 0),
    ('gpt-4o-mini',       0.15,  0.60,  0.075, 0.15,  0),
    ('claude-3-5-sonnet', 3.00,  15.00, 0.30,  3.75,  0),
    ('claude-3-5-haiku',  0.80,  4.00,  0.08,  1.00,  0),
    ('gemini-1.5-pro',    1.25,  5.00,  0.3125, 0,    0),
    ('gemini-1.5-flash',  0.075, 0.30,  0.01875, 0,   0),
    ('deepseek-chat',     0.27,  1.10,  0.07,  0,     0),
    ('deepseek-reasoner', 0.55,  2.19,  0.14,  0,     0),
    ('qwen-max',          1.60,  6.40,  0,     0,     0),
    ('grok-2',            2.00,  10.00, 0,     0,     0),
    ('moonshot-v1-8k',    0.20,  0.20,  0,     0,     0)
) AS v(slug, input_cost, output_cost, cache_read, cache_write, image)
JOIN models m ON m.slug = v.slug
WHERE NOT EXISTS (
    SELECT 1 FROM model_pricing pr WHERE pr.model_id = m.id AND pr.effective_to IS NULL
);

-- +goose Down
-- 000009_seed_catalog (down)
DELETE FROM model_pricing WHERE model_id IN (
    SELECT id FROM models WHERE slug IN (
        'gpt-4o','gpt-4o-mini','claude-3-5-sonnet','claude-3-5-haiku',
        'gemini-1.5-pro','gemini-1.5-flash','deepseek-chat','deepseek-reasoner',
        'qwen-max','grok-2','moonshot-v1-8k'
    )
);
DELETE FROM models WHERE slug IN (
    'gpt-4o','gpt-4o-mini','claude-3-5-sonnet','claude-3-5-haiku',
    'gemini-1.5-pro','gemini-1.5-flash','deepseek-chat','deepseek-reasoner',
    'qwen-max','grok-2','moonshot-v1-8k'
);
DELETE FROM providers WHERE slug IN
    ('openai','anthropic','gemini','deepseek','qwen','grok','kimi');


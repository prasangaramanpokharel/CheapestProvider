-- +goose Up
-- 000048_fix_opencodezen_slugs (up)
-- Fix OpenCode Zen model slugs to match the actual API model IDs used by
-- https://opencode.ai/zen. The real API model IDs end with "-free" suffix.
-- Also update upstream_model_id so the wire name matches exactly.

UPDATE models m
SET slug = v.new_slug,
    display_name = v.new_display_name,
    upstream_model_id = v.new_slug
FROM (VALUES
    ('ling-3.0-flash',      'ling-3.0-flash-free',      'Ling 3.0 Flash Free'),
    ('laguna-s-2.1',        'laguna-s-2.1-free',        'Laguna S 2.1 Free'),
    ('north-mini-code',     'north-mini-code-free',      'North Mini Code Free'),
    ('nemotron-3-ultra',    'nemotron-3-ultra-free',     'Nemotron 3 Ultra Free'),
    ('deepseek-v4-flash',   'deepseek-v4-flash-free',    'DeepSeek V4 Flash Free'),
    ('mimo-v2.5',           'mimo-v2.5-free',            'MiMo V2.5 Free'),
    ('big-pickle',          'big-pickle-free',           'Big Pickle Free'),
    ('gemini-3.5-flash-lite', 'gemini-3.5-flash-lite-free', 'Gemini 3.5 Flash Lite Free')
) AS v(old_slug, new_slug, new_display_name)
WHERE m.slug = v.old_slug
  AND m.provider_id = (SELECT id FROM providers WHERE slug = 'opencodezen');

-- +goose Down
-- 000048_fix_opencodezen_slugs (down)
UPDATE models m
SET slug = v.old_slug,
    display_name = v.old_display_name,
    upstream_model_id = NULL
FROM (VALUES
    ('ling-3.0-flash-free',      'ling-3.0-flash',      'Ling 3.0 Flash'),
    ('laguna-s-2.1-free',        'laguna-s-2.1',        'Laguna S 2.1'),
    ('north-mini-code-free',     'north-mini-code',     'North Mini Code'),
    ('nemotron-3-ultra-free',    'nemotron-3-ultra',    'Nemotron 3 Ultra'),
    ('deepseek-v4-flash-free',   'deepseek-v4-flash',   'DeepSeek V4 Flash'),
    ('mimo-v2.5-free',           'mimo-v2.5',           'MiMo V2.5'),
    ('big-pickle-free',          'big-pickle',          'Big Pickle'),
    ('gemini-3.5-flash-lite-free', 'gemini-3.5-flash-lite', 'Gemini 3.5 Flash Lite')
) AS v(new_slug, old_slug, old_display_name)
WHERE m.slug = v.new_slug
  AND m.provider_id = (SELECT id FROM providers WHERE slug = 'opencodezen');

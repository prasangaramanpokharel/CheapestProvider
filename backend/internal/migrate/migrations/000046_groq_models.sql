-- +goose Up
-- 000046_groq_models (up)
-- Seed the Groq-hosted (llama provider) model catalog. Groq speaks the
-- OpenAI-compatible wire format and forwards the model name, so this is a pure
-- data seed. Costs are credits per 1,000,000 tokens (1 credit = 1 USD) at Groq's
-- published Developer-plan prices; the user is charged cost*margin at billing.
--
-- Two fixes/additions:
--  1. The existing 'llama-3.3-70b' row had no upstream wire name, so Groq rejected
--     it with model_not_found. Point it at the real id 'llama-3.3-70b-versatile'.
--  2. Add the best Groq models. openai/gpt-oss-* support Groq prompt caching
--     (cached input at 50% off), so cache_read_cost = half input — under our
--     billing that discount becomes margin. The others aren't cached by Groq, so
--     cache_read_cost stays 0 (no discount applied).
-- Model ids verified live against api.groq.com before seeding.
--
-- llama-3.1-8b-instant is deliberately NOT seeded: on Groq's on-demand tier it
-- caps at 6,000 TPM, so any coding-client request (Codex/Claude Code send large
-- contexts) returns 413 "request too large". As the cheapest model it would be
-- picked first by auto/downgrade routing and fail, so it is excluded.

UPDATE models m SET upstream_model_id = 'llama-3.3-70b-versatile'
  FROM providers p
 WHERE m.provider_id = p.id AND p.slug = 'llama' AND m.slug = 'llama-3.3-70b';

INSERT INTO models (provider_id, slug, display_name, upstream_model_id, supports_stream, supports_tools, supports_images, supports_reasoning, supports_thinking, context_window)
SELECT p.id, v.slug, v.display_name, v.upstream, v.stream, v.tools, v.images, v.reasoning, v.thinking, v.ctx
FROM (VALUES
    ('gpt-oss-20b',    'GPT-OSS 20B',      'openai/gpt-oss-20b',   true, true, false, true,  false, 131072),
    ('gpt-oss-120b',   'GPT-OSS 120B',     'openai/gpt-oss-120b',  true, true, false, true,  false, 131072),
    ('groq-qwen3-27b', 'Qwen3 27B (Groq)', 'qwen/qwen3.6-27b',     true, true, true,  true,  false, 131072)
) AS v(slug, display_name, upstream, stream, tools, images, reasoning, thinking, ctx)
JOIN providers p ON p.slug = 'llama'
ON CONFLICT (provider_id, slug) DO NOTHING;

INSERT INTO model_pricing (model_id, input_cost, output_cost, cache_read_cost, cache_write_cost, image_cost)
SELECT m.id, v.input_cost, v.output_cost, v.cache_read, 0, 0
FROM (VALUES
    ('gpt-oss-20b',    0.075, 0.30,  0.0375),
    ('gpt-oss-120b',   0.15,  0.60,  0.075),
    ('groq-qwen3-27b', 0.60,  3.00,  0.0)
) AS v(slug, input_cost, output_cost, cache_read)
JOIN models m ON m.slug = v.slug
JOIN providers p ON p.id = m.provider_id AND p.slug = 'llama'
WHERE NOT EXISTS (
    SELECT 1 FROM model_pricing pr WHERE pr.model_id = m.id AND pr.effective_to IS NULL
);

-- +goose Down
-- 000046_groq_models (down)
DELETE FROM model_pricing pr USING models m, providers p
 WHERE pr.model_id = m.id AND m.provider_id = p.id AND p.slug = 'llama'
   AND m.slug IN ('gpt-oss-20b', 'gpt-oss-120b', 'groq-qwen3-27b');

DELETE FROM models m USING providers p
 WHERE m.provider_id = p.id AND p.slug = 'llama'
   AND m.slug IN ('gpt-oss-20b', 'gpt-oss-120b', 'groq-qwen3-27b');

UPDATE models m SET upstream_model_id = NULL
  FROM providers p
 WHERE m.provider_id = p.id AND p.slug = 'llama' AND m.slug = 'llama-3.3-70b';


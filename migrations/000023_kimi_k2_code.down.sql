-- 000023_kimi_k2_code (down)
-- Re-enable the legacy Kimi model and drop the K2 code model + its pricing.
UPDATE models SET enabled = true WHERE slug = 'moonshot-v1-8k';

DELETE FROM model_pricing pr USING models m
 WHERE pr.model_id = m.id
   AND m.slug = 'kimi-k2.7-code';

DELETE FROM models WHERE slug = 'kimi-k2.7-code';

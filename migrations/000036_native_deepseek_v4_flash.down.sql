-- 000036_native_deepseek_v4_flash (down)
DELETE FROM model_pricing pr USING models m
 WHERE pr.model_id = m.id AND m.slug = 'deepseek-v4-flash'
   AND m.provider_id = (SELECT id FROM providers WHERE slug = 'deepseek');
DELETE FROM models
 WHERE slug = 'deepseek-v4-flash' AND provider_id = (SELECT id FROM providers WHERE slug = 'deepseek');
ALTER TABLE models DROP COLUMN IF EXISTS upstream_model_id;

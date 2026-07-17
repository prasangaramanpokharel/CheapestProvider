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

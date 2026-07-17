-- 000027_disable_glm_no_credit (down)
-- Re-enable GLM models (use once the GLM account is funded).
UPDATE models m
   SET enabled = true
  FROM providers p
 WHERE m.provider_id = p.id AND p.slug = 'glm';

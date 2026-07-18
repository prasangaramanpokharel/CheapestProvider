-- +goose Up
-- 000027_disable_glm_no_credit (up)
-- The GLM (Zhipu) key is configured but the account has no balance/resource
-- pack, so every GLM call fails with code 1113 ("余额不足"). Disable GLM's model
-- so model="auto" skips it and free-tier callers land on a working CometAPI open
-- model (deepseek-v4-flash) instead. Reversible: re-enable once GLM is funded.
UPDATE models m
   SET enabled = false
  FROM providers p
 WHERE m.provider_id = p.id AND p.slug = 'glm';

-- +goose Down
-- 000027_disable_glm_no_credit (down)
-- Re-enable GLM models (use once the GLM account is funded).
UPDATE models m
   SET enabled = true
  FROM providers p
 WHERE m.provider_id = p.id AND p.slug = 'glm';


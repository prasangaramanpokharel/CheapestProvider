-- +goose Up
-- 000050_fallback_vision (up)
--
-- Add fallback_vision column to models, enabling text-only models to route
-- image input through a dedicated vision engine. When supports_images is false
-- and fallback_vision is set, the pipeline automatically analyzes images via
-- the named vision engine before sending the text-only request to the model.

ALTER TABLE models
    ADD COLUMN fallback_vision text CHECK (fallback_vision IS NULL OR fallback_vision <> '');

-- +goose Down
-- 000050_fallback_vision (down)
ALTER TABLE models DROP COLUMN IF EXISTS fallback_vision;

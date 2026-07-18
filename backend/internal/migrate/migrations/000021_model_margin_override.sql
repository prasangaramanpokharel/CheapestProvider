-- +goose Up
-- 000021_model_margin_override (up)
-- Per-model markup override. When set, a model is charged
-- provider_cost × margin_override instead of the global margin_multiplier.
-- NULL (the default) means "use the global margin" so existing rows are
-- unaffected. Lets cheap high-volume models carry a higher markup invisibly
-- while flagship models stay competitive, all without a code change.
ALTER TABLE models
    ADD COLUMN margin_override numeric(6,4)
        CHECK (margin_override IS NULL OR margin_override >= 1.0);

-- +goose Down
-- 000021_model_margin_override (down)
ALTER TABLE models DROP COLUMN IF EXISTS margin_override;


-- +goose Up
-- 000044_plan_models (up)
-- Per-plan model allowlist. 3NF: a pure plan↔model join, no derived data.
-- Empty set for a plan means unrestricted (all models allowed).

CREATE TABLE plan_models (
    id         uuid PRIMARY KEY DEFAULT uuidv7(),
    plan_id    uuid NOT NULL REFERENCES plans(id)  ON DELETE CASCADE,
    model_id   uuid NOT NULL REFERENCES models(id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (plan_id, model_id)
);

CREATE INDEX idx_plan_models_plan  ON plan_models(plan_id);
CREATE INDEX idx_plan_models_model ON plan_models(model_id);

-- +goose Down
-- 000044_plan_models (down)
DROP TABLE plan_models;

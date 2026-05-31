-- +goose Up
-- +goose StatementBegin
CREATE TABLE departments (
    id         BIGSERIAL PRIMARY KEY,
    name       VARCHAR(200) NOT NULL,
    parent_id  BIGINT REFERENCES departments(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_departments_parent_id ON departments(parent_id);

CREATE UNIQUE INDEX uq_departments_name_parent
    ON departments(name, parent_id)
    WHERE parent_id IS NOT NULL;

CREATE UNIQUE INDEX uq_departments_name_root
    ON departments(name)
    WHERE parent_id IS NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE departments;
-- +goose StatementEnd

-- +goose Up

ALTER TABLE app.oauth_code ADD COLUMN used_at timestamptz;

-- +goose Down

ALTER TABLE app.oauth_code DROP COLUMN used_at;

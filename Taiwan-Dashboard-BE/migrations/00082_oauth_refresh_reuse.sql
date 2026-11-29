-- +goose Up

ALTER TABLE app.oauth_refresh ADD COLUMN used_at timestamptz;

-- +goose Down

DELETE FROM app.oauth_refresh WHERE used_at IS NOT NULL;
ALTER TABLE app.oauth_refresh DROP COLUMN used_at;

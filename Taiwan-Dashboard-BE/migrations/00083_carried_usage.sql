-- +goose Up

CREATE TABLE app.carried_usage (
    identity_hash bytea NOT NULL CHECK (length(identity_hash) = 32),
    day           date NOT NULL,
    requests      integer NOT NULL DEFAULT 0,
    bytes         bigint NOT NULL DEFAULT 0,
    PRIMARY KEY (identity_hash, day)
);

-- +goose Down

DROP TABLE app.carried_usage;

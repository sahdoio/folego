-- +goose Up
CREATE TABLE users (
    id                BIGINT      GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name              TEXT        NOT NULL DEFAULT '',
    -- Stored normalized (trimmed, lower case) by the RegisterUser use case.
    email             TEXT        NOT NULL UNIQUE,
    password          TEXT        NOT NULL,
    email_verified_at TIMESTAMPTZ NULL,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE users;

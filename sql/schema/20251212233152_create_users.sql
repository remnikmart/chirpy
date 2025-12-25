-- +goose Up
CREATE TABLE users (
    id UUID PRIMARY KEY,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    email VARCHAR NOT NULL CONSTRAINT un_user_email UNIQUE
);

-- +goose Down
DROP TABLE users;

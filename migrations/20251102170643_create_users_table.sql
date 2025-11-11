-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS users (
	id CHAR(26) PRIMARY KEY,
    display_name VARCHAR(255) NOT NULL,
	email VARCHAR(255) NOT NULL UNIQUE,
    username VARCHAR(255) UNIQUE NULL,
    password_hash VARCHAR(255) NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'active',
    user_roles JSONB NOT NULL DEFAULT '[]',
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ DEFAULT NULL
);

CREATE INDEX idx_users_email ON users (email);
CREATE INDEX idx_users_username ON users (username);
CREATE INDEX idx_users_display_name ON users (display_name);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS users;
-- +goose StatementEnd

-- Users table stores account credentials.
-- We use gen_random_uuid() (built-in since PostgreSQL 13) for IDs so there is
-- no dependency on the uuid-ossp extension.

CREATE TABLE users (
    id            UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    email         VARCHAR(255) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

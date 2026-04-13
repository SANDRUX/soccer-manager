-- Each user owns exactly one team (UNIQUE on user_id).
-- Budget starts at $5,000,000 as required by the spec.

CREATE TABLE teams (
    id         UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID          NOT NULL UNIQUE REFERENCES users(id) ON DELETE CASCADE,
    name       VARCHAR(255)  NOT NULL,
    country    VARCHAR(100)  NOT NULL,
    -- Business rule: initial budget is $5,000,000.
    budget     NUMERIC(15,2) NOT NULL DEFAULT 5000000.00,
    created_at TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

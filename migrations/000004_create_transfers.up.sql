-- Transfers track both open listings and completed sales.
-- to_team_id and completed_at are NULL until a purchase happens.
-- asking_price must be positive (CHECK constraint).
-- status transitions: 'listed' → 'completed'  (no other states).

CREATE TABLE transfers (
    id           UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    player_id    UUID          NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    from_team_id UUID          NOT NULL REFERENCES teams(id),
    -- Filled in when a purchase completes.
    to_team_id   UUID          REFERENCES teams(id),
    -- Business rule: asking price must be > 0.
    asking_price NUMERIC(15,2) NOT NULL CHECK (asking_price > 0),
    status       VARCHAR(20)   NOT NULL DEFAULT 'listed'
                               CHECK (status IN ('listed','completed')),
    created_at   TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    -- Set to NOW() when status flips to 'completed'.
    completed_at TIMESTAMPTZ
);

-- Fast lookup of open listings (the market page).
CREATE INDEX idx_transfers_status     ON transfers(status);
-- Fast check for "is this player already listed?".
CREATE INDEX idx_transfers_player_id  ON transfers(player_id);

-- Players belong to a team.  After a transfer, team_id is updated to the buyer.
-- The age CHECK mirrors the spec (18–40).
-- The position CHECK keeps values in sync with the Go Position constants.
-- Business rule: initial market_value is $1,000,000.

CREATE TABLE players (
    id           UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    team_id      UUID          NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
    first_name   VARCHAR(100)  NOT NULL,
    last_name    VARCHAR(100)  NOT NULL,
    country      VARCHAR(100)  NOT NULL,
    -- Spec: age is randomly generated between 18 and 40.
    age          SMALLINT      NOT NULL CHECK (age >= 18 AND age <= 40),
    -- Must match the Position constants in internal/model/player.go.
    position     VARCHAR(20)   NOT NULL CHECK (position IN ('goalkeeper','defender','midfielder','attacker')),
    -- Spec: initial value $1,000,000; increases 10–100% on each transfer.
    market_value NUMERIC(15,2) NOT NULL DEFAULT 1000000.00,
    created_at   TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

-- Most player queries filter by team, so this index is critical.
CREATE INDEX idx_players_team_id ON players(team_id);

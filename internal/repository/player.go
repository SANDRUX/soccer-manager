package repository

import (
	"database/sql"
	"errors"
	"fmt"

	"soccer-manager/internal/model"
)

// PlayerRepository handles all SQL operations for the players table.
type PlayerRepository struct {
	db *sql.DB
}

func NewPlayerRepository(db *sql.DB) *PlayerRepository {
	return &PlayerRepository{db: db}
}

// CreateBulkTx inserts multiple players within an existing transaction.
// Used during signup to create the initial squad of 20 players atomically.
func (r *PlayerRepository) CreateBulkTx(tx *sql.Tx, players []model.Player) error {
	const query = `
		INSERT INTO players (team_id, first_name, last_name, country, age, position, market_value)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`

	for _, p := range players {
		if _, err := tx.Exec(query,
			p.TeamID, p.FirstName, p.LastName, p.Country, p.Age, p.Position, p.MarketValue,
		); err != nil {
			return fmt.Errorf("inserting player %s %s: %w", p.FirstName, p.LastName, err)
		}
	}
	return nil
}

// FindByID returns a single player by primary key.
// Returns (nil, nil) if not found.
func (r *PlayerRepository) FindByID(id string) (*model.Player, error) {
	p := &model.Player{}
	const query = `
		SELECT id, team_id, first_name, last_name, country, age, position, market_value, created_at
		FROM players WHERE id = $1`

	err := r.db.QueryRow(query, id).Scan(
		&p.ID, &p.TeamID, &p.FirstName, &p.LastName,
		&p.Country, &p.Age, &p.Position, &p.MarketValue, &p.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("finding player by id: %w", err)
	}
	return p, nil
}

// FindByTeamID returns all players belonging to a team, ordered by position then name.
func (r *PlayerRepository) FindByTeamID(teamID string) ([]model.Player, error) {
	const query = `
		SELECT id, team_id, first_name, last_name, country, age, position, market_value, created_at
		FROM players
		WHERE team_id = $1
		ORDER BY position, last_name`

	rows, err := r.db.Query(query, teamID)
	if err != nil {
		return nil, fmt.Errorf("querying players by team: %w", err)
	}
	defer rows.Close()

	var players []model.Player
	for rows.Next() {
		var p model.Player
		if err := rows.Scan(
			&p.ID, &p.TeamID, &p.FirstName, &p.LastName,
			&p.Country, &p.Age, &p.Position, &p.MarketValue, &p.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scanning player row: %w", err)
		}
		players = append(players, p)
	}
	return players, rows.Err()
}

// Update changes the three user-editable player fields.
func (r *PlayerRepository) Update(playerID, firstName, lastName, country string) error {
	const query = `UPDATE players SET first_name=$1, last_name=$2, country=$3 WHERE id=$4`
	if _, err := r.db.Exec(query, firstName, lastName, country, playerID); err != nil {
		return fmt.Errorf("updating player: %w", err)
	}
	return nil
}

// UpdateTeamAndValue re-assigns a player to a new team and sets their new market value.
// Always called inside a transfer transaction.
func (r *PlayerRepository) UpdateTeamAndValue(tx *sql.Tx, playerID, newTeamID string, newValue float64) error {
	const query = `UPDATE players SET team_id=$1, market_value=$2 WHERE id=$3`
	if _, err := tx.Exec(query, newTeamID, newValue, playerID); err != nil {
		return fmt.Errorf("updating player team and value: %w", err)
	}
	return nil
}

// GetTotalValueByTeamID sums the market_value of all players on a team.
// Returns 0 when the team has no players (COALESCE in SQL).
func (r *PlayerRepository) GetTotalValueByTeamID(teamID string) (float64, error) {
	var total float64
	const query = `SELECT COALESCE(SUM(market_value), 0) FROM players WHERE team_id = $1`
	if err := r.db.QueryRow(query, teamID).Scan(&total); err != nil {
		return 0, fmt.Errorf("summing player values: %w", err)
	}
	return total, nil
}

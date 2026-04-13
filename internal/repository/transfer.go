package repository

import (
	"database/sql"
	"errors"
	"fmt"

	"soccer-manager/internal/model"
)

// TransferRepository handles all SQL operations for the transfers table.
type TransferRepository struct {
	db *sql.DB
}

func NewTransferRepository(db *sql.DB) *TransferRepository {
	return &TransferRepository{db: db}
}

// Create inserts a new transfer listing.
// status defaults to "listed" (set in the migration DEFAULT).
func (r *TransferRepository) Create(playerID, fromTeamID string, askingPrice float64) (*model.Transfer, error) {
	t := &model.Transfer{}
	const query = `
		INSERT INTO transfers (player_id, from_team_id, asking_price)
		VALUES ($1, $2, $3)
		RETURNING id, player_id, from_team_id, asking_price, status, created_at`

	err := r.db.QueryRow(query, playerID, fromTeamID, askingPrice).Scan(
		&t.ID, &t.PlayerID, &t.FromTeamID, &t.AskingPrice, &t.Status, &t.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("inserting transfer: %w", err)
	}
	return t, nil
}

// FindByID returns a single transfer by primary key.
// Returns (nil, nil) if not found.
func (r *TransferRepository) FindByID(id string) (*model.Transfer, error) {
	t := &model.Transfer{}

	// to_team_id and completed_at are nullable — use sql.Null* types for scanning.
	var toTeamID sql.NullString
	var completedAt sql.NullTime

	const query = `
		SELECT id, player_id, from_team_id, to_team_id, asking_price, status, created_at, completed_at
		FROM transfers WHERE id = $1`

	err := r.db.QueryRow(query, id).Scan(
		&t.ID, &t.PlayerID, &t.FromTeamID, &toTeamID,
		&t.AskingPrice, &t.Status, &t.CreatedAt, &completedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("finding transfer by id: %w", err)
	}

	if toTeamID.Valid {
		t.ToTeamID = &toTeamID.String
	}
	if completedAt.Valid {
		t.CompletedAt = &completedAt.Time
	}
	return t, nil
}

// FindActiveByPlayerID returns the open listing for a player, or (nil, nil) if none.
// Used to prevent double-listing the same player.
func (r *TransferRepository) FindActiveByPlayerID(playerID string) (*model.Transfer, error) {
	t := &model.Transfer{}
	const query = `
		SELECT id, player_id, from_team_id, asking_price, status, created_at
		FROM transfers
		WHERE player_id = $1 AND status = 'listed'
		LIMIT 1`

	err := r.db.QueryRow(query, playerID).Scan(
		&t.ID, &t.PlayerID, &t.FromTeamID, &t.AskingPrice, &t.Status, &t.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("finding active transfer by player: %w", err)
	}
	return t, nil
}

// ListActive returns all transfers with status='listed', joined with their player data.
func (r *TransferRepository) ListActive() ([]model.Transfer, error) {
	const query = `
		SELECT
			t.id, t.player_id, t.from_team_id, t.asking_price, t.status, t.created_at,
			p.id, p.team_id, p.first_name, p.last_name, p.country, p.age, p.position, p.market_value, p.created_at
		FROM transfers t
		JOIN players p ON p.id = t.player_id
		WHERE t.status = 'listed'
		ORDER BY t.created_at DESC`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("listing active transfers: %w", err)
	}
	defer rows.Close()

	var transfers []model.Transfer
	for rows.Next() {
		var t model.Transfer
		var p model.Player
		if err := rows.Scan(
			&t.ID, &t.PlayerID, &t.FromTeamID, &t.AskingPrice, &t.Status, &t.CreatedAt,
			&p.ID, &p.TeamID, &p.FirstName, &p.LastName, &p.Country,
			&p.Age, &p.Position, &p.MarketValue, &p.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scanning transfer row: %w", err)
		}
		t.Player = &p
		transfers = append(transfers, t)
	}
	return transfers, rows.Err()
}

// Complete marks a transfer as completed within a transaction.
// Sets status='completed', to_team_id, and completed_at=NOW().
func (r *TransferRepository) Complete(tx *sql.Tx, transferID, toTeamID string) error {
	const query = `
		UPDATE transfers
		SET status = 'completed', to_team_id = $1, completed_at = NOW()
		WHERE id = $2`

	if _, err := tx.Exec(query, toTeamID, transferID); err != nil {
		return fmt.Errorf("completing transfer: %w", err)
	}
	return nil
}

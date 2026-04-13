package repository

import (
	"database/sql"
	"errors"
	"fmt"

	"soccer-manager/internal/model"
)

// TeamRepository handles all SQL operations for the teams table.
type TeamRepository struct {
	db *sql.DB
}

func NewTeamRepository(db *sql.DB) *TeamRepository {
	return &TeamRepository{db: db}
}

// CreateTx inserts a new team within an existing transaction.
// Initial budget is set by the DEFAULT in the migration (5 000 000).
func (r *TeamRepository) CreateTx(tx *sql.Tx, userID, name, country string) (*model.Team, error) {
	t := &model.Team{}
	const query = `
		INSERT INTO teams (user_id, name, country)
		VALUES ($1, $2, $3)
		RETURNING id, user_id, name, country, budget, created_at`

	err := tx.QueryRow(query, userID, name, country).Scan(
		&t.ID, &t.UserID, &t.Name, &t.Country, &t.Budget, &t.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("inserting team: %w", err)
	}
	return t, nil
}

// FindByUserID returns the team that belongs to userID.
// Returns (nil, nil) if the user has no team yet.
func (r *TeamRepository) FindByUserID(userID string) (*model.Team, error) {
	t := &model.Team{}
	const query = `
		SELECT id, user_id, name, country, budget, created_at
		FROM teams WHERE user_id = $1`

	err := r.db.QueryRow(query, userID).Scan(
		&t.ID, &t.UserID, &t.Name, &t.Country, &t.Budget, &t.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("finding team by user_id: %w", err)
	}
	return t, nil
}

// FindByID returns a team by its primary key.
// Returns (nil, nil) if not found.
func (r *TeamRepository) FindByID(id string) (*model.Team, error) {
	t := &model.Team{}
	const query = `
		SELECT id, user_id, name, country, budget, created_at
		FROM teams WHERE id = $1`

	err := r.db.QueryRow(query, id).Scan(
		&t.ID, &t.UserID, &t.Name, &t.Country, &t.Budget, &t.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("finding team by id: %w", err)
	}
	return t, nil
}

// Update changes the editable fields of a team (name and country).
func (r *TeamRepository) Update(teamID, name, country string) error {
	const query = `UPDATE teams SET name = $1, country = $2 WHERE id = $3`
	if _, err := r.db.Exec(query, name, country, teamID); err != nil {
		return fmt.Errorf("updating team: %w", err)
	}
	return nil
}

// UpdateBudget sets the team's budget to newBudget within a transaction.
// This is always called as part of a transfer — never in isolation.
func (r *TeamRepository) UpdateBudget(tx *sql.Tx, teamID string, newBudget float64) error {
	const query = `UPDATE teams SET budget = $1 WHERE id = $2`
	if _, err := tx.Exec(query, newBudget, teamID); err != nil {
		return fmt.Errorf("updating team budget: %w", err)
	}
	return nil
}

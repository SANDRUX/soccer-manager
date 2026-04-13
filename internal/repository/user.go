package repository

import (
	"database/sql"
	"errors"
	"fmt"

	"soccer-manager/internal/model"
)

// UserRepository handles all SQL operations for the users table.
type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

// CreateTx inserts a new user within an existing transaction.
func (r *UserRepository) CreateTx(tx *sql.Tx, email, passwordHash string) (*model.User, error) {
	return createUser(tx, email, passwordHash)
}

// createUser creates an user with the given email and password hash.
func createUser(tx *sql.Tx, email, passwordHash string) (*model.User, error) {
	u := &model.User{}
	const query = `
		INSERT INTO users (email, password_hash)
		VALUES ($1, $2)
		RETURNING id, email, password_hash, created_at`

	err := tx.QueryRow(query, email, passwordHash).Scan(
		&u.ID, &u.Email, &u.PasswordHash, &u.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("inserting user: %w", err)
	}
	return u, nil
}

// FindByEmail looks up a user by email address.
// Returns (nil, nil) when no row is found — callers must check for nil.
func (r *UserRepository) FindByEmail(email string) (*model.User, error) {
	u := &model.User{}
	const query = `SELECT id, email, password_hash, created_at FROM users WHERE email = $1`

	err := r.db.QueryRow(query, email).Scan(
		&u.ID, &u.Email, &u.PasswordHash, &u.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("finding user by email: %w", err)
	}
	return u, nil
}

// Package model contains the plain data structs that map to database tables.
// There is no business logic here — models are just data carriers.
package model

import "time"

// User represents a registered account.
type User struct {
	ID           string    `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"` // never expose the hash in API responses
	CreatedAt    time.Time `json:"created_at"`
}

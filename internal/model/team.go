package model

import "time"

// Team belongs to exactly one User (enforced by a UNIQUE constraint on user_id).
type Team struct {
	ID      string `json:"id"`
	UserID  string `json:"user_id"`
	Name    string `json:"name"`
	Country string `json:"country"`
	// Budget by detault is 5000000
	Budget    float64   `json:"budget"`
	CreatedAt time.Time `json:"created_at"`

	// Computed fields – populated by the service.
	TotalValue float64  `json:"total_value,omitempty"`
	Players    []Player `json:"players,omitempty"`
}

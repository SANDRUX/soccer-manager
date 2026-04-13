package model

import "time"

// TransferStatus tracks the lifecycle of a transfer listing.
type TransferStatus string

const (
	// TransferStatusListed means the player is on the market and can be bought.
	TransferStatusListed    TransferStatus = "listed"
	TransferStatusCompleted TransferStatus = "completed"
)

// Transfer represents a listing of a player on the transfer market.
type Transfer struct {
	ID          string         `json:"id"`
	PlayerID    string         `json:"player_id"`
	FromTeamID  string         `json:"from_team_id"`
	ToTeamID    *string        `json:"to_team_id,omitempty"`
	AskingPrice float64        `json:"asking_price"`
	Status      TransferStatus `json:"status"`
	CreatedAt   time.Time      `json:"created_at"`
	CompletedAt *time.Time     `json:"completed_at,omitempty"`

	Player *Player `json:"player,omitempty"`
}

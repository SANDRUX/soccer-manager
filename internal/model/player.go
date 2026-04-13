package model

import "time"

// Position enumerates the four valid player positions.
type Position string

const (
	PositionGoalkeeper Position = "goalkeeper"
	PositionDefender   Position = "defender"
	PositionMidfielder Position = "midfielder"
	PositionAttacker   Position = "attacker"
)

type Player struct {
	ID          string    `json:"id"`
	TeamID      string    `json:"team_id"`
	FirstName   string    `json:"first_name"`
	LastName    string    `json:"last_name"`
	Country     string    `json:"country"`
	Age         int       `json:"age"`
	Position    Position  `json:"position"`
	MarketValue float64   `json:"market_value"`
	CreatedAt   time.Time `json:"created_at"`
}

package service

import (
	"fmt"

	"soccer-manager/internal/model"
	"soccer-manager/internal/repository"
)

// PlayerService handles reading and updating individual players.
type PlayerService struct {
	playerRepo *repository.PlayerRepository
	teamRepo   *repository.TeamRepository
}

func NewPlayerService(
	playerRepo *repository.PlayerRepository,
	teamRepo *repository.TeamRepository,
) *PlayerService {
	return &PlayerService{playerRepo: playerRepo, teamRepo: teamRepo}
}

// UpdatePlayerInput holds the three editable player fields.
type UpdatePlayerInput struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Country   string `json:"country"`
}

// GetPlayer returns a player by ID.  Returns ErrNotFound if it doesn't exist.
func (s *PlayerService) GetPlayer(id string) (*model.Player, error) {
	p, err := s.playerRepo.FindByID(id)
	if err != nil {
		return nil, fmt.Errorf("finding player: %w", err)
	}
	if p == nil {
		return nil, ErrNotFound
	}
	return p, nil
}

// UpdatePlayer updates a player by ID.
func (s *PlayerService) UpdatePlayer(userID, playerID string, input UpdatePlayerInput) (*model.Player, error) {
	player, err := s.playerRepo.FindByID(playerID)
	if err != nil {
		return nil, ErrNotFound
	}

	team, err := s.teamRepo.FindByUserID(userID)
	if err != nil {
		return nil, ErrNotFound
	}

	if player == nil || team == nil {
		return nil, fmt.Errorf("%w: player or team are nil", ErrNotFound)
	}

	if player.TeamID != team.ID {
		return nil, fmt.Errorf("%w: player %s is not owned by %s", ErrPlayerNotOwned, player.ID, userID)
	}

	if input.FirstName == "" || input.LastName == "" || input.Country == "" {
		return nil, fmt.Errorf("first_name, last_name, and country are required")
	}

	if err = s.playerRepo.Update(playerID, input.FirstName, input.LastName, input.Country); err != nil {
		return nil, fmt.Errorf("updating player: %w", err)
	}

	return s.playerRepo.FindByID(playerID)
}

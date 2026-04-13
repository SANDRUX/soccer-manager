package service

import (
	"fmt"

	"soccer-manager/internal/model"
	"soccer-manager/internal/repository"
)

// TeamService handles team retrieval and updates.
type TeamService struct {
	teamRepo   *repository.TeamRepository
	playerRepo *repository.PlayerRepository
}

func NewTeamService(
	teamRepo *repository.TeamRepository,
	playerRepo *repository.PlayerRepository,
) *TeamService {
	return &TeamService{teamRepo: teamRepo, playerRepo: playerRepo}
}

// UpdateTeamInput holds the fields a user is allowed to change on their team.
type UpdateTeamInput struct {
	Name    string `json:"name"`
	Country string `json:"country"`
}

// GetMyTeam returns the authenticated user's team, including the full player
func (s *TeamService) GetMyTeam(userID string) (*model.Team, error) {
	team, err := s.teamRepo.FindByUserID(userID)
	if err != nil {
		return nil, fmt.Errorf("finding team: %w", err)
	}
	if team == nil {
		return nil, ErrNotFound
	}

	players, err := s.playerRepo.FindByTeamID(team.ID)
	if err != nil {
		return nil, fmt.Errorf("finding players: %w", err)
	}
	if players == nil {
		players = []model.Player{}
	}
	team.Players = players

	totalValue, err := s.playerRepo.GetTotalValueByTeamID(team.ID)
	if err != nil {
		return nil, fmt.Errorf("computing team value: %w", err)
	}
	team.TotalValue = totalValue

	return team, nil
}

// UpdateMyTeam changes the team's name and country.
// Returns the updated team (with players and total value) after the change.
func (s *TeamService) UpdateMyTeam(userID string, input UpdateTeamInput) (*model.Team, error) {
	team, err := s.teamRepo.FindByUserID(userID)
	if err != nil {
		return nil, fmt.Errorf("finding team: %w", err)
	}
	if team == nil {
		return nil, ErrNotFound
	}

	if err := s.teamRepo.Update(team.ID, input.Name, input.Country); err != nil {
		return nil, fmt.Errorf("updating team: %w", err)
	}

	return s.GetMyTeam(userID)
}

package service

import (
	"database/sql"
	"fmt"
	"math/rand"

	"soccer-manager/internal/model"
	"soccer-manager/internal/repository"
)

// TransferService handles listing players for sale and executing purchases.
type TransferService struct {
	db           *sql.DB
	transferRepo *repository.TransferRepository
	playerRepo   *repository.PlayerRepository
	teamRepo     *repository.TeamRepository
}

func NewTransferService(
	db *sql.DB,
	transferRepo *repository.TransferRepository,
	playerRepo *repository.PlayerRepository,
	teamRepo *repository.TeamRepository,
) *TransferService {
	return &TransferService{
		db:           db,
		transferRepo: transferRepo,
		playerRepo:   playerRepo,
		teamRepo:     teamRepo,
	}
}

// ListPlayerForTransfer puts one of the user's players on the transfer market.
// Returns ErrPlayerNotOwned if the player doesn't belong to the user's team.
// Returns ErrPlayerAlreadyListed if the player is already listed.
func (s *TransferService) ListPlayerForTransfer(userID, playerID string, askingPrice float64) (*model.Transfer, error) {
	team, err := s.teamRepo.FindByUserID(userID)
	if err != nil {
		return nil, fmt.Errorf("finding team: %w", err)
	}
	if team == nil {
		return nil, ErrNotFound
	}

	player, err := s.playerRepo.FindByID(playerID)
	if err != nil {
		return nil, fmt.Errorf("finding player: %w", err)
	}
	if player == nil {
		return nil, ErrNotFound
	}

	if player.TeamID != team.ID {
		return nil, ErrPlayerNotOwned
	}

	existing, err := s.transferRepo.FindActiveByPlayerID(playerID)
	if err != nil {
		return nil, fmt.Errorf("checking existing listing: %w", err)
	}
	if existing != nil {
		return nil, ErrPlayerAlreadyListed
	}

	transfer, err := s.transferRepo.Create(playerID, team.ID, askingPrice)
	if err != nil {
		return nil, fmt.Errorf("creating transfer listing: %w", err)
	}
	return transfer, nil
}

// GetActiveTransfers returns all players currently on the market.
// Returns an empty slice (never nil) when there are no active listings.
func (s *TransferService) GetActiveTransfers() ([]model.Transfer, error) {
	transfers, err := s.transferRepo.ListActive()
	if err != nil {
		return nil, fmt.Errorf("listing transfers: %w", err)
	}
	if transfers == nil {
		return []model.Transfer{}, nil
	}
	return transfers, nil
}

// BuyPlayer takes a player from the market and transfers it to the buyer's team.
// Returns ErrTransferAlreadyComplete if the transfer is already complete.
// Returns ErrCannotBuyOwnPlayer if the buyer is the same team as the seller.
// Returns ErrInsufficientFunds if the buyer doesn't have enough money.
func (s *TransferService) BuyPlayer(buyerUserID, transferID string) (*model.Transfer, error) {
	buyerTeam, err := s.teamRepo.FindByUserID(buyerUserID)
	if err != nil || buyerTeam == nil {
		return nil, ErrNotFound
	}

	transfer, err := s.transferRepo.FindByID(transferID)
	if err != nil || transfer == nil {
		return nil, ErrNotFound
	}

	if transfer.Status != model.TransferStatusListed {
		return nil, ErrTransferAlreadyComplete
	}

	if transfer.FromTeamID == buyerTeam.ID {
		return nil, ErrCannotBuyOwnPlayer
	}

	if buyerTeam.Budget < transfer.AskingPrice {
		return nil, ErrInsufficientFunds
	}

	sellerTeam, err := s.teamRepo.FindByID(transfer.FromTeamID)
	if err != nil || sellerTeam == nil {
		return nil, ErrNotFound
	}

	player, err := s.playerRepo.FindByID(transfer.PlayerID)
	if err != nil || player == nil {
		return nil, ErrNotFound
	}

	tx, err := s.db.Begin()
	if err != nil {
		return nil, fmt.Errorf("starting transaction: %w", err)
	}
	defer tx.Rollback()

	err = s.transferRepo.Complete(tx, transferID, buyerTeam.ID)
	if err != nil {
		return nil, fmt.Errorf("completing transfer: %w", err)
	}

	factor := 1.0 + float64(rand.Intn(91)+10)/100.0
	newValue := player.MarketValue * factor
	err = s.playerRepo.UpdateTeamAndValue(tx, player.ID, buyerTeam.ID, newValue)
	if err != nil {
		return nil, fmt.Errorf("updating player team and value: %w", err)
	}

	err = s.teamRepo.UpdateBudget(tx, buyerTeam.ID, buyerTeam.Budget-transfer.AskingPrice)
	if err != nil {
		return nil, fmt.Errorf("updating buyer budget: %w", err)
	}
	err = s.teamRepo.UpdateBudget(tx, sellerTeam.ID, sellerTeam.Budget+transfer.AskingPrice)
	if err != nil {
		return nil, fmt.Errorf("updating seller budget: %w", err)
	}

	transfer.Status = model.TransferStatusCompleted
	transfer.ToTeamID = &buyerTeam.ID

	if err = tx.Commit(); err != nil {
		return nil, fmt.Errorf("committing transaction: %w", err)
	}

	return s.transferRepo.FindByID(transferID)
}

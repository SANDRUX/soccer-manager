package service

import (
	"database/sql"
	"fmt"
	"math/rand"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"soccer-manager/internal/model"
	"soccer-manager/internal/repository"
)

// AuthService handles user registration and login.
type AuthService struct {
	db         *sql.DB
	userRepo   *repository.UserRepository
	teamRepo   *repository.TeamRepository
	playerRepo *repository.PlayerRepository
	jwtSecret  []byte
}

func NewAuthService(
	db *sql.DB,
	userRepo *repository.UserRepository,
	teamRepo *repository.TeamRepository,
	playerRepo *repository.PlayerRepository,
	jwtSecret string,
) *AuthService {
	return &AuthService{
		db:         db,
		userRepo:   userRepo,
		teamRepo:   teamRepo,
		playerRepo: playerRepo,
		jwtSecret:  []byte(jwtSecret),
	}
}

// SignupInput is the data required to register a new user.
type SignupInput struct {
	Email    string
	Password string
	TeamName string
	Country  string
}

// AuthResult is returned on successful signup or login.
type AuthResult struct {
	Token string     `json:"token"`
	User  model.User `json:"user"`
	Team  model.Team `json:"team"`
}

// Signup registers a new user, creates their team, and generates the initial squad.
func (s *AuthService) Signup(input SignupInput) (*AuthResult, error) {
	existing, err := s.userRepo.FindByEmail(input.Email)
	if err != nil {
		return nil, fmt.Errorf("checking email: %w", err)
	}
	if existing != nil {
		return nil, ErrEmailTaken
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("hashing password: %w", err)
	}

	tx, err := s.db.Begin()
	if err != nil {
		return nil, fmt.Errorf("starting transaction: %w", err)
	}

	defer tx.Rollback()

	user, err := s.userRepo.CreateTx(tx, input.Email, string(hash))
	if err != nil {
		return nil, fmt.Errorf("creating user: %w", err)
	}

	team, err := s.teamRepo.CreateTx(tx, user.ID, input.TeamName, input.Country)
	if err != nil {
		return nil, fmt.Errorf("creating team: %w", err)
	}

	if err := s.createInitialSquad(tx, team.ID); err != nil {
		return nil, fmt.Errorf("creating initial squad: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("committing signup transaction: %w", err)
	}

	token, err := s.generateToken(user.ID)
	if err != nil {
		return nil, fmt.Errorf("generating token: %w", err)
	}

	return &AuthResult{Token: token, User: *user, Team: *team}, nil
}

// Login verifies credentials and returns a JWT if they match.
func (s *AuthService) Login(email, password string) (*AuthResult, error) {
	user, err := s.userRepo.FindByEmail(email)
	if err != nil {
		return nil, fmt.Errorf("finding user: %w", err)
	}

	if user == nil {
		return nil, ErrInvalidCredentials
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, ErrInvalidCredentials
	}

	team, err := s.teamRepo.FindByUserID(user.ID)
	if err != nil {
		return nil, fmt.Errorf("finding team: %w", err)
	}

	token, err := s.generateToken(user.ID)
	if err != nil {
		return nil, fmt.Errorf("generating token: %w", err)
	}

	result := &AuthResult{Token: token, User: *user}
	if team != nil {
		result.Team = *team
	}
	return result, nil
}

// generateToken creates a signed HS256 JWT that encodes the user's ID.
// Tokens expire after 24 hours.
func (s *AuthService) generateToken(userID string) (string, error) {
	claims := jwt.MapClaims{
		"sub": userID,
		"iat": time.Now().Unix(),
		"exp": time.Now().Add(24 * time.Hour).Unix(),
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return t.SignedString(s.jwtSecret)
}

var playerConfig = []struct {
	position model.Position
	count    int
}{
	{model.PositionGoalkeeper, 3},
	{model.PositionDefender, 6},
	{model.PositionMidfielder, 6},
	{model.PositionAttacker, 5},
}

// firstNames is the pool of random first names used during squad generation.
var firstNames = []string{
	"James", "Oliver", "Noah", "Liam", "William", "Benjamin", "Elijah",
	"Lucas", "Mason", "Ethan", "Alexander", "Henry", "Sebastian", "Michael",
	"Daniel", "Jacob", "Logan", "Jackson", "Samuel", "David", "Giorgi",
	"Luka", "Nika", "Irakli", "Davit",
}

// lastNames is the pool of random last names used during squad generation.
var lastNames = []string{
	"Smith", "Johnson", "Williams", "Brown", "Jones", "Garcia", "Miller",
	"Davis", "Wilson", "Anderson", "Taylor", "Thomas", "Jackson", "White",
	"Harris", "Martin", "Thompson", "Young", "Lewis", "Walker", "Beridze",
	"Kvaratskhelia", "Maisuradze", "Chikviladze", "Lominadze",
}

// countries is the pool of countries assigned randomly to new players.
var countries = []string{
	"England", "Spain", "Germany", "France", "Italy", "Portugal", "Brazil",
	"Argentina", "Netherlands", "Belgium", "Croatia", "Uruguay", "Colombia",
	"Mexico", "USA", "Georgia", "Poland", "Sweden", "Denmark", "Switzerland",
}

func (s *AuthService) createInitialSquad(tx *sql.Tx, teamID string) error {
	var players []model.Player
	for _, playerCfg := range playerConfig {
		for i := 0; i < playerCfg.count; i++ {
			players = append(players, model.Player{
				Position:    playerCfg.position,
				TeamID:      teamID,
				FirstName:   firstNames[rand.Intn(len(firstNames))],
				LastName:    lastNames[rand.Intn(len(lastNames))],
				Country:     countries[rand.Intn(len(countries))],
				Age:         rand.Intn(23) + 18,
				MarketValue: 1_000_000,
			})
		}
	}

	if err := s.playerRepo.CreateBulkTx(tx, players); err != nil {
		return fmt.Errorf("creating initial squad: %w", err)
	}

	return nil
}

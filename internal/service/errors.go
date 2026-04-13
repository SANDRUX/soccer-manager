// Package service contains business logic.
// All domain errors are defined here so handlers can use errors.Is() to map
// them to the correct HTTP status codes without importing database packages.
package service

import "errors"

var (
	// ErrNotFound is returned when a requested resource does not exist.
	ErrNotFound = errors.New("not found")

	// ErrForbidden is returned when the caller does not own the resource.
	ErrForbidden = errors.New("forbidden")

	// ErrEmailTaken is returned when a signup email is already registered.
	ErrEmailTaken = errors.New("email already taken")

	// ErrInvalidCredentials is returned when email/password do not match.
	ErrInvalidCredentials = errors.New("invalid credentials")

	// Transfer-specific errors -------------------------------------------------

	// ErrTransferNotFound means no transfer listing exists for the given ID.
	ErrTransferNotFound = errors.New("transfer not found")

	// ErrTransferAlreadyComplete means the listing has already been purchased.
	ErrTransferAlreadyComplete = errors.New("transfer already completed")

	// ErrCannotBuyOwnPlayer means the buyer's team is also the seller's team.
	ErrCannotBuyOwnPlayer = errors.New("cannot buy your own player")

	// ErrInsufficientFunds means the buyer's budget < asking price.
	ErrInsufficientFunds = errors.New("insufficient funds")

	// ErrPlayerAlreadyListed means the player is already on the market.
	ErrPlayerAlreadyListed = errors.New("player already listed for transfer")

	// ErrPlayerNotOwned means the caller tried to list a player they don't own.
	ErrPlayerNotOwned = errors.New("player does not belong to your team")
)

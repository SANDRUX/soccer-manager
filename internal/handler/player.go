package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"soccer-manager/internal/httputil"
	"soccer-manager/internal/i18n"
	"soccer-manager/internal/middleware"
	"soccer-manager/internal/service"
)

// PlayerHandler handles /api/players/* routes.
type PlayerHandler struct {
	playerService *service.PlayerService
}

func NewPlayerHandler(playerService *service.PlayerService) *PlayerHandler {
	return &PlayerHandler{playerService: playerService}
}

// GetPlayer handles GET /api/players/{id}
//
// Any authenticated user can view any player (public market info).
//
// Responses:
//
//	200 OK  – { data: player }
//	401     – missing/invalid token
//	404     – player not found
func (h *PlayerHandler) GetPlayer(w http.ResponseWriter, r *http.Request) {
	lang := middleware.GetLang(r)
	playerID := r.PathValue("id")

	player, err := h.playerService.GetPlayer(playerID)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrNotFound):
			httputil.WriteError(w, http.StatusNotFound, i18n.T(lang, "error.not_found"))
		default:
			httputil.WriteError(w, http.StatusInternalServerError, i18n.T(lang, "error.internal"))
		}
		return
	}

	httputil.WriteSuccess(w, http.StatusOK, "", player)
}

// UpdatePlayer handles PUT /api/players/{id}
//
// Only the owner of the player's team may call this.
//
// Request body (JSON):
//
//	{ "first_name": "...", "last_name": "...", "country": "..." }
//
// Responses:
//
//	200 OK    – { data: updated player }
//	400       – missing fields
//	401       – missing/invalid token
//	403       – caller doesn't own this player
//	404       – player not found
func (h *PlayerHandler) UpdatePlayer(w http.ResponseWriter, r *http.Request) {
	lang := middleware.GetLang(r)

	userID, ok := middleware.GetUserID(r)
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, i18n.T(lang, "error.unauthorized"))
		return
	}

	playerID := r.PathValue("id")

	var input service.UpdatePlayerInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, i18n.T(lang, "error.bad_request"))
		return
	}

	player, err := h.playerService.UpdatePlayer(userID, playerID, input)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrNotFound):
			httputil.WriteError(w, http.StatusNotFound, i18n.T(lang, "error.not_found"))
		case errors.Is(err, service.ErrPlayerNotOwned):
			httputil.WriteError(w, http.StatusForbidden, i18n.T(lang, "error.forbidden"))
		default:
			httputil.WriteError(w, http.StatusInternalServerError, i18n.T(lang, "error.internal"))
		}
		return
	}

	httputil.WriteSuccess(w, http.StatusOK, i18n.T(lang, "player.updated"), player)
}

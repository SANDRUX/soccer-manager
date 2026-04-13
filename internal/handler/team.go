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

// TeamHandler handles /api/teams/* routes.
type TeamHandler struct {
	teamService *service.TeamService
}

func NewTeamHandler(teamService *service.TeamService) *TeamHandler {
	return &TeamHandler{teamService: teamService}
}

// GetMyTeam handles GET /api/teams/my
//
// Returns the authenticated user's team, including all players and the total
// market value.  Requires a valid Bearer token.
//
// Responses:
//
//	200 OK       – { data: team }
//	401          – missing/invalid token
//	404          – team not found (should not happen after signup)
//	500			- internal server error
func (h *TeamHandler) GetMyTeam(w http.ResponseWriter, r *http.Request) {
	lang := middleware.GetLang(r)

	userID, ok := middleware.GetUserID(r)
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, i18n.T(lang, "error.unauthorized"))
		return
	}

	team, err := h.teamService.GetMyTeam(userID)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrNotFound):
			httputil.WriteError(w, http.StatusNotFound, i18n.T(lang, "error.not_found"))
		default:
			httputil.WriteError(w, http.StatusInternalServerError, i18n.T(lang, "error.internal"))
		}
		return
	}

	httputil.WriteSuccess(w, http.StatusOK, "", team)
}

// UpdateMyTeam handles PUT /api/teams/my
//
// Request body (JSON):
//
//	{ "name": "...", "country": "..." }
//
// Responses:
//
//	200 OK      – { data: updated team }
//	400         – missing fields
//	401         – missing/invalid token
//	404         – team not found
//	500 		- internal server error
func (h *TeamHandler) UpdateMyTeam(w http.ResponseWriter, r *http.Request) {
	lang := middleware.GetLang(r)

	userID, ok := middleware.GetUserID(r)
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, i18n.T(lang, "error.unauthorized"))
		return
	}

	var input service.UpdateTeamInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, i18n.T(lang, "error.bad_request"))
		return
	}
	if input.Name == "" || input.Country == "" {
		httputil.WriteError(w, http.StatusBadRequest, i18n.T(lang, "error.bad_request"))
		return
	}

	team, err := h.teamService.UpdateMyTeam(userID, input)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrNotFound):
			httputil.WriteError(w, http.StatusNotFound, i18n.T(lang, "error.not_found"))
		default:
			httputil.WriteError(w, http.StatusInternalServerError, i18n.T(lang, "error.internal"))
		}
		return
	}

	httputil.WriteSuccess(w, http.StatusOK, i18n.T(lang, "team.updated"), team)
}

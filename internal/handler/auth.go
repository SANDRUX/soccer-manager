// Package handler wires HTTP requests to service calls and writes JSON responses.
// Each handler struct owns one service.  Handlers are intentionally thin —
// they validate input, call the service, and map errors to HTTP status codes.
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

// AuthHandler handles /api/auth/* routes.
type AuthHandler struct {
	authService *service.AuthService
}

func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

type signupRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	TeamName string `json:"team_name"`
	Country  string `json:"country"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// Signup handles POST /api/auth/signup
//
// Request body (JSON):
//
//	{ "email": "...", "password": "...", "team_name": "...", "country": "..." }
//
// Responses:
//
//	201  Created    – { data: { token, user, team } }
//	400  BadRequest – missing or empty fields
//	409  Conflict   – email already registered
func (h *AuthHandler) Signup(w http.ResponseWriter, r *http.Request) {
	lang := middleware.GetLang(r)

	var req signupRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, i18n.T(lang, "error.bad_request"))
		return
	}
	if req.Email == "" || req.Password == "" || req.TeamName == "" || req.Country == "" {
		httputil.WriteError(w, http.StatusBadRequest, i18n.T(lang, "error.bad_request"))
		return
	}

	result, err := h.authService.Signup(service.SignupInput{
		Email:    req.Email,
		Password: req.Password,
		TeamName: req.TeamName,
		Country:  req.Country,
	})
	if err != nil {
		switch {
		case errors.Is(err, service.ErrEmailTaken):
			httputil.WriteError(w, http.StatusConflict, i18n.T(lang, "error.email_taken"))
		default:
			httputil.WriteError(w, http.StatusInternalServerError, i18n.T(lang, "error.internal"))
		}
		return
	}

	httputil.WriteSuccess(w, http.StatusCreated, i18n.T(lang, "user.created"), result)
}

// Login handles POST /api/auth/login
//
// Request body (JSON):
//
//	{ "email": "...", "password": "..." }
//
// Responses:
//
//	200  OK          – { data: { token, user, team } }
//	400  BadRequest  – missing fields
//	401  Unauthorized – wrong email or password
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	lang := middleware.GetLang(r)

	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, i18n.T(lang, "error.bad_request"))
		return
	}
	if req.Email == "" || req.Password == "" {
		httputil.WriteError(w, http.StatusBadRequest, i18n.T(lang, "error.bad_request"))
		return
	}

	result, err := h.authService.Login(req.Email, req.Password)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidCredentials):
			httputil.WriteError(w, http.StatusUnauthorized, i18n.T(lang, "error.invalid_credentials"))
		default:
			httputil.WriteError(w, http.StatusInternalServerError, i18n.T(lang, "error.internal"))
		}
		return
	}

	httputil.WriteSuccess(w, http.StatusOK, i18n.T(lang, "user.login"), result)
}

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

// TransferHandler handles /api/transfers/* routes.
type TransferHandler struct {
	transferService *service.TransferService
}

func NewTransferHandler(transferService *service.TransferService) *TransferHandler {
	return &TransferHandler{transferService: transferService}
}

type listTransferRequest struct {
	PlayerID    string  `json:"player_id"`
	AskingPrice float64 `json:"asking_price"`
}

// GetTransfers handles GET /api/transfers
//
// Returns every player currently on the transfer market, including player
// details.  Any authenticated user can view the market.
//
// Responses:
//
//	200 OK – { data: [ transfer, ... ] }  (empty array when market is empty)
//	500 - internal server error
func (h *TransferHandler) GetTransfers(w http.ResponseWriter, r *http.Request) {
	lang := middleware.GetLang(r)

	transfers, err := h.transferService.GetActiveTransfers()
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, i18n.T(lang, "error.internal"))
		return
	}

	httputil.WriteSuccess(w, http.StatusOK, "", transfers)
}

// ListPlayerForTransfer handles POST /api/transfers
//
// Puts one of the caller's players on the market at the given asking price.
//
// Request body (JSON):
//
//	{ "player_id": "...", "asking_price": 1500000 }
//
// Responses:
//
//		201 Created – { data: transfer }
//		400         – bad request
//	 	401			- missing/invalid token
//		403         – player doesn't belong to caller's team
//		404         – player not found
//		409         – player already listed
//		500 		- internal server error
func (h *TransferHandler) ListPlayerForTransfer(w http.ResponseWriter, r *http.Request) {
	lang := middleware.GetLang(r)

	userID, ok := middleware.GetUserID(r)
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, i18n.T(lang, "error.unauthorized"))
		return
	}

	var req listTransferRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, i18n.T(lang, "error.bad_request"))
		return
	}
	if req.PlayerID == "" || req.AskingPrice <= 0 {
		httputil.WriteError(w, http.StatusBadRequest, i18n.T(lang, "error.bad_request"))
		return
	}

	transfer, err := h.transferService.ListPlayerForTransfer(userID, req.PlayerID, req.AskingPrice)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrNotFound):
			httputil.WriteError(w, http.StatusNotFound, i18n.T(lang, "error.not_found"))
		case errors.Is(err, service.ErrPlayerNotOwned):
			httputil.WriteError(w, http.StatusForbidden, i18n.T(lang, "error.forbidden"))
		case errors.Is(err, service.ErrPlayerAlreadyListed):
			httputil.WriteError(w, http.StatusConflict, i18n.T(lang, "error.already_listed"))
		default:
			httputil.WriteError(w, http.StatusInternalServerError, i18n.T(lang, "error.internal"))
		}
		return
	}

	httputil.WriteSuccess(w, http.StatusCreated, i18n.T(lang, "transfer.listed"), transfer)
}

// BuyPlayer handles POST /api/transfers/{id}/buy
//
// Responses:
//
//	200 OK  – { data: completed transfer }
//	400     – trying to buy own player
//	401     – missing/invalid token
//	402     – insufficient budget
//	404     – transfer not found
//	409     – transfer already completed
//	500 		- internal server error
func (h *TransferHandler) BuyPlayer(w http.ResponseWriter, r *http.Request) {
	lang := middleware.GetLang(r)

	userID, ok := middleware.GetUserID(r)
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, i18n.T(lang, "error.unauthorized"))
		return
	}

	transferID := r.PathValue("id")

	transfer, err := h.transferService.BuyPlayer(userID, transferID)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrTransferNotFound):
			httputil.WriteError(w, http.StatusNotFound, i18n.T(lang, "error.not_found"))
		case errors.Is(err, service.ErrTransferAlreadyComplete):
			httputil.WriteError(w, http.StatusConflict, i18n.T(lang, "error.transfer_complete"))
		case errors.Is(err, service.ErrCannotBuyOwnPlayer):
			httputil.WriteError(w, http.StatusBadRequest, i18n.T(lang, "error.own_player"))
		case errors.Is(err, service.ErrInsufficientFunds):
			// 402 Payment Required is semantically perfect here.
			httputil.WriteError(w, http.StatusPaymentRequired, i18n.T(lang, "error.insufficient_funds"))
		default:
			httputil.WriteError(w, http.StatusInternalServerError, i18n.T(lang, "error.internal"))
		}
		return
	}

	httputil.WriteSuccess(w, http.StatusOK, i18n.T(lang, "transfer.bought"), transfer)
}

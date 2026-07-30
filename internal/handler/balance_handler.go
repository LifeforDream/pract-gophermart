package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/LifeforDream/pract-gophermart/internal/model"
	"github.com/LifeforDream/pract-gophermart/internal/service"
)

type BalanceHandler struct {
	svc *service.BalanceService
}

func NewBalanceHandler(svc *service.BalanceService) *BalanceHandler {
	return &BalanceHandler{svc: svc}
}

type balanceResponse struct {
	Current   float64 `json:"current"`
	Withdrawn float64 `json:"withdrawn"`
}

func (h *BalanceHandler) GetBalance(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		respondStatus(w, http.StatusUnauthorized)
		return
	}
	balance, err := h.svc.GetBalance(r.Context(), userID)
	if err != nil {
		respondStatus(w, http.StatusInternalServerError)
		return
	}
	respondJSON(w, http.StatusOK, balanceResponse{
		Current:   balance.Current,
		Withdrawn: balance.Withdrawn,
	})
}

type withdrawRequest struct {
	Order string  `json:"order"`
	Sum   float64 `json:"sum"`
}

func (h *BalanceHandler) Withdraw(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		respondStatus(w, http.StatusUnauthorized)
		return
	}
	var req withdrawRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Order == "" {
		respondStatus(w, http.StatusBadRequest)
		return
	}
	err := h.svc.Withdraw(r.Context(), userID, req.Order, req.Sum)
	switch {
	case err == nil:
		respondStatus(w, http.StatusOK)
	case errors.Is(err, model.ErrOrderNumberInvalid), errors.Is(err, model.ErrInvalidWithdrawSum):
		respondStatus(w, http.StatusUnprocessableEntity)
	case errors.Is(err, model.ErrInsufficientFunds):
		respondStatus(w, http.StatusPaymentRequired)
	default:
		respondStatus(w, http.StatusInternalServerError)
	}
}

type withdrawalResponse struct {
	Order       string  `json:"order"`
	Sum         float64 `json:"sum"`
	ProcessedAt string  `json:"processed_at"`
}

func (h *BalanceHandler) ListWithdrawals(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		respondStatus(w, http.StatusUnauthorized)
		return
	}
	withdrawals, err := h.svc.ListWithdrawals(r.Context(), userID)
	if err != nil {
		respondStatus(w, http.StatusInternalServerError)
		return
	}
	if len(withdrawals) == 0 {
		respondStatus(w, http.StatusNoContent)
		return
	}
	resp := make([]withdrawalResponse, 0, len(withdrawals))
	for _, wd := range withdrawals {
		resp = append(resp,
			withdrawalResponse{
				Order:       wd.OrderNumber,
				Sum:         wd.Sum,
				ProcessedAt: wd.ProcessedAt.Format(time.RFC3339),
			})
	}
	respondJSON(w, http.StatusOK, resp)
}

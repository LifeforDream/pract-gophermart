package handler

import (
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/LifeforDream/pract-gophermart/internal/model"
	"github.com/LifeforDream/pract-gophermart/internal/service"
)

type OrderHandler struct {
	svc *service.OrderService
}

func NewOrderHandler(svc *service.OrderService) *OrderHandler {
	return &OrderHandler{svc: svc}
}

func (h *OrderHandler) Submit(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		respondStatus(w, http.StatusUnauthorized)
		return
	}
	body, err := io.ReadAll(r.Body)
	if err != nil || len(body) == 0 {
		respondStatus(w, http.StatusBadRequest)
		return
	}
	number := string(body)
	err = h.svc.SubmitOrder(r.Context(), userID, number)
	switch {
	case err == nil:
		respondStatus(w, http.StatusAccepted)
	case errors.Is(err, model.ErrOrderNumberInvalid):
		respondStatus(w, http.StatusUnprocessableEntity)
	case errors.Is(err, model.ErrOrderAlreadyUploadedBySelf):
		respondStatus(w, http.StatusOK)
	case errors.Is(err, model.ErrOrderAlreadyUploadedByAnotherUser):
		respondStatus(w, http.StatusConflict)
	default:
		respondStatus(w, http.StatusInternalServerError)
	}
}

type orderResponse struct {
	Number     string   `json:"number"`
	Status     string   `json:"status"`
	Accrual    *float64 `json:"accrual,omitempty"`
	UploadedAt string   `json:"uploaded_at"`
}

func (h *OrderHandler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		respondStatus(w, http.StatusUnauthorized)
		return
	}
	orders, err := h.svc.ListOrders(r.Context(), userID)
	if err != nil {
		respondStatus(w, http.StatusInternalServerError)
		return
	}
	if len(orders) == 0 {
		respondStatus(w, http.StatusNoContent)
		return
	}
	resp := make([]orderResponse, 0, len(orders))
	for _, o := range orders {
		resp = append(resp, orderResponse{
			Number:     o.Number,
			Status:     string(o.Status),
			Accrual:    o.Accrual,
			UploadedAt: o.UploadedAt.Format(time.RFC3339),
		})
	}
	respondJSON(w, http.StatusOK, resp)
}

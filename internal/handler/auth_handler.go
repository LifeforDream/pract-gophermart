package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/LifeforDream/pract-gophermart/internal/model"
	"github.com/LifeforDream/pract-gophermart/internal/service"
)

type AuthHandler struct {
	svc *service.AuthService
}

func NewAuthHandler(svc *service.AuthService) *AuthHandler {
	return &AuthHandler{svc: svc}
}

type credentialsRequest struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

func decodeCredentials(r *http.Request) (login, password string, ok bool) {
	var req credentialsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return "", "", false
	}
	if req.Login == "" || req.Password == "" {
		return "", "", false
	}
	return req.Login, req.Password, true
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	login, password, ok := decodeCredentials(r)
	if !ok {
		respondStatus(w, http.StatusBadRequest)
		return
	}

	token, err := h.svc.Register(r.Context(), login, password)
	if err != nil {
		if errors.Is(err, model.ErrLoginTaken) {
			respondStatus(w, http.StatusConflict)
			return
		}
		respondStatus(w, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Authorization", "Bearer "+token)
	respondStatus(w, http.StatusOK)
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	login, password, ok := decodeCredentials(r)
	if !ok {
		respondStatus(w, http.StatusBadRequest)
		return
	}

	token, err := h.svc.Login(r.Context(), login, password)
	if err != nil {
		if errors.Is(err, model.ErrInvalidCredentials) {
			respondStatus(w, http.StatusUnauthorized)
			return
		}
		respondStatus(w, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Authorization", "Bearer "+token)
	respondStatus(w, http.StatusOK)
}

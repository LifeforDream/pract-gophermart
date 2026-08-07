package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"regexp"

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
	ok, err := regexp.Match(`^\w{2,19}$`, []byte(req.Login))
	if !ok || err != nil {
		return "", "", false
	}
	return req.Login, req.Password, true
}

// Register handles POST /api/user/register: registers a new user by
// login/password and automatically authenticates them on success.
//
// @Summary      Register a new user
// @Description  Registers a user by login/password and logs them in automatically on success.
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        credentials  body  credentialsRequest  true  "Login and password"
// @Success      200  "User registered and authenticated; token in the Authorization response header"
// @Failure      400  "Malformed request"
// @Failure      409  "Login already taken"
// @Failure      500  "Internal server error"
// @Router       /api/user/register [post]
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

// Login handles POST /api/user/login: authenticates a user by
// login/password.
//
// @Summary      Authenticate a user
// @Description  Authenticates by login/password.
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        credentials  body  credentialsRequest  true  "Login and password"
// @Success      200  "Authenticated; token in the Authorization response header"
// @Failure      400  "Malformed request"
// @Failure      401  "Invalid login/password pair"
// @Failure      500  "Internal server error"
// @Router       /api/user/login [post]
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

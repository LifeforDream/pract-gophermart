package handler_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/LifeforDream/pract-gophermart/internal/auth"
	"github.com/LifeforDream/pract-gophermart/internal/handler"
	"github.com/LifeforDream/pract-gophermart/internal/model"
	"github.com/LifeforDream/pract-gophermart/internal/repository"
	"github.com/LifeforDream/pract-gophermart/internal/service"
)

type fakeUserRepo struct {
	byLogin map[string]*model.User
	nextID  int64
}

func newFakeUserRepo() *fakeUserRepo { return &fakeUserRepo{byLogin: map[string]*model.User{}} }

func (f *fakeUserRepo) Create(ctx context.Context, login, passwordHash string) (*model.User, error) {
	if _, ok := f.byLogin[login]; ok {
		return nil, repository.ErrLoginTaken
	}
	f.nextID++
	u := &model.User{ID: f.nextID, Login: login, PasswordHash: passwordHash}
	f.byLogin[login] = u
	return u, nil
}

func (f *fakeUserRepo) GetByLogin(ctx context.Context, login string) (*model.User, error) {
	u, ok := f.byLogin[login]
	if !ok {
		return nil, repository.ErrNotFound
	}
	return u, nil
}

func newTestRouter() chi.Router {
	tm := auth.NewTokenManager("test-secret", time.Hour)
	authSvc := service.NewAuthService(newFakeUserRepo(), tm)
	authHandler := handler.NewAuthHandler(authSvc)

	r := chi.NewRouter()
	r.Post("/api/user/register", authHandler.Register)
	r.Post("/api/user/login", authHandler.Login)
	return r
}

func TestAuthHandler_RegisterThenLogin(t *testing.T) {
	r := newTestRouter()

	registerBody := bytes.NewBufferString(`{"login":"alice","password":"pw123"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/user/register", registerBody)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Header().Get("Authorization"), "Bearer ")

	loginBody := bytes.NewBufferString(`{"login":"alice","password":"pw123"}`)
	req = httptest.NewRequest(http.MethodPost, "/api/user/login", loginBody)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Header().Get("Authorization"), "Bearer ")
}

func TestAuthHandler_RegisterConflict(t *testing.T) {
	r := newTestRouter()

	body := `{"login":"bob","password":"pw123"}`
	req := httptest.NewRequest(http.MethodPost, "/api/user/register", bytes.NewBufferString(body))
	r.ServeHTTP(httptest.NewRecorder(), req)

	req = httptest.NewRequest(http.MethodPost, "/api/user/register", bytes.NewBufferString(body))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusConflict, rec.Code)
}

func TestAuthHandler_LoginWrongPassword(t *testing.T) {
	r := newTestRouter()

	req := httptest.NewRequest(http.MethodPost, "/api/user/register", bytes.NewBufferString(`{"login":"carol","password":"pw123"}`))
	r.ServeHTTP(httptest.NewRecorder(), req)

	req = httptest.NewRequest(http.MethodPost, "/api/user/login", bytes.NewBufferString(`{"login":"carol","password":"wrong"}`))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}

func TestAuthHandler_RegisterBadJSON(t *testing.T) {
	r := newTestRouter()

	req := httptest.NewRequest(http.MethodPost, "/api/user/register", bytes.NewBufferString(`not-json`))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

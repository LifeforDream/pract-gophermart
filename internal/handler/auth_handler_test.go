package handler_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/LifeforDream/pract-gophermart/internal/auth"
	"github.com/LifeforDream/pract-gophermart/internal/handler"
	"github.com/LifeforDream/pract-gophermart/internal/repository/fakerepository"
	"github.com/LifeforDream/pract-gophermart/internal/service"
)

func newTestRouter() http.Handler {
	tm := auth.NewTokenManager("test-secret", time.Hour)
	authSvc := service.NewAuthService(fakerepository.NewFakeUserRepo(), tm)
	authHandler := handler.NewAuthHandler(authSvc)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/user/register", authHandler.Register)
	mux.HandleFunc("POST /api/user/login", authHandler.Login)
	return mux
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

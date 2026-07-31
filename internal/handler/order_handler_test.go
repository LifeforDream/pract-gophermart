package handler_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/LifeforDream/pract-gophermart/internal/handler"
	"github.com/LifeforDream/pract-gophermart/internal/repository/fakerepository"
	"github.com/LifeforDream/pract-gophermart/internal/service"
)

func withFixedUser(userID int64) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), TestUserIDKey, userID)))
		})
	}
}

func newOrderTestRouter(repo *fakerepository.FakeOrderRepo, userID int64) chi.Router {
	svc := service.NewOrderService(repo)
	h := handler.NewOrderHandler(svc)

	r := chi.NewRouter()
	r.With(withFixedUser(userID)).Post("/api/user/orders", h.Submit)
	r.With(withFixedUser(userID)).Get("/api/user/orders", h.List)
	return r
}

func TestOrderHandler_SubmitNewOrder(t *testing.T) {
	r := newOrderTestRouter(fakerepository.NewFakeOrderRepo(), 1)

	req := httptest.NewRequest(http.MethodPost, "/api/user/orders", strings.NewReader("12345678903"))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusAccepted, rec.Code)
}

func TestOrderHandler_SubmitInvalidNumber(t *testing.T) {
	r := newOrderTestRouter(fakerepository.NewFakeOrderRepo(), 1)

	req := httptest.NewRequest(http.MethodPost, "/api/user/orders", strings.NewReader("12345678901"))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusUnprocessableEntity, rec.Code)
}

func TestOrderHandler_SubmitDuplicateBySameUser(t *testing.T) {
	repo := fakerepository.NewFakeOrderRepo()
	r := newOrderTestRouter(repo, 1)

	req := httptest.NewRequest(http.MethodPost, "/api/user/orders", strings.NewReader("12345678903"))
	r.ServeHTTP(httptest.NewRecorder(), req)

	req = httptest.NewRequest(http.MethodPost, "/api/user/orders", strings.NewReader("12345678903"))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestOrderHandler_SubmitDuplicateByAnotherUser(t *testing.T) {
	repo := fakerepository.NewFakeOrderRepo()
	firstUser := newOrderTestRouter(repo, 1)
	secondUser := newOrderTestRouter(repo, 2)

	req := httptest.NewRequest(http.MethodPost, "/api/user/orders", strings.NewReader("12345678903"))
	firstUser.ServeHTTP(httptest.NewRecorder(), req)

	req = httptest.NewRequest(http.MethodPost, "/api/user/orders", strings.NewReader("12345678903"))
	rec := httptest.NewRecorder()
	secondUser.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusConflict, rec.Code)
}

func TestOrderHandler_ListOrders(t *testing.T) {
	repo := fakerepository.NewFakeOrderRepo()
	r := newOrderTestRouter(repo, 1)

	req := httptest.NewRequest(http.MethodPost, "/api/user/orders", strings.NewReader("12345678903"))
	r.ServeHTTP(httptest.NewRecorder(), req)

	req = httptest.NewRequest(http.MethodGet, "/api/user/orders", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), "12345678903")
	assert.Contains(t, rec.Body.String(), `"status":"NEW"`)
}

func TestOrderHandler_ListOrdersEmpty(t *testing.T) {
	r := newOrderTestRouter(fakerepository.NewFakeOrderRepo(), 1)

	req := httptest.NewRequest(http.MethodGet, "/api/user/orders", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusNoContent, rec.Code)
}

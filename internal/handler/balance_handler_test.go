package handler_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/LifeforDream/pract-gophermart/internal/handler"
	"github.com/LifeforDream/pract-gophermart/internal/model"
	"github.com/LifeforDream/pract-gophermart/internal/repository/test_repository"
	"github.com/LifeforDream/pract-gophermart/internal/service"
)

func newBalanceTestRouter(balances *test_repository.FakeBalanceRepo, withdrawals *test_repository.FakeWithdrawalRepo, userID int64) chi.Router {
	svc := service.NewBalanceService(balances, withdrawals)
	h := handler.NewBalanceHandler(svc)

	fixUser := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), TestUserIDKey, userID)))
		})
	}

	r := chi.NewRouter()
	r.With(fixUser).Get("/api/user/balance", h.GetBalance)
	r.With(fixUser).Post("/api/user/balance/withdraw", h.Withdraw)
	r.With(fixUser).Get("/api/user/withdrawals", h.ListWithdrawals)
	return r
}

func TestBalanceHandler_GetBalance(t *testing.T) {
	balances := &test_repository.FakeBalanceRepo{Balance: model.Balance{Current: 500.5, Withdrawn: 42}}
	r := newBalanceTestRouter(balances, &test_repository.FakeWithdrawalRepo{Balance: balances}, 1)

	req := httptest.NewRequest(http.MethodGet, "/api/user/balance", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	assert.JSONEq(t, `{"current":500.5,"withdrawn":42}`, rec.Body.String())
}

func TestBalanceHandler_Withdraw_Success(t *testing.T) {
	balances := &test_repository.FakeBalanceRepo{Balance: model.Balance{Current: 1000}}
	r := newBalanceTestRouter(balances, &test_repository.FakeWithdrawalRepo{Balance: balances}, 1)

	body := bytes.NewBufferString(`{"order":"2377225624","sum":751}`)
	req := httptest.NewRequest(http.MethodPost, "/api/user/balance/withdraw", body)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestBalanceHandler_Withdraw_InsufficientFunds(t *testing.T) {
	balances := &test_repository.FakeBalanceRepo{Balance: model.Balance{Current: 10}}
	r := newBalanceTestRouter(balances, &test_repository.FakeWithdrawalRepo{Balance: balances}, 1)

	body := bytes.NewBufferString(`{"order":"2377225624","sum":751}`)
	req := httptest.NewRequest(http.MethodPost, "/api/user/balance/withdraw", body)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusPaymentRequired, rec.Code)
}

func TestBalanceHandler_Withdraw_InvalidOrderNumber(t *testing.T) {
	balances := &test_repository.FakeBalanceRepo{Balance: model.Balance{Current: 1000}}
	r := newBalanceTestRouter(balances, &test_repository.FakeWithdrawalRepo{Balance: balances}, 1)

	body := bytes.NewBufferString(`{"order":"12345678901","sum":100}`)
	req := httptest.NewRequest(http.MethodPost, "/api/user/balance/withdraw", body)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusUnprocessableEntity, rec.Code)
}

func TestBalanceHandler_Withdraw_NonPositiveSum(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{"zero", `{"order":"2377225624","sum":0}`},
		{"negative", `{"order":"2377225624","sum":-100}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			balances := &test_repository.FakeBalanceRepo{Balance: model.Balance{Current: 1000}}
			r := newBalanceTestRouter(balances, &test_repository.FakeWithdrawalRepo{Balance: balances}, 1)

			req := httptest.NewRequest(http.MethodPost, "/api/user/balance/withdraw", bytes.NewBufferString(tt.body))
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)

			assert.Equal(t, http.StatusUnprocessableEntity, rec.Code)
			assert.Equal(t, 1000.0, balances.Balance.Current, "balance must be unchanged")
		})
	}
}

func TestBalanceHandler_ListWithdrawals_Empty(t *testing.T) {
	balances := &test_repository.FakeBalanceRepo{}
	r := newBalanceTestRouter(balances, &test_repository.FakeWithdrawalRepo{Balance: balances}, 1)

	req := httptest.NewRequest(http.MethodGet, "/api/user/withdrawals", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusNoContent, rec.Code)
}

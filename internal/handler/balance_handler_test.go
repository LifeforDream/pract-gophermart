package handler_test

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/LifeforDream/pract-gophermart/internal/handler"
	"github.com/LifeforDream/pract-gophermart/internal/model"
	"github.com/LifeforDream/pract-gophermart/internal/repository/fakerepository"
	"github.com/LifeforDream/pract-gophermart/internal/service"
)

func newBalanceTestRouter(balances *fakerepository.FakeBalanceRepo, withdrawals *fakerepository.FakeWithdrawalRepo, userID int64) http.Handler {
	svc := service.NewBalanceService(balances, withdrawals)
	h := handler.NewBalanceHandler(svc, slog.New(slog.DiscardHandler))

	fixUser := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), TestUserIDKey, userID)))
		})
	}

	mux := http.NewServeMux()
	mux.Handle("GET /api/user/balance", fixUser(http.HandlerFunc(h.GetBalance)))
	mux.Handle("POST /api/user/balance/withdraw", fixUser(http.HandlerFunc(h.Withdraw)))
	mux.Handle("GET /api/user/withdrawals", fixUser(http.HandlerFunc(h.ListWithdrawals)))
	return mux
}

func TestBalanceHandler_GetBalance(t *testing.T) {
	balances := &fakerepository.FakeBalanceRepo{Balance: model.Balance{Current: 500.5, Withdrawn: 42}}
	r := newBalanceTestRouter(balances, &fakerepository.FakeWithdrawalRepo{Balance: balances}, 1)

	req := httptest.NewRequest(http.MethodGet, "/api/user/balance", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	assert.JSONEq(t, `{"current":500.5,"withdrawn":42}`, rec.Body.String())
}

func TestBalanceHandler_Withdraw_Success(t *testing.T) {
	balances := &fakerepository.FakeBalanceRepo{Balance: model.Balance{Current: 1000}}
	r := newBalanceTestRouter(balances, &fakerepository.FakeWithdrawalRepo{Balance: balances}, 1)

	body := bytes.NewBufferString(`{"order":"2377225624","sum":751}`)
	req := httptest.NewRequest(http.MethodPost, "/api/user/balance/withdraw", body)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestBalanceHandler_Withdraw_InsufficientFunds(t *testing.T) {
	balances := &fakerepository.FakeBalanceRepo{Balance: model.Balance{Current: 10}}
	r := newBalanceTestRouter(balances, &fakerepository.FakeWithdrawalRepo{Balance: balances}, 1)

	body := bytes.NewBufferString(`{"order":"2377225624","sum":751}`)
	req := httptest.NewRequest(http.MethodPost, "/api/user/balance/withdraw", body)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusPaymentRequired, rec.Code)
}

func TestBalanceHandler_Withdraw_InvalidOrderNumber(t *testing.T) {
	balances := &fakerepository.FakeBalanceRepo{Balance: model.Balance{Current: 1000}}
	r := newBalanceTestRouter(balances, &fakerepository.FakeWithdrawalRepo{Balance: balances}, 1)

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
			balances := &fakerepository.FakeBalanceRepo{Balance: model.Balance{Current: 1000}}
			r := newBalanceTestRouter(balances, &fakerepository.FakeWithdrawalRepo{Balance: balances}, 1)

			req := httptest.NewRequest(http.MethodPost, "/api/user/balance/withdraw", bytes.NewBufferString(tt.body))
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)

			assert.Equal(t, http.StatusUnprocessableEntity, rec.Code)
			assert.Equal(t, 1000.0, balances.Balance.Current, "balance must be unchanged")
		})
	}
}

func TestBalanceHandler_ListWithdrawals_Empty(t *testing.T) {
	balances := &fakerepository.FakeBalanceRepo{}
	r := newBalanceTestRouter(balances, &fakerepository.FakeWithdrawalRepo{Balance: balances}, 1)

	req := httptest.NewRequest(http.MethodGet, "/api/user/withdrawals", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusNoContent, rec.Code)
}

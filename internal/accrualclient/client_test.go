package accrualclient_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/LifeforDream/pract-gophermart/internal/accrualclient"
)

func TestClient_GetOrder_Processed(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/api/orders/12345678903", r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"order":"12345678903","status":"PROCESSED","accrual":500}`))
	}))
	defer srv.Close()

	client := accrualclient.New(srv.URL)
	info, err := client.GetOrder(context.Background(), "12345678903")
	require.NoError(t, err)
	require.NotNil(t, info)
	assert.Equal(t, accrualclient.AccrOrderStatusProcessed, info.Status)
	require.NotNil(t, info.Accrual)
	assert.Equal(t, 500.0, *info.Accrual)
}

func TestClient_GetOrder_NotRegistered(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	client := accrualclient.New(srv.URL)
	_, err := client.GetOrder(context.Background(), "00000000000")
	assert.ErrorIs(t, err, accrualclient.ErrOrderNotRegistered)
}

func TestClient_GetOrder_RateLimited(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "5")
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer srv.Close()

	client := accrualclient.New(srv.URL)
	_, err := client.GetOrder(context.Background(), "12345678903")

	var rateLimitErr accrualclient.RateLimitError
	require.True(t, errors.As(err, &rateLimitErr))
	assert.Equal(t, 5, int(rateLimitErr.RetryAfter.Seconds()))
}

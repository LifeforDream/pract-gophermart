package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/LifeforDream/pract-gophermart/internal/model"
	"github.com/LifeforDream/pract-gophermart/internal/repository/test_repository"
	"github.com/LifeforDream/pract-gophermart/internal/service"
)

func TestOrderService_SubmitOrder_New(t *testing.T) {
	svc := service.NewOrderService(test_repository.NewFakeOrderRepo())
	err := svc.SubmitOrder(context.Background(), 1, "12345678903")
	assert.NoError(t, err)
}

func TestOrderService_SubmitOrder_InvalidLuhn(t *testing.T) {
	svc := service.NewOrderService(test_repository.NewFakeOrderRepo())
	err := svc.SubmitOrder(context.Background(), 1, "12345678901")
	assert.True(t, errors.Is(err, model.ErrOrderNumberInvalid))
}

func TestOrderService_SubmitOrder_SameUserResubmits(t *testing.T) {
	repo := test_repository.NewFakeOrderRepo()
	svc := service.NewOrderService(repo)
	ctx := context.Background()

	require.NoError(t, svc.SubmitOrder(ctx, 1, "12345678903"))
	err := svc.SubmitOrder(ctx, 1, "12345678903")
	assert.True(t, errors.Is(err, model.ErrOrderAlreadyUploadedBySelf))
}

func TestOrderService_SubmitOrder_DifferentUserConflict(t *testing.T) {
	repo := test_repository.NewFakeOrderRepo()
	svc := service.NewOrderService(repo)
	ctx := context.Background()

	require.NoError(t, svc.SubmitOrder(ctx, 1, "12345678903"))
	err := svc.SubmitOrder(ctx, 2, "12345678903")
	assert.True(t, errors.Is(err, model.ErrOrderAlreadyUploadedByAnotherUser))
}

func TestOrderService_SubmitOrder_ConflictLookupFails(t *testing.T) {
	repo := test_repository.NewFakeOrderRepo()
	svc := service.NewOrderService(repo)
	ctx := context.Background()

	require.NoError(t, svc.SubmitOrder(ctx, 1, "12345678903"))

	lookupErr := errors.New("boom")
	repo.GetErr = lookupErr
	err := svc.SubmitOrder(ctx, 2, "12345678903")
	assert.ErrorIs(t, err, lookupErr)
}

func TestOrderService_ListOrders(t *testing.T) {
	repo := test_repository.NewFakeOrderRepo()
	svc := service.NewOrderService(repo)
	ctx := context.Background()

	require.NoError(t, svc.SubmitOrder(ctx, 1, "12345678903"))
	orders, err := svc.ListOrders(ctx, 1)
	require.NoError(t, err)
	require.Len(t, orders, 1)
	assert.Equal(t, "12345678903", orders[0].Number)
}

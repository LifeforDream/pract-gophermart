package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/LifeforDream/pract-gophermart/internal/model"
	"github.com/LifeforDream/pract-gophermart/internal/repository"
)

type OrderService struct {
	orders repository.OrderRepository
}

func NewOrderService(orders repository.OrderRepository) *OrderService {
	return &OrderService{orders: orders}
}

func (s *OrderService) SubmitOrder(ctx context.Context, userID int64, number string) error {
	if !ValidateLuhn(number) {
		return model.ErrOrderNumberInvalid
	}
	_, err := s.orders.Create(ctx, userID, number)
	if err != nil {
		if errors.Is(err, repository.ErrOrderNumberTaken) {
			order, err := s.orders.GetByNumber(ctx, number)
			if err != nil {
				return fmt.Errorf("get order by number: %w", err)
			}
			if order.UserID == userID {
				return model.ErrOrderAlreadyUploadedBySelf
			}
			return model.ErrOrderAlreadyUploadedByAnotherUser
		}
	}
	return err
}

func (s *OrderService) ListOrders(ctx context.Context, userID int64) ([]model.Order, error) {
	return s.orders.ListByUser(ctx, userID)
}

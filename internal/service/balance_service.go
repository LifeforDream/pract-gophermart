package service

import (
	"context"
	"errors"

	"github.com/LifeforDream/pract-gophermart/internal/model"
	"github.com/LifeforDream/pract-gophermart/internal/repository"
)

type BalanceService struct {
	balances    repository.BalanceRepository
	withdrawals repository.WithdrawalRepository
}

func NewBalanceService(balances repository.BalanceRepository, withdrawals repository.WithdrawalRepository) *BalanceService {
	return &BalanceService{balances: balances, withdrawals: withdrawals}
}

func (s *BalanceService) GetBalance(ctx context.Context, userID int64) (model.Balance, error) {
	return s.balances.GetBalance(ctx, userID)
}

func (s *BalanceService) Withdraw(ctx context.Context, userID int64, orderNumber string, sum float64) error {
	if sum <= 0 {
		return model.ErrInvalidWithdrawSum
	}
	if !ValidateLuhn(orderNumber) {
		return model.ErrOrderNumberInvalid
	}
	err := s.withdrawals.Withdraw(ctx, userID, orderNumber, sum)
	if err != nil {
		if errors.Is(err, repository.ErrInsufficientFunds) {
			return model.ErrInsufficientFunds
		}
		return err
	}
	return nil
}

func (s *BalanceService) ListWithdrawals(ctx context.Context, userID int64) ([]model.Withdrawal, error) {
	return s.withdrawals.ListByUser(ctx, userID)
}

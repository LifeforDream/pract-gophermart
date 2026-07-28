package router

import (
	"github.com/LifeforDream/pract-gophermart/internal/auth"
	"github.com/LifeforDream/pract-gophermart/internal/handler"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type Handlers struct {
	Auth    *handler.AuthHandler
	Order   *handler.OrderHandler
	Balance *handler.BalanceHandler
}

func NewRouter(h Handlers, tm *auth.TokenManager) chi.Router {
	r := chi.NewRouter()
	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)

	r.Post("/api/user/register", h.Auth.Register)
	r.Post("/api/user/login", h.Auth.Login)

	r.Group(func(protected chi.Router) {
		protected.Use(handler.Auth(tm))

		protected.Post("/api/user/orders", h.Order.Submit)
		protected.Get("/api/user/orders", h.Order.List)

		protected.Get("/api/user/balance", h.Balance.GetBalance)
		protected.Post("/api/user/balance/withdraw", h.Balance.Withdraw)
		protected.Get("/api/user/withdrawals", h.Balance.ListWithdrawals)
	})
	return r
}

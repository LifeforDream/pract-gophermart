package router

import (
	"compress/gzip"
	"net/http"

	"github.com/LifeforDream/pract-gophermart/internal/auth"
	"github.com/LifeforDream/pract-gophermart/internal/handler"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	httpSwagger "github.com/swaggo/http-swagger/v2"
)

type Handlers struct {
	Auth    *handler.AuthHandler
	Order   *handler.OrderHandler
	Balance *handler.BalanceHandler
}

func Decompress(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Content-Encoding") == "gzip" {
			gz, err := gzip.NewReader(r.Body)
			if err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			defer gz.Close()
			r.Body = gz
		}
		next.ServeHTTP(w, r)
	})
}

func NewRouter(h Handlers, tm *auth.TokenManager) chi.Router {
	r := chi.NewRouter()
	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)
	r.Use(middleware.Compress(5, "application/json", "text/plain"))
	r.Use(Decompress)

	r.Post("/api/user/register", h.Auth.Register)
	r.Post("/api/user/login", h.Auth.Login)
	r.Get("/swagger/*", httpSwagger.WrapHandler)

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

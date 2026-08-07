package router

import (
	"compress/gzip"
	"log"
	"net/http"
	"runtime/debug"
	"strings"

	"github.com/LifeforDream/pract-gophermart/internal/auth"
	"github.com/LifeforDream/pract-gophermart/internal/handler"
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

func Recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("panic: %v\n%s", rec, debug.Stack())
				w.WriteHeader(http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

type gzipResponseWriter struct {
	http.ResponseWriter
	gz *gzip.Writer
}

func (w *gzipResponseWriter) Write(b []byte) (int, error) {
	return w.gz.Write(b)
}

func Compress(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			next.ServeHTTP(w, r)
			return
		}
		w.Header().Set("Content-Encoding", "gzip")
		w.Header().Add("Vary", "Accept-Encoding")
		gz := gzip.NewWriter(w)
		defer gz.Close()
		next.ServeHTTP(&gzipResponseWriter{ResponseWriter: w, gz: gz}, r)
	})
}

func chain(h http.Handler, mw ...func(http.Handler) http.Handler) http.Handler {
	for i := len(mw) - 1; i >= 0; i-- {
		h = mw[i](h)
	}
	return h
}

func NewRouter(h Handlers, tm *auth.TokenManager) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/user/register", h.Auth.Register)
	mux.HandleFunc("POST /api/user/login", h.Auth.Login)
	mux.HandleFunc("GET /swagger/", httpSwagger.WrapHandler)

	authMW := handler.Auth(tm)
	protect := func(pattern string, hf http.HandlerFunc) {
		mux.Handle(pattern, authMW(hf))
	}

	protect("POST /api/user/orders", h.Order.Submit)
	protect("GET /api/user/orders", h.Order.List)
	protect("GET /api/user/balance", h.Balance.GetBalance)
	protect("POST /api/user/balance/withdraw", h.Balance.Withdraw)
	protect("GET /api/user/withdrawals", h.Balance.ListWithdrawals)

	return chain(mux, Recoverer, Compress, Decompress)
}

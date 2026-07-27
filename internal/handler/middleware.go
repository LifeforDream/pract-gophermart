package handler

import (
	"net/http"
	"strings"

	"github.com/LifeforDream/pract-gophermart/internal/auth"
)

func Auth(tm *auth.TokenManager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			token := strings.TrimPrefix(header, "Bearer")
			if token == "" || token == header {
				respondStatus(w, http.StatusUnauthorized)
				return
			}
			userID, err := tm.Parse(token)
			if err != nil {
				respondStatus(w, http.StatusUnauthorized)
				return
			}
			next.ServeHTTP(w, r.WithContext(withUserID(r.Context(), userID)))
		})
	}
}

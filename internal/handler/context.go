package handler

import (
	"context"
	"net/http"
)

type contextKey string

const UserIDContextKey contextKey = "userID"

func withUserID(ctx context.Context, userID int64) context.Context {
	return context.WithValue(ctx, UserIDContextKey, userID)
}

func UserIDFromContext(ctx context.Context) (int64, bool) {
	userID, ok := ctx.Value(UserIDContextKey).(int64)
	return userID, ok
}

// requireUserID extracts the authenticated user's ID from the request context,
// writing a 401 and returning ok=false if it's absent. Defense-in-depth: the Auth
// middleware guarantees this for every route that calls it.
func requireUserID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		respondStatus(w, http.StatusUnauthorized)
		return 0, false
	}
	return userID, true
}

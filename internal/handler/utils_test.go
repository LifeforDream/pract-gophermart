package handler_test

import "github.com/LifeforDream/pract-gophermart/internal/handler"

// TestUserIDKey lets handler tests inject a fixed user ID without going through
// the real Auth middleware.
const TestUserIDKey = handler.UserIDContextKey

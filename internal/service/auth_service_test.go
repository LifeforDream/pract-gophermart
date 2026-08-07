package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/LifeforDream/pract-gophermart/internal/auth"
	"github.com/LifeforDream/pract-gophermart/internal/model"
	"github.com/LifeforDream/pract-gophermart/internal/repository/fakerepository"
	"github.com/LifeforDream/pract-gophermart/internal/service"
)

func newTestAuthService() *service.AuthService {
	tm := auth.NewTokenManager("test-secret", time.Hour)
	return service.NewAuthService(fakerepository.NewFakeUserRepo(), tm)
}

func TestAuthService_RegisterAndLogin(t *testing.T) {
	svc := newTestAuthService()
	ctx := context.Background()

	token, err := svc.Register(ctx, "alice", "pw123")
	require.NoError(t, err)
	assert.NotEmpty(t, token)

	loginToken, err := svc.Login(ctx, "alice", "pw123")
	require.NoError(t, err)
	assert.NotEmpty(t, loginToken)
}

func TestAuthService_RegisterDuplicateLogin(t *testing.T) {
	svc := newTestAuthService()
	ctx := context.Background()

	_, err := svc.Register(ctx, "bob", "pw123")
	require.NoError(t, err)

	_, err = svc.Register(ctx, "bob", "different")
	assert.True(t, errors.Is(err, model.ErrLoginTaken))
}

func TestAuthService_LoginWrongPassword(t *testing.T) {
	svc := newTestAuthService()
	ctx := context.Background()

	_, err := svc.Register(ctx, "carol", "pw123")
	require.NoError(t, err)

	_, err = svc.Login(ctx, "carol", "wrong")
	assert.True(t, errors.Is(err, model.ErrInvalidCredentials))
}

func TestAuthService_LoginUnknownUser(t *testing.T) {
	svc := newTestAuthService()

	_, err := svc.Login(context.Background(), "ghost", "pw123")
	assert.True(t, errors.Is(err, model.ErrInvalidCredentials))
}

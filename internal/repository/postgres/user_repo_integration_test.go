//go:build integration

package postgres_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/LifeforDream/pract-gophermart/internal/repository"
	"github.com/LifeforDream/pract-gophermart/internal/repository/postgres"
)

func TestUserRepository_CreateAndGet(t *testing.T) {
	pool := newTestPool(t)
	repo := postgres.NewUserRepository(pool)
	ctx := context.Background()

	user, err := repo.Create(ctx, "alice", "hashed-pw")
	require.NoError(t, err)
	require.NotZero(t, user.ID)
	require.Equal(t, "alice", user.Login)

	fetched, err := repo.GetByLogin(ctx, "alice")
	require.NoError(t, err)
	require.Equal(t, user.ID, fetched.ID)
	require.Equal(t, "hashed-pw", fetched.PasswordHash)
}

func TestUserRepository_CreateDuplicateLogin(t *testing.T) {
	pool := newTestPool(t)
	repo := postgres.NewUserRepository(pool)
	ctx := context.Background()

	_, err := repo.Create(ctx, "bob", "hash1")
	require.NoError(t, err)

	_, err = repo.Create(ctx, "bob", "hash2")
	require.ErrorIs(t, err, repository.ErrLoginTaken)
}

func TestUserRepository_GetByLoginNotFound(t *testing.T) {
	pool := newTestPool(t)
	repo := postgres.NewUserRepository(pool)

	_, err := repo.GetByLogin(context.Background(), "nobody")
	require.ErrorIs(t, err, repository.ErrNotFound)
}

package auth

import (
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
)

func TestHashAndComparePassword(t *testing.T) {
	hash, err := HashPassword("testpassword")
	require.NoError(t, err)
	assert.NotEqual(t, "testpassword", hash)
	assert.NoError(t, ComparePassword(hash, "testpassword"))
	assert.Error(t, ComparePassword(hash, "wrongpassword"))
}

func TestHashPassword_RejectsPasswordOver72Bytes(t *testing.T) {
	longPassword := strings.Repeat("a", 73)

	_, err := HashPassword(longPassword)

	require.Error(t, err)
	assert.True(t, errors.Is(err, bcrypt.ErrPasswordTooLong))
}

func TestHashPassword_AcceptsPasswordAt72Bytes(t *testing.T) {
	maxPassword := strings.Repeat("a", 72)

	hash, err := HashPassword(maxPassword)

	require.NoError(t, err)
	assert.NoError(t, ComparePassword(hash, maxPassword))
}

func TestHashAndComparePassword_EmptyPassword(t *testing.T) {
	hash, err := HashPassword("")
	require.NoError(t, err)
	assert.NoError(t, ComparePassword(hash, ""))
	assert.Error(t, ComparePassword(hash, "notempty"))
}

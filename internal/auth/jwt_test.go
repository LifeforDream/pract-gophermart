package auth

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerateAndParse(t *testing.T) {
	tm := NewTokenManager("testsecret", time.Hour)
	token, err := tm.Generate(42)
	require.NoError(t, err)
	require.NotEmpty(t, token)

	userID, err := tm.Parse(token)
	require.NoError(t, err)
	assert.Equal(t, int64(42), userID)
}

func TestParseExpiredToken(t *testing.T) {
	tm := NewTokenManager("testsecret", -time.Hour)
	token, err := tm.Generate(42)
	require.NoError(t, err)
	require.NotEmpty(t, token)

	_, err = tm.Parse(token)
	assert.ErrorIs(t, err, ErrInvalidToken)
}

func TestParseInvalid(t *testing.T) {
	tm := NewTokenManager("testsecret", time.Hour)
	_, err := tm.Parse("invalidtoken")
	assert.ErrorIs(t, err, ErrInvalidToken)
}

package auth

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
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

func TestParseTokenSignedWithWrongSecret(t *testing.T) {
	issuer := NewTokenManager("issuer-secret", time.Hour)
	token, err := issuer.Generate(42)
	require.NoError(t, err)

	verifier := NewTokenManager("different-secret", time.Hour)
	_, err = verifier.Parse(token)
	assert.ErrorIs(t, err, ErrInvalidToken)
}

func TestParseRejectsNonHMACAlgorithm(t *testing.T) {
	tm := NewTokenManager("testsecret", time.Hour)

	c := claims{
		UserID: 42,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}
	noneToken := jwt.NewWithClaims(jwt.SigningMethodNone, c)
	tokenStr, err := noneToken.SignedString(jwt.UnsafeAllowNoneSignatureType)
	require.NoError(t, err)

	_, err = tm.Parse(tokenStr)
	assert.ErrorIs(t, err, ErrInvalidToken)
}

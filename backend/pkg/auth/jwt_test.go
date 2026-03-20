package auth

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestJWTManager_GenerateAndValidate(t *testing.T) {
	mgr := NewJWTManager("test-secret-key-1234", 1*time.Hour)

	token, err := mgr.Generate("user-123", "test@example.com")
	require.NoError(t, err)
	assert.NotEmpty(t, token)

	claims, err := mgr.Validate(token)
	require.NoError(t, err)
	assert.Equal(t, "user-123", claims.UserID)
	assert.Equal(t, "test@example.com", claims.Email)
	assert.Equal(t, "gocommerce", claims.Issuer)
}

func TestJWTManager_ExpiredToken(t *testing.T) {
	mgr := NewJWTManager("test-secret-key-1234", -1*time.Hour)

	token, err := mgr.Generate("user-123", "test@example.com")
	require.NoError(t, err)

	_, err = mgr.Validate(token)
	assert.ErrorIs(t, err, ErrExpiredToken)
}

func TestJWTManager_InvalidToken(t *testing.T) {
	mgr := NewJWTManager("test-secret-key-1234", 1*time.Hour)

	_, err := mgr.Validate("invalid.token.string")
	assert.ErrorIs(t, err, ErrInvalidToken)
}

func TestJWTManager_WrongSecret(t *testing.T) {
	mgr1 := NewJWTManager("secret-one", 1*time.Hour)
	mgr2 := NewJWTManager("secret-two", 1*time.Hour)

	token, err := mgr1.Generate("user-123", "test@example.com")
	require.NoError(t, err)

	_, err = mgr2.Validate(token)
	assert.ErrorIs(t, err, ErrInvalidToken)
}

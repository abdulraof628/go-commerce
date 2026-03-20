package auth

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHashAndVerifyPassword(t *testing.T) {
	hash, salt, err := HashPassword("mypassword123")
	require.NoError(t, err)
	assert.NotEmpty(t, hash)
	assert.NotEmpty(t, salt)

	assert.True(t, VerifyPassword("mypassword123", hash, salt))
	assert.False(t, VerifyPassword("wrongpassword", hash, salt))
}

func TestHashPassword_UniqueSalts(t *testing.T) {
	hash1, salt1, _ := HashPassword("same-password")
	hash2, salt2, _ := HashPassword("same-password")

	assert.NotEqual(t, salt1, salt2)
	assert.NotEqual(t, hash1, hash2)
}

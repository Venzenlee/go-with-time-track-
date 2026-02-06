package middleware_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"todoapp/middleware"
)

func TestGenerateJWT(t *testing.T) {
	userID := uint(1)
	role := "user"

	token, err := middleware.GenerateJWT(userID, role)

	assert.NoError(t, err)
	assert.NotEmpty(t, token)
}

package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"todoapp/middleware"
)

// Test for valid JWT token
func TestAuthMiddleware_ValidToken(t *testing.T) {
	// Set Gin to test mode (prevents logs)
	gin.SetMode(gin.TestMode)

	// Create a new Gin router instance
	r := gin.New()
	r.Use(middleware.AuthMiddleware()) // Use the AuthMiddleware for this router

	// Protected route that checks if the userID and role are set by the middleware
	r.GET("/protected", func(c *gin.Context) {
		userID, _ := c.Get("userID")
		role, _ := c.Get("role")

		// Respond with the user data
		c.JSON(http.StatusOK, gin.H{
			"userID": userID,
			"role":   role,
		})
	})

	// Generate a fake JWT token
	token, err := middleware.GenerateJWT(1, "user")
	assert.NoError(t, err)

	// Create a new GET request with the Authorization header set to the Bearer token
	req, _ := http.NewRequest("GET", "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	// Create a response recorder to capture the response
	w := httptest.NewRecorder()

	// Serve the HTTP request using the Gin router
	r.ServeHTTP(w, req)

	// Assert that the response status is OK (200)
	assert.Equal(t, http.StatusOK, w.Code)
}

// Test for missing token in request header
func TestAuthMiddleware_MissingToken(t *testing.T) {
	// Set Gin to test mode
	gin.SetMode(gin.TestMode)

	// Create a new Gin router instance
	r := gin.New()
	r.Use(middleware.AuthMiddleware())

	// Protected route that simply returns "ok"
	r.GET("/protected", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "ok"})
	})

	// Create a new GET request without the Authorization header
	req, _ := http.NewRequest("GET", "/protected", nil)

	// Create a response recorder to capture the response
	w := httptest.NewRecorder()

	// Serve the HTTP request using the Gin router
	r.ServeHTTP(w, req)

	// Assert that the response status is Unauthorized (401)
	assert.Equal(t, http.StatusUnauthorized, w.Code) // Corrected: w.Code instead of w.code
}

// Test for invalid JWT token
func TestAuthMiddleware_InvalidToken(t *testing.T) {
	// Set Gin to test mode
	gin.SetMode(gin.TestMode)

	// Create a new Gin router instance
	r := gin.New()
	r.Use(middleware.AuthMiddleware())

	// Protected route that simply returns "ok"
	r.GET("/protected", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "ok"})
	})

	// Create a new GET request with an invalid JWT token
	req, _ := http.NewRequest("GET", "/protected", nil)
	req.Header.Set("Authorization", "Bearer invalid.token.value")

	// Create a response recorder to capture the response
	w := httptest.NewRecorder()

	// Serve the HTTP request using the Gin router
	r.ServeHTTP(w, req)

	// Assert that the response status is Unauthorized (401)
	assert.Equal(t, http.StatusUnauthorized, w.Code) // Corrected: w.Code instead of w.code
}

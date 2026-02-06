package handlers

import (
	//"fmt"
	"net/http"
	"strings"
	"todoapp/config"
	"todoapp/middleware"
	"todoapp/models"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type LoginInput struct {
	UserID   int    `json:"user_id"`
	Email    string `json:"email"`
	Password string `json:"password"`

}
// @Summary Login user
// @Description Authenticate user and return JWT token
// @Tags auth
// @Accept json
// @Produce json
// @Param credentials body LoginInput true "Login credentials"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Router /login [post]
func Login(c *gin.Context) {
	var input LoginInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var user models.User
	config.DB.Preload("Role").Where("email = ?", strings.ToLower(input.Email)).First(&user)
	if user.UserID == 0 {
		//fmt.Printf("User fetched: %+v\n", user)

		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credential"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		return
	}

	token, _ := middleware.GenerateJWT(user.UserID, user.Role.Role)
	c.JSON(http.StatusOK, gin.H{"token": token})
}

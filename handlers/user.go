package handlers

import (
	"net/http"
	"strconv"
	"time"
	"todoapp/config"
	"todoapp/models"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"

)

// Signup godoc
// @Summary Create a new user
// @Description Register a new user in the system
// @Tags users
// @Accept json
// @Produce json
// @Param user body map[string]string true "User info"
// @Success 201 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Router /signup [post]

func Signup(c *gin.Context) {
	var input models.User
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	hash, _ := bcrypt.GenerateFromPassword([]byte(input.Password), 10)
	input.Password = string(hash)
	input.CreatedAt = time.Now()
	config.DB.Create(&input)
	c.JSON(http.StatusOK, input)
}
// GetUsers godoc
// @Summary Get all users
// @Description Retrieve a list of users. Employers only see their own users
// @Tags users
// @Produce json
// @Success 200 {array} models.User
// @Failure 401 {object} map[string]string
// @Router /users [get]
func GetUsers(c *gin.Context) {
	role := c.GetString("role")
	userID := c.GetUint("userID")
	var users []models.User
	if role == "employer" {
		config.DB.Preload("Tasks").Preload("Role").Where("user_id = ?", userID).Find(&users)
	} else {
		config.DB.Preload("Tasks").Preload("Role").Find(&users)
	}
	c.JSON(http.StatusOK, users)
}

// @Summary Update a user
// @Description Update username and email of a user by ID
// @Tags users
// @Accept json
// @Produce json
// @Param id path int true "User ID"
// @Param user body models.User true "Updated user info"
// @Success 200 {object} models.User
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /users/{id} [put]
func UpdateUser(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var user models.User
	if err := config.DB.First(&user, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}
	var input models.User
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	user.Username = input.Username
	user.Email = input.Email
	config.DB.Save(&user)
	c.JSON(http.StatusOK, user)
}
// DeleteUser godoc
// @Summary Delete a user
// @Description Delete a user by ID
// @Tags users
// @Produce json
// @Param id path int true "User ID"
// @Success 200 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /users/{id} [delete]

func DeleteUser(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	config.DB.Delete(&models.User{}, id)
	c.JSON(http.StatusOK, gin.H{"message": "Deleted"})
}

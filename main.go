package main

import (
	"fmt"
	_ "net/http/pprof"
	"todoapp/config"
	"todoapp/models"
	"todoapp/routes"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	// temporary password
	tempPassword := "TempPass123!" // temporary password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(tempPassword), bcrypt.DefaultCost)
	if err != nil {
		panic(err)
	}
	fmt.Println(string(hashedPassword))

	r := gin.Default()
	config.ConnectDB()

	// AutoMigrate (safe with existing tables)
	config.DB.AutoMigrate(&models.User{}, &models.Task{}, &models.Role{})

	fmt.Println("Server running on :8080")
	routes.SetupRoutes(r)
	r.Run(":8080")
}

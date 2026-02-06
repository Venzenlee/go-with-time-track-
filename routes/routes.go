package routes

import (
	"todoapp/handlers"
	"todoapp/middleware"
	"github.com/gin-gonic/gin"
	"github.com/swaggo/gin-swagger"
	"github.com/swaggo/files"
	_"todoapp/docs"
)

func SetupRoutes(r *gin.Engine) {
	// Swagger endpoint
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Auth endpoints
	r.POST("/signup", handlers.Signup)
	r.POST("/login", handlers.Login)

	auth := r.Group("/")
	auth.Use(middleware.AuthMiddleware())

	// Users CRUD
	auth.GET("/users", handlers.GetUsers)
	auth.PUT("/users/:id", middleware.RoleMiddleware("superadmin", "manager"), handlers.UpdateUser)
	auth.DELETE("/users/:id", middleware.RoleMiddleware("superadmin", "manager"), handlers.DeleteUser)

	// Tasks CRUD
	auth.POST("/tasks", middleware.RoleMiddleware("superadmin", "manager"), handlers.CreateTask)
	auth.GET("/tasks", handlers.GetTasks)
	auth.PUT("/tasks/:id", handlers.UpdateTaskStatus)
	auth.DELETE("/tasks/:id", handlers.DeleteTask)
}

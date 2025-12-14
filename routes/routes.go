package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/mxnuchim/go-crud/controllers"
	"github.com/mxnuchim/go-crud/repositories"
	"github.com/mxnuchim/go-crud/services"
)

func SetupRoutes(r *gin.Engine) {
	// 1️⃣ Initialize repository
	userRepo := &repositories.UserRepository{}

	// 2️⃣ Initialize service
	userService := services.NewUserService(userRepo)

	// 3️⃣ Initialize controller
	userController := controllers.NewUserController(userService)

	// 4️⃣ Define routes with controller methods
	r.GET("/users", userController.GetUsers)
	r.GET("/users/:id", userController.GetUser)
	r.POST("/users", userController.CreateUser)
	r.PATCH("/users/:id", userController.UpdateUser)
	r.DELETE("/users/:id", userController.DeleteUser)
}

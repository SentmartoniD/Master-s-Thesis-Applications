package handlers

import (
	"go-food-delivery-app/user-service/internal/services"

	"github.com/gin-gonic/gin"
)

func SetupRouter(router *gin.Engine) {
	router.Static("/front", "./front")

	// Initalize all services
	userService := services.NewUserService()

	// Initalize all handlers
	userHandler := NewUserHandler(userService)

	routerV1 := router.Group("api/v1")

	userRouter := routerV1.Group("users")
	userRouter.POST("", userHandler.CreateUserHandler)
}

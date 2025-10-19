package handlers

import (
	"go-food-delivery-app/user-service/internal/models"
	"go-food-delivery-app/user-service/internal/services"
	"go-food-delivery-app/user-service/pkg/logger"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"
)

type UserService interface {
	CreateUser(newUserData services.CreateUserData) (string, error)
}

type UserHandler struct {
	userService UserService
}

func NewUserHandler(userService UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

type CreateUserRequest struct {
	Email     string          `json:"email" validate:"required"`
	Password  string          `json:"password" validate:"required"`
	UserRole  models.UserRole `json:"user_role" validate:"required"`
	FirstName string          `json:"first_name" validate:"required"`
	LastName  string          `json:"last_name" validate:"required"`
}

func (handler *UserHandler) CreateUserHandler(context *gin.Context) {
	log := logger.Log.Named("CreateUserHandler")

	log.Info("started")

	var request CreateUserRequest

	err := context.ShouldBind(&request)
	if err != nil {
		log.Warn("error with binding request",
			zap.Error(err),
		)

		context.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	validate := validator.New()
	err = validate.Struct(&request)
	if err != nil {
		log.Warn("request is not valid",
			zap.Error(err),
		)

		context.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	newUserData := services.CreateUserData{
		Email:     request.Email,
		Password:  request.Password,
		UserRole:  request.UserRole,
		FirstName: request.FirstName,
		LastName:  request.LastName,
	}

	userID, err := handler.userService.CreateUser(newUserData)
	if err != nil {
		log.Error("error with creating user",
			zap.Error(err),
		)

		context.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	log.Info("finished")

	context.JSON(http.StatusOK, userID)
}

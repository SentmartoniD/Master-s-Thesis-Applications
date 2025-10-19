package services

import (
	"fmt"
	"go-food-delivery-app/user-service/internal/models"
	"go-food-delivery-app/user-service/internal/platform/database"
	"go-food-delivery-app/user-service/pkg/crypto"
)

type UserService struct {
}

func NewUserService() *UserService {
	return &UserService{}
}

type CreateUserData struct {
	Email     string
	Password  string
	UserRole  models.UserRole
	FirstName string
	LastName  string
}

func (service *UserService) CreateUser(newUserData CreateUserData) (string, error) {
	tx := database.DB.Begin()
	defer func() {
		if tx.Error != nil {
			tx.Rollback()
		}
	}()

	hashedPassword := crypto.HashPassword(newUserData.Password)

	user := models.User{
		UserRole:  newUserData.UserRole,
		Email:     newUserData.Email,
		Password:  hashedPassword,
		FirstName: newUserData.FirstName,
		LastName:  newUserData.LastName,
	}

	err := tx.Create(&user).Error
	if err != nil {
		return "", fmt.Errorf("failed to create user: %w", err)
	}

	err = tx.Commit().Error
	if err != nil {
		return "", fmt.Errorf("failed to commit transaction: %w", err)
	}

	return user.ID, nil
}

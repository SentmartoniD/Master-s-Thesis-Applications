package services

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"go-food-delivery-app/auth-service/internal/models"
	"go-food-delivery-app/auth-service/pkg/crypto"
	"go-food-delivery-app/auth-service/pkg/jwt"
	"go-food-delivery-app/auth-service/platform/database"
	"io"
	"net/http"
	"os"
	"time"

	"gorm.io/gorm"
)

type AuthService struct {
	httpClient *http.Client
}

func NewAuthService() *AuthService {
	return &AuthService{
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

type CreateUserData struct {
	Email     string          `json:"email" validate:"required"`
	Password  string          `json:"password" validate:"required"`
	UserRole  models.UserRole `json:"user_role" validate:"required"`
	FirstName string          `json:"first_name" validate:"required"`
	LastName  string          `json:"last_name" validate:"required"`
}

func (service *AuthService) SignUp(newUserData CreateUserData) (string, error) {

	var count int64
	database.DB.Model(&models.UserCredentials{}).Where("email = ?", newUserData.Email).Count(&count)

	if count > 0 {
		return "", fmt.Errorf("email already registered")
	}

	userServiceUrl := os.Getenv("USER_SERVICE")
	if userServiceUrl == "" {
		return "", fmt.Errorf("USER_SERVICE environment variable not set")
	}

	userJsonData, err := json.Marshal(newUserData)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request body: %w", err)
	}

	resp, err := service.httpClient.Post(
		userServiceUrl,
		"application/json",
		bytes.NewBuffer(userJsonData),
	)
	if err != nil {
		return "", fmt.Errorf("failed to call user service: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("user service returned status %d: %s", resp.StatusCode, string(body))
	}

	//TODO:
	//maybe retrieve the whole user
	var userID string
	err = json.NewDecoder(resp.Body).Decode(&userID)
	if err != nil {
		return "", fmt.Errorf("failed to decode user service response: %w", err)
	}

	tx := database.DB.Begin()
	defer func() {
		if tx.Error != nil {
			tx.Rollback()
		}
	}()

	hashedPassword := crypto.HashPassword(newUserData.Password)

	userCredentials := models.UserCredentials{
		ID:       userID,
		UserRole: newUserData.UserRole,
		Email:    newUserData.Email,
		Password: hashedPassword,
	}

	err = tx.Create(&userCredentials).Error
	if err != nil {
		return "", fmt.Errorf("failed to create user credentials: %w", err)
	}

	err = tx.Commit().Error
	if err != nil {
		return "", fmt.Errorf("failed to commit transaction: %w", err)
	}

	token, err := jwt.GenerateSessionToken(userCredentials.ID, userCredentials.Email, string(userCredentials.UserRole))
	if err != nil {
		return "", fmt.Errorf("failed to generate JWT token: %w", err)
	}

	return token, nil
}

func (service *AuthService) SignIn(email string, password string) (string, error) {
	var userCredentials *models.UserCredentials
	result := database.DB.First(&userCredentials, "email = ?", email)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return "", fmt.Errorf("invalid email")
		}
		return "", result.Error
	}

	valid := crypto.IsPasswordValid(userCredentials.Password, password)
	if !valid {
		return "", fmt.Errorf("invalid password")
	}

	token, err := jwt.GenerateSessionToken(userCredentials.ID, userCredentials.Email, string(models.Admin))
	if err != nil {
		return "", fmt.Errorf("failed to generate JWT token: %w", err)
	}

	return token, nil
}

func (service *AuthService) VerifySessionToken(token string) (*jwt.CustomClaims, error) {

	claims, err := jwt.ValidateSessionToken(token)
	if err != nil {
		return nil, fmt.Errorf("failed to validate JWT token: %w", err)
	}

	return claims, nil
}

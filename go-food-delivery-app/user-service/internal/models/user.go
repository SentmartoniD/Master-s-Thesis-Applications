package models

import (
	"go-food-delivery-app/user-service/pkg/crypto"
	"time"

	"gorm.io/gorm"
)

type UserRole string

const (
	Admin    UserRole = "ADMIN"
	Customer UserRole = "CUSTOMER"
)

type User struct {
	ID        string    `gorm:"type:varchar(36);primaryKey"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
	UpdatedAt time.Time `gorm:"autoUpdateTime"`

	UserRole  UserRole
	Email     string `gorm:"unique"`
	Password  string
	FirstName string
	LastName  string
}

func (c *User) BeforeCreate(tx *gorm.DB) error {
	if c.ID == "" {
		id, _ := crypto.UUID()
		c.ID = id
	}
	return nil
}

func (User) TableName() string {
	return "users"
}

package models

import (
	"time"
)

type UserRole string

const (
	Admin    UserRole = "ADMIN"
	Customer UserRole = "CUSTOMER"
)

type UserCredentials struct {
	ID        string    `gorm:"type:varchar(36);primaryKey"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
	UpdatedAt time.Time `gorm:"autoUpdateTime"`

	UserRole UserRole
	Email    string `gorm:"unique"`
	Password string
}

// func (c *UserCredentials) BeforeCreate(tx *gorm.DB) error {
// 	if c.ID == "" {
// 		id, _ := crypto.UUID()
// 		c.ID = id
// 	}
// 	return nil
// }

func (UserCredentials) TableName() string {
	return "user_credentials"
}

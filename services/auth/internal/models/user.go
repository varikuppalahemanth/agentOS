package models

import (
	"time"

	"gorm.io/gorm"
)

// User represents the user model in the database.
type User struct {
	gorm.Model
	ID             string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Email          string `gorm:"uniqueIndex;not null"`
	Username       string `gorm:"uniqueIndex;not null"`
	PasswordHash   string `gorm:"not null"`
	OrganizationID string `gorm:"type:uuid;index"`
	Role           string `gorm:"default:'user'"`
	CreatedAt      time.Time
}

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
	OrganizationID string `gorm:"type:uuid;index"`
	Role           string `gorm:"default:'user'"`
	CreatedAt      time.Time
}

// Organization represents the organization model in the database.
type Organization struct {
	gorm.Model
	ID        string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Name      string `gorm:"uniqueIndex;not null"`
	OwnerID   string `gorm:"type:uuid;not null"`
	CreatedAt time.Time
}

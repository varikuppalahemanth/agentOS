package models

import (
	"time"

	"gorm.io/gorm"
)

// Agent represents a published agent in the marketplace.
type Agent struct {
	gorm.Model
	ID            string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Name          string `gorm:"not null"`
	Description   string
	PublisherID   string `gorm:"type:uuid;not null"` // User or Organization ID
	Version       string `gorm:"not null"`
	PriceCents    int64  `gorm:"not null"`
	LicenseModel  string `gorm:"not null"` // e.g., "per-use", "subscription", "free"
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

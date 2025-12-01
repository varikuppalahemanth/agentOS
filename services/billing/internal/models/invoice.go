package models

import (
	"time"

	"gorm.io/gorm"
)

// Invoice represents a billing invoice.
type Invoice struct {
	gorm.Model
	ID             string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	OrganizationID string `gorm:"type:uuid;not null"`
	AmountCents    int64  `gorm:"not null"`
	Status         string `gorm:"default:'pending'"` // e.g., "paid", "pending", "failed"
	Description    string
	CreatedAt      time.Time
}

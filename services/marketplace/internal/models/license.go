package models

import (
	"time"

	"gorm.io/gorm"
)

// License represents a purchased license for an agent.
type License struct {
	gorm.Model
	ID             string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	AgentID        string `gorm:"type:uuid;not null"`
	OrganizationID string `gorm:"type:uuid;not null"`
	UserID         string `gorm:"type:uuid;not null"`
	TransactionID  string `gorm:"type:uuid;not null"`
	Status         string `gorm:"default:'active'"` // e.g., "active", "expired", "revoked"
	ValidUntil     time.Time
	CreatedAt      time.Time
}

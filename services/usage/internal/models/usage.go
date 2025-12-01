package models

import (
	"time"

	"gorm.io/gorm"
)

// UsageRecord represents a single record of agent usage.
type UsageRecord struct {
	gorm.Model
	ID             string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	OrganizationID string `gorm:"type:uuid;not null"`
	AgentID        string `gorm:"type:uuid;not null"`
	UnitsUsed      int32  `gorm:"not null"`
	Timestamp      time.Time
}

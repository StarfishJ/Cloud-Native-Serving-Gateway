package models

import (
	"time"

	"gorm.io/gorm"
)

// EventLog event deduplication table for idempotency
type EventLog struct {
	ID         uint           `gorm:"primaryKey" json:"id"`
	EventID    string         `gorm:"uniqueIndex;not null" json:"event_id"`
	DocumentID uint           `gorm:"not null" json:"document_id"`
	Status     string         `gorm:"not null" json:"status"` // PROCESSED, FAILED, DLQ
	ProcessedAt *time.Time    `json:"processed_at"`
	RetryCount int            `gorm:"default:0" json:"retry_count"`
	ErrorMsg   string         `gorm:"type:text" json:"error_msg"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`
}


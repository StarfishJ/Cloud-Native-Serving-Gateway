package models

import (
	"time"

	"gorm.io/gorm"
)

// DocumentStatus
type DocumentStatus string

const (
	StatusQueued    DocumentStatus = "QUEUED"    // queued
	StatusProcessing DocumentStatus = "PROCESSING" // processing
	StatusReady     DocumentStatus = "READY"     // ready
	StatusFailed    DocumentStatus = "FAILED"    // failed
)

// Document document model
type Document struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	Status      DocumentStatus `gorm:"type:varchar(20);not null;default:'QUEUED'" json:"status"`
	Content     string         `gorm:"type:text;not null" json:"content"`
	ErrorMessage *string       `gorm:"type:text" json:"error_message,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
	
	// foreign key relationship
	Chunks      []Chunk        `gorm:"foreignKey:DocumentID" json:"chunks,omitempty"`
}

// TableName specify table name
func (Document) TableName() string {
	return "documents"
}


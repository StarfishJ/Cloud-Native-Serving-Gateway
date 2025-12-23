package models

import (
	"time"

	"gorm.io/gorm"
)

// Chunk chunk model
type Chunk struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	DocumentID  uint           `gorm:"not null;index" json:"document_id"`
	Content     string         `gorm:"type:text;not null" json:"content"`
	ChunkIndex  int            `gorm:"not null;default:0" json:"chunk_index"`
	Embedding   string         `gorm:"type:jsonb" json:"embedding,omitempty"` // 存储为 JSON 数组
	CreatedAt   time.Time      `json:"created_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
	
	// foreign key relationship
	Document    Document       `gorm:"foreignKey:DocumentID" json:"document,omitempty"`
}

// TableName specify table name
func (Chunk) TableName() string {
	return "chunks"
}


package models

import (
	"time"
)

// Request request record model
type Request struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	APIKey     string    `gorm:"type:varchar(255);index" json:"api_key"`
	Endpoint   string    `gorm:"type:varchar(255);not null" json:"endpoint"`
	Method     string    `gorm:"type:varchar(10);not null" json:"method"`
	StatusCode int       `gorm:"not null" json:"status_code"`
	LatencyMs  int       `gorm:"not null" json:"latency_ms"`
	CreatedAt  time.Time `gorm:"index" json:"created_at"`
}

// TableName specify table name
func (Request) TableName() string {
	return "requests"
}


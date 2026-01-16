package models

import (
	"time"

	"gorm.io/gorm"
)

// UsageRecord tracks the consumption of resources and serves as the Order record
type UsageRecord struct {
	gorm.Model
	ChannelID       uint      `gorm:"not null;index" json:"channel_id"`
	Channel         Channel   `gorm:"foreignKey:ChannelID"`
	UserID          string    `gorm:"size:100;index" json:"user_id"`
	MetricType      string    `gorm:"not null;size:50;index" json:"metric_type"`
	Region          string    `gorm:"size:50" json:"region"`     // Runtime dimension
	UserLevel       int       `json:"user_level"`                // Runtime dimension
	BaseAmount      float64   `gorm:"not null;type:decimal(15,4);column:amount" json:"base_amount"`
	FeeAmount       float64   `gorm:"type:decimal(15,4)" json:"fee_amount"`
	DiscountAmount  float64   `gorm:"type:decimal(15,4)" json:"discount_amount"`
	FinalAmount     float64   `gorm:"type:decimal(15,4)" json:"final_amount"`
	RecordTime      time.Time `gorm:"not null;index" json:"record_time"`
	ProcessedStatus string    `gorm:"default:'pending';size:20;index" json:"processed_status"` // pending, processed, failed
}

package models

import (
	"gorm.io/gorm"
)

// BillingRule defines the pricing strategy for metrics
type BillingRule struct {
	gorm.Model
	ChannelID  *uint   `gorm:"index" json:"channel_id"` // Nullable for global rules
	Channel    Channel `gorm:"foreignKey:ChannelID"`
	MetricType string  `gorm:"not null;size:50" json:"metric_type"` // e.g., 'api_call', 'storage_gb'
	UnitPrice  float64 `gorm:"not null;type:decimal(10,4)" json:"unit_price"`
	Currency   string  `gorm:"default:'USD';size:10" json:"currency"`
}

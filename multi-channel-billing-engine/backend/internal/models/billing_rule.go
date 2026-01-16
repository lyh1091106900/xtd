package models

import (
	"gorm.io/gorm"
)

// BillingRule defines the pricing strategy or discount configuration
type BillingRule struct {
	gorm.Model
	ChannelID    *uint   `gorm:"index" json:"channel_id"` // Nullable for global rules
	Channel      Channel `gorm:"foreignKey:ChannelID"`
	MetricType   string  `gorm:"not null;size:50" json:"metric_type"`
	Region       *string `gorm:"size:50" json:"region"`     // Nullable: applied to all regions if null
	UserLevel    *int    `gorm:"not null;type:decimal(10,4);default:0" json:"user_level"`          // Nullable: match <= user_level
	FeeRate      float64 `gorm:"not null;type:decimal(10,4);default:0" json:"fee_rate"`
	DiscountRate float64 `gorm:"not null;type:decimal(10,4);default:0" json:"discount_rate"`
}
package models

import (
	"gorm.io/gorm"
)

// Channel represents a business channel source
type Channel struct {
	gorm.Model
	Code   string `gorm:"uniqueIndex;not null;size:50" json:"code"`
	Name   string `gorm:"not null;size:100" json:"name"`
	Status string `gorm:"default:'active';size:20" json:"status"` // active, inactive
}

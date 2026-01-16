package repositories

import (
	"multi-channel-billing-engine/internal/models"

	"gorm.io/gorm"
)

type GenericRepository interface {
	Create(value interface{}) error
}

type UsageRecordRepository interface {
	Create(record *models.UsageRecord) error
}

// UsageRecordRepositoryImpl implements UsageRecordRepository with GORM
type UsageRecordRepositoryImpl struct {
	db *gorm.DB
}

// NewUsageRecordRepository creates a new UsageRecordRepository
func NewUsageRecordRepository(db *gorm.DB) *UsageRecordRepositoryImpl {
	return &UsageRecordRepositoryImpl{db: db}
}

// Create persists a UsageRecord to the database
func (r *UsageRecordRepositoryImpl) Create(record *models.UsageRecord) error {
	return r.db.Create(record).Error
}

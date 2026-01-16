package services

import (
	"multi-channel-billing-engine/internal/services/strategies"
)

// PricingService defines the interface for calculating order price
type PricingService interface {
	CalculatePrice(ctx strategies.PricingContext) strategies.PricingResult
}

// PricingServiceImpl implements PricingService using a Strategy
type PricingServiceImpl struct {
	Strategy *strategies.StandardStrategy
}

// NewPricingService creates a new PricingService
func NewPricingService(strategy *strategies.StandardStrategy) *PricingServiceImpl {
	return &PricingServiceImpl{
		Strategy: strategy,
	}
}

// CalculatePrice delegates to the strategy
func (s *PricingServiceImpl) CalculatePrice(ctx strategies.PricingContext) strategies.PricingResult {
	return s.Strategy.Calculate(ctx)
}

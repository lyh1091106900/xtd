package unit_test

import (
	"multi-channel-billing-engine/internal/services/strategies"
	"testing"

	"github.com/stretchr/testify/assert"
)

// MockDiscountService simulates database lookup
type MockDiscountService struct{}

func (s *MockDiscountService) GetPricingRule(channelID uint, metricType, region string, userLevel int) (float64, float64) {
	// Simulated DB Table: billing_rules
	type billingRule struct {
		MetricType   string
		Region       string
		MaxUserLevel int // The rule applies if input_level <= MaxUserLevel
		FeeRate      float64
		DiscountRate float64
	}

	// Mock Data Store (Ordered by UserLevel ASC)
	rules := []billingRule{
		// WeChat Rules
		{MetricType: "payment_wechat", Region: "CN-HZ", MaxUserLevel: 100, FeeRate: 0.006, DiscountRate: 0.0},
		
		// Alipay Rules - tiered
		{MetricType: "payment_alipay", Region: "CN-HZ", MaxUserLevel: 100, FeeRate: 0.0055, DiscountRate: 0.0},   // Normal
		{MetricType: "payment_alipay", Region: "CN-HZ", MaxUserLevel: 200, FeeRate: 0.0055, DiscountRate: 0.10},  // VIP (Level > 100 and <= 200)
		{MetricType: "payment_alipay", Region: "CN-HZ", MaxUserLevel: 999, FeeRate: 0.0055, DiscountRate: 0.20},  // SVIP (Level > 200)

		// Credit Card Rules
		{MetricType: "payment_credit", Region: "CN-HZ", MaxUserLevel: 100, FeeRate: 0.029, DiscountRate: 0.0},
		{MetricType: "payment_credit", Region: "CN-HZ", MaxUserLevel: 999, FeeRate: 0.029, DiscountRate: 0.20}, // VIP > 100
	}

	// Logic: "Match from low to high, greater than this number enters the next record"
	// So we find the FIRST rule where input.UserLevel <= rule.MaxUserLevel
	
	for _, rule := range rules {
		if rule.MetricType == metricType && (rule.Region == "" || rule.Region == region) {
			if userLevel <= rule.MaxUserLevel {
				return rule.FeeRate, rule.DiscountRate
			}
		}
	}
	
	// Default Fallback if no rule matches
	return 0.0, 0.0
}

func TestStandardStrategy(t *testing.T) {
	// Setup
	mockService := &MockDiscountService{}
	strategy := &strategies.StandardStrategy{DiscountService: mockService}

	tests := []struct {
		name     string
		ctx      strategies.PricingContext
		expected strategies.PricingResult
	}{
		// 1. WeChat: 0.6% fee (found by rule <= 100), No Discount
		{
			name: "WeChat Normal - 100",
			ctx: strategies.PricingContext{
				ChannelID:  1,
				MetricType: "payment_wechat",
				BaseAmount: 100,
				Region:     "CN-HZ", // Using HZ to match the mock rule region
				UserLevel:  50,      // Matches rule <= 100
			},
			expected: strategies.PricingResult{
				FeeAmount:      0.60,
				DiscountAmount: 0.0,
				FinalAmount:    100.60,
			},
		},
		// 2. Alipay: 0.55% fee. Hangzhou Region gets 10% discount if Level between 101-200 (VIP)
		{
			name: "Alipay HZ VIP (Level 150) - 100",
			ctx: strategies.PricingContext{
				ChannelID:  2,
				MetricType: "payment_alipay",
				BaseAmount: 100,
				Region:     "CN-HZ",
				UserLevel:  150, // > 100 (Normal) and <= 200 (VIP)
			},
			// Fee: 0.55
			// Discount: 10% of 0.55 = 0.055
			// Final Fee: 0.495
			expected: strategies.PricingResult{
				FeeAmount:      0.55,
				DiscountAmount: 0.055,
				FinalAmount:    100.495,
			},
		},
		// 3. Alipay: Normal (Level 50) - Should get 0% discount
		{
			name: "Alipay HZ Normal (Level 50) - 100",
			ctx: strategies.PricingContext{
				ChannelID:  2,
				MetricType: "payment_alipay",
				BaseAmount: 100,
				Region:     "CN-HZ",
				UserLevel:  50, // Matches <= 100
			},
			expected: strategies.PricingResult{
				FeeAmount:      0.55,
				DiscountAmount: 0.0,
				FinalAmount:    100.55,
			},
		},
		// 4. CreditCard: 2.9% fee. VIP (Level 500) gets 20% discount on FEE
		{
			name: "CreditCard VIP (Level 500) - 100",
			ctx: strategies.PricingContext{
				ChannelID:  3,
				MetricType: "payment_credit",
				BaseAmount: 100,
				Region:     "CN-HZ",
				UserLevel:  500, // Matches <= 999
			},
			// Fee: 2.9
			// Discount: 20% of 2.9 = 0.58
			// Final Fee: 2.32
			expected: strategies.PricingResult{
				FeeAmount:      2.9,
				DiscountAmount: 0.58,
				FinalAmount:    102.32,
			},
		},
		// 5. Zero Amount
		{
			name: "Zero Amount",
			ctx: strategies.PricingContext{
				BaseAmount: 0,
			},
			expected: strategies.PricingResult{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := strategy.Calculate(tt.ctx)
			assert.InDelta(t, tt.expected.FeeAmount, result.FeeAmount, 0.0001, "FeeAmount mismatch")
			assert.InDelta(t, tt.expected.DiscountAmount, result.DiscountAmount, 0.0001, "DiscountAmount mismatch")
			assert.InDelta(t, tt.expected.FinalAmount, result.FinalAmount, 0.0001, "FinalAmount mismatch")
		})
	}
}

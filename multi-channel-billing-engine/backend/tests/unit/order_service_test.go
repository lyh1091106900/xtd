package unit_test

import (
"errors"
"multi-channel-billing-engine/internal/api/dto"
"multi-channel-billing-engine/internal/models"
"multi-channel-billing-engine/internal/services"
"multi-channel-billing-engine/internal/services/strategies"
"testing"

"github.com/stretchr/testify/assert"
"github.com/stretchr/testify/mock"
)

// MockUsageRecordRepository
type MockUsageRecordRepository struct {
mock.Mock
}

func (m *MockUsageRecordRepository) Create(record *models.UsageRecord) error {
args := m.Called(record)
return args.Error(0)
}

// MockPricingService
type MockPricingService struct {
mock.Mock
}

func (m *MockPricingService) CalculatePrice(ctx strategies.PricingContext) strategies.PricingResult {
args := m.Called(ctx)
return args.Get(0).(strategies.PricingResult)
}

// RED: TestOrderService_CreateOrder_Success
// Test normal flow: DTO -> Pricing -> Repo -> Response
func TestOrderService_CreateOrder_Success(t *testing.T) {
// Setup
mockRepo := new(MockUsageRecordRepository)
mockPricing := new(MockPricingService)
service := services.NewOrderService(mockRepo, mockPricing)

req := dto.CreateOrderRequest{
UserID:     "user123",
ChannelID:  1,
MetricType: "payment_wechat",
BaseAmount: 100.0,
Region:     "CN-HZ",
UserLevel:  10,
}

expectedPricing := strategies.PricingResult{
FeeAmount:      0.6,
DiscountAmount: 0.0,
FinalAmount:    100.6,
}

// Expectations
mockPricing.On("CalculatePrice", mock.MatchedBy(func(ctx strategies.PricingContext) bool {
return ctx.ChannelID == uint(1) && ctx.BaseAmount == 100.0 && ctx.MetricType == "payment_wechat"
})).Return(expectedPricing)

mockRepo.On("Create", mock.MatchedBy(func(record *models.UsageRecord) bool {
return record.UserID == "user123" && 
   record.FinalAmount == 100.6 &&
   record.FeeAmount == 0.6 &&
   record.ProcessedStatus == "pending" &&
   record.BaseAmount == 100.0
})).Return(nil)

// Execute
resp, err := service.CreateOrder(req)

// Verify
assert.NoError(t, err)
assert.NotNil(t, resp)
if resp != nil {
assert.Equal(t, 100.6, resp.FinalAmount)
assert.Equal(t, "user123", resp.UserID)
assert.Equal(t, "success", resp.Status)
}

mockPricing.AssertExpectations(t)
mockRepo.AssertExpectations(t)
}

// RED: TestOrderService_CreateOrder_RepoError
// Test database failure scenarios
func TestOrderService_CreateOrder_RepoError(t *testing.T) {
mockRepo := new(MockUsageRecordRepository)
mockPricing := new(MockPricingService)
service := services.NewOrderService(mockRepo, mockPricing)

req := dto.CreateOrderRequest{
UserID:     "user123",
ChannelID:  1,
BaseAmount: 100.0,
}

mockPricing.On("CalculatePrice", mock.Anything).Return(strategies.PricingResult{
FinalAmount: 105.0,
})

mockRepo.On("Create", mock.Anything).Return(errors.New("db error"))

resp, err := service.CreateOrder(req)

assert.Error(t, err)
assert.Nil(t, resp)
assert.Equal(t, "failed to create usage record: db error", err.Error())
}

// RED: TestOrderService_CreateOrder_ZeroAmount
// Test boundary/validation: Amount <= 0 (Logic could be in service or DTO validation)
// Assuming service performs double check
func TestOrderService_CreateOrder_ZeroAmount(t *testing.T) {
mockRepo := new(MockUsageRecordRepository)
mockPricing := new(MockPricingService)
service := services.NewOrderService(mockRepo, mockPricing)

req := dto.CreateOrderRequest{
UserID:     "user123",
BaseAmount: 0.0, // Invalid
}

// Should not call pricing or repo
resp, err := service.CreateOrder(req)

assert.Error(t, err)
assert.Nil(t, resp)
assert.Contains(t, err.Error(), "base amount must be positive")
}


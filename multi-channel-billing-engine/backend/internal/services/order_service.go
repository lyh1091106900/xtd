package services

import (
	"errors"
	"multi-channel-billing-engine/internal/api/dto"
	"multi-channel-billing-engine/internal/models"
	"multi-channel-billing-engine/internal/repositories"
	"multi-channel-billing-engine/internal/services/strategies"
	"time"
)

// GREEN: OrderService 业务逻辑实现
type OrderService struct {
	repo    repositories.UsageRecordRepository
	pricing PricingService
}

func NewOrderService(repo repositories.UsageRecordRepository, pricing PricingService) *OrderService {
	return &OrderService{repo: repo, pricing: pricing}
}

// CreateOrder handles the creation of a new order by calculating price and saving the usage record
func (s *OrderService) CreateOrder(req dto.CreateOrderRequest) (*dto.OrderResponse, error) {
	// GREEN: 边界校验
	if req.BaseAmount <= 0 {
		return nil, errors.New("base amount must be positive")
	}

	// GREEN: 1. 组装 PricingContext 并计算价格
	pricingCtx := strategies.PricingContext{
		ChannelID:  req.ChannelID,
		MetricType: req.MetricType,
		BaseAmount: req.BaseAmount,
		Region:     req.Region,
		UserLevel:  req.UserLevel,
	}
	pricingResult := s.pricing.CalculatePrice(pricingCtx)

	// GREEN: 2. 构建 UsageRecord 模型
	record := &models.UsageRecord{
		ChannelID:       req.ChannelID,
		UserID:          req.UserID,
		MetricType:      req.MetricType,
		Region:          req.Region,
		UserLevel:       req.UserLevel,
		BaseAmount:      req.BaseAmount,
		FeeAmount:       pricingResult.FeeAmount,
		DiscountAmount:  pricingResult.DiscountAmount,
		FinalAmount:     pricingResult.FinalAmount,
		RecordTime:      time.Now(),
		ProcessedStatus: "pending",
	}

	// GREEN: 3. 持久化到数据库
	if err := s.repo.Create(record); err != nil {
		return nil, errors.New("failed to create usage record: " + err.Error())
	}

	// GREEN: 4. 构造响应
	return &dto.OrderResponse{
		OrderID:        record.ID,
		UserID:         record.UserID,
		BaseAmount:     record.BaseAmount,
		FeeAmount:      record.FeeAmount,
		DiscountAmount: record.DiscountAmount,
		FinalAmount:    record.FinalAmount,
		Status:         "success",
	}, nil
}

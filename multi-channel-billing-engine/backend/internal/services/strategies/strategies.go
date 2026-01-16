package strategies

import (
	"log"
	"multi-channel-billing-engine/internal/models"

	"gorm.io/gorm"
)

type PricingContext struct {
	ChannelID  uint
	MetricType string // e.g., payment_wechat, payment_alipay
	BaseAmount float64
	Region     string
	UserLevel  int
}

type PricingResult struct {
	FeeAmount      float64
	DiscountAmount float64
	FinalAmount    float64
}

// DiscountService defines the interface for fetching discount rules
type DiscountService interface {
	GetPricingRule(channelID uint, metricType, region string, userLevel int) (float64, float64)
}

// StandardStrategy implements the unified pricing logic
type StandardStrategy struct {
	DiscountService DiscountService
}

func (s *StandardStrategy) Calculate(ctx PricingContext) PricingResult {
	if ctx.BaseAmount <= 0 {
		return PricingResult{}
	}

	// 1. Get Fee Rate and Discount Rate from Service (DB)
	feeRate, discountRate := s.DiscountService.GetPricingRule(ctx.ChannelID, ctx.MetricType, ctx.Region, ctx.UserLevel)

	rawFee := ctx.BaseAmount * feeRate

	// 2. Calculate Final values
	// Discount is applied to the Fee amount based on business logic
	discountAmount := rawFee * discountRate
	finalFee := rawFee - discountAmount

	return PricingResult{
		FeeAmount:      rawFee,
		DiscountAmount: discountAmount,
		FinalAmount:    ctx.BaseAmount + finalFee,
	}
}

// DefaultDiscountService provides default pricing rules for production use
type DefaultDiscountService struct {
	ruleService *RuleBasedDiscountService
}

// NewDefaultDiscountService 创建带默认规则的服务（硬编码规则，用于测试）
func NewDefaultDiscountService() *DefaultDiscountService {
	ruleService := NewRuleBasedDiscountService()
	// 初始化默认规则
	ruleService.SetRules([]BillingRule{
		// WeChat Rules
		{MetricType: "payment_wechat", Region: "CN-HZ", MaxUserLevel: 100, FeeRate: 0.006, DiscountRate: 0.0},

		// Alipay Rules - tiered
		{MetricType: "payment_alipay", Region: "CN-HZ", MaxUserLevel: 100, FeeRate: 0.0055, DiscountRate: 0.0},
		{MetricType: "payment_alipay", Region: "CN-HZ", MaxUserLevel: 200, FeeRate: 0.0055, DiscountRate: 0.10},
		{MetricType: "payment_alipay", Region: "CN-HZ", MaxUserLevel: 999, FeeRate: 0.0055, DiscountRate: 0.20},

		// Credit Card Rules
		{MetricType: "payment_credit", Region: "CN-HZ", MaxUserLevel: 100, FeeRate: 0.029, DiscountRate: 0.0},
		{MetricType: "payment_credit", Region: "CN-HZ", MaxUserLevel: 999, FeeRate: 0.029, DiscountRate: 0.20},
	})
	return &DefaultDiscountService{ruleService: ruleService}
}

// NewDefaultDiscountServiceFromDB 从数据库加载规则创建服务（生产环境推荐）
func NewDefaultDiscountServiceFromDB(db *gorm.DB) *DefaultDiscountService {
	ruleService := NewRuleBasedDiscountServiceFromDB(db)
	return &DefaultDiscountService{ruleService: ruleService}
}

func (d *DefaultDiscountService) GetPricingRule(channelID uint, metricType, region string, userLevel int) (float64, float64) {
	return d.ruleService.GetPricingRule(channelID, metricType, region, userLevel)
}

// GetRuleService 获取内部规则服务，支持动态更新
func (d *DefaultDiscountService) GetRuleService() *RuleBasedDiscountService {
	return d.ruleService
}

// ReloadFromDB 重新从数据库加载规则
func (d *DefaultDiscountService) ReloadFromDB(db *gorm.DB) error {
	return d.ruleService.LoadFromDB(db)
}

// BillingRule 计费规则结构体
type BillingRule struct {
	MetricType   string
	Region       string
	MaxUserLevel int // 规则适用于 input_level <= MaxUserLevel
	FeeRate      float64
	DiscountRate float64
}

// RuleBasedDiscountService 基于规则的折扣服务，支持动态更新
type RuleBasedDiscountService struct {
	rules []BillingRule
}

// NewRuleBasedDiscountService 创建新的规则服务
func NewRuleBasedDiscountService() *RuleBasedDiscountService {
	return &RuleBasedDiscountService{
		rules: []BillingRule{},
	}
}

// NewRuleBasedDiscountServiceFromDB 从数据库加载规则创建服务
func NewRuleBasedDiscountServiceFromDB(db *gorm.DB) *RuleBasedDiscountService {
	service := &RuleBasedDiscountService{
		rules: []BillingRule{},
	}
	service.LoadFromDB(db)
	return service
}

// LoadFromDB 从数据库表 billing_rules 加载规则
func (s *RuleBasedDiscountService) LoadFromDB(db *gorm.DB) error {
	var dbRules []models.BillingRule
	// 按 MetricType, Region, UserLevel 排序，确保匹配顺序正确
	if err := db.Order("metric_type, region, user_level ASC").Find(&dbRules).Error; err != nil {
		log.Printf("Failed to load billing rules from DB: %v", err)
		return err
	}

	// 转换为内部 BillingRule 格式
	rules := make([]BillingRule, 0, len(dbRules))
	for _, r := range dbRules {
		region := ""
		if r.Region != nil {
			region = *r.Region
		}
		maxUserLevel := 999
		if r.UserLevel != nil {
			maxUserLevel = *r.UserLevel
		}
		rules = append(rules, BillingRule{
			MetricType:   r.MetricType,
			Region:       region,
			MaxUserLevel: maxUserLevel,
			FeeRate:      r.FeeRate,
			DiscountRate: r.DiscountRate,
		})
	}

	s.rules = rules
	log.Printf("Loaded %d billing rules from database", len(rules))
	return nil
}

// SetRules 设置/更新规则列表
func (s *RuleBasedDiscountService) SetRules(rules []BillingRule) {
	s.rules = rules
}

// AddRule 添加单条规则
func (s *RuleBasedDiscountService) AddRule(rule BillingRule) {
	s.rules = append(s.rules, rule)
}

// ClearRules 清空所有规则
func (s *RuleBasedDiscountService) ClearRules() {
	s.rules = []BillingRule{}
}

// GetRules 获取当前所有规则
func (s *RuleBasedDiscountService) GetRules() []BillingRule {
	return s.rules
}

// GetPricingRule 匹配规则返回费率和折扣率
// 逻辑: 从低到高匹配，找到第一个 userLevel <= MaxUserLevel 的规则
func (s *RuleBasedDiscountService) GetPricingRule(channelID uint, metricType, region string, userLevel int) (float64, float64) {
	for _, rule := range s.rules {
		if rule.MetricType == metricType && (rule.Region == "" || rule.Region == region) {
			if userLevel <= rule.MaxUserLevel {
				return rule.FeeRate, rule.DiscountRate
			}
		}
	}
	// 默认: 0.6% 费率, 无折扣
	return 0.006, 0.0
}

package dto

// CreateOrderRequest defines the payload for creating a new order
type CreateOrderRequest struct {
	UserID     string  `json:"user_id" binding:"required"`
	ChannelID  uint    `json:"channel_id" binding:"required"` // Can use ID for simplicity, or look up by code if needed
	MetricType string  `json:"metric_type" binding:"required"` // e.g. payment_wechat, payment_alipay
	BaseAmount float64 `json:"base_amount" binding:"required,gt=0"`
	Region     string  `json:"region"`
	UserLevel  string  `json:"user_level"`
}

// OrderResponse returns the calculated order details
type OrderResponse struct {
	OrderID        uint    `json:"order_id"`
	UserID         string  `json:"user_id"`
	BaseAmount     float64 `json:"base_amount"`
	FeeAmount      float64 `json:"fee_amount"`
	DiscountAmount float64 `json:"discount_amount"`
	FinalAmount    float64 `json:"final_amount"`
	Status         string  `json:"status"`
}

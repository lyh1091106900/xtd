package handlers

import (
	"multi-channel-billing-engine/internal/api/dto"
	"net/http"

	"github.com/gin-gonic/gin"
)

// OrderServiceInterface defines the interface for order operations (for mocking)
type OrderServiceInterface interface {
	CreateOrder(req dto.CreateOrderRequest) (*dto.OrderResponse, error)
}

// GREEN: OrderHandler handles HTTP requests for orders
type OrderHandler struct {
	service OrderServiceInterface
}

// NewOrderHandler creates a new OrderHandler
func NewOrderHandler(service OrderServiceInterface) *OrderHandler {
	return &OrderHandler{service: service}
}

// CreateOrder handles POST /api/v1/orders
// @Summary Create a new order
// @Description Create a new order with pricing calculation
// @Tags orders
// @Accept json
// @Produce json
// @Param request body dto.CreateOrderRequest true "Order request"
// @Success 201 {object} dto.OrderResponse
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/v1/orders [post]
func (h *OrderHandler) CreateOrder(c *gin.Context) {
	var req dto.CreateOrderRequest

	// GREEN: 绑定并验证请求体
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// GREEN: 调用服务层
	resp, err := h.service.CreateOrder(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// GREEN: 返回成功响应
	c.JSON(http.StatusCreated, resp)
}

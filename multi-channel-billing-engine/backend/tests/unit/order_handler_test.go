package unit_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"multi-channel-billing-engine/internal/api/dto"
	"multi-channel-billing-engine/internal/handlers"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockOrderService mocks the OrderService for handler tests
type MockOrderService struct {
	mock.Mock
}

func (m *MockOrderService) CreateOrder(req dto.CreateOrderRequest) (*dto.OrderResponse, error) {
	args := m.Called(req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.OrderResponse), args.Error(1)
}

// RED: TestOrderHandler_CreateOrder_Success
// 测试正常请求流程：HTTP 201 + 正确响应体
func TestOrderHandler_CreateOrder_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockService := new(MockOrderService)
	handler := handlers.NewOrderHandler(mockService)

	reqBody := dto.CreateOrderRequest{
		UserID:     "user123",
		ChannelID:  1,
		MetricType: "payment_wechat",
		BaseAmount: 100.0,
		Region:     "CN-HZ",
		UserLevel:  10,
	}

	expectedResp := &dto.OrderResponse{
		OrderID:        1,
		UserID:         "user123",
		BaseAmount:     100.0,
		FeeAmount:      0.6,
		DiscountAmount: 0.0,
		FinalAmount:    100.6,
		Status:         "success",
	}

	mockService.On("CreateOrder", mock.MatchedBy(func(req dto.CreateOrderRequest) bool {
		return req.UserID == "user123" && req.BaseAmount == 100.0
	})).Return(expectedResp, nil)

	body, _ := json.Marshal(reqBody)
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/orders", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	r := gin.New()
	r.POST("/api/v1/orders", handler.CreateOrder)
	r.ServeHTTP(w, req)

	// 调试：打印响应详情
	t.Logf("Response Status Code: %d", w.Code)
	t.Logf("Response Body: %s", w.Body.String())

	assert.Equal(t, http.StatusCreated, w.Code)

	var resp dto.OrderResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Equal(t, "user123", resp.UserID)
	assert.Equal(t, 100.6, resp.FinalAmount)
	assert.Equal(t, "success", resp.Status)

	mockService.AssertExpectations(t)
}

// RED: TestOrderHandler_CreateOrder_InvalidRequest
// 测试无效请求：缺少必填字段返回 400
func TestOrderHandler_CreateOrder_InvalidRequest(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockService := new(MockOrderService)
	handler := handlers.NewOrderHandler(mockService)

	// Missing required fields
	reqBody := map[string]interface{}{
		"user_id": "user123",
		// Missing channel_id, metric_type, base_amount
	}

	body, _ := json.Marshal(reqBody)
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/orders", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	r := gin.New()
	r.POST("/api/v1/orders", handler.CreateOrder)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// RED: TestOrderHandler_CreateOrder_ServiceError
// 测试服务层错误：返回 500
func TestOrderHandler_CreateOrder_ServiceError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockService := new(MockOrderService)
	handler := handlers.NewOrderHandler(mockService)

	reqBody := dto.CreateOrderRequest{
		UserID:     "user123",
		ChannelID:  1,
		MetricType: "payment_wechat",
		BaseAmount: 100.0,
	}

	mockService.On("CreateOrder", mock.Anything).Return(nil, errors.New("internal error"))

	body, _ := json.Marshal(reqBody)
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/orders", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	r := gin.New()
	r.POST("/api/v1/orders", handler.CreateOrder)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	mockService.AssertExpectations(t)
}

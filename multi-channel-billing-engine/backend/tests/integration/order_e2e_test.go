package integration_test

import (
	"bytes"
	"io"
	"net/http"
	"testing"
)

// TestOrderHandler_CreateOrder_E2E 端到端测试
// 向已启动的服务器发送请求，打印返回结果
// 运行前确保服务器已启动: go run main.go
func TestOrderHandler_CreateOrder_E2E(t *testing.T) {
	// 请求体
	reqBody := `{
		"user_id": "e2e_test_user1",
		"channel_id": 4,
		"metric_type": "payment_wechat",
		"base_amount": 100.0,
		"region": "CN-HZ",
		"user_level": 10
	}`

	// 发送请求到真实服务器
	resp, err := http.Post(
		"http://localhost:8080/api/v1/orders",
		"application/json",
		bytes.NewBufferString(reqBody),
	)
	if err != nil {
		t.Fatalf("请求失败: %v", err)
	}
	defer resp.Body.Close()

	// 读取响应
	body, _ := io.ReadAll(resp.Body)

	// 打印结果
	t.Logf("Status Code: %d", resp.StatusCode)
	t.Logf("Response Body: %s", string(body))
}

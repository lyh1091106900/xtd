# 任务列表：创建订单 API (TDD 模式)

## 1. 定义 API 契约与数据模型
- [x] 扩展数据模型与迁移
  - **文件修改**: `backend/internal/models/usage_record.go`
  - **文件修改**: `backend/migrations/schema.sql`
  - **文件新增**: `backend/internal/api/dto/order_dto.go`
  - **子任务**:
    1. 修改 `UsageRecord` 结构体：添加 `UserID`, `FeeAmount`, `DiscountAmount`, `FinalAmount`。
    2. 编写 SQL 迁移脚本：向 `usage_records` 表添加上述列。
    3. 定义 DTO：`CreateOrderRequest`。

## 2. 核心计费逻辑 (PricingService & Strategies) - TDD
- [ ] 实现基于 MetricType 的策略引擎
  - **文件新增**: `backend/internal/services/pricing_service.go`
  - **文件新增**: `backend/internal/services/strategies/` (strategy implementations)
  - **文件新增**: `backend/tests/unit/pricing_test.go`
  - **子任务**:
    1. **RED**: 针对 `WechatStrategy`, `AlipayStrategy`, `CreditCardStrategy` 编写单元测试。
    2. **GREEN**: 实现具体的策略代码（公式实现）。
    3. **RED**: 编写 `PricingService` 测试，验证根据 `metric_type` 选择正确策略。
    4. **GREEN**: 实现 `PricingService` 的策略路由逻辑。

## 3. 订单服务与 API 实现 (OrderService & Handler) - TDD
- [ ] 实现 Order 流程（写入 UsageRecord）
  - **文件新增**: `backend/internal/services/order_service.go`
  - **文件新增**: `backend/internal/handlers/order_handler.go`
  - **子任务**:
    1. **RED**: 测试 `OrderService` 调用计费服务并保存到 `UsageRecord`。
    2. **GREEN**: 实现业务逻辑：DTO -> Pricing -> Model -> DB。
    3. **RED/GREEN**: 实现 HTTP Handler 并绑定 `/api/v1/orders`。

## 4. 集成与验证
- [ ] 端到端验证
  - **文件修改**: `backend/main.go` (注册路由)
  - **子任务**:
    1. 在 `main.go` 中初始化 Handler 并注册 POST 路由。
    2. 使用 `curl` 或 Postman 本地验证接口。

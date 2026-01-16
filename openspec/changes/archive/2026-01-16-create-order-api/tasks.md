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

- [x] 实现基于 StandardStrategy 的统一计费逻辑
  - **文件新增**: `backend/internal/services/pricing_service.go`
  - **文件新增**: `backend/internal/services/strategies/strategies.go`
  - **文件新增**: `backend/tests/unit/pricing_strategies_test.go`
  - **子任务**:
    1. **RED**: 针对 `StandardStrategy` 编写单元测试（包含 Mock DiscountService）。
    2. **GREEN**: 实现 `PricingContext` 和 `StandardStrategy`，通过 Mock 服务获取折扣计算费用。
    3. **RED**: 编写 `PricingService` 测试，验证其正确组装 Context 并调用 Strategy。
    4. **GREEN**: 实现 `PricingService`。

## 3. 订单服务与 API 实现 (OrderService & Handler) - TDD

- [x] 实现 Order 流程（写入 UsageRecord）
  - **文件新增**: `backend/internal/services/order_service.go`
  - **文件新增**: `backend/internal/handlers/order_handler.go`
  - **文件新增**: `backend/tests/unit/order_handler_test.go`
  - **子任务**:
    1. **RED**: 测试 `OrderService` 调用计费服务并保存到 `UsageRecord`。 ✅
    2. **GREEN**: 实现业务逻辑：DTO -> Pricing -> Model -> DB。 ✅
    3. **RED/GREEN**: 实现 HTTP Handler 并绑定 `/api/v1/orders`。 ✅

## 4. 集成与验证

- [x] 端到端验证
  - **文件修改**: `backend/main.go` (注册路由)
  - **文件修改**: `backend/internal/repositories/usage_record_repository.go` (添加 GORM 实现)
  - **文件修改**: `backend/internal/services/strategies/strategies.go` (添加 DefaultDiscountService)
  - **子任务**:
    1. 在 `main.go` 中初始化 Handler 并注册 POST 路由。 ✅
    2. 使用 `curl` 或 Postman 本地验证接口。 (需要数据库环境)

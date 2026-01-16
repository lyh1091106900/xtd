# order-api 规范

## 目的
提供订单创建 HTTP API，支持动态计费逻辑，根据支付渠道、地区和用户等级自动计算手续费和折扣。

## 需求
### 需求：动态计费订单生成

系统**必须**提供 HTTP 接口，允许创建订单并自动计算相关费用。

#### 场景：创建订单并计算费用

- **Given** 用户 ID 为 `user_123`，支付渠道为 `wechat`，基础金额为 `100.00`。
- **And** 用户地区为 `CN`，等级为 `regular`。
- **When** 调用 `POST /api/v1/orders`。
- **Then** 系统应返回 HTTP 201 Created。
- **And** 响应体应包含 `final_amount`，其值为 `100.60` (假设微信手续费 0.6%)。
- **And** 数据库 `orders` 表中应新增一条记录。

#### 场景：处理 VIP 折扣

- **Given** 用户等级为 `VIP`，支付渠道为 `credit_card`（标准费率 3%）。
- **When** 创建订单。
- **Then** 系统应应用 VIP 折扣逻辑（例如手续费打折）。
- **And** 返回的 `final_amount` 应低于标准费率计算结果。

#### 场景：无效渠道

- **Given** 支付渠道为 `unknown_channel`。
- **When** 创建订单。
- **Then** 系统应返回 HTTP 400 Bad Request。
- **And** 错误信息应提示渠道无效。


# 设计文档/架构决策

## 核心设计：动态计费策略模式

为了满足“根据支付渠道、地区、用户等级动态计算手续费和折扣”的需求，我们将避免大量的 `if-else` 嵌套，而是采用**策略模式 (Strategy Pattern)** 或 **责任链模式 (Chain of Responsibility)** 的简化变体。

### 1. 计费上下文 (PricingContext)
所有影响价格的因素将被封装在一个上下文对象中：
```go
type PricingContext struct {
    ChannelCode string
    Region      string
    UserLevel   string
    BaseAmount  float64
}
```

### 2. 计算组件
计费逻辑分为两个主要部分：
1.  **FeeCalculator**: 计算渠道手续费（通常是 BaseAmount 的百分比 + 固定费用）。
2.  **DiscountCalculator**: 计算折扣（基于 UserLevel 或 Region 的减免）。

### 3. 公式定义 (Strategy Pattern)
`BillingRule` 中的 `metric_type` 字段将作为**策略键 (Strategy Key)**。系统不在数据库中存储公式，而是通过代码映射：

*   **MetricType: `payment_wechat`**:
    *   对应策略：`WechatPayStrategy`
    *   公式：`Final = Base + (Base * 0.006)`
*   **MetricType: `payment_alipay`**:
    *   对应策略：`AlipayStrategy`
    *   公式：`Final = Base + (Base * 0.0055) - Discount(Region)`
*   **MetricType: `payment_credit`**:
    *   对应策略：`CreditCardStrategy`
    *   公式：`Final = Base + (Base * 0.029 + 0.3) - Discount(UserLevel)`

### 4. 数据流
1.  **API Handler**: 接收请求。
2.  **Order Service**:
    *   根据请求参数构建 `PricingContext`。
    *   根据传入的 `metric_type` (或渠道隐式确定的 type) 获取对应的 Go 策略实现。
    *   计算费用。
    *   **持久化**: 将订单详情写入 **`usage_records`** 表 (即 Order 表)。

## 数据库变更
修改现有 `usage_records` 表（作为订单表使用）：
- 新增 `user_id`: String (记录下单用户)
- 新增 `base_amount`: Decimal (原 `amount` 字段含义明确化)
- 新增 `fee_amount`: Decimal (记录计算的手续费)
- 新增 `discount_amount`: Decimal (记录减免金额)
- 新增 `final_amount`: Decimal (最终支付金额)
- 原 `amount` 字段可复用为 `base_amount` 或 `final_amount`，建议明确拆分。

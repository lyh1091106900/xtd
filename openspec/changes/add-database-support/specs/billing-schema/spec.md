# 规范：多渠道计费数据模型

## 新增需求

#### 场景：持久化渠道信息
- **Given** 需要管理多个业务渠道。
- **Then** 数据库中应存在 `channels` 表。
- **And** 表结构应包含 `code` (唯一), `name`, `status` 等核心字段。

#### 场景：定义动态计费规则
- **Given** 系统需要支持灵活的计费策略。
- **Then** 数据库中应存在 `billing_rules` 表。
- **And** 表应支持关联特定 `channel_id` 或全局规则（`channel_id` 为空）。
- **And** 表应包含 `metric_type` (计费指标), `unit_price`, `currency` 字段。

#### 场景：记录计费流水
- **Given** 渠道产生了业务流量。
- **Then** 数据库中应存在 `usage_records` 表。
- **And** 每一条记录应包含 `channel_id`, `amount`, `record_time` 和处理状态 `processed_status`。

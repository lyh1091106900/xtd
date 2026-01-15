# 设计：数据库架构与配置

## 数据库配置设计
使用 YAML 文件存储配置，支持环境变量覆盖（可选）。
配置结构示例：
```yaml
database:
  host: "PLACEHOLDER_IP"
  port: "PLACEHOLDER_PORT"
  user: "PLACEHOLDER_USER"
  password: "PLACEHOLDER_PASSWORD"
  dbname: "billing_engine"
  sslmode: "disable"
```

## 核心表结构设计

### 1. 渠道表 (channels)
用于管理接入的各个业务渠道。
- `id` (PK, UUID/Int)
- `name` (String, 渠道名称)
- `code` (String, 唯一标识)
- `api_key` (String, 鉴权用)
- `status` (Enum, 状态: active/inactive)
- `created_at`, `updated_at`

### 2. 计费规则表 (billing_rules)
定义针对不同渠道或全局的动态计费策略。
- `id` (PK)
- `channel_id` (FK, 可为空，为空表示全局规则)
- `metric_type` (String, 计费指标，如: api_call_count, storage_gb)
- `unit_price` (Decimal, 单价)
- `currency` (String, 货币代码)
- `effective_time` (Timestamp, 生效时间)
- `status` (Enum)

### 3. 使用记录表 (usage_records)
记录各渠道的实际使用量，用于计算费用。
- `id` (PK)
- `channel_id` (FK)
- `metric_type` (String)
- `amount` (Decimal, 数量)
- `record_time` (Timestamp, 发生时间)
- `processed_status` (Enum, 处理状态: pending, processed, failed)

## 架构决策
- 使用 GORM 的 AutoMigrate 或简单的 SQL 脚本进行初始迁移。考虑到项目阶段，建议使用简单的 SQL 迁移文件或 GORM 模型定义。本提案将采用 GORM 模型定义配合迁移脚本。

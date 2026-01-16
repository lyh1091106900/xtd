# 任务列表

## 1. 数据库配置

- [ ] 创建配置文件结构
  - **依赖添加**: 无 (利用现有库)
  - **文件新增**: `backend/config.yaml` (包含 IP/Port 占位符)
  - **文件新增**: `backend/internal/config/config.go` (定义 Config 结构体)
  - **子任务**:
    1. 定义 `DatabaseConfig` 结构体。
    2. 实现 `LoadConfig` 函数读取 YAML 文件。

## 2. 数据库连接初始化

- [ ] 实现数据库连接逻辑
  - **文件修改**: `backend/internal/database/database.go` (新建或修改现有)
  - **文件修改**: `backend/main.go`
  - **子任务**:
    1. 编写 `InitDB` 函数，使用配置中的参数连接 PostgreSQL。
    2. 在 `main.go` 启动时调用配置加载和数据库初始化。

## 3. 定义数据模型 (表结构)

- [x] 创建 GORM 模型文件及 SQL 脚本
  - **文件新增**: `backend/internal/models/channel.go`
  - **文件新增**: `backend/internal/models/billing_rule.go`
  - **文件新增**: `backend/internal/models/usage_record.go`
  - **文件新增**: `backend/migrations/schema.sql` (供手动执行的建表语句)
  - **子任务**:
    1. 编写 SQL Create Table 语句至 `schema.sql`。
    2. 定义 `Channel` 结构体及 GORM tag。
    3. 定义 `BillingRule` 结构体及 GORM tag。
    4. 定义 `UsageRecord` 结构体及 GORM tag。

## 4. 迁移脚本

- [ ] 创建自动迁移入口
  - **文件新增**: `backend/cmd/migrate/main.go` 或集成到 server 启动
  - **子任务**:
    1. 编写代码调用 `db.AutoMigrate(&Channel{}, &BillingRule{}, &UsageRecord{})`。
    - _注：用户要求“写多渠道动态计费需要创建的表文件”，此处理解为定义模型和迁移逻辑。_

# 提案：添加数据库支持及多渠道计费表结构

## 变更 ID
add-database-support

## 描述
本提案旨在为多渠道动态计费引擎服务器添加 PostgreSQL 数据库连接支持，引入配置文件管理数据库凭证（使用占位符），并定义核心计费业务的数据库表结构。

## 动机
目前服务器仅有基本的 Web 服务骨架，缺乏持久化存储能力。为了实现动态计费规则配置和计费数据处理，必须引入数据库层并定义相应的数据模型。

## 范围
- **配置管理**：引入数据库配置结构及配置文件，暂用占位符填充敏感信息。
- **数据库连接**：在应用启动时初始化 GORM 数据库连接。
- **数据模型**：创建多渠道、计费规则及使用记录的数据库迁移文件。

## 关键变更
1. 新增 `internal/config` 模块用于加载配置。
2. 修改 `main.go` 集成数据库连接初始化。
3. 新增 `migrations/` 目录下的 SQL/Go 迁移文件（定义 `channels`, `billing_rules`, `usage_records` 表）。

## 依赖项
- `gorm.io/gorm` (已引入)
- `gorm.io/driver/postgres` (已引入)
- `gopkg.in/yaml.v3` 或类似 YAML 解析库 (本项目已有 `github.com/goccy/go-yaml`)

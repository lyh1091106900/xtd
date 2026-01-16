-- Channels Table
CREATE TABLE IF NOT EXISTS channels (
    id SERIAL PRIMARY KEY,
    created_at TIMESTAMP WITH TIME ZONE,
    updated_at TIMESTAMP WITH TIME ZONE,
    deleted_at TIMESTAMP WITH TIME ZONE,
    code VARCHAR(50) NOT NULL UNIQUE,
    name VARCHAR(100) NOT NULL,
    status VARCHAR(20) DEFAULT 'active'
);

CREATE INDEX idx_channels_deleted_at ON channels(deleted_at);

-- Billing Rules Table
CREATE TABLE IF NOT EXISTS billing_rules (
    id SERIAL PRIMARY KEY,
    created_at TIMESTAMP WITH TIME ZONE,
    updated_at TIMESTAMP WITH TIME ZONE,
    deleted_at TIMESTAMP WITH TIME ZONE,
    channel_id INTEGER REFERENCES channels(id),
    metric_type VARCHAR(50) NOT NULL,
    region VARCHAR(50),          -- Nullable: specific region config
    user_level INTEGER,          -- Nullable: max user level for this rule (matching logic: input <= rule.user_level)
    fee_rate DECIMAL(10, 4) NOT NULL DEFAULT 0, -- Base fee rate (e.g., 0.006 for 0.6%)
    discount_rate DECIMAL(10, 4) NOT NULL DEFAULT 0 -- Discount percentage (e.g., 0.1 for 10% off)
);

CREATE INDEX idx_billing_rules_deleted_at ON billing_rules(deleted_at);
CREATE INDEX idx_billing_rules_channel_id ON billing_rules(channel_id);
CREATE INDEX idx_billing_rules_lookup ON billing_rules(channel_id, metric_type, region, user_level);

-- Usage Records Table (Orders)
CREATE TABLE IF NOT EXISTS usage_records (
    id SERIAL PRIMARY KEY,
    created_at TIMESTAMP WITH TIME ZONE,
    updated_at TIMESTAMP WITH TIME ZONE,
    deleted_at TIMESTAMP WITH TIME ZONE,
    channel_id INTEGER NOT NULL REFERENCES channels(id),
    user_id VARCHAR(100),
    metric_type VARCHAR(50) NOT NULL,
    region VARCHAR(50),          -- Dimension for billing match
    user_level INTEGER,          -- Dimension for billing match
    amount DECIMAL(15, 4) NOT NULL, -- Base Amount
    fee_amount DECIMAL(15, 4),
    discount_amount DECIMAL(15, 4),
    final_amount DECIMAL(15, 4),
    record_time TIMESTAMP WITH TIME ZONE NOT NULL,
    processed_status VARCHAR(20) DEFAULT 'pending'
);

CREATE INDEX idx_usage_records_deleted_at ON usage_records(deleted_at);
CREATE INDEX idx_usage_records_channel_id ON usage_records(channel_id);
CREATE INDEX idx_usage_records_user_id ON usage_records(user_id);
CREATE INDEX idx_usage_records_metric_type ON usage_records(metric_type);
CREATE INDEX idx_usage_records_record_time ON usage_records(record_time);
CREATE INDEX idx_usage_records_processed_status ON usage_records(processed_status);

-- Seed Data: Channels
INSERT INTO channels (code, name, status, created_at, updated_at) VALUES
    ('wechat_pay', 'WeChat Pay', 'active', NOW(), NOW()),
    ('alipay', 'Alipay', 'active', NOW(), NOW()),
    ('credit_card', 'Credit Card', 'active', NOW(), NOW())
ON CONFLICT (code) DO NOTHING;

-- Seed Data: Billing Rules
-- WeChat Pay Rules
INSERT INTO billing_rules (channel_id, metric_type, region, user_level, fee_rate, discount_rate, created_at, updated_at)
SELECT id, 'payment_wechat', 'CN-HZ', 100, 0.0060, 0.0000, NOW(), NOW()
FROM channels WHERE code = 'wechat_pay';

-- Alipay Rules - tiered
INSERT INTO billing_rules (channel_id, metric_type, region, user_level, fee_rate, discount_rate, created_at, updated_at)
SELECT id, 'payment_alipay', 'CN-HZ', 100, 0.0055, 0.0000, NOW(), NOW()
FROM channels WHERE code = 'alipay';

INSERT INTO billing_rules (channel_id, metric_type, region, user_level, fee_rate, discount_rate, created_at, updated_at)
SELECT id, 'payment_alipay', 'CN-HZ', 200, 0.0055, 0.1000, NOW(), NOW()
FROM channels WHERE code = 'alipay';

INSERT INTO billing_rules (channel_id, metric_type, region, user_level, fee_rate, discount_rate, created_at, updated_at)
SELECT id, 'payment_alipay', 'CN-HZ', 999, 0.0055, 0.2000, NOW(), NOW()
FROM channels WHERE code = 'alipay';

-- Credit Card Rules
INSERT INTO billing_rules (channel_id, metric_type, region, user_level, fee_rate, discount_rate, created_at, updated_at)
SELECT id, 'payment_credit', 'CN-HZ', 100, 0.0290, 0.0000, NOW(), NOW()
FROM channels WHERE code = 'credit_card';

INSERT INTO billing_rules (channel_id, metric_type, region, user_level, fee_rate, discount_rate, created_at, updated_at)
SELECT id, 'payment_credit', 'CN-HZ', 999, 0.0290, 0.2000, NOW(), NOW()
FROM channels WHERE code = 'credit_card';

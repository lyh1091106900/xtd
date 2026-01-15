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
    unit_price DECIMAL(10, 4) NOT NULL,
    currency VARCHAR(10) DEFAULT 'USD'
);

CREATE INDEX idx_billing_rules_deleted_at ON billing_rules(deleted_at);
CREATE INDEX idx_billing_rules_channel_id ON billing_rules(channel_id);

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
    user_level VARCHAR(50),      -- Dimension for billing match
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

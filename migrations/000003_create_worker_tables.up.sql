-- Create reconciliation_reports table for tracking reconciliation results
CREATE TABLE IF NOT EXISTS reconciliation_reports (
    id BIGSERIAL PRIMARY KEY,
    timestamp TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    total_eth_balance TEXT NOT NULL, -- ETH balance in contract
    total_obp_balance TEXT NOT NULL, -- Total OBP balance
    discrepancy TEXT NOT NULL, -- Calculated difference
    is_reconciled BOOLEAN NOT NULL DEFAULT false,
    user_discrepancies JSONB, -- Array of user-level discrepancies
    errors JSONB, -- Array of error messages
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Create indexes for reconciliation_reports
CREATE INDEX IF NOT EXISTS idx_reconciliation_timestamp ON reconciliation_reports(timestamp);
CREATE INDEX IF NOT EXISTS idx_reconciliation_is_reconciled ON reconciliation_reports(is_reconciled);
CREATE INDEX IF NOT EXISTS idx_reconciliation_created_at ON reconciliation_reports(created_at);

-- Create failed_messages table for dead letter queue
CREATE TABLE IF NOT EXISTS failed_messages (
    id VARCHAR(255) PRIMARY KEY, -- Unique failure ID
    topic VARCHAR(255) NOT NULL,
    key BYTEA,
    value BYTEA NOT NULL,
    original_error TEXT NOT NULL,
    retry_count INTEGER NOT NULL DEFAULT 0,
    first_failed_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    last_retried_at TIMESTAMP,
    metadata JSONB, -- Additional metadata
    status VARCHAR(20) NOT NULL DEFAULT 'failed', -- failed, retrying, dead_letter
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Create indexes for failed_messages
CREATE INDEX IF NOT EXISTS idx_failed_messages_topic ON failed_messages(topic);
CREATE INDEX IF NOT EXISTS idx_failed_messages_status ON failed_messages(status);
CREATE INDEX IF NOT EXISTS idx_failed_messages_retry_count ON failed_messages(retry_count);
CREATE INDEX IF NOT EXISTS idx_failed_messages_first_failed_at ON failed_messages(first_failed_at);
CREATE INDEX IF NOT EXISTS idx_failed_messages_created_at ON failed_messages(created_at);

-- Add constraint for valid statuses
ALTER TABLE failed_messages 
    ADD CONSTRAINT chk_failed_messages_status 
    CHECK (status IN ('failed', 'retrying', 'dead_letter', 'resolved'));

-- Create updated_at trigger for failed_messages
DROP TRIGGER IF EXISTS update_failed_messages_updated_at ON failed_messages;
CREATE TRIGGER update_failed_messages_updated_at
    BEFORE UPDATE ON failed_messages
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Create updated_at trigger for reconciliation_reports  
DROP TRIGGER IF EXISTS update_reconciliation_reports_updated_at ON reconciliation_reports;
CREATE TRIGGER update_reconciliation_reports_updated_at
    BEFORE UPDATE ON reconciliation_reports
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Create bridge_events table for event audit trail
CREATE TABLE IF NOT EXISTS bridge_events (
    id BIGSERIAL PRIMARY KEY,
    event_id VARCHAR(255) UNIQUE NOT NULL, -- UUID for deduplication
    event_type VARCHAR(100) NOT NULL,
    user_id VARCHAR(36), -- Optional user ID
    data JSONB NOT NULL, -- Event payload
    topic VARCHAR(255) NOT NULL, -- Kafka topic
    partition_key VARCHAR(255), -- Kafka partition key
    published_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    processed_at TIMESTAMP, -- When event was processed by workers
    status VARCHAR(20) NOT NULL DEFAULT 'published', -- published, processing, processed, failed
    error_message TEXT, -- Error if processing failed
    retry_count INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Create indexes for bridge_events
CREATE INDEX IF NOT EXISTS idx_bridge_events_event_id ON bridge_events(event_id);
CREATE INDEX IF NOT EXISTS idx_bridge_events_event_type ON bridge_events(event_type);
CREATE INDEX IF NOT EXISTS idx_bridge_events_user_id ON bridge_events(user_id);
CREATE INDEX IF NOT EXISTS idx_bridge_events_topic ON bridge_events(topic);
CREATE INDEX IF NOT EXISTS idx_bridge_events_status ON bridge_events(status);
CREATE INDEX IF NOT EXISTS idx_bridge_events_published_at ON bridge_events(published_at);
CREATE INDEX IF NOT EXISTS idx_bridge_events_processed_at ON bridge_events(processed_at);
CREATE INDEX IF NOT EXISTS idx_bridge_events_created_at ON bridge_events(created_at);

-- Add constraint for valid statuses
ALTER TABLE bridge_events 
    ADD CONSTRAINT chk_bridge_events_status 
    CHECK (status IN ('published', 'processing', 'processed', 'failed'));

-- Create updated_at trigger for bridge_events
DROP TRIGGER IF EXISTS update_bridge_events_updated_at ON bridge_events;
CREATE TRIGGER update_bridge_events_updated_at
    BEFORE UPDATE ON bridge_events
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();
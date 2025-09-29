-- Create wallet_links table
CREATE TABLE IF NOT EXISTS wallet_links (
    id BIGSERIAL PRIMARY KEY,
    user_id VARCHAR(36) NOT NULL, -- UUID format
    eth_address VARCHAR(42) NOT NULL UNIQUE,
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Create indexes for wallet_links
CREATE INDEX IF NOT EXISTS idx_wallet_links_user_id ON wallet_links(user_id);
CREATE INDEX IF NOT EXISTS idx_wallet_links_eth_address ON wallet_links(eth_address);
CREATE INDEX IF NOT EXISTS idx_wallet_links_active ON wallet_links(is_active);

-- Add foreign key constraint (assuming users table exists)
-- ALTER TABLE wallet_links ADD CONSTRAINT fk_wallet_links_user_id 
--     FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE;

-- Create deposit_transactions table
CREATE TABLE IF NOT EXISTS deposit_transactions (
    id BIGSERIAL PRIMARY KEY,
    user_id VARCHAR(36) NOT NULL, -- UUID format
    eth_address VARCHAR(42) NOT NULL,
    tx_hash VARCHAR(66) NOT NULL UNIQUE, -- Ethereum tx hash
    block_number BIGINT NOT NULL,
    amount TEXT NOT NULL, -- Wei amount as text to handle big numbers
    amount_eth TEXT NOT NULL, -- Human readable ETH amount
    contract_address VARCHAR(42) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    obp_transaction_id VARCHAR(255),
    error_message TEXT,
    processed_at TIMESTAMP,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Create indexes for deposit_transactions
CREATE INDEX IF NOT EXISTS idx_deposit_user_id ON deposit_transactions(user_id);
CREATE INDEX IF NOT EXISTS idx_deposit_eth_address ON deposit_transactions(eth_address);
CREATE INDEX IF NOT EXISTS idx_deposit_tx_hash ON deposit_transactions(tx_hash);
CREATE INDEX IF NOT EXISTS idx_deposit_block_number ON deposit_transactions(block_number);
CREATE INDEX IF NOT EXISTS idx_deposit_contract_address ON deposit_transactions(contract_address);
CREATE INDEX IF NOT EXISTS idx_deposit_status ON deposit_transactions(status);
CREATE INDEX IF NOT EXISTS idx_deposit_obp_transaction_id ON deposit_transactions(obp_transaction_id);
CREATE INDEX IF NOT EXISTS idx_deposit_created_at ON deposit_transactions(created_at);

-- Create withdraw_transactions table
CREATE TABLE IF NOT EXISTS withdraw_transactions (
    id BIGSERIAL PRIMARY KEY,
    user_id VARCHAR(36) NOT NULL, -- UUID format
    eth_address VARCHAR(42) NOT NULL,
    request_id VARCHAR(255) NOT NULL UNIQUE, -- UUID from OBP request
    amount TEXT NOT NULL, -- Wei amount as text
    amount_eth TEXT NOT NULL, -- Human readable ETH amount
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    tx_hash VARCHAR(66), -- Ethereum tx hash (nullable until sent)
    block_number BIGINT,
    gas_price TEXT,
    gas_used BIGINT,
    obp_transaction_id VARCHAR(255),
    error_message TEXT,
    processed_at TIMESTAMP,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Create indexes for withdraw_transactions
CREATE INDEX IF NOT EXISTS idx_withdraw_user_id ON withdraw_transactions(user_id);
CREATE INDEX IF NOT EXISTS idx_withdraw_eth_address ON withdraw_transactions(eth_address);
CREATE INDEX IF NOT EXISTS idx_withdraw_request_id ON withdraw_transactions(request_id);
CREATE INDEX IF NOT EXISTS idx_withdraw_tx_hash ON withdraw_transactions(tx_hash);
CREATE INDEX IF NOT EXISTS idx_withdraw_block_number ON withdraw_transactions(block_number);
CREATE INDEX IF NOT EXISTS idx_withdraw_status ON withdraw_transactions(status);
CREATE INDEX IF NOT EXISTS idx_withdraw_obp_transaction_id ON withdraw_transactions(obp_transaction_id);
CREATE INDEX IF NOT EXISTS idx_withdraw_created_at ON withdraw_transactions(created_at);

-- Create bridge_transactions table for reconciliation
CREATE TABLE IF NOT EXISTS bridge_transactions (
    id BIGSERIAL PRIMARY KEY,
    transaction_type VARCHAR(20) NOT NULL, -- 'deposit' or 'withdraw'
    reference_id BIGINT NOT NULL, -- ID from deposits or withdrawals table
    eth_balance TEXT NOT NULL, -- Current ETH balance in Wei
    obp_balance TEXT NOT NULL, -- Current OBP balance
    is_reconciled BOOLEAN NOT NULL DEFAULT false,
    reconcile_error TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Create indexes for bridge_transactions
CREATE INDEX IF NOT EXISTS idx_bridge_transaction_type ON bridge_transactions(transaction_type);
CREATE INDEX IF NOT EXISTS idx_bridge_reference_id ON bridge_transactions(reference_id);
CREATE INDEX IF NOT EXISTS idx_bridge_is_reconciled ON bridge_transactions(is_reconciled);
CREATE INDEX IF NOT EXISTS idx_bridge_created_at ON bridge_transactions(created_at);

-- Add constraints for valid statuses
ALTER TABLE deposit_transactions 
    ADD CONSTRAINT chk_deposit_status 
    CHECK (status IN ('pending', 'processed', 'failed', 'confirmed'));

ALTER TABLE withdraw_transactions 
    ADD CONSTRAINT chk_withdraw_status 
    CHECK (status IN ('pending', 'processed', 'failed', 'confirmed', 'sent'));

ALTER TABLE bridge_transactions 
    ADD CONSTRAINT chk_transaction_type 
    CHECK (transaction_type IN ('deposit', 'withdraw'));

-- Create updated_at trigger function if not exists
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Create triggers for updated_at
DROP TRIGGER IF EXISTS update_wallet_links_updated_at ON wallet_links;
CREATE TRIGGER update_wallet_links_updated_at
    BEFORE UPDATE ON wallet_links
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

DROP TRIGGER IF EXISTS update_deposit_transactions_updated_at ON deposit_transactions;
CREATE TRIGGER update_deposit_transactions_updated_at
    BEFORE UPDATE ON deposit_transactions
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

DROP TRIGGER IF EXISTS update_withdraw_transactions_updated_at ON withdraw_transactions;
CREATE TRIGGER update_withdraw_transactions_updated_at
    BEFORE UPDATE ON withdraw_transactions
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();
-- Drop triggers first
DROP TRIGGER IF EXISTS update_withdraw_transactions_updated_at ON withdraw_transactions;
DROP TRIGGER IF EXISTS update_deposit_transactions_updated_at ON deposit_transactions;
DROP TRIGGER IF EXISTS update_wallet_links_updated_at ON wallet_links;

-- Drop function
DROP FUNCTION IF EXISTS update_updated_at_column();

-- Drop constraints
ALTER TABLE bridge_transactions DROP CONSTRAINT IF EXISTS chk_transaction_type;
ALTER TABLE withdraw_transactions DROP CONSTRAINT IF EXISTS chk_withdraw_status;
ALTER TABLE deposit_transactions DROP CONSTRAINT IF EXISTS chk_deposit_status;

-- Drop tables in reverse order (considering potential foreign keys)
DROP TABLE IF EXISTS bridge_transactions;
DROP TABLE IF EXISTS withdraw_transactions;
DROP TABLE IF EXISTS deposit_transactions;
DROP TABLE IF EXISTS wallet_links;
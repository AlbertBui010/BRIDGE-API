-- Create users table
CREATE TABLE IF NOT EXISTS users (
    id VARCHAR(36) PRIMARY KEY, -- UUID format
    email VARCHAR(255) NOT NULL UNIQUE,
    username VARCHAR(255) NOT NULL,
    password VARCHAR(255) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Create indexes for users
CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
CREATE INDEX IF NOT EXISTS idx_users_username ON users(username);
CREATE INDEX IF NOT EXISTS idx_users_created_at ON users(created_at);

-- Create trigger function for updating updated_at
CREATE OR REPLACE FUNCTION update_updated_at_column()
    RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Create trigger for users table
CREATE TRIGGER update_users_updated_at 
    BEFORE UPDATE ON users 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Create other necessary tables for complete application

-- Create translations table  
CREATE TABLE IF NOT EXISTS translations (
    id BIGSERIAL PRIMARY KEY,
    source VARCHAR(10) NOT NULL,
    destination VARCHAR(10) NOT NULL,
    original TEXT NOT NULL,
    translation TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Create indexes for translations
CREATE INDEX IF NOT EXISTS idx_translations_created_at ON translations(created_at);
CREATE INDEX IF NOT EXISTS idx_translations_source ON translations(source);
CREATE INDEX IF NOT EXISTS idx_translations_destination ON translations(destination);

-- Create payments table
CREATE TABLE IF NOT EXISTS payments (
    id BIGSERIAL PRIMARY KEY,
    user_id VARCHAR(36) NOT NULL,
    amount DECIMAL(15,2) NOT NULL,
    currency VARCHAR(3) NOT NULL DEFAULT 'VND',
    customer_code VARCHAR(50) NOT NULL,
    meter_number VARCHAR(50),
    payment_type VARCHAR(20) NOT NULL,
    payment_method VARCHAR(20) NOT NULL,
    description TEXT,
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Create indexes for payments
CREATE INDEX IF NOT EXISTS idx_payments_user_id ON payments(user_id);
CREATE INDEX IF NOT EXISTS idx_payments_status ON payments(status);
CREATE INDEX IF NOT EXISTS idx_payments_created_at ON payments(created_at);
CREATE INDEX IF NOT EXISTS idx_payments_customer_code ON payments(customer_code);

-- Create trigger for payments table
CREATE TRIGGER update_payments_updated_at 
    BEFORE UPDATE ON payments 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Create vietqr table
CREATE TABLE IF NOT EXISTS vietqr (
    id VARCHAR(36) PRIMARY KEY,
    amount DECIMAL(15,2) NOT NULL,
    description TEXT,
    qr_code TEXT NOT NULL,
    bank_code VARCHAR(10) NOT NULL,
    account_number VARCHAR(50) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'active',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    expires_at TIMESTAMP
);

-- Create indexes for vietqr
CREATE INDEX IF NOT EXISTS idx_vietqr_status ON vietqr(status);
CREATE INDEX IF NOT EXISTS idx_vietqr_created_at ON vietqr(created_at);
CREATE INDEX IF NOT EXISTS idx_vietqr_expires_at ON vietqr(expires_at);

-- Create trigger for vietqr table
CREATE TRIGGER update_vietqr_updated_at 
    BEFORE UPDATE ON vietqr 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Create shipper_locations table
CREATE TABLE IF NOT EXISTS shipper_locations (
    id BIGSERIAL PRIMARY KEY,
    shipper_id VARCHAR(36) NOT NULL,
    latitude DECIMAL(10,8) NOT NULL,
    longitude DECIMAL(11,8) NOT NULL,
    timestamp TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Create indexes for shipper_locations
CREATE INDEX IF NOT EXISTS idx_shipper_locations_shipper_id ON shipper_locations(shipper_id);
CREATE INDEX IF NOT EXISTS idx_shipper_locations_timestamp ON shipper_locations(timestamp);

-- Add foreign key constraints where appropriate
-- Note: Uncomment these if you want strict referential integrity
-- ALTER TABLE payments ADD CONSTRAINT fk_payments_user_id 
--     FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE;
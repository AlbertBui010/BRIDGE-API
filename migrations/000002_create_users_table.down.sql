-- Drop tables in reverse order to handle dependencies
DROP TABLE IF EXISTS shipper_locations;
DROP TABLE IF EXISTS vietqr;
DROP TABLE IF EXISTS payments;
DROP TABLE IF EXISTS translations;

-- Drop triggers and function
DROP TRIGGER IF EXISTS update_users_updated_at ON users;
DROP TRIGGER IF EXISTS update_payments_updated_at ON payments;
DROP TRIGGER IF EXISTS update_vietqr_updated_at ON vietqr;

-- Drop function
DROP FUNCTION IF EXISTS update_updated_at_column();

-- Drop users table
DROP TABLE IF EXISTS users;
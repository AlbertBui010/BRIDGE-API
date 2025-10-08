-- Drop bridge_events table and related objects
DROP TRIGGER IF EXISTS update_bridge_events_updated_at ON bridge_events;
DROP TABLE IF EXISTS bridge_events;

-- Drop reconciliation_reports table and related objects  
DROP TRIGGER IF EXISTS update_reconciliation_reports_updated_at ON reconciliation_reports;
DROP TABLE IF EXISTS reconciliation_reports;

-- Drop failed_messages table and related objects
DROP TRIGGER IF EXISTS update_failed_messages_updated_at ON failed_messages;
DROP TABLE IF EXISTS failed_messages;
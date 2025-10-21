-- Drop incidents table
DROP TRIGGER IF EXISTS update_incidents_updated_at ON incidents;
DROP INDEX IF EXISTS idx_incidents_account_status;
DROP INDEX IF EXISTS idx_incidents_deleted_at;
DROP INDEX IF EXISTS idx_incidents_created_at;
DROP INDEX IF EXISTS idx_incidents_assigned_to;
DROP INDEX IF EXISTS idx_incidents_created_by;
DROP INDEX IF EXISTS idx_incidents_priority;
DROP INDEX IF EXISTS idx_incidents_status;
DROP INDEX IF EXISTS idx_incidents_account_id;
DROP TABLE IF EXISTS incidents;


-- Drop incident_comments table
DROP TRIGGER IF EXISTS update_incident_comments_updated_at ON incident_comments;
DROP INDEX IF EXISTS idx_incident_comments_deleted_at;
DROP INDEX IF EXISTS idx_incident_comments_created_at;
DROP INDEX IF EXISTS idx_incident_comments_user_id;
DROP INDEX IF EXISTS idx_incident_comments_incident_id;
DROP TABLE IF EXISTS incident_comments;


-- Drop account_members table
DROP TRIGGER IF EXISTS update_account_members_updated_at ON account_members;
DROP INDEX IF EXISTS idx_account_members_deleted_at;
DROP INDEX IF EXISTS idx_account_members_role;
DROP INDEX IF EXISTS idx_account_members_user_id;
DROP INDEX IF EXISTS idx_account_members_account_id;
DROP INDEX IF EXISTS idx_account_members_unique;
DROP TABLE IF EXISTS account_members;


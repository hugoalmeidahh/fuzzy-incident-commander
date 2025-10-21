-- Drop accounts table
DROP TRIGGER IF EXISTS update_accounts_updated_at ON accounts;
DROP INDEX IF EXISTS idx_accounts_deleted_at;
DROP INDEX IF EXISTS idx_accounts_is_active;
DROP INDEX IF EXISTS idx_accounts_owner_id;
DROP INDEX IF EXISTS idx_accounts_slug;
DROP TABLE IF EXISTS accounts;


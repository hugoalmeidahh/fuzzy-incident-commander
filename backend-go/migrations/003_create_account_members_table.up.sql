-- Create account_members table
CREATE TABLE IF NOT EXISTS account_members (
    id BIGSERIAL PRIMARY KEY,
    account_id BIGINT NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role VARCHAR(20) DEFAULT 'member',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP,
    deleted_at TIMESTAMP
);

-- Create indexes
CREATE UNIQUE INDEX idx_account_members_unique ON account_members(account_id, user_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_account_members_account_id ON account_members(account_id);
CREATE INDEX idx_account_members_user_id ON account_members(user_id);
CREATE INDEX idx_account_members_role ON account_members(role);
CREATE INDEX idx_account_members_deleted_at ON account_members(deleted_at);

-- Create updated_at trigger
CREATE TRIGGER update_account_members_updated_at BEFORE UPDATE ON account_members
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();


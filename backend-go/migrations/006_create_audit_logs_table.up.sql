-- Create audit_logs table
CREATE TABLE IF NOT EXISTS audit_logs (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT REFERENCES users(id) ON DELETE SET NULL,
    account_id BIGINT REFERENCES accounts(id) ON DELETE SET NULL,
    action VARCHAR(50) NOT NULL, -- GET, POST, PUT, PATCH, DELETE, etc
    resource VARCHAR(255) NOT NULL, -- /api/v1/incidents
    method VARCHAR(10) NOT NULL, -- GET, POST, etc
    status_code INT,
    request_body JSONB,
    response_body JSONB,
    path_params JSONB, -- {"incident_id": "123", "comment_id": "456"}
    ip_address VARCHAR(45),
    user_agent TEXT,
    error_message TEXT,
    execution_time_ms INT,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Create indexes
CREATE INDEX idx_audit_logs_user_id ON audit_logs(user_id);
CREATE INDEX idx_audit_logs_account_id ON audit_logs(account_id);
CREATE INDEX idx_audit_logs_action ON audit_logs(action);
CREATE INDEX idx_audit_logs_resource ON audit_logs(resource);
CREATE INDEX idx_audit_logs_method ON audit_logs(method);
CREATE INDEX idx_audit_logs_status_code ON audit_logs(status_code);
CREATE INDEX idx_audit_logs_created_at ON audit_logs(created_at);
CREATE INDEX idx_audit_logs_user_action ON audit_logs(user_id, action);
CREATE INDEX idx_audit_logs_created_at_desc ON audit_logs(created_at DESC);

-- migrate:up
CREATE TABLE IF NOT EXISTS refresh_tokens (
    uid UUID PRIMARY KEY,
    user_id BIGINT NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    revoked_at TIMESTAMPTZ,
    last_used_at TIMESTAMPTZ,
    ip_address VARCHAR(45),
    user_agent TEXT,

    CONSTRAINT fk_refresh_tokens_user
        FOREIGN KEY (user_id)
        REFERENCES users(id)
        ON DELETE CASCADE
);

COMMENT ON COLUMN refresh_tokens.uid IS 'Primary key UUID';
COMMENT ON COLUMN refresh_tokens.user_id IS 'Reference to users table';
COMMENT ON COLUMN refresh_tokens.expires_at IS 'Token expiration time';
COMMENT ON COLUMN refresh_tokens.created_at IS 'Creation timestamp';
COMMENT ON COLUMN refresh_tokens.revoked_at IS 'Revocation timestamp';
COMMENT ON COLUMN refresh_tokens.last_used_at IS 'Last usage timestamp';
COMMENT ON COLUMN refresh_tokens.ip_address IS 'IP address of creation/last use';
COMMENT ON COLUMN refresh_tokens.user_agent IS 'User agent string';

-- Index for fast user lookup (for revoke-all operations)
CREATE INDEX idx_refresh_tokens_user_id ON refresh_tokens(user_id) WHERE revoked_at IS NULL;

-- Index for cleanup of expired tokens
CREATE INDEX idx_refresh_tokens_expires_at ON refresh_tokens(expires_at) WHERE revoked_at IS NULL;

-- Index for finding active tokens
CREATE INDEX idx_refresh_tokens_active ON refresh_tokens(revoked_at, expires_at);

-- migrate:down
DROP TABLE IF EXISTS refresh_tokens;

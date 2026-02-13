-- migrate:up
CREATE TABLE IF NOT EXISTS identities (
    id BIGSERIAL PRIMARY KEY,
    uid UUID NOT NULL UNIQUE,
    user_id BIGINT NOT NULL,
    provider VARCHAR(50) NOT NULL,
    provider_id_encrypted TEXT,
    provider_id_lookup_hash TEXT,
    password_hash TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_by BIGINT NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_by BIGINT NOT NULL,
    deleted_at TIMESTAMPTZ,
    deleted_by TEXT,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    UNIQUE (provider, provider_id_lookup_hash)
);

COMMENT ON COLUMN identities.id IS 'Internal primary key';
COMMENT ON COLUMN identities.uid IS 'External UUID identifier';
COMMENT ON COLUMN identities.user_id IS 'Reference to users table';
COMMENT ON COLUMN identities.provider IS 'Authentication provider (local, discord, etc.)';
COMMENT ON COLUMN identities.provider_id_encrypted IS 'Encrypted provider ID';
COMMENT ON COLUMN identities.provider_id_lookup_hash IS 'HMAC hash for provider ID lookups';
COMMENT ON COLUMN identities.password_hash IS 'Password hash (for local auth)';
COMMENT ON COLUMN identities.created_at IS 'Creation timestamp';
COMMENT ON COLUMN identities.created_by IS 'Who created this record';
COMMENT ON COLUMN identities.updated_at IS 'Last update timestamp';
COMMENT ON COLUMN identities.updated_by IS 'Who last updated this record';
COMMENT ON COLUMN identities.deleted_at IS 'Soft delete timestamp';
COMMENT ON COLUMN identities.deleted_by IS 'Who deleted this record';

CREATE INDEX idx_identities_uid ON identities(uid);
CREATE INDEX idx_identities_user_id ON identities(user_id);
CREATE INDEX idx_identities_provider_lookup ON identities(provider, provider_id_lookup_hash);

-- migrate:down
DROP TABLE IF EXISTS identities;

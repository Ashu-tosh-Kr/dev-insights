-- +goose Up
-- Create orgs table (group-scoped)
CREATE TABLE orgs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    external_id VARCHAR(255) NOT NULL,
    data_source VARCHAR(100) NOT NULL,
    group_id BIGINT NOT NULL REFERENCES groups(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    raw_data JSONB,
    metadata JSONB,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(group_id, data_source, external_id)
);

-- Indexes for common query patterns
CREATE INDEX idx_orgs_group_id ON orgs(group_id);
CREATE INDEX idx_orgs_data_source ON orgs(data_source);
CREATE INDEX idx_orgs_name ON orgs(name);
CREATE INDEX idx_orgs_external ON orgs(data_source, external_id);

-- +goose Down
DROP TABLE IF EXISTS orgs;

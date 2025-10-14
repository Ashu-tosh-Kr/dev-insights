-- +goose Up
-- Create projects table (group and org scoped)
CREATE TABLE projects (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    external_id VARCHAR(255) NOT NULL,
    data_source VARCHAR(100) NOT NULL,
    group_id BIGINT NOT NULL REFERENCES groups(id) ON DELETE CASCADE,
    org_id UUID REFERENCES orgs(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    raw_data JSONB,
    metadata JSONB,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(group_id, org_id, data_source, external_id)
);

-- Indexes for common query patterns
CREATE INDEX idx_projects_group_id ON projects(group_id);
CREATE INDEX idx_projects_org_id ON projects(org_id);
CREATE INDEX idx_projects_data_source ON projects(data_source);
CREATE INDEX idx_projects_name ON projects(name);
CREATE INDEX idx_projects_external ON projects(data_source, external_id);

-- +goose Down
DROP TABLE IF EXISTS projects;

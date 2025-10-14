-- +goose Up
-- Create scm_issues table for normalized SCM items (e.g., PRs/issues) keyed by project external id
CREATE TABLE scm_issues (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    external_id VARCHAR(255) NOT NULL,
    data_source VARCHAR(100) NOT NULL,
    group_id BIGINT NOT NULL REFERENCES groups(id) ON DELETE CASCADE,
    project_external_id VARCHAR(255) NOT NULL,
    name TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    raw_data JSONB,
    metadata JSONB,
    UNIQUE (group_id, data_source, project_external_id, external_id)
);

-- Indexes for common query patterns
CREATE INDEX idx_scm_issues_group_ds_proj ON scm_issues(group_id, data_source, project_external_id);
CREATE INDEX idx_scm_issues_external ON scm_issues(data_source, external_id);

-- Trigger to automatically update updated_at
CREATE TRIGGER update_scm_issues_updated_at
BEFORE UPDATE ON scm_issues
FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- +goose Down
DROP TABLE IF EXISTS scm_issues;
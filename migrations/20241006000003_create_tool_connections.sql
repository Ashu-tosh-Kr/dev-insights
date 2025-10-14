-- +goose Up
-- Create tool_connections table (group-scoped; no per-user ownership)
CREATE TABLE tool_connections (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    group_id BIGINT NOT NULL REFERENCES groups(id) ON DELETE CASCADE,
    tool_id VARCHAR(50) NOT NULL,
    config JSONB NOT NULL,
    status VARCHAR(20) DEFAULT 'active',
    last_verified TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(group_id, tool_id)
);

-- Create indexes for better performance
CREATE INDEX idx_tool_connections_group_id ON tool_connections(group_id);
CREATE INDEX idx_tool_connections_tool_id ON tool_connections(tool_id);
CREATE INDEX idx_tool_connections_status ON tool_connections(status);

-- +goose Down
DROP TABLE IF EXISTS tool_connections;
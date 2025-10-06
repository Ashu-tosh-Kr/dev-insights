-- +goose Up
-- Create groups table
CREATE TABLE groups (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    created_by UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Add foreign key constraint to the existing group_id column in users table
ALTER TABLE users ADD CONSTRAINT fk_users_group_id FOREIGN KEY (group_id) REFERENCES groups(id) ON DELETE SET NULL;

-- Create indexes for better performance
CREATE INDEX idx_groups_created_by ON groups(created_by);

-- +goose Down
-- Remove foreign key constraint from users table
ALTER TABLE users DROP CONSTRAINT IF EXISTS fk_users_group_id;

-- Drop groups table
DROP TABLE IF EXISTS groups;
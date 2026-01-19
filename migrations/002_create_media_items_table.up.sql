CREATE TABLE media_items (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    title VARCHAR(500) NOT NULL,
    type VARCHAR(50) NOT NULL,
    external_id VARCHAR(255),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Index for media type filtering
CREATE INDEX idx_media_items_type ON media_items(type);

-- Index for external ID lookups
CREATE INDEX idx_media_items_external_id ON media_items(external_id) WHERE external_id IS NOT NULL;
CREATE TABLE tracking_entries (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    media_id UUID NOT NULL REFERENCES media_items(id) ON DELETE CASCADE,
    status VARCHAR(50) NOT NULL DEFAULT 'not_started',
    start_date DATE,
    end_date DATE,
    rating DECIMAL(2,1) CHECK (rating >= 0 AND rating <= 5),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    UNIQUE(user_id, media_id)
);

-- Index for user dashboard queries
CREATE INDEX idx_tracking_entries_user_id ON tracking_entries(user_id);

-- Index for media item lookups
CREATE INDEX idx_tracking_entries_media_id ON tracking_entries(media_id);

-- Composite index for dashboard filtering
CREATE INDEX idx_tracking_entries_user_status ON tracking_entries(user_id, status);

-- Index for date-based filtering
CREATE INDEX idx_tracking_entries_dates ON tracking_entries(start_date, end_date) WHERE start_date IS NOT NULL OR end_date IS NOT NULL;
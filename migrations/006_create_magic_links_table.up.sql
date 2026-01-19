CREATE TABLE magic_links (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    email VARCHAR(255) NOT NULL,
    token VARCHAR(255) UNIQUE NOT NULL,
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    used BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Index for token lookups
CREATE INDEX idx_magic_links_token ON magic_links(token);

-- Index for email lookups
CREATE INDEX idx_magic_links_email ON magic_links(email);

-- Index for cleanup of expired tokens
CREATE INDEX idx_magic_links_expires_at ON magic_links(expires_at);
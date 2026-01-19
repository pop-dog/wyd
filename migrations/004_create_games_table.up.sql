CREATE TABLE games (
    media_item_id UUID PRIMARY KEY REFERENCES media_items(id) ON DELETE CASCADE,
    developer VARCHAR(255) NOT NULL,
    publisher VARCHAR(255),
    release_date DATE,
    platform VARCHAR(100),
    steam_app_id VARCHAR(50),
    cover_image_url TEXT
);

-- Index for Steam App ID lookups
CREATE INDEX idx_games_steam_app_id ON games(steam_app_id) WHERE steam_app_id IS NOT NULL;
CREATE TABLE books (
    media_item_id UUID PRIMARY KEY REFERENCES media_items(id) ON DELETE CASCADE,
    author VARCHAR(255) NOT NULL,
    isbn VARCHAR(20),
    publication_date DATE,
    publisher VARCHAR(255),
    page_count INTEGER,
    cover_image_url TEXT
);

-- Index for ISBN lookups
CREATE INDEX idx_books_isbn ON books(isbn) WHERE isbn IS NOT NULL;
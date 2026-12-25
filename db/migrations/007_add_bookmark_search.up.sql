-- Store searchable content automatically.
ALTER TABLE bookmarks
ADD COLUMN search_vector TSVECTOR
GENERATED ALWAYS AS (
    setweight(
        to_tsvector('english', COALESCE(title, '')),
        'A'
    )
    ||
    setweight(
        to_tsvector('english', COALESCE(url, '')),
        'B'
    )
) STORED;

-- Make full-text searches efficient.
CREATE INDEX idx_bookmarks_search_vector
ON bookmarks
USING GIN (search_vector);
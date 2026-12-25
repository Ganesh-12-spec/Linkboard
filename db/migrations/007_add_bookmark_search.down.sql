DROP INDEX IF EXISTS idx_bookmarks_search_vector;

ALTER TABLE bookmarks
DROP COLUMN IF EXISTS search_vector;
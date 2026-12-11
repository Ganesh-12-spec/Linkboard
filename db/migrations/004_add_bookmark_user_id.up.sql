
-- Add nullable user_id first to preserve existing bookmarks.
ALTER TABLE bookmarks
ADD COLUMN user_id BIGINT;

-- Assign existing bookmarks to the existing user.
UPDATE bookmarks
SET user_id = 1
WHERE user_id IS NULL;

-- Every bookmark must belong to a user.
ALTER TABLE bookmarks
ALTER COLUMN user_id SET NOT NULL;

-- Ensure the owner exists.
ALTER TABLE bookmarks
ADD CONSTRAINT fk_bookmarks_user
FOREIGN KEY (user_id)
REFERENCES users(id)
ON DELETE CASCADE;

-- Improve queries that filter bookmarks by user.
CREATE INDEX idx_bookmarks_user_id
ON bookmarks(user_id);


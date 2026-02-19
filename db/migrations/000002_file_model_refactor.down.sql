-- Remove type column
ALTER TABLE files DROP COLUMN type;

-- Rename files table back to images
RENAME TABLE files TO images;

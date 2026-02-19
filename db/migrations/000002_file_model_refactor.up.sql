-- Rename images table to files
RENAME TABLE images TO files;

-- Add type column if it doesn't exist
ALTER TABLE files ADD COLUMN type VARCHAR(20) DEFAULT 'image' AFTER id;

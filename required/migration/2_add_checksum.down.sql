DROP INDEX idx_entry_checksum ON entry;
ALTER TABLE entry DROP COLUMN checksum;
ALTER TABLE file DROP COLUMN checksum;

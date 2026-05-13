ALTER TABLE entry
  ADD COLUMN checksum VARCHAR(255) NOT NULL DEFAULT '' AFTER error_details;

ALTER TABLE file
  ADD COLUMN checksum VARCHAR(255) NOT NULL DEFAULT '' AFTER error_details;

CREATE INDEX idx_entry_checksum ON entry (checksum);

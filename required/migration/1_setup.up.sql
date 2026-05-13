CREATE TABLE IF NOT EXISTS file (
  id              BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  created_at      TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at      TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  size            BIGINT NOT NULL DEFAULT 0,
  total_entries   INT NOT NULL DEFAULT 0,
  store_id        VARCHAR(64) NOT NULL,
  error_details   TEXT,
  name            VARCHAR(255) NOT NULL,
  uploaded_by     VARCHAR(255) NOT NULL,
  type            VARCHAR(64) NOT NULL,
  status          VARCHAR(64) NOT NULL,
  path            VARCHAR(512) NOT NULL,
  PRIMARY KEY (id),
  INDEX idx_file_status (status),
  INDEX idx_file_type (type),
  INDEX idx_file_store (store_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS file_status_history (
  id          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  created_at  TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  file_id     BIGINT UNSIGNED NOT NULL,
  from_status VARCHAR(64) NOT NULL,
  to_status   VARCHAR(64) NOT NULL,
  PRIMARY KEY (id),
  INDEX idx_file_status_history_file_id (file_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS entry (
  id                 BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  created_at         TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at         TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  file_id            BIGINT UNSIGNED NOT NULL,
  file_row_number    INT NOT NULL,
  unique_identifier  VARCHAR(255),
  entities_created   VARCHAR(255),
  error_details      TEXT,
  content            JSON NOT NULL,
  status             VARCHAR(64) NOT NULL,
  output             JSON,
  PRIMARY KEY (id),
  INDEX idx_entry_file_id (file_id),
  INDEX idx_entry_status (status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

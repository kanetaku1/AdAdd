ALTER TABLE activity_logs
  ADD COLUMN contact_method VARCHAR(16) NULL AFTER description,
  ADD COLUMN next_contact_date DATE NULL AFTER contact_method,
  ADD COLUMN updated_at DATETIME NULL AFTER created_at,
  ADD COLUMN deleted_at DATETIME NULL AFTER updated_at;

CREATE INDEX idx_activity_logs_deleted_at ON activity_logs (deleted_at);

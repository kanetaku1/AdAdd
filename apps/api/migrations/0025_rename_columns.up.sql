-- Migration 0025: Rename columns to match domain model
-- Renames old column names to new spec-aligned names.
-- FK constraints on activity_logs and company_assignments must be
-- dropped before renaming and re-added afterwards.

-- 1. Drop FK constraints that reference columns being renamed
ALTER TABLE activity_logs DROP FOREIGN KEY fk_activity_logs_company;
ALTER TABLE company_assignments DROP FOREIGN KEY fk_company_assignments_company;

-- 2. Rename columns
-- companies: company_id → company_master_id
ALTER TABLE companies CHANGE COLUMN company_id company_master_id char(36) NOT NULL;

-- confirmed_sponsorships: yearly_company_id → company_id
ALTER TABLE confirmed_sponsorships CHANGE COLUMN yearly_company_id company_id char(36) NOT NULL;

-- company_assignments: yearly_company_id → company_id
ALTER TABLE company_assignments CHANGE COLUMN yearly_company_id company_id char(36) NOT NULL;

-- activity_logs: yearly_company_id → company_id
ALTER TABLE activity_logs CHANGE COLUMN yearly_company_id company_id char(36) NOT NULL;

-- sponsorship_contents: contract_id → confirmed_sponsorship_id
ALTER TABLE sponsorship_contents CHANGE COLUMN contract_id confirmed_sponsorship_id char(36) NOT NULL;

-- payments: contract_id → confirmed_sponsorship_id
ALTER TABLE payments CHANGE COLUMN contract_id confirmed_sponsorship_id char(36) NOT NULL;

-- ad_data_files: contract_menu_id → sponsorship_content_id
ALTER TABLE ad_data_files CHANGE COLUMN contract_menu_id sponsorship_content_id char(36) NOT NULL;

-- ad_data_submissions: contract_menu_id → sponsorship_content_id
ALTER TABLE ad_data_submissions CHANGE COLUMN contract_menu_id sponsorship_content_id char(36) NOT NULL;

-- ad_data_events: contract_menu_id → sponsorship_content_id
ALTER TABLE ad_data_events CHANGE COLUMN contract_menu_id sponsorship_content_id char(36) NOT NULL;

-- ad_data_events: contract_menu_drive_file_id → ad_data_file_id
ALTER TABLE ad_data_events CHANGE COLUMN contract_menu_drive_file_id ad_data_file_id char(36);

-- ad_data_reviews: contract_menu_drive_file_id → ad_data_file_id
ALTER TABLE ad_data_reviews CHANGE COLUMN contract_menu_drive_file_id ad_data_file_id char(36) NOT NULL;

-- 3. Re-add FK constraints with new column names
ALTER TABLE activity_logs
  ADD CONSTRAINT fk_activity_logs_company FOREIGN KEY (company_id) REFERENCES companies (id) ON DELETE RESTRICT;

ALTER TABLE company_assignments
  ADD CONSTRAINT fk_company_assignments_company FOREIGN KEY (company_id) REFERENCES companies (id) ON DELETE RESTRICT;

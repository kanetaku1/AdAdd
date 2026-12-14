-- Phase 8a: Rename tables to match new domain terminology.
-- MySQL RENAME TABLE is atomic and updates FK references automatically.
-- Column names are intentionally kept unchanged in this migration.

-- Step 1: Drop existing FK constraints on tables being renamed.
-- Only drop FKs that actually exist in this database.

-- FK on assignments referencing yearly_companies
ALTER TABLE assignments DROP FOREIGN KEY fk_assignments_yearly_company;
ALTER TABLE assignments DROP FOREIGN KEY fk_assignments_user;

-- FK on activity_logs referencing yearly_companies
ALTER TABLE activity_logs DROP FOREIGN KEY fk_activity_logs_yearly_company;
ALTER TABLE activity_logs DROP FOREIGN KEY fk_activity_logs_user;

-- FK on payments referencing users (confirmed_by)
ALTER TABLE payments DROP FOREIGN KEY fk_payments_confirmed_by;

-- Step 2: Atomic rename of all tables.
RENAME TABLE
  companies TO company_masters,
  yearly_companies TO companies,
  sponsorship_contracts TO confirmed_sponsorships,
  contract_menus TO sponsorship_contents,
  contract_menu_drive_files TO ad_data_files,
  contract_menu_submissions TO ad_data_submissions,
  contract_menu_file_reviews TO ad_data_reviews,
  contract_menu_file_review_items TO ad_data_review_items,
  contract_menu_workflow_events TO ad_data_events,
  assignments TO company_assignments;

-- Step 3: Re-add FK constraints with new table names.

-- company_assignments (was assignments) → companies (was yearly_companies), users
ALTER TABLE company_assignments
  ADD CONSTRAINT fk_company_assignments_company
    FOREIGN KEY (yearly_company_id) REFERENCES companies (id) ON DELETE RESTRICT,
  ADD CONSTRAINT fk_company_assignments_user
    FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE RESTRICT;

-- activity_logs → companies (was yearly_companies), users
ALTER TABLE activity_logs
  ADD CONSTRAINT fk_activity_logs_company
    FOREIGN KEY (yearly_company_id) REFERENCES companies (id) ON DELETE RESTRICT,
  ADD CONSTRAINT fk_activity_logs_user
    FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE RESTRICT;

-- payments → users (confirmed_by)
ALTER TABLE payments
  ADD CONSTRAINT fk_payments_confirmed_by
    FOREIGN KEY (confirmed_by_id) REFERENCES users (id) ON DELETE SET NULL;

ALTER TABLE activity_logs DROP FOREIGN KEY fk_activity_logs_company;
ALTER TABLE company_assignments DROP FOREIGN KEY fk_company_assignments_company;

ALTER TABLE companies CHANGE COLUMN company_master_id company_id char(36) NOT NULL;
ALTER TABLE confirmed_sponsorships CHANGE COLUMN company_id yearly_company_id char(36) NOT NULL;
ALTER TABLE company_assignments CHANGE COLUMN company_id yearly_company_id char(36) NOT NULL;
ALTER TABLE activity_logs CHANGE COLUMN company_id yearly_company_id char(36) NOT NULL;
ALTER TABLE sponsorship_contents CHANGE COLUMN confirmed_sponsorship_id contract_id char(36) NOT NULL;
ALTER TABLE payments CHANGE COLUMN confirmed_sponsorship_id contract_id char(36) NOT NULL;
ALTER TABLE ad_data_files CHANGE COLUMN sponsorship_content_id contract_menu_id char(36) NOT NULL;
ALTER TABLE ad_data_submissions CHANGE COLUMN sponsorship_content_id contract_menu_id char(36) NOT NULL;
ALTER TABLE ad_data_events CHANGE COLUMN sponsorship_content_id contract_menu_id char(36) NOT NULL;
ALTER TABLE ad_data_events CHANGE COLUMN ad_data_file_id contract_menu_drive_file_id char(36);
ALTER TABLE ad_data_reviews CHANGE COLUMN ad_data_file_id contract_menu_drive_file_id char(36) NOT NULL;

ALTER TABLE activity_logs ADD CONSTRAINT fk_activity_logs_company FOREIGN KEY (yearly_company_id) REFERENCES companies (id) ON DELETE RESTRICT;
ALTER TABLE company_assignments ADD CONSTRAINT fk_company_assignments_company FOREIGN KEY (yearly_company_id) REFERENCES companies (id) ON DELETE RESTRICT;

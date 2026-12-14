-- 0022_model_redesign_new_tables.up.sql
-- Phase 1 of the domain model redesign (spec/model.md 2026-12-11).
-- Adds new tables and columns alongside existing ones (backward-compatible).
-- Existing tables are NOT renamed or dropped here.

-- ============================================================
-- 1. SponsorshipMenuMaster — cross-year menu template
-- ============================================================
CREATE TABLE sponsorship_menu_masters (
  id CHAR(36) NOT NULL,
  name VARCHAR(255) NOT NULL,
  default_price DECIMAL(15,2) NOT NULL DEFAULT 0.00,
  requires_submission TINYINT(1) NOT NULL DEFAULT 0,
  max_quantity INT NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at DATETIME NULL,
  PRIMARY KEY (id),
  KEY idx_sponsorship_menu_masters_deleted_at (deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_bin;

-- Add master_menu_id to sponsorship_menus for cross-year tracking.
-- Nullable: existing rows have no master yet; backfill is a later step.
ALTER TABLE sponsorship_menus
  ADD COLUMN master_menu_id CHAR(36) NULL AFTER year_id,
  ADD KEY idx_sponsorship_menus_master (master_menu_id);

-- ============================================================
-- 2. YearlyUser (yearly_users) — year-scoped user snapshot
-- ============================================================
CREATE TABLE yearly_users (
  id CHAR(36) NOT NULL,
  year_id CHAR(36) NOT NULL,
  user_master_id CHAR(36) NOT NULL,
  name VARCHAR(255) NOT NULL,
  email VARCHAR(255) NOT NULL,
  slack_id VARCHAR(255) NULL,
  is_active TINYINT(1) NOT NULL DEFAULT 1,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at DATETIME NULL,
  PRIMARY KEY (id),
  UNIQUE KEY ux_yearly_user_year_master (year_id, user_master_id),
  KEY idx_yearly_users_year (year_id),
  KEY idx_yearly_users_master (user_master_id),
  KEY idx_yearly_users_deleted_at (deleted_at),
  CONSTRAINT fk_yearly_users_year FOREIGN KEY (year_id) REFERENCES years(id),
  CONSTRAINT fk_yearly_users_master FOREIGN KEY (user_master_id) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_bin;

-- Year-scoped user roles (replaces user_roles for year-variable layer).
-- A yearly_user may hold multiple roles; stored as a join table.
CREATE TABLE yearly_user_roles (
  id CHAR(36) NOT NULL,
  yearly_user_id CHAR(36) NOT NULL,
  role_id CHAR(36) NOT NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  UNIQUE KEY ux_yearly_user_role (yearly_user_id, role_id),
  KEY idx_yearly_user_roles_user (yearly_user_id),
  CONSTRAINT fk_yearly_user_roles_user FOREIGN KEY (yearly_user_id) REFERENCES yearly_users(id) ON DELETE CASCADE,
  CONSTRAINT fk_yearly_user_roles_role FOREIGN KEY (role_id) REFERENCES roles(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_bin;

-- ============================================================
-- 3. ProductionDepartment — year master choice
-- ============================================================
CREATE TABLE production_departments (
  id CHAR(36) NOT NULL,
  year_id CHAR(36) NOT NULL,
  name VARCHAR(255) NOT NULL,
  is_active TINYINT(1) NOT NULL DEFAULT 1,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at DATETIME NULL,
  PRIMARY KEY (id),
  UNIQUE KEY ux_production_department_year_name (year_id, name),
  KEY idx_production_departments_year (year_id),
  KEY idx_production_departments_deleted_at (deleted_at),
  CONSTRAINT fk_production_departments_year FOREIGN KEY (year_id) REFERENCES years(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_bin;

-- ============================================================
-- 4. AdDataChecklist — year master choice (review checklist items)
-- ============================================================
CREATE TABLE ad_data_checklists (
  id CHAR(36) NOT NULL,
  year_id CHAR(36) NOT NULL,
  code VARCHAR(64) NOT NULL,
  label VARCHAR(255) NOT NULL,
  description TEXT NULL,
  is_active TINYINT(1) NOT NULL DEFAULT 1,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at DATETIME NULL,
  PRIMARY KEY (id),
  UNIQUE KEY ux_ad_data_checklist_year_code (year_id, code),
  KEY idx_ad_data_checklists_year (year_id),
  KEY idx_ad_data_checklists_deleted_at (deleted_at),
  CONSTRAINT fk_ad_data_checklists_year FOREIGN KEY (year_id) REFERENCES years(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_bin;

-- ============================================================
-- 5. AdData — separated from contract_menus
-- ============================================================
CREATE TABLE ad_data (
  id CHAR(36) NOT NULL,
  contract_menu_id CHAR(36) NOT NULL,
  drive_folder_id VARCHAR(512) NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at DATETIME NULL,
  PRIMARY KEY (id),
  UNIQUE KEY ux_ad_data_contract_menu (contract_menu_id),
  KEY idx_ad_data_deleted_at (deleted_at),
  CONSTRAINT fk_ad_data_contract_menu FOREIGN KEY (contract_menu_id) REFERENCES contract_menus(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_bin;

-- Populate ad_data from existing contract_menus that have drive_folder_id.
INSERT INTO ad_data (id, contract_menu_id, drive_folder_id, created_at, updated_at)
SELECT UUID(), id, drive_folder_id, created_at, updated_at
FROM contract_menus
WHERE drive_folder_id IS NOT NULL
  AND drive_folder_id != ''
  AND deleted_at IS NULL;

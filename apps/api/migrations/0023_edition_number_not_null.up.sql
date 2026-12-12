-- 0023_edition_number_not_null.up.sql
-- Make editionNumber required and unique (spec/model.md#Year).
-- Existing rows without a value get a placeholder derived from their name.

UPDATE years
SET edition_number = CAST(name AS UNSIGNED)
WHERE edition_number IS NULL AND name REGEXP '^[0-9]+$';

UPDATE years
SET edition_number = 0
WHERE edition_number IS NULL;

ALTER TABLE years
  MODIFY COLUMN edition_number INT NOT NULL,
  ADD UNIQUE KEY ux_years_edition_number (edition_number);

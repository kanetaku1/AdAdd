-- Migration 0026: Rename remaining columns to match spec terminology
-- contract_date → confirmed_date (ConfirmedSponsorship)
-- production_type → production_source (SponsorshipContent)

ALTER TABLE confirmed_sponsorships CHANGE COLUMN contract_date confirmed_date date;
ALTER TABLE sponsorship_contents CHANGE COLUMN production_type production_source varchar(32);

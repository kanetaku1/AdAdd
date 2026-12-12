# Master Data

## Purpose

This document lists the master data managed within AdAdd.

Master data is data that is configured and maintained through operations, rather than generated as a byproduct of a single business transaction.

Distinguishing master data from transactional data helps implementers (including AI) understand:

* What must be editable through an admin/management screen.
* What must never be hardcoded.
* What changes rarely, and what changes as part of daily operations.

---

# What Counts as Master Data

A concept is master data if it satisfies at least one of the following:

* It is referenced by many transactional records (e.g. a Sponsorship Menu is referenced by many Sponsorship Contents).
* It is configured by an operator before the season/year starts, not created as a side effect of a sponsorship activity.
* Its definition can change from year to year, but individual instances must remain stable once referenced.

Master data is distinct from:

* **Value Objects / Enumerations** defined at the code level (e.g. `PaymentStatus`), which rarely change and do not need an admin UI.
* **Transactional entities** (e.g. `ConfirmedSponsorship`, `SponsorshipContent`, `Payment`), which are created and updated as business activities occur.

Some enumerations listed below started as fixed value objects but are documented here because they are strong candidates to become operator-managed master data as the system matures.

---

# Master Data List

## Sponsorship Menu

### Definition

The set of sponsorship benefits offered during a specific festival Year (e.g. Pamphlet advertisement, Homepage banner advertisement, Company booth).

### Scope

Per Year. Defined before sponsorship activities begin, referenced throughout the year by Sponsorship Contents.

### Maintained By

Sponsorship Menu Management Team.

### Referenced By

`SponsorshipContent.sponsorshipMenuId`

### Source

See `spec/model.md` → `SponsorshipMenu`, `spec/domain.md` → Sponsorship Menu aggregate.

### Notes

Once a Sponsorship Menu is referenced by a Sponsorship Content, its identity must remain stable for that Year. New Years get their own set of Sponsorship Menus — menus are not shared or mutated across years.

---

## Role

### Definition

The set of permission roles a User can hold: Sponsorship Member, Advisor, Finance Department, Advertisement Manager（広告管理部門）, Administrator. Fixed, seeded master data — 5 codes (`spec/model.md#Role`).

### Scope

Global. Not scoped to a Year.

### Maintained By

System Administrator.

### Referenced By

`User.roles` (attribute, not a separate entity)

### Source

See `spec/model.md` → `Role`, `spec/business.md` → Roles.

---

## Department (Organizational Group)

### Definition

The organizational teams involved in sponsorship operations (Company Management Team, Sponsorship Members, Sponsorship Advisors, Sponsorship Menu Management Team, Advertisement Management Department（広告管理部門）, Finance Department, System Administrator).

### Scope

Global.

### Maintained By

System Administrator.

### Notes

Not a permission axis. Permissions come only from `Role`; Department is organizational affiliation (Issue #126, #127). Where one department's work needs its own permission, that is a Role — the Advertisement Management Department（広告管理部門）has the Role `ADVERTISEMENT_MANAGER`.

Not a dedicated entity yet. If departments and permission roles diverge in the future (e.g. one department needing multiple permission levels), this should be split into its own master table. See `spec/business.md` → Organization.

---

## Company Status

### Definition

The classification of a company's ongoing relationship history with the festival (e.g. Continuing, New, Do Not Contact).

### Scope

Global enumeration, applied per Company.

### Maintained By

Company Management Team.

### Referenced By

`Company.companyStatus`

### Source

See `spec/model.md` → `CompanyStatus`.

---

## Sponsorship Phase

### Definition

The outreach priority ranking (Phase1, Phase2, Phase3) assigned to a Company during the Year preparation period, used to sequence sponsorship outreach. Independent of Company Status.

### Scope

Per Year, applied per Company. Reset/reassigned every Year.

### Maintained By

Company Management Team.

### Referenced By

`Company.phase`

### Source

See `spec/model.md` → `SponsorshipPhase`, `spec/usecase.md` → UC-02.

---

## Sponsorship Progress

### Definition

The stages a Company's sponsorship activity moves through (e.g. Not Contacted, Materials Sent, Sponsorship Confirmed, Invoice Sent, Payment Received, Receipt Sent, Declined, Pending).

### Scope

Global enumeration, applied per Company.

### Maintained By

Company Management Team / Sponsorship Advisors (definition); Sponsorship Members (day-to-day updates).

### Referenced By

`Company.progress`

### Source

See `spec/model.md` → `SponsorshipProgress`, `spec/business.md` → Sponsorship Progress.

---

## Sponsorship Content Status / Production Source

### Definition

The progress states (`Waiting`, `Requested`, `Producing`, `Completed`, `Submitted`) and production methods (`Company`, `Committee`, `Continued`) of a Sponsorship Content, and the production department (year-scoped choice — `ProductionDepartment`).

### Scope

Global enumeration, applied per Sponsorship Content.

### Maintained By

The enumeration values are fixed and are not maintained as editable master data. Per Sponsorship Content, Sponsorship Members select the production source; Advertisement Managers update the status and production department. Administrators are allowed as superusers (`spec/api.md#Authorization Matrix`).

### Referenced By

`SponsorshipContent.status`, `SponsorshipContent.productionSource`, `SponsorshipContent.productionDepartment`

### Notes

The values themselves are fixed. Per Sponsorship Content, `status` and `productionDepartment` are set by the Advertisement Manager Role (and Administrator); `productionSource` is selected by the Sponsorship Member. On the 広告管理 list, `productionSource` is read-only and the Advertisement Manager may assign or change a department only for `COMMITTEE` (`spec/api.md#Authorization Matrix`, `spec/frontend.md#Sponsorship Content List`).

Submission-required menus use `WAITING`, `PROVISIONAL_SUBMITTED`, `MATERIAL_COMPLETED`, `REQUESTED`, `COMPANY_REVIEWING`, and `COMPLETED` according to `productionSource`. `SUBMITTED` is legacy-only. File presence is exposed separately through `isSubmitted` / `fileCount`.

### Source

See `spec/model.md` → `SponsorshipContentStatus`, `ProductionSource`, `ProductionDepartment`.

---

## Payment Status

### Definition

The states a Payment moves through (`Waiting`, `Confirmed`).

### Scope

Global enumeration, applied per Payment.

### Maintained By

Finance Department.

### Referenced By

`Payment.status`

### Source

See `spec/model.md` → `PaymentStatus`.

---

# Design Principle

Master data must be editable by the responsible department without a code change.

Transactional entities should reference master data by ID, never duplicate its attributes.

When a new operationally-managed concept is introduced, first check this document to see if it already exists before adding a new one.

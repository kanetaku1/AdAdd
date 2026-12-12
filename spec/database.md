# Entity Relationship Design

## Purpose

This document defines the relationships between entities in AdAdd.

The ER design represents business relationships and does not describe database implementation details.

---

# ER Overview

```text
                         Year
                          │
        ┌─────────────────┴─────────────────┐
        │                                   │
        ▼                                   ▼
  Company (year-scoped)             SponsorshipMenu
        │                                   │
        │                                   │
        │                              (Menu Master)
        │
        ├───────────────┐
        │               │
        ▼               ▼
CompanyAssignment   ConfirmedSponsorship
        │               │
        │               ├──────────────┐
        │               │              │
        ▼               ▼              ▼
      User        SponsorshipContent  Payment
                        │
                        ├──────────┐
                        ▼          ▼
                SponsorshipMenu   AdData


User
 │
 ├────────────── Department
 │
 ├────────────── Role
 │
 └────────────── AdvisorAssignment
                      │
                      │
                      ▼
                    User
```

---

# Entities

## Year

Represents one festival operation cycle.

Example:

* 2026年度技大祭
* 2027年度技大祭

### Relationships

```text
Year

1 ─── * Company

1 ─── * SponsorshipMenu
```

### Notes

A Year also holds the document issuer information for its invoices and receipts — issuer name, postal code, address, contact email, and bank transfer account (`spec/model.md#Year`). It is data, edited by an Administrator, not a constant in the source code. A new Year copies these values and `edition_number` from the previous Year.

The `edition_number` column (`INT NULL`) stores the festival edition number (回数, e.g. 45 for the 45th festival). It is used in Drive file naming (`spec/domain.md#Drive File Naming`).

The seal image (印影) is not stored in the database. It stays in the source code repository (`apps/web/public/images/43rd_Stamp.png`) by the user's decision on Issue #176 (`spec/domain.md#Document Issuer Information`).

---

# CompanyMaster

Represents permanent company information.

Company information exists independently from festival years.

### Relationships

```text
CompanyMaster

1 ─── * Company (year-scoped)
```

---

# Company (Year-scoped)

Represents a company's participation in a specific festival year.

This is the central business entity of sponsorship activities.

Examples:

* 株式会社A × 2026年度
* 株式会社B × 2027年度

### Relationships

```text
Company

* ─── 1 Year

* ─── 1 CompanyMaster

1 ─── 0..1 CompanyAssignment

1 ─── 0..1 ConfirmedSponsorship

1 ─── * ActivityLog
```

`Company` (year-scoped) stores a per-Year copy of CompanyMaster contact fields (`postal_code`, `address`, `phone_number`, `website`, `contact_person_name`, `contact_email_or_form`, `memo`), populated at insert from `company_masters`. Updating one Company row plus its `company_masters` row must not rewrite other year-scoped Company rows for the same `company_master_id`.

---

# CompanyAssignment

Represents the sponsorship member responsible for a company.

This relationship represents sales responsibility.

### Relationship

```text
Company

1 ─── 0..1 CompanyAssignment

CompanyAssignment

* ─── 1 User
```

### Notes

* A Company has at most one CompanyAssignment: zero before an assignee is decided, one afterward.
* A single sponsorship member may be the assignee for multiple companies.
* Assignment is different from department membership.
* Sponsorship members may belong to any department.

---

# AdvisorAssignment

Represents advisor relationships between sponsorship members.

An advisor is also a sponsorship member.

### Relationship

```text
AdvisorAssignment

advisorUser
      │
      ▼
     User

memberUser
      │
      ▼
     User
```

### Notes

* A Sponsorship Member may have multiple Advisors within the same Year (no upper bound).
* Year + memberId + advisorId must be unique.
* The advisor does not directly own companies; the advisor manages assigned members.

Example:

```text
佐藤（Advisor）

supports

田中
鈴木
高橋
```

The advisor does not directly own companies.

The advisor manages assigned members.

A member may also be supported by more than one advisor at the same time within a Year — this relationship is many-to-many, not one advisor per member.

---

# ConfirmedSponsorship

Represents a company's sponsorship agreement.

A Company has at most one ConfirmedSponsorship (zero before it is created).

### Relationship

```text
Company

1 ─── 0..1 ConfirmedSponsorship
```

### Notes

The ConfirmedSponsorship contains multiple SponsorshipContents.

---

# SponsorshipMenu

Represents a sponsorship menu master for a specific year.

Examples:

* パンフレット広告 1P
* Web掲載
* 企業ブース

### Relationship

```text
Year

1 ─── * SponsorshipMenu
```

---

# SponsorshipContent

Represents a sponsorship menu selected in a ConfirmedSponsorship.

This is the actual confirmed sponsorship item.

Example:

```text
株式会社A

Contract

├── パンフレット広告1P ×1
├── Web掲載 ×2
└── 企業ブース ×1
```

### Relationship

```text
ConfirmedSponsorship

1 ─── * SponsorshipContent


SponsorshipContent

* ─── 1 SponsorshipMenu
```

---

# Payment

Represents sponsorship payment status.

### Relationship

```text
ConfirmedSponsorship

1 ─── 1 Payment
```

### Notes

Payment is confirmed by the Finance Department.

A Payment keeps the billed amount (`amount`, the confirmed sponsorship total) and the received amount (`receivedAmount`) side by side, with `remarks` for the reason of any difference. A split payment is still one Payment row; `receivedAmount` holds the cumulative total (`spec/model.md#Payment`).

---

# Advertisement / Production Data

Advertisement itself is not an independent business entity.

Production-related information belongs to SponsorshipContent.

Examples:

* Google Drive folder
* Production method
* Completion status
* Submission status

are managed by SponsorshipContent.

---

# User

Represents system users.

A user may have:

* department membership
* roles
* sponsorship responsibilities
* advisor responsibilities

### Relationships

```text
User

* ─── 1 Department

* ─── * Role

1 ─── * CompanyAssignment

1 ─── * AdvisorAssignment
```

---

# Department

Represents organizational affiliation.

Example:

* 企業管理部門
* 広告管理部門
* 資料作成部門
* 企業ブース部門

### Relationship

```text
Department

1 ─── * User
```

---

# Role

Represents system permissions.

Fixed set (`spec/model.md#Role`):

* SPONSORSHIP_MEMBER
* ADVISOR
* FINANCE_DEPARTMENT
* ADVERTISEMENT_MANAGER
* ADMINISTRATOR

### Relationship

```text
User

* ─── * Role
```

---

# ActivityLog

Stores business history.

### Relationship

```text
Company

1 ─── * ActivityLog


User

1 ─── * ActivityLog
```

---

# Cardinality Summary

| Entity A            | Relationship | Entity B            |
| ------------------- | ------------ | -------------------- |
| Year                | 1:N          | Company        |
| CompanyMaster       | 1:N          | Company        |
| Year                | 1:N          | SponsorshipMenu       |
| Company       | 1:0..1       | CompanyAssignment     |
| User                | 1:N          | CompanyAssignment     |
| User                | 1:N          | AdvisorAssignment     |
| Company       | 1:0..1       | ConfirmedSponsorship   |
| ConfirmedSponsorship | 1:N          | SponsorshipContent          |
| SponsorshipMenu     | 1:N          | SponsorshipContent          |
| ConfirmedSponsorship | 1:1          | Payment               |
| User                | N:1          | Department            |
| User                | N:N          | Role                  |
| Company       | 1:N          | ActivityLog           |

---

# Design Principles

## Separate Organization and Responsibility

Department represents organizational affiliation.

CompanyAssignment and AdvisorAssignment represent sponsorship activities.

These concepts must not be combined.

---

## Separate Master and Transaction

SponsorshipMenu is master data.

SponsorshipContent is transactional data.

A SponsorshipContent must always reference an existing SponsorshipMenu.

---

## Preserve Historical Data

Past festival years must remain unchanged.

Changes in future sponsorship menus must not affect completed confirmed sponsorships.

---

## Character Set and Collation

Every table uses `utf8mb4` with the binary collation `utf8mb4_0900_bin`.

Company names are Japanese, and similar names can be different companies. Comparison, uniqueness, and search therefore distinguish every character difference:

| Difference | Example | Treated as |
| ---------- | ------- | ---------- |
| Dakuten / handakuten | ビ / ピ | different |
| Kana type | ア / あ | different |
| Full / half width | Ａ / A, ハ / ﾊ | different |
| Letter case | A / a | different |
| Small kana | ヤ / ャ | different |
| Trailing space | `ABC` / `ABC ` | different |

The Japanese-aware collations (`utf8mb4_ja_0900_as_cs`, `_ks`) still treat full and half width as equal, so they are not used.

Consequences:

* `companies.company_name` and `sponsorship_menus (year_id, name)` uniqueness is exact. The same company written two ways (e.g. `株式会社ＡＢＣ` / `株式会社ABC`) becomes two Companies. Notation is normalized by people, before import or entry.
* Name search in the API (e.g. the `companyName` filter on Sponsorship Contents) is case- and width-sensitive.
* Sorting is by code point, not by Japanese reading. Lists that need reading order sort by `companyNameKana` in the frontend.

**Exception: `users.email`** uses `utf8mb4_0900_ai_ci`. Email addresses are case-insensitive, and the email from Google sign-in may differ in case from the registered one.

The database default is also `utf8mb4_0900_bin` (set by `0001_baseline.up.sql`), so tables added later inherit it. Creating a database is covered in `spec/operations.md` and `spec/development.md`.

---

## Referential Integrity

The database itself rejects a row whose reference points to nothing. Every reference column has a foreign key (Issue #175):

| Column | References | ON DELETE |
| ------ | ---------- | --------- |
| `companies.year_id` | `years` | RESTRICT |
| `companies.company_id` | `companies` | RESTRICT |
| `confirmed_sponsorships.company_id` | `companies` | RESTRICT |
| `sponsorship_menus.year_id` | `years` | RESTRICT |
| `sponsorship_contents.contract_id` | `confirmed_sponsorships` | RESTRICT |
| `sponsorship_contents.sponsorship_menu_id` | `sponsorship_menus` | RESTRICT |
| `ad_data_files.sponsorship_content_id` | `sponsorship_contents` | CASCADE |
| `payments.contract_id` | `confirmed_sponsorships` | RESTRICT |
| `payments.confirmed_by_id` | `users` | RESTRICT |
| `assignments.company_id` | `companies` | RESTRICT |
| `assignments.user_id` | `users` | RESTRICT |
| `advisor_assignments.year_id` | `years` | RESTRICT |
| `advisor_assignments.advisor_id` | `users` | RESTRICT |
| `advisor_assignments.member_id` | `users` | RESTRICT |
| `activity_logs.company_id` | `companies` | RESTRICT |
| `activity_logs.user_id` | `users` | RESTRICT |
| `user_roles.user_id` | `users` | RESTRICT |
| `user_roles.role_id` | `roles` | RESTRICT |

Rules:

* **RESTRICT by default.** A row that is referenced cannot be deleted. Past records are kept (Preserve Historical Data), and the API already refuses these deletions with a business error before the database does (e.g. Delete CompanyMaster while it has a year-scoped Company, Delete Sponsorship Menu while a Sponsorship Content uses it).
* **CASCADE only for `ad_data_files`.** A Drive reference has no meaning without its Sponsorship Content, and deleting a Sponsorship Content removes its references with it.
* **ON UPDATE is not set** (RESTRICT). IDs are UUIDs and never change.
* **An optional reference is NULL when unset, never an empty string.** `payments.confirmed_by_id` is NULL while the Payment is `WAITING`. An empty string would point to no User and is rejected.
* **Every foreign key column is indexed**: by its own named index, or as the first column of a UNIQUE key. MySQL needs one to check a foreign key, and the same index serves joins. Indexes added for Issue #175 are named `idx_<table>_<column>`; older ones keep their names (e.g. `idx_yearlycompany_year`).

`confirmed_sponsorships.assignee_id` has no foreign key. A ConfirmedSponsorship has no assignee (`spec/model.md#ConfirmedSponsorship`); the column is a leftover to be removed (Issue #216).

---

## Deletion

A row is either kept or deleted physically. Soft delete (`deleted_at`) is used only where a UNIQUE key cannot conflict with it.

| Table | Deleted by | How |
| ----- | ---------- | --- |
| `years` | never (`spec/domain.md#Year`) | — |
| `users` | never; deactivated with `is_active = false` | — |
| `roles` | never (fixed master data) | — |
| `company_masters` | Delete CompanyMaster, only without a year-scoped Company | physical |
| `companies` (year-scoped) | never | — |
| `confirmed_sponsorships` | never | — |
| `sponsorship_menus` | Delete Sponsorship Menu, only without a Sponsorship Content | physical |
| `sponsorship_contents` | Delete Sponsorship Content | physical |
| `ad_data_files` | Delete Sponsorship Content File / its Sponsorship Content | soft; physical by CASCADE |
| `payments` | removed when the confirmed sponsorship total becomes 0 while `WAITING` | physical |
| `assignments` | clearing the assignee | physical |
| `advisor_assignments` | Delete Advisor Assignment | physical |
| `user_roles` | revoking a Role | physical |
| `activity_logs` | never | — |

Why physical: these tables have UNIQUE keys (`users.email`, `user_roles (user_id, role_id)`, `confirmed_sponsorships.company_id`, `payments.contract_id`, `assignments.company_id`, `advisor_assignments (year_id, member_id, advisor_id)`, `companies.company_name`, `sponsorship_menus (year_id, name)`). A soft-deleted row would keep its value and block creating the same value again (re-granting a Role, a new Payment after the total becomes positive again). The Activity Log keeps the history of what was removed.

The `deleted_at` column still exists on these tables, but the application never sets it. Before a table starts using soft delete, its UNIQUE keys must first be changed to cover only rows that are not deleted, and this section updated.

---

## Concurrent Updates

An update writes only the columns that the request changes. It never reads a whole row and writes every column back.

Why: two requests on the same row at the same time must not undo each other. For example, changing a Company's phase while a confirmed sponsorship is created for it (which sets `progress` to `CONFIRMED`) keeps both changes.

* Two concurrent changes to **different** columns of a row both persist.
* Two concurrent changes to the **same** column: the later write wins. AdAdd has no optimistic locking (version column); at its scale, two members editing the same field at the same moment is rare, and the Activity Log shows both changes.
* A check that must see the current row before writing (e.g. at most one ConfirmedSponsorship per Company) locks the row in its transaction (`SELECT … FOR UPDATE`).

---

## Single Source of Truth

MySQL stores all authoritative business data.

Google Sheets, Forms, and Drive are external services.

# Model

## Purpose

This document defines the conceptual model of AdAdd.

Unlike the domain model, this document describes the entities, attributes, relationships, and constraints that will be implemented in software.

This model is implementation-oriented but independent of any programming language or database.

---

# Data Classification

All entities belong to one of the following categories:

| Category | Description | Examples |
| -------- | ----------- | -------- |
| **Entity Master** | Persists across years. Tracks identity across year boundaries. Suffixed with `Master`. | CompanyMaster, UserMaster, SponsorshipMenuMaster |
| **Fixed Seed** | Never changed through user-facing APIs. | Role |
| **Year Root** | The year itself. Neither master nor year-variable. | Year |
| **Year-variable (Year direct)** | Scoped to a Year. Holds `yearId` directly. | User, SponsorshipMenu, ProductionDepartment, AdDataChecklist, AdvisorAssignment |
| **Year-variable (Company aggregate)** | Scoped to a Year through the Company → Year chain. | Company, CompanyAssignment, ActivityLog, ConfirmedSponsorship, SponsorshipContent, AdData hierarchy, Payment |
| **Year master choices** | Year-scoped editable choice lists. Copied from the previous year. No independent Master entity. | ProductionDepartment, AdDataChecklist |
| **Value object** | No independent ID. Stored as columns on the parent entity. | DocumentIssuer, BankAccount, CompanyContact |

---

# Model Overview

```text
Entity Master
    CompanyMaster
    UserMaster (roles: Role[])
    SponsorshipMenuMaster
    Role (fixed seed)

Year-variable
    Year
    ├── [value] DocumentIssuer
    ├── [value] BankAccount
    ├── User ──→ UserMaster
    ├── SponsorshipMenu ──→ SponsorshipMenuMaster
    ├── ProductionDepartment (year master choice)
    ├── AdDataChecklist (year master choice)
    ├── AdvisorAssignment ──→ User × User
    │
    └── Company ──→ CompanyMaster
          ├── [value] CompanyContact
          ├── CompanyAssignment (0..1) ──→ User
          ├── ActivityLog ──→ User
          └── ConfirmedSponsorship (0..1)
                ├── SponsorshipContent (1..*) ──→ SponsorshipMenu
                │     └── AdData (0..1)
                │           ├── AdDataSubmission ──→ User
                │           │     ├── AdDataFile ──→ User
                │           │     └── AdDataReview (0..1) ──→ User
                │           │           └── AdDataReviewItem ──→ AdDataChecklist
                │           └── AdDataEvent ──→ User
                └── Payment (0..1) ──→ User
```

---

# Entity — Master

## CompanyMaster

Represents a company across all festival years. Year-end finalization writes back the latest contact information from the year-scoped Company.

### Attributes

| Name                  | Type     | Required | Description |
| --------------------- | -------- | -------- | ----------- |
| id                    | UUID     | ✓        | Unique identifier |
| companyName           | string   | ✓        | UNIQUE |
| companyNameKana       | string   |          | |
| postalCode            | string   |          | |
| address               | string   |          | |
| phoneNumber           | string   |          | |
| website               | string   |          | |
| contactPersonName     | string   |          | |
| contactEmailOrForm    | string   |          | |
| firstSponsorshipYear  | string   |          | Pre-AdAdd history preserved |
| memo                  | text     |          | |

`contactPersonName` is stored without honorific (e.g. 様) or job title.

`contactEmailOrForm` holds either the company's contact email address or an inquiry form URL.

`firstSponsorshipYear` preserves the year the company first sponsored, including history that predates AdAdd (see `spec/database.md` → Preserve Historical Data).

`memo` consolidates what the legacy spreadsheet tracked as separate 企業詳細 (company details), 備考 (remarks), and 以前の情報 (previous information) columns.

A CompanyMaster does not store a Slack ID. The Slack ID belongs to the internal Sponsorship Member assigned via `CompanyAssignment`, not to the company — see `User.slackId`.

Write-back rule: CompanyMaster is updated from the year-scoped Company only at year finalization (next year creation). `PATCH /companies/{companyId}` updates the master only and does not write through to existing year-scoped Companies.

---

## UserMaster

Represents a system user across all festival years.

### Attributes

| Name      | Type    | Required | Description |
| --------- | ------- | -------- | ----------- |
| id        | UUID    | ✓        | Unique identifier |
| studentId | string  |          | |
| name      | string  | ✓        | |
| email     | string  | ✓        | UNIQUE |
| slackId   | string  |          | |
| roles     | Role[]  |          | Granted roles (attribute, not a separate entity) |
| isActive  | boolean | ✓        | |

`slackId` is optional (a user may not have linked their Slack account).

`roles` replaces the former `UserRole` join entity. Roles are granted/revoked by an Administrator. A user with no roles is a valid state (pre-registered, before an Administrator grants a Role).

Write-back rule: UserMaster roles and attributes are updated from the year-scoped User only at year finalization.

---

## SponsorshipMenuMaster

Represents a sponsorship menu template that persists across years. Used to track the same menu across year boundaries (e.g. price comparison).

### Attributes

| Name               | Type    | Required | Description |
| ------------------ | ------- | -------- | ----------- |
| id                 | UUID    | ✓        | Unique identifier |
| name               | string  | ✓        | |
| defaultPrice       | decimal | ✓        | |
| requiresSubmission | boolean | ✓        | |
| maxQuantity        | integer |          | Nullable. null = unlimited |

Year-scoped SponsorshipMenu references this via `masterMenuId` for cross-year tracking.

---

## Role

Represents system permissions. Fixed, seeded master data — not user-creatable (see `spec/domain.md#Role` for the canonical set of 5).

### Attributes

| Name | Type   | Required | Description |
| ---- | ------ | -------- | ----------- |
| id   | UUID   | ✓        | |
| code | string | ✓        | UNIQUE. Stable machine-readable identifier |
| name | string | ✓        | Japanese display label |

Codes:

* `SPONSORSHIP_MEMBER`
* `ADVISOR`
* `FINANCE_DEPARTMENT`
* `ADVERTISEMENT_MANAGER` — 広告管理部門
* `ADMINISTRATOR`

Holding none of these is a valid, deliberate state (a pre-registered user before an Administrator grants a Role) — it is the view-only baseline, not an error.

---

# Entity — Year

## Year

Represents one festival year. The root of all year-variable data.

### Attributes

| Name          | Type    | Required | Description |
| ------------- | ------- | -------- | ----------- |
| id            | UUID    | ✓        | Unique identifier |
| name          | string  | ✓        | Calendar year. Example: 2026 |
| editionNumber | integer | ✓        | Festival edition number (回数). UNIQUE |
| startDate     | date    | ✓        | Festival cycle start |
| endDate       | date    | ✓        | Festival cycle end |
| isActive      | boolean | ✓        | Current operating year |

### Display Name Rules

The festival edition number (`editionNumber`) is the primary display axis.

| Context | Format | Example |
| ------- | ------ | ------- |
| Formal (documents) | 第{N}回技大祭（{name}年度） | 第43回技大祭（2026年度） |
| Navigation | 第{N}回（{name}） | 第43回（2026） |
| Short | 第{N}回 | 第43回 |
| Internal / URL | {name} | 2026 |

`editionNumber` is used in invoice/receipt headers and the year selector. Creating a new Year defaults `editionNumber` to the previous Year's value + 1 and `name` to the next calendar year.

### Value Objects

**DocumentIssuer** — Issuer information printed on invoices and receipts.

| Name                 | Type   | Required | Description |
| -------------------- | ------ | -------- | ----------- |
| issuerName           | string |          | Document issuer name |
| issuerPostalCode     | string |          | Issuer postal code |
| issuerAddressLine1   | string |          | Issuer address, first line |
| issuerAddressLine2   | string |          | Issuer address, second line |
| issuerEmail          | string |          | Issuer contact email |

**BankAccount** — Bank transfer destination printed on invoices.

| Name                  | Type   | Required | Description |
| --------------------- | ------ | -------- | ----------- |
| bankName              | string |          | Bank name |
| bankBranchName        | string |          | Branch name |
| bankAccountType       | string |          | Account type (e.g. 普通預金) |
| bankAccountNumber     | string |          | Account number |
| bankAccountHolderName | string |          | Account holder name |

Both value objects are stored as columns on the Year table. They are nullable in storage, but documents cannot be generated while required fields are empty — the UI blocks generation and lists the missing fields (`spec/frontend.md#Invoice and Receipt Documents`):

| Document | Required |
| -------- | -------- |
| Invoice  | `issuerName`, `issuerPostalCode`, `issuerAddressLine1`, `issuerEmail`, `bankName`, `bankBranchName`, `bankAccountType`, `bankAccountNumber`, `bankAccountHolderName` |
| Receipt  | `issuerName`, `issuerPostalCode`, `issuerAddressLine1`, `issuerEmail` |

`issuerAddressLine2` is optional.

The seal image (印影) is not a Year attribute. It stays in the repository as `apps/web/public/images/43rd_Stamp.png`, by the user's decision on Issue #176 (`spec/domain.md#Document Issuer Information`).

Creating a new Year copies DocumentIssuer and BankAccount from the previous Year, and defaults `editionNumber` to `previousYear.editionNumber + 1` and `name` to the next calendar year. The first Year starts with `editionNumber` and `name` entered manually.

`name`, `startDate`, and `endDate` can be corrected by an Administrator while the Year is active. `isActive` changes only when a new Year is created (`spec/domain.md#Active Year and Past Years`).

---

# Entity — Year Direct

## User

Year-scoped snapshot of a UserMaster. All actor references in year-variable entities point to this entity, not to UserMaster.

### Attributes

| Name         | Type    | Required | Description |
| ------------ | ------- | -------- | ----------- |
| id           | UUID    | ✓        | Unique identifier |
| yearId       | UUID    | ✓        | FK → Year |
| userMasterId | UUID    | ✓        | FK → UserMaster |
| name         | string  | ✓        | Snapshot |
| email        | string  | ✓        | Snapshot |
| slackId      | string  |          | Snapshot |
| roles        | Role[]  |          | Snapshot (attribute) |
| isActive     | boolean | ✓        | Year-scoped active status |

Copied from UserMaster at year creation. Editable within the year (e.g. role changes, Slack ID updates via Import). Year-end finalization writes back to UserMaster.

Past-year display shows the user's name and roles as they were during that year.

---

## SponsorshipMenu

Represents one type of sponsorship benefit offered during a festival year. Year-scoped master data, managed independently of any company or contract.

### Attributes

| Name               | Type            | Required | Description |
| ------------------ | --------------- | -------- | ----------- |
| id                 | UUID            | ✓        | Unique identifier |
| yearId             | UUID            | ✓        | FK → Year |
| masterMenuId       | UUID            |          | FK → SponsorshipMenuMaster. For cross-year tracking |
| name               | string          | ✓        | UNIQUE within Year |
| defaultPrice       | decimal         | ✓        | |
| requiresSubmission | boolean         | ✓        | Determines workflow |
| isActive           | boolean         | ✓        | |
| maxQuantity        | integer         |          | Nullable. null = unlimited |

`requiresSubmission` alone determines the SponsorshipContent management workflow (submission/production tracking vs. none).

`isActive = false` means the menu is no longer offered: it cannot be referenced by a newly added SponsorshipContent. Existing SponsorshipContent that reference it are unaffected.

A Year's menus can be copied from the immediately preceding Year on demand. A copy creates a new row with the target `yearId` and sets `masterMenuId` to the same SponsorshipMenuMaster as the source, enabling cross-year tracking.

`maxQuantity` is an optional sponsorship cap. `null` means unlimited. It is a guide, not a hard limit: the API never rejects a SponsorshipContent for exceeding it.

---

## ProductionDepartment

Year-scoped editable choice list for committee departments that produce ad data. Copied from the previous year at year creation. No independent Master entity.

### Attributes

| Name     | Type    | Required | Description |
| -------- | ------- | -------- | ----------- |
| id       | UUID    | ✓        | Unique identifier |
| yearId   | UUID    | ✓        | FK → Year |
| name     | string  | ✓        | Department name (e.g. 資料作成部門) |
| isActive | boolean | ✓        | |

Referenced by `SponsorshipContent.productionDepartmentId` when `productionSource` is `COMMITTEE`.

---

## AdDataChecklist

Year-scoped editable choice list for ad data review checklist items. Copied from the previous year at year creation. No independent Master entity.

### Attributes

| Name        | Type    | Required | Description |
| ----------- | ------- | -------- | ----------- |
| id          | UUID    | ✓        | Unique identifier |
| yearId      | UUID    | ✓        | FK → Year |
| code        | string  | ✓        | Item code (e.g. TEXT_OUTLINED) |
| label       | string  | ✓        | Display name |
| description | string  |          | Explanation |
| isActive    | boolean | ✓        | |

Referenced by `AdDataReviewItem.checklistId`. The label is snapshotted at review time so later edits do not rewrite history.

---

## AdvisorAssignment

Represents the supervision relationship between an Advisor and a Sponsorship Member.

An Advisor is assigned to a Member, not to a Company. A Sponsorship Member may have multiple Advisors within the same Year (no upper bound); this is independent of `CompanyAssignment`.

### Attributes

| Name       | Type     | Required | Description |
| ---------- | -------- | -------- | ----------- |
| id         | UUID     | ✓        | Unique identifier |
| yearId     | UUID     | ✓        | FK → Year |
| advisorId  | UUID     | ✓        | FK → User (year-scoped) |
| memberId   | UUID     | ✓        | FK → User (year-scoped) |
| assignedAt | datetime | ✓        | |

UNIQUE(yearId, advisorId, memberId).

---

# Entity — Company Aggregate

## Company

Represents one company's activity during one festival year. Year-scoped copy of CompanyMaster.

This is the central model of AdAdd.

### Attributes

| Name            | Type     | Required | Description |
| --------------- | -------- | -------- | ----------- |
| id              | UUID     | ✓        | Unique identifier |
| yearId          | UUID     | ✓        | FK → Year |
| companyMasterId | UUID     | ✓        | FK → CompanyMaster |
| companyStatus   | enum     | ✓        | CompanyStatus |
| phase           | enum     | ✓        | SponsorshipPhase |
| progress        | enum     | ✓        | SponsorshipProgress |
| notes           | text     |          | |

### Value Object: CompanyContact

Per-year working copy of the company's contact information, taken from CompanyMaster when the Company is created.

| Name               | Type   | Required | Description |
| ------------------ | ------ | -------- | ----------- |
| postalCode         | string |          | |
| address            | string |          | |
| phoneNumber        | string |          | |
| website            | string |          | |
| contactPersonName  | string |          | |
| contactEmailOrForm | string |          | |
| memo               | text   |          | |

Stored as columns on the Company table. Editing CompanyContact updates only this year's Company. CompanyMaster is updated only at year finalization.

`companyStatus` (Continuing / New / DoNotContact) reflects the company's sponsorship history, independent of `phase`.

`phase` (Phase1 – Phase4) is the outreach priority ranking set by a Sponsorship Member during the Year preparation period. It must never be confused with `companyStatus`.

`companyName` / `companyNameKana` / `firstSponsorshipYear` stay on CompanyMaster (identity / pre-AdAdd history). `notes` is unused in the UI; handover text is `memo`.

Company does not reference an Advisor. Advisors are assigned to Sponsorship Members via `AdvisorAssignment`.

---

## CompanyAssignment

Represents the Sponsorship Member responsible for a Company.

A Company has at most one CompanyAssignment (0..1). A single Sponsorship Member may be assigned to multiple Companies.

### Attributes

| Name       | Type     | Required | Description |
| ---------- | -------- | -------- | ----------- |
| id         | UUID     | ✓        | Unique identifier |
| companyId  | UUID     | ✓        | FK → Company. UNIQUE |
| userId     | UUID     | ✓        | FK → User (year-scoped) |
| assignedAt | datetime | ✓        | |

---

## ActivityLog

Stores business history. User-facing name: **活動記録** (`spec/domain.md#Activity Log`).

### Attributes

| Name            | Type              | Required | Description |
| --------------- | ----------------- | -------- | ----------- |
| id              | UUID              | ✓        | |
| companyId       | UUID              | ✓        | FK → Company |
| userId          | UUID              | ✓        | FK → User (year-scoped) |
| eventType       | string            | ✓        | ActivityEventType |
| message         | text              | ✓        | Japanese business language |
| contactMethod   | string (nullable) |          | `EMAIL` / `PHONE` / `VISIT` / `OTHER`. Non-null only when `eventType = MANUAL_NOTE` |
| nextContactDate | date (nullable)   |          | Optional follow-up date. Non-null only when `eventType = MANUAL_NOTE` |
| createdAt       | datetime          | ✓        | Displayed in JST |
| updatedAt       | datetime (nullable) |        | Set only when a `MANUAL_NOTE` is edited |

System-generated entries are append-only and immutable. `MANUAL_NOTE` entries may be updated or soft-deleted by the user who created them (`userId`). Soft-deleted manual notes are excluded from the list API.

---

# Entity — Confirmed Sponsorship

## ConfirmedSponsorship

Represents one sponsorship agreement. Created only once an agreement is actually reached.

### Attributes

| Name          | Type     | Required | Description |
| ------------- | -------- | -------- | ----------- |
| id            | UUID     | ✓        | Unique identifier |
| companyId     | UUID     | ✓        | FK → Company. UNIQUE |
| confirmedDate | date     |          | Date the agreement was reached |
| totalAmount   | decimal  | ✓        | Server-computed: sum of quantity × unitPrice across SponsorshipContent |
| remarks       | text     |          | Goods received description goes here |

A ConfirmedSponsorship has no assignee attribute. The assignee is the Company's current `CompanyAssignment`, read at display time.

A Company has at most one ConfirmedSponsorship (0..1) — zero before it is created, one afterward.

A ConfirmedSponsorship is always created together with at least one SponsorshipContent, in one transaction. `totalAmount` is maintained only by the server, recalculated every time a SponsorshipContent is added, updated, or removed.

Creating a ConfirmedSponsorship sets `Company.progress` to `Confirmed` automatically. A `Payment` is created separately when registered for a ConfirmedSponsorship whose `totalAmount > 0`; a goods-sponsorship-only ConfirmedSponsorship (`totalAmount = 0`) gets no `Payment`.

---

## SponsorshipContent

Represents one Sponsorship Menu that a company has actually contracted for. The contract core data, separated from ad data management.

### Attributes

| Name                     | Type            | Required | Description |
| ------------------------ | --------------- | -------- | ----------- |
| id                       | UUID            | ✓        | Unique identifier |
| confirmedSponsorshipId   | UUID            | ✓        | FK → ConfirmedSponsorship |
| sponsorshipMenuId        | UUID            | ✓        | FK → SponsorshipMenu |
| quantity                 | integer         | ✓        | Default 1 |
| unitPrice                | decimal         | ✓        | Defaults from SponsorshipMenu.defaultPrice |
| isGoodsSponsorship       | boolean         | ✓        | Per-sponsorship-content flag for 物品協賛 |
| productionSource         | enum (nullable) |          | ProductionSource. null when requiresSubmission = false |
| productionDepartmentId   | UUID (nullable) |          | FK → ProductionDepartment. Non-null only when productionSource = COMMITTEE |
| status                   | enum            | ✓        | SponsorshipContentStatus |
| remarks                  | text            |          | |

SponsorshipContent does not have its own assignee. Like its ConfirmedSponsorship, it is handled by the Company's `CompanyAssignment`.

`quantity`, `unitPrice`, `isGoodsSponsorship`, and `productionSource` remain editable after creation, each recalculating `totalAmount`.

`productionDepartmentId` is `null` until assigned, and always `null` when `productionSource` is not `COMMITTEE`. When `productionSource` changes away from `COMMITTEE`, the server clears `productionDepartmentId`.

`status` is changed only by the Advertisement Manager Role and Administrator.

A new SponsorshipContent starts with `status = WAITING`, including `productionSource = CONTINUED`.

`isGoodsSponsorship` marks this SponsorshipContent as a free return for goods sponsorship — `unitPrice` is conventionally `0` when this is true. The goods received are recorded in `ConfirmedSponsorship.remarks`.

---

# Entity — Ad Data Management

## AdData

Manages the ad data (広告データ) for one SponsorshipContent. Separated from SponsorshipContent to isolate Drive/submission/review concerns.

### Attributes

| Name                 | Type   | Required | Description |
| -------------------- | ------ | -------- | ----------- |
| id                   | UUID   | ✓        | Unique identifier |
| sponsorshipContentId | UUID   | ✓        | FK → SponsorshipContent. UNIQUE |
| driveFolderId        | string |          | Google Drive folder ID |

A SponsorshipContent has at most one AdData (0..1). Created when submission management is needed (SponsorshipMenu.requiresSubmission = true).

---

## AdDataSubmission

Groups the files uploaded in one submission.

### Attributes

| Name          | Type     | Required | Description |
| ------------- | -------- | -------- | ----------- |
| id            | UUID     | ✓        | Unique identifier |
| adDataId      | UUID     | ✓        | FK → AdData |
| kind          | string   | ✓        | Submission kind |
| sequence      | integer  | ✓        | Sequence number within AdData |
| submittedById | UUID     |          | FK → User (year-scoped) |
| submittedAt   | datetime | ✓        | |

A DRAFT submission is promoted to completion on review approval (no separate FINAL_DATA kind needed).

The highest undeleted sequence is the current submission.

---

## AdDataFile

Represents one Google Drive file reference attached to a submission. Google Drive stores the file body; AdAdd stores only metadata and reference.

### Attributes

| Name          | Type     | Required | Description |
| ------------- | -------- | -------- | ----------- |
| id            | UUID     | ✓        | Unique identifier |
| submissionId  | UUID     | ✓        | FK → AdDataSubmission |
| uploadedById  | UUID     |          | FK → User (year-scoped). Nullable for legacy rows |
| driveFileId   | string   |          | Immutable Google Drive file identifier |
| driveUrl      | string   | ✓        | |
| driveFileName | string   | ✓        | |

Soft-deleted rows are excluded from submission state and API lists.

---

## AdDataReview

Stores the review of one submission (submission-level, not file-level).

### Attributes

| Name         | Type     | Required | Description |
| ------------ | -------- | -------- | ----------- |
| id           | UUID     | ✓        | Unique identifier |
| submissionId | UUID     | ✓        | FK → AdDataSubmission |
| reviewerId   | UUID     |          | FK → User (year-scoped) |
| result       | string   | ✓        | Review result |
| reviewedAt   | datetime | ✓        | |
| reviewNote   | string   |          | Trimmed, max 2000 chars. Non-empty note = CHANGES_REQUESTED |

An AdDataSubmission has at most one AdDataReview (0..1).

A non-empty `reviewNote` represents an additional problem and makes the submission `CHANGES_REQUESTED` even when every checklist item passes.

---

## AdDataReviewItem

Stores one checklist item result within a review.

### Attributes

| Name        | Type   | Required | Description |
| ----------- | ------ | -------- | ----------- |
| id          | UUID   | ✓        | Unique identifier |
| reviewId    | UUID   | ✓        | FK → AdDataReview |
| checklistId | UUID   | ✓        | FK → AdDataChecklist (year master) |
| label       | string | ✓        | Snapshot of checklist label at review time |
| result      | string | ✓        | `PASS`, `FAIL`, or `NOT_APPLICABLE` |

The `label` snapshot ensures later checklist edits do not rewrite history. Only `FAIL` requests changes; `PASS` and `NOT_APPLICABLE` satisfy completion.

---

## AdDataEvent

Append-only audit history for ad data operations.

### Attributes

| Name         | Type            | Required | Description |
| ------------ | --------------- | -------- | ----------- |
| id           | UUID            | ✓        | Unique identifier |
| adDataId     | UUID            | ✓        | FK → AdData |
| submissionId | UUID            |          | FK → AdDataSubmission (nullable) |
| fileId       | UUID            |          | FK → AdDataFile (nullable) |
| eventType    | string          | ✓        | |
| actorId      | UUID            |          | FK → User (year-scoped) |
| details      | JSON            |          | |
| createdAt    | datetime        | ✓        | |

Records upload, review, changes requested, Slack delivery result, manual status change, and completion. Review event details snapshot the failed item labels and `reviewNote`.

---

# Entity — Payment

## Payment

Represents payment information for a confirmed sponsorship's amount.

### Attributes

| Name                   | Type              | Required | Description |
| ---------------------- | ----------------- | -------- | ----------- |
| id                     | UUID              | ✓        | Unique identifier |
| confirmedSponsorshipId | UUID              | ✓        | FK → ConfirmedSponsorship. UNIQUE |
| amount                 | decimal           | ✓        | Billed amount (請求額) |
| receivedAmount         | decimal (nullable)|          | Received amount (実入金額) |
| remarks                | text              |          | Reason for difference |
| status                 | enum              | ✓        | PaymentStatus |
| confirmedAt            | datetime (nullable)|         | Payment confirmation date |
| confirmedById          | UUID (nullable)   |          | FK → User (year-scoped) |

`amount` is the billed amount: the ConfirmedSponsorship total that was invoiced. `receivedAmount` is what the Finance Department has actually seen arrive. `null` means nothing has been recorded yet. The difference is computed for display, not stored.

A ConfirmedSponsorship has at most one Payment (0..1). A split/installment payment is still one Payment; each transfer overwrites `receivedAmount` with the cumulative total.

Rules:

* **Required to confirm.** A Payment cannot move to `Confirmed` while `receivedAmount` is `null`. The confirmation input defaults to `amount`.
* **Editable after confirmation.** `receivedAmount` and `remarks` can be changed while `Confirmed`.
* **Kept on revert.** Moving back to `Waiting` keeps `receivedAmount` (only `confirmedAt`/`confirmedById` are cleared).
* **Recorded.** Every change of `receivedAmount` or `remarks` is recorded in ActivityLog as `PAYMENT_DETAILS_UPDATED`.
* **Printed on the receipt.** A `Confirmed` Payment receipt uses `receivedAmount` as its amount.

Payment updates are allowed only while the Payment belongs to the active Year. A past-Year Payment is read-only.

A Waiting Payment's `amount` is kept in sync with the parent `ConfirmedSponsorship.totalAmount`. Any SponsorshipContent add/update/delete recalculates the total and updates the Waiting Payment amount. When the new total is `0`, the Waiting Payment is deleted (with a `PAYMENT_REMOVED` ActivityLog entry) — unless `receivedAmount` is already set, in which case the change is rejected.

Once `Confirmed`, `amount` is fixed. A SponsorshipContent change that would alter the total must be rejected while the Payment remains Confirmed. To change the amount, the Payment must first be moved back to `Waiting`.

The Company's `progress` always matches Payment `status`:

* `status` → `Confirmed`: `progress` → `PaymentReceived`, unless already `ReceiptSent`.
* `status` → `Waiting` from `Confirmed`: if `progress` is `PaymentReceived` or `ReceiptSent`, it becomes `Confirmed`; other values kept.

---

# Enumerations

## CompanyStatus

The company's relationship history with the festival. Applies to `Company.companyStatus`.

* Continuing
* New
* DoNotContact

---

## SponsorshipPhase

Outreach priority ranking for a Company within the current Year. Applies to `Company.phase`. Independent of `CompanyStatus`.

* Phase1 (highest priority)
* Phase2
* Phase3
* Phase4 (lowest priority)

API / storage codes: `PHASE_1` – `PHASE_4`.

---

## SponsorshipProgress

Applies to `Company.progress`.

* NotContacted
* MaterialsSent
* Confirmed
* InvoiceSent
* PaymentReceived
* ReceiptSent
* Declined
* Pending

API / storage codes: `NOT_CONTACTED`, `MATERIALS_SENT`, `CONFIRMED`, `INVOICE_SENT`, `PAYMENT_RECEIVED`, `RECEIPT_SENT`, `DECLINED`, `PENDING`.

---

## ProductionSource

Applies to `SponsorshipContent.productionSource`. Only when the referenced SponsorshipMenu has `requiresSubmission = true`. `null` when `requiresSubmission = false`.

* Company — 企業. Company submits a finished product (完成品).
* Committee — 委員. Company submits raw material (素材) for the committee to produce from. The producing department is held in `SponsorshipContent.productionDepartmentId`.
* Continued — 継続. The ad data from a previous Year is continued. Its production is already complete, so it has no producing department.

API / storage codes: `COMPANY`, `COMMITTEE`, `CONTINUED`.

---

## SponsorshipContentStatus

Applies to `SponsorshipContent.status`.

* Waiting
* ProvisionalSubmitted
* MaterialCompleted
* Requested
* CompanyReviewing
* Producing
* Completed
* Submitted (deprecated, read-compatible legacy value)

`PROVISIONAL_SUBMITTED` is set by an upload that requires review. `MATERIAL_COMPLETED` is set when every file in the current `COMMITTEE` material submission passes review. `REQUESTED` and `COMPANY_REVIEWING` are manual states for `COMMITTEE`. `COMPANY` and `CONTINUED` become `COMPLETED` when every current file passes review. `SUBMITTED` and `PRODUCING` are obsolete read-compatible values.

---

## PaymentStatus

Applies to `Payment.status`.

* Waiting
* Confirmed

---

# Relationships

## Year

```
Year
  1 ──── * User
  1 ──── * SponsorshipMenu
  1 ──── * ProductionDepartment
  1 ──── * AdDataChecklist
  1 ──── * AdvisorAssignment
  1 ──── * Company
```

## CompanyMaster

```
CompanyMaster
  1 ──── * Company (across years)
```

## UserMaster

```
UserMaster
  1 ──── * User (across years)
```

## SponsorshipMenuMaster

```
SponsorshipMenuMaster
  1 ──── * SponsorshipMenu (across years)
```

## User (year-scoped)

```
User
  1 ──── * CompanyAssignment
  1 ──── * ActivityLog
  1 ──── * AdvisorAssignment (as Advisor)
  1 ──── * AdvisorAssignment (as Member)
  1 ──── * AdDataSubmission (as submitter)
  1 ──── * AdDataFile (as uploader)
  1 ──── * AdDataReview (as reviewer)
  1 ──── * AdDataEvent (as actor)
  0..1 ── * Payment (as confirmer)
```

## Company

```
Company
  1 ──── 0..1 CompanyAssignment
  1 ──── *    ActivityLog
  1 ──── 0..1 ConfirmedSponsorship
```

## ConfirmedSponsorship

```
ConfirmedSponsorship
  1 ──── 1..* SponsorshipContent
  1 ──── 0..1 Payment
```

## SponsorshipContent

```
SponsorshipContent
  * ────  1   SponsorshipMenu
  * ────  0..1 ProductionDepartment
  1 ──── 0..1 AdData
```

## AdData

```
AdData
  1 ──── * AdDataSubmission
  1 ──── * AdDataEvent
```

## AdDataSubmission

```
AdDataSubmission
  1 ──── * AdDataFile
  1 ──── 0..1 AdDataReview
```

## AdDataReview

```
AdDataReview
  1 ──── * AdDataReviewItem
```

## AdDataReviewItem

```
AdDataReviewItem
  * ──── 1 AdDataChecklist
```

---

# Constraints

## CompanyMaster

* Company name must be unique.

---

## Company

* One CompanyMaster can appear only once in the same Year.
* companyMasterId + yearId must be unique.
* `progress` cannot be set to `Confirmed` while the Company has no ConfirmedSponsorship.
* `progress` cannot be set to a pre-contract stage (`NotContacted`, `MaterialsSent`, `Declined`, `Pending`) while a ConfirmedSponsorship exists. `InvoiceSent` is allowed.
* `progress` cannot be set to `PaymentReceived` unless the Payment is `Confirmed`, and cannot be set to `ReceiptSent` when there is no ConfirmedSponsorship or while the Payment is not `Confirmed`.

---

## CompanyAssignment

* A Company has at most one CompanyAssignment — `companyId` is unique.

---

## AdvisorAssignment

* A Sponsorship Member may have multiple Advisors within the same Year (no upper bound).
* yearId + memberId + advisorId must be unique.
* A Company must never store a direct reference to an Advisor.

---

## ConfirmedSponsorship

* Every ConfirmedSponsorship belongs to one Company.
* A Company has at most one ConfirmedSponsorship — `companyId` is unique.
* A ConfirmedSponsorship stores no assignee; the assignee is the Company's `CompanyAssignment`.
* A ConfirmedSponsorship may exist while the Company has no `CompanyAssignment`.

---

## SponsorshipMenu

* Every SponsorshipMenu belongs to one Year.
* Name must be unique within the same Year.

---

## SponsorshipContent

* Every SponsorshipContent belongs to one ConfirmedSponsorship.
* Every SponsorshipContent references exactly one SponsorshipMenu.
* `sponsorshipMenuId` must belong to the same Year as the ConfirmedSponsorship's Company.
* A newly added SponsorshipContent must reference a SponsorshipMenu with `isActive = true`.
* `productionDepartmentId` is non-null only when `productionSource` is `COMMITTEE`.

---

## AdDataFile

* Every file reference belongs to exactly one AdDataSubmission.
* File bodies remain in Google Drive; AdAdd never stores them.
* Soft-deleted references do not count as submitted material.

---

## AdDataReview

* An AdDataSubmission has at most one AdDataReview.

---

## Payment

* Every Payment belongs to one ConfirmedSponsorship.
* A ConfirmedSponsorship has at most one Payment — `confirmedSponsorshipId` is unique.
* A Waiting Payment's `amount` must equal its ConfirmedSponsorship's `totalAmount`.
* A ConfirmedSponsorship with `totalAmount = 0` has no Payment.
* `receivedAmount` is never synchronized from the ConfirmedSponsorship; only the Finance Department (or Administrator) sets it.
* A Confirmed Payment's `amount` must not be silently changed by SponsorshipContent edits.

---

# Business Invariants

* A CompanyMaster never belongs directly to a Year.
* Sponsorship progress belongs to a Company (year-scoped).
* SponsorshipContent always belongs to a ConfirmedSponsorship.
* Every SponsorshipContent references exactly one SponsorshipMenu.
* SponsorshipMenus are year-scoped master data and never belong to a specific Company or ConfirmedSponsorship.
* Payments always belong to a ConfirmedSponsorship.
* System-generated ActivityLog entries are append-only and immutable.
* MySQL is the only authoritative data source.
* An Advisor is assigned to Sponsorship Members, never directly to a Company.
* The assignee of a ConfirmedSponsorship and its SponsorshipContent is the Company's CompanyAssignment; neither stores one of its own.
* A UserMaster must be pre-registered (by email, by an Administrator) before they can authenticate — there is no self-service signup.
* Roles are granted by an Administrator through UserMaster.roles; a user is never able to grant themselves a Role.
* Entity deletion is Administrator-only across the system. Deleting an AdDataFile reference is a material-management operation, not entity-master deletion.
* All actor references in year-variable entities (userId, submittedById, reviewerId, actorId, confirmedById, etc.) point to the year-scoped User, not to UserMaster.
* Year-scoped data is copied from masters (or previous year) at year creation and written back at year finalization.
* System-generated ActivityLog entries are created only by the system, and only when a value actually changes. `MANUAL_NOTE` entries are created by users to record interactions outside AdAdd (`spec/domain.md#Activity Log → Manual Note`). The recorded operations are listed in `spec/domain.md#Activity Log`.

---

# Future Extensions

The model is designed to support future features without changing the core structure.

Possible extensions include:

* Printing schedules
* Email synchronization
* Accounting integration
* Automatic address/postal code validation

These extensions should reference existing entities rather than introducing duplicate business concepts.

---

# Implementation Status (2026-12-12)

This section tracks alignment between this specification and the current implementation (`refactor/model-redesign-2026` branch).

## Completed

| Area | Status |
| ---- | ------ |
| DB table renames (migration 0024) | 9 tables renamed to match spec naming |
| Go struct renames | All domain structs renamed (CompanyMaster, Company, ConfirmedSponsorship, SponsorshipContent, AdData*, etc.) |
| New tables (migration 0022) | sponsorship_menu_masters, yearly_users, yearly_user_roles, production_departments, ad_data_checklists, ad_data |
| New entity CRUD APIs | SponsorshipMenuMaster, YearlyUser, ProductionDepartment, AdDataChecklist |
| CompanyMaster API path | `/company-masters` (master entity) |
| SponsorshipMenu.masterMenuId | Column and model field added |
| PastYearWriteGuard | Covers all new year-scoped entities |
| API path renames | `/yearly-companies` → `/companies`, `/contracts` → `/confirmed-sponsorships`, `/contract-menus` → `/sponsorship-contents` |
| JSON field rename | `yearlyCompanyId` → `companyId` on all DTOs |
| Frontend type renames | `YearlyCompany` → `Company`, `ContractMenu` → `SponsorshipContent`, route/file renames |
| CompanyStatus rename | `DORMANT` → `DO_NOT_CONTACT` (連絡NG) across backend, frontend, and spec |

## Pending (future phases)

| Area | Detail |
| ---- | ------ |
| DB column renames | `yearly_company_id` → `company_id`, `contract_id` → `confirmed_sponsorship_id`, `contract_menu_id` → `sponsorship_content_id`. GORM column tags bridge the gap. |
| AdData indirection | AdDataSubmission/File/Event still FK to SponsorshipContent directly; spec requires FK → AdData |
| JSON field renames | `contractId` → `confirmedSponsorshipId`, `contractDate` → `confirmedDate`, `productionType` → `productionSource` |
| ProductionDepartment FK | SponsorshipContent.productionDepartment stores a string name; spec requires UUID FK → ProductionDepartment |
| UserMaster Go struct rename | Go `User` struct serves as UserMaster; not yet renamed to avoid auth layer disruption |
| ActivityLog fields | `contactMethod` and `nextContactDate` not yet added |

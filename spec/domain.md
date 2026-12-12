# Domain Model

## Purpose

This document defines the business domain of AdAdd.

The domain model represents business concepts rather than database tables or API resources.

All implementations should follow this model.

---

# Domain Overview

The sponsorship business is centered around the **Company** (year-scoped).

AdAdd manages sponsorship data across festival years. Every entity falls into one of two categories — **master data** or **year-variable data** — and the boundary between them is the foundation of the domain model.

```text
Master Data（マスタ）                     Year-Variable Data（年度可変）
─────────────────────                     ──────────────────────────────
CompanyMaster          ──copy──→          Company
UserMaster             ──copy──→          User
SponsorshipMenuMaster  ──copy──→          SponsorshipMenu
Role (fixed seed)                         │
                                          Year
                                          ├── Company
                                          │     ├── ConfirmedSponsorship
                                          │     │     ├── SponsorshipContent ──→ SponsorshipMenu
                                          │     │     │     └── AdData
                                          │     │     │           └── AdDataFile, AdDataSubmission, ...
                                          │     │     └── Payment
                                          │     ├── CompanyAssignment (0..1) ──→ User
                                          │     └── ActivityLog ──→ User
                                          ├── User
                                          ├── SponsorshipMenu
                                          ├── ProductionDepartment (year master choice)
                                          ├── AdDataChecklist (year master choice)
                                          └── AdvisorAssignment ──→ User × User
```

A Sponsorship Menu is the yearly master definition of what can be sponsored (e.g. Pamphlet advertisement, Homepage banner advertisement, Company booth). A SponsorshipContent is the concrete instance a company actually contracted for, carrying its own progress, assignee, and Drive folder. A SponsorshipContent may be a goods-sponsorship return (`isGoodsSponsorship`) rather than a paid item — see SponsorshipContent → Goods Sponsorship below.

---

# Data Classification

## Master Data（マスタ）

Master data is the **reference source** that persists across festival years. It represents the latest confirmed state of each entity. Master data is copied into year-variable data at year creation; it is written back from year-variable data at year finalization.

| Entity | Description |
| ------ | ----------- |
| CompanyMaster | The latest confirmed company information (name, contact, etc.) |
| UserMaster | The latest user information (name, email, studentId, slackId, roles) |
| SponsorshipMenuMaster | The template for sponsorship menu definitions (name, defaultPrice, requiresSubmission, etc.) |
| Role | Fixed permission definitions (5 canonical codes). Seed data, never user-created |

Master data is editable at any time, independent of the active year.

## Year-Variable Data（年度可変）

Year-variable data is **created by copying from master data** (or from the previous year's data) at year creation. It is modified freely during the year. Once the year is finalized (by creating the next year), it becomes **read-only**.

| Entity | Copy source |
| ------ | ----------- |
| Company | CompanyMaster (contact fields are a per-year working copy) |
| User | UserMaster (name, slackId, roles are a per-year snapshot) |
| SponsorshipMenu | SponsorshipMenuMaster (name, defaultPrice, etc. are copied and may be adjusted for the year) |
| ProductionDepartment | Previous year's ProductionDepartment (year master choice, no independent master) |
| AdDataChecklist | Previous year's AdDataChecklist (year master choice, no independent master) |

Year-variable data that is created during the year (not copied from master):

| Entity | Belongs to |
| ------ | ---------- |
| ConfirmedSponsorship | Company |
| SponsorshipContent | ConfirmedSponsorship |
| AdData | SponsorshipContent |
| AdDataSubmission | AdData |
| AdDataFile | AdDataSubmission |
| AdDataReview | AdDataSubmission |
| AdDataReviewItem | AdDataReview |
| AdDataEvent | AdData |
| Payment | ConfirmedSponsorship |
| CompanyAssignment | Company, references User |
| ActivityLog | Company, references User |
| AdvisorAssignment | Year, references User × User |

## Copy and Write-back

The relationship between master data and year-variable data follows a **copy-on-creation, write-back-on-finalization** pattern:

1. **Year creation** — master data is copied into the new year's variable data. The copy is independent; changes to master data do not propagate to existing year-variable data, and vice versa.
2. **Year operation** — year-variable data is modified freely. Master data is not updated.
3. **Year finalization** (triggered by creating the next year) — year-variable data is written back to master data, so that master data reflects the latest confirmed state.

This means:
- During the year, editing a Company's contact does **not** update CompanyMaster. CompanyMaster is updated only at year finalization.
- During the year, editing a User's roles does **not** update UserMaster. UserMaster is updated only at year finalization.
- Master data can still be edited directly (e.g. correcting a company name on CompanyMaster), but such edits do not propagate to existing year-scoped Companies.

---

# Aggregates

## Year

Represents one festival cycle.

### Responsibilities

* Manage festival years
* Archive yearly data
* Separate yearly business information
* Document issuer information for that Year's invoices and receipts (committee name, address, contact email, bank transfer account)
* Edition number (回数) for Drive file naming (e.g. 45 for the 45th festival). Copied from the previous Year on creation; the Administrator may edit it.

A Year is never deleted. It owns that cycle's Companies, Users, Sponsorship Menus, ConfirmedSponsorships, and Payments, and the next Year's Company Status is computed from it (see Company Status below). Deleting it would orphan that history and change later statuses (`spec/database.md#Preserve Historical Data`, `spec/api.md#Festival Year API`).

### Relationships

```
Year
 ├── Company (0..*)
 ├── User (0..*)
 ├── SponsorshipMenu (0..*)
 ├── ProductionDepartment (0..*)
 ├── AdDataChecklist (0..*)
 └── AdvisorAssignment (0..*)
```

### Year Lifecycle

A Year follows four stages:

```
1. Year Creation（年度作成）
   ├── Previous year becomes read-only (finalized)
   ├── Previous year's data is written back to master
   │     Company contact → CompanyMaster
   │     User roles → UserMaster
   │     (SponsorshipMenu is not written back — master is updated separately)
   ├── Master data is copied into the new year
   │     CompanyMaster → Company
   │     UserMaster → User
   │     SponsorshipMenuMaster → SponsorshipMenu
   │     Previous year's ProductionDepartment → ProductionDepartment
   │     Previous year's AdDataChecklist → AdDataChecklist
   ├── Previous year's ConfirmedSponsorship status determines CompanyStatus
   │     Had ConfirmedSponsorship → CONTINUING
   │     No ConfirmedSponsorship → computed (see Company Status)
   └── Confirmation dialog warns that the previous year becomes read-only

2. Year Operation（年度運用）
   ├── Company management: phase assignment, status classification
   ├── User changes: new members join (around May), role changes
   ├── ConfirmedSponsorships, payments, ad data, activity logs
   └── All year-variable data is freely editable

3. Year Completion（年度完了, around October）
   ├── All payments finalized
   ├── All contract statuses confirmed
   └── Data is ready for the next year creation

4. Export（エクスポート, available at any time）
   ├── Year data can be exported individually per entity type
   │     Company info, contracts, ad data (Drive URLs), payments, users
   └── Format: JSON or Excel, as needed
```

### Active Year and Past Years

Exactly one Year is active: the most recently created one. Creating a new Year makes every earlier Year a **past Year**. There is no separate archive step, and a past Year never becomes active again.

A past Year is read-only. This includes every Payment field and its related Company progress: the Finance Department cannot confirm or revert a past Year's Payment, or change its received amount or remarks, after the next Year is created.

Everything else in a past Year — Companies, Users, assignments, ConfirmedSponsorships, SponsorshipContent, Sponsorship Menus, creating Payments — cannot be changed. Viewing it and producing documents from it (invoice and receipt PDFs, CSV export) do not change data and stay available.

Master data (CompanyMaster, UserMaster, SponsorshipMenuMaster, Role) is not part of any Year and stays editable.

Next-Year carryover and other financial adjustments handled separately by the Finance Department do not justify changing a past Year's AdAdd records. AdAdd does not provide a separate carryover-recording workflow.

When viewing a past Year, all displayed data reflects the state as it was during that year — including user names, roles, and company contact information — because these are stored as year-variable snapshots (User, Company), not live references to master data.

### Correcting a Year

A Year is never deleted, so a Year created with a wrong name or period is corrected in place. An Administrator can change the Year's `name`, `startDate`, and `endDate` (`spec/api.md#Update Year`). The correction does not touch anything the Year owns.

The Past Years rule above applies to the Year itself: a past Year's name and period cannot be changed. Whether a past Year's name should become correctable is not decided (Issue #172).

### Document Issuer Information

The issuer block and the bank transfer account printed on invoices and receipts (FR-015) belong to the Year, not to the frontend source code. The committee's contact details and its bank account can change between Years, and an Administrator must be able to update them in the UI without a redeploy (Issue #170).

Creating a new Year copies the issuer information and bank transfer account from the previous Year; the Administrator then edits them as needed.

A document is always produced with the issuer information of the ConfirmedSponsorship's own Year, so a past Year's invoice or receipt keeps that Year's issuer and account. If a required field is empty, the document cannot be generated (`spec/model.md#Year`).

The seal image (印影) is not part of the Year. It stays as an image file in the source code repository (`apps/web/public/images/43rd_Stamp.png`), as on the receipts issued so far. Issue #176 raised moving it out of the public repository; the user decided to keep it there, and no seal-image management feature is built. Only the bank account moves out of the source code.

---

## Sponsorship Menu Master

Represents the persistent template for a sponsorship benefit type. This is master data that persists across festival years and serves as the copy source for year-scoped Sponsorship Menus.

A Sponsorship Menu Master allows the same menu to be tracked across years — for example, to compare how the price of "パンフレット広告" changed over time, or to know that the same conceptual menu exists in multiple years.

### Responsibilities

* Name (canonical menu name)
* Default price (baseline for year copies)
* Whether submission/production is required
* Optional sponsorship cap template

### Relationships

```
SponsorshipMenuMaster
 └── SponsorshipMenu (0..* across years)
```

---

## Sponsorship Menu

Represents one type of sponsorship benefit offered during a specific festival year. This is **year-variable data**, copied from a Sponsorship Menu Master at year creation.

A Sponsorship Menu's attributes (name, defaultPrice, requiresSubmission, etc.) may be adjusted for the year without affecting the master or other years' menus.

### Responsibilities

* Name
* Default price
* Whether submission/production is required
* Whether the menu is currently offered
* Optional sponsorship cap (max quantity) for menus with limited availability

A menu that is not currently offered (`isActive = false`) cannot be newly added to a ConfirmedSponsorship. SponsorshipContent that already reference it stay as they are.

Changing a menu's `requiresSubmission` later does not change existing SponsorshipContent. Their stored production source and status are kept; only SponsorshipContent added afterwards follow the new value.

### Relationships

```
SponsorshipMenuMaster
 └── SponsorshipMenu (year-scoped)
       └── SponsorshipContent (0..*)
```

### Year Creation and Menu Copying

At year creation, Sponsorship Menus are copied from the Sponsorship Menu Master. The copy is automatic — unlike the previous manual "copy from previous year" approach.

After copying, menus may be added, removed, or modified for the new year. New menus added during the year are also reflected back to the master (a new SponsorshipMenuMaster is created). Menus removed from a year do not remove the master (the master may still be referenced by other years).

Changes to a Sponsorship Menu during the year (e.g. price adjustments) do **not** write back to the Sponsorship Menu Master automatically. The master is updated separately by the administrator when the canonical definition should change.

---

## CompanyMaster

Represents a company. This is **master data**.

A CompanyMaster is permanent. It does not belong to a specific festival year. It holds the latest confirmed company information, written back from the active year's Company at year finalization.

### Responsibilities

* Company profile (name, name kana)
* Contact information (latest confirmed: address, phone, website, contact person, email/form, memo)
* Company history (first sponsorship year)

### Write-back Rule

CompanyMaster data is updated **only at year finalization** (when the next year is created). During the year, editing a Company's contact information updates only that Company — CompanyMaster is not touched.

At year finalization, the active year's Company contact fields (CompanyContact) are written back to CompanyMaster. This ensures the master always reflects the latest confirmed state, without mid-year interference between years.

CompanyMaster identity fields (`companyName`, `companyNameKana`, `firstSponsorshipYear`) stay on CompanyMaster only and are always editable directly.

### Relationships

```
CompanyMaster
 └── Company (0..* across years)
```

---

## Company (Year-scoped, Aggregate Root)

This is the core aggregate of AdAdd.

It represents a company's sponsorship activity during one festival year. Year-scoped copy of CompanyMaster.

Every business process starts from a Company.

### Responsibilities

* Sponsorship progress
* Assigned member (at most one — see Company Assignment)
* Company status (continuing / new / do_not_contact)
* Sponsorship phase (outreach priority ranking for the current Year)
* Per-Year working copy of company contact (CompanyContact value object: address, phone, website, company-side contact person, contact, handover memo)
* Activity history
* Confirmed sponsorships

Contact fields on a Company (CompanyContact) are copied from CompanyMaster at year creation. They are the working copy for that Year — a later change to CompanyMaster, or to another Year's Company, does not rewrite them. Editing contact on Company Detail updates only this Year's copy. CompanyMaster is written back at year finalization (see CompanyMaster → Write-back Rule).

Advisors are not assigned to a Company directly. An Advisor supervises Sponsorship Members, and monitors company progress indirectly through the members assigned to that company.

### Relationships

```
Company

├── Year
├── CompanyMaster
├── CompanyAssignment (0..1)
├── ConfirmedSponsorship (0..1)
└── ActivityLog
```

---

## Confirmed Sponsorship

Represents one sponsorship agreement (確定した協賛).

A Company has at most one ConfirmedSponsorship (zero before it is created). A single company/organization is invoiced and receipted once per Year, even though the ConfirmedSponsorship may bundle multiple Sponsorship Menus (via multiple SponsorshipContent). A ConfirmedSponsorship is created together with at least one SponsorshipContent — an agreement always covers at least one Sponsorship Menu.

### Responsibilities

* Confirmed sponsorship information
* Sponsorship contents (SponsorshipContent)

### Assignee

A ConfirmedSponsorship has no assignee of its own. The member responsible for the ConfirmedSponsorship, and for every SponsorshipContent under it, is always the Company's current Company Assignment. Changing the assignment changes who is shown for the ConfirmedSponsorship at once; there is no second copy to fall out of date.

A ConfirmedSponsorship can be created while the Company has no assignee. Who created the ConfirmedSponsorship is recorded in the Activity Log (`SPONSORSHIP_CONFIRMED`, with the acting user), not on the ConfirmedSponsorship.

### Relationships

```
Company
      │
      └── ConfirmedSponsorship
```

---

## SponsorshipContent

Represents one Sponsorship Menu that a company has actually contracted for, as part of a ConfirmedSponsorship (協賛内容).

A SponsorshipContent references exactly one Sponsorship Menu. A ConfirmedSponsorship may contain multiple SponsorshipContent. Ad data management (Drive files, submissions, reviews) is handled by the AdData entity, separated from SponsorshipContent.

The management content differs depending on the referenced Sponsorship Menu's `requiresSubmission`: submission/production management when true (e.g. print advertisements, web-based formats such as a homepage banner), or none when false (e.g. company booth — booth logistics only).

### Goods Sponsorship (物品協賛)

A company may sponsor with goods/items instead of money. The festival provides advertising in exchange, equivalent to the value of the goods received.

Goods sponsorship is **not** a Sponsorship Menu of its own — the same Sponsorship Menu (e.g. a Pamphlet ad) is contracted normally in some ConfirmedSponsorships and given as a goods-sponsorship return in others, so the distinction cannot live on the menu. It is a property of the individual SponsorshipContent:

* `SponsorshipContent.isGoodsSponsorship` (boolean) marks that this specific line is provided free of charge as a return for goods received, rather than a paid item. When true, `unitPrice` is conventionally `0`.
* The goods description and estimated value are recorded in `ConfirmedSponsorship.remarks` (free text, ConfirmedSponsorship-wide — not per SponsorshipContent) — this content is always entered manually (see `spec/usecase.md` UC-06).
* A ConfirmedSponsorship may mix ordinary paid SponsorshipContent and `isGoodsSponsorship` ones; `ConfirmedSponsorship.totalAmount` still sums `quantity * unitPrice` across all of them, so goods-sponsorship-only ConfirmedSponsorships correctly total ¥0.

### Responsibilities

* Quantity and unit price
* Production source (when submission is required)
* Production department (when the production source is Committee — see Production Department below)
* Progress status

### Ad Data Management (AdData)

When a Sponsorship Menu requires submission, an AdData entity (0..1) is associated with the SponsorshipContent. AdData manages the Google Drive folder and the submission/review workflow. See the Ad Data Management section below.

### Drive Folder Structure

When ad data is uploaded for a SponsorshipContent, the files are stored in a folder hierarchy under the configured root folder:

```
root (GOOGLE_DRIVE_ROOT_FOLDER_ID)
  └── {SponsorshipMenu.name}
        └── {CompanyMaster.companyName}
              ├── 素材
              ├── 仮完成
              └── 完成
```

The backend auto-creates any missing folders on an explicit folder-generation request (`spec/api.md#Auto-generate Drive Folder Structure`). The request specifies which data category subfolder to create; only that single subfolder is created (not all three). Existing folders are reused by matching the name under the same parent. The three possible leaf subfolders represent **data categories** (データ区分):

* **素材** — raw material (logos, text, images) provided by the company for committee production.
* **仮完成** — draft completion, shared for review before finalization.
* **完成** — final completion, ready to use.

The user selects a data category when uploading; the selection determines which subfolder receives the file.

### Drive File Naming

Each uploaded file is renamed as:

```
{editionNumber}_{companyName}_{sponsorshipMenuName}_{productionSourceLabel}_{dataCategory}.{ext}
```

* `editionNumber` — the Year's edition number (回数, e.g. `45`). Always present; set during Year creation (copied from the previous Year or entered manually).
* `companyName` — the Company's company name.
* `sponsorshipMenuName` — the referenced Sponsorship Menu's name.
* `productionSourceLabel` — `企業` (Company), `委員` (Committee), `継続` (Continued). Omitted when the SponsorshipContent has no production source.
* `dataCategory` — the data category (データ区分): `素材`, `仮完成`, or `完成`. Present only in auto-upload mode (when the system creates the folder structure). Omitted in manual-upload mode.

When a file with the same name already exists in the target folder, a sequential number is appended: `_2`, `_3`, etc.

### Relationships

```
ConfirmedSponsorship
        │
        └── SponsorshipContent ──→ SponsorshipMenu
                    └── AdData (0..1)
                          ├── AdDataSubmission (0..*)
                          │     ├── AdDataFile (0..*)
                          │     └── AdDataReview (0..1)
                          │           └── AdDataReviewItem (0..*)
                          └── AdDataEvent (0..*)
```

---

## Payment

Represents payment information for a confirmed sponsorship.

A ConfirmedSponsorship has at most one Payment, in every case below.

### Responsibilities

* Billed amount (the ConfirmedSponsorship total)
* Received amount (実入金額 — what actually arrived, recorded by the Finance Department)
* Remarks (備考 — e.g. the reason the received amount differs from the billed amount)
* Payment status
* Confirmation (date and performer of the Finance Department's manual confirmation — see `spec/model.md#Payment`)

### Amount Differences

Decided in Issue #171:

* **Bank fee deducted, or overpayment.** The Finance Department records the received amount as it arrived and may confirm the Payment even though it differs from the billed amount. The difference (received amount − billed amount) is shown, and the reason is written in the remarks.
* **Split payment.** Each time a transfer arrives, the received amount is overwritten with the cumulative total so far. The Payment stays Waiting until the full amount is in, and is then confirmed. There is no partial-payment status. The history of each transfer is traced through 活動記録 and the remarks.

AdAdd does not decide whether a difference is acceptable. Confirming is the Finance Department's judgment; the system only keeps the billed amount, the received amount, and the remarks side by side.

The received amount is required to confirm a Payment; its input defaults to the billed amount. After confirmation, the received amount and the remarks stay editable without moving the Payment back to Waiting. Moving the Payment back to Waiting keeps the received amount.

The receipt prints the received amount (see `spec/requirements.md` FR-015 → Receipt Timing).

The mutability described above applies only while the Payment belongs to the active Year. Once that Year becomes past, its Payment and related progress are read-only under Active Year and Past Years.

### Relation to Sponsorship Progress

Confirming a Payment moves the Company's progress to Payment Received (協賛金入金), or keeps Receipt Sent (領収書送付); moving the Payment back to Waiting returns 協賛金入金 / 領収書送付 to Sponsorship Confirmed (協賛確定) (see Lifecycle → Sponsorship Progress Consistency). Payment reverts are recorded in 活動記録, and so are changes to the received amount and remarks (`PAYMENT_DETAILS_UPDATED`).

### Relationships

```
ConfirmedSponsorship
        │
        └── Payment
```

---

## Activity Log（活動記録）

Represents business history. The user-facing name is **活動記録**.

Activity Logs are of two kinds:

1. **System-generated** — written automatically when a value changes. The system decides the message.
2. **Manual note (`MANUAL_NOTE`)** — a user records something that happened outside AdAdd (a phone call, an email sent via Google Groups, a verbal agreement). The user chooses a contact method, writes a short message, and optionally sets a next-contact date. Manual notes capture context that the system cannot observe; they do not duplicate actions the system already records.

History should never be modified. System-generated entries cannot be edited or deleted. Manual notes can be edited or deleted only by the user who created them.

Messages are written in Japanese using business labels (`spec/frontend.md` Principle 2), not raw enum tokens. Example: `進捗を「資料送付」から「請求書送付」に更新`, not `進捗を MATERIALS_SENT から INVOICE_SENT に更新`.

`createdAt` is shown in Japan Standard Time (JST, Asia/Tokyo). Persistence remains a timezone-aware datetime; the UI always renders JST so committee work is read in Japan time regardless of the viewer's browser timezone.

### What Is Recorded

An entry is written only when a value actually changes. Saving the same value again writes nothing.

* Progress, company status, and phase changes (including progress changed automatically by the server — see Lifecycle → Sponsorship Progress Consistency)
* Member assigned or cleared
* ConfirmedSponsorship created (the acting user is who confirmed the sponsorship)
* ConfirmedSponsorship edited (confirmed date, remarks)
* SponsorshipContent added or removed
* SponsorshipContent quantity or unit price changed
* SponsorshipContent status changed (ad status)
* Ad data registered/uploaded, and its Drive file moved to trash
* Payment confirmed, and payment confirmation reverted
* Payment removed because the ConfirmedSponsorship total became ¥0 (all remaining SponsorshipContent are goods sponsorship, or none remain)
* Payment actual received amount or remarks changed (the fields are defined by Issue #170 / #171)
* Company contact information changed on the Company

### Manual Note

A manual note (`MANUAL_NOTE`) is authored by a user to record an interaction that took place outside AdAdd.

Fields:

* **contactMethod** — `EMAIL`, `PHONE`, `VISIT`, or `OTHER`. Required.
* **message** — free-text, one line. Required. Placeholder examples guide the user: `「請求書をメールで送付した」「電話で担当者に確認、決裁に1週間かかるとのこと」`.
* **nextContactDate** — optional date (no time). When set, the entry appears in overdue-contact detection (see Issue #245 radar).

Manual notes are shown in the same timeline as system-generated entries. The UI distinguishes them by showing the author name prominently and using a distinct badge (see `spec/frontend.md`).

The exact event types are in `spec/api.md#List Activity Logs for a Company`.

---

# Supporting Entities

## UserMaster

Represents a system user. This is **master data**.

A UserMaster holds the latest confirmed user information (name, email, studentId, slackId). Roles are an attribute of UserMaster and represent the current state.

At year creation, UserMaster data (including current roles) is copied into User (year-scoped) for that year. During the year, role changes and member additions are made on User. At year finalization, the active year's User data is written back to UserMaster.

A UserMaster must be pre-registered (by an Administrator) before they can authenticate. There is no self-service signup.

---

## User (Year-scoped)

Represents a user's state during one festival year. This is **year-variable data**, copied from UserMaster at year creation.

A User (year-scoped) is the year-scoped identity used by all year-variable references: CompanyAssignment, AdvisorAssignment, ActivityLog, Payment confirmation, and submission/review actors all reference User (year-scoped), not UserMaster directly. This ensures that when viewing a past year, the displayed name, slackId, and roles reflect the state as it was during that year.

### Responsibilities

* Name (snapshot from UserMaster at year creation, may be updated via Import)
* SlackId (snapshot, typically updated each year via Import as workspace IDs change)
* Roles (snapshot from UserMaster at year creation, may change during the year)
* Active status for this year

### Year Operation

During the year:
* New members join (around May, when new students start). A new User is created for each, also creating a UserMaster if one does not exist.
* Roles may change (e.g. a member becomes an advisor). The change is made on User.
* SlackId and other fields may be bulk-updated via Import.

### Write-back Rule

At year finalization, each User's roles, name, slackId, and isActive are written back to UserMaster.

### Relationships

```
Year
 └── User (0..*)
       │
       └── UserMaster (master reference)
```

---

## Role

Represents permissions. A User may hold multiple Roles at once, and Roles may be granted or revoked at any time (see `spec/frontend.md` → System Administration → User List).

The canonical set (matching the actor roles in `spec/frontend.md` → User Roles) is:

* Sponsorship Member
* Advisor
* Finance Department
* Advertisement Manager（広告管理部門）
* Administrator

A User holding none of these has base-level, read-only access — this replaced the earlier "General Member" Role, which added nothing beyond that baseline. Company Management Department and Sponsorship Menu Management Team were removed as separate Roles: master-data management (Company, Year, Sponsorship Menu) is now Sponsorship Member's responsibility, and Year creation is Administrator-only (see `spec/api.md#Authorization Matrix`).

Advertisement Manager (`ADVERTISEMENT_MANAGER`, display name 広告管理部門) is a Role, not a Department (Issue #126, #127). Two SponsorshipContent operations belong to it alone, not to every Sponsorship Member:

* Changing a SponsorshipContent's status (SponsorshipContentStatus).
* Assigning the production department of a Committee-produced SponsorshipContent (ProductionDepartment).

On its own, the Role also covers the other work of the 広告管理 screen (SponsorshipContent List): production source, production information (remarks, Drive URL), and Drive upload. It does not cover money-related edits (quantity, unit price, goods sponsorship); those stay with Sponsorship Member — see `spec/api.md#Authorization Matrix`.

A user who belongs to the 広告管理部門 receives this Role like any other Role (as an attribute of UserMaster/User). Usually the holder also holds `SPONSORSHIP_MEMBER`. Because the 広告管理部門 works with other bureaus (e.g. the SNS部門), a user may hold `ADVERTISEMENT_MANAGER` alone; the Role must therefore be usable on its own (see its permissions below).

Department stays organizational affiliation only and is never used for permission checks (`spec/masters.md#Department`).

Administrator is a superuser — it satisfies every permission check regardless of what else is required. See `spec/model.md#Role` for the machine-readable `code` per Role.

---

## Company Assignment

Represents the Sponsorship Member responsible for a Company (year-scoped).

A Company has at most one Company Assignment — zero before an Administrator decides an assignee, one afterward. A single Sponsorship Member may be the assignee for multiple Companies.

### Responsibilities

* Link one Sponsorship Member (as User, year-scoped) to a Company
* Be the only source of the assignee for the Company's ConfirmedSponsorship and its SponsorshipContent (see ConfirmedSponsorship → Assignee)

### Relationships

```
Company
      │
      └── CompanyAssignment (0..1)
                │
                └── User (Sponsorship Member)
```

---

## Advisor Assignment

Represents the supervision relationship between a Sponsorship Advisor and a Sponsorship Member.

An Advisor is assigned to Members, not to Companies. This is independent of Company Assignment — an Advisor supervises a Member, not a specific company.

A Sponsorship Member may have multiple Advisors at once (no upper bound); an Advisor may likewise supervise multiple Members.

### Responsibilities

* Link an Advisor (User, year-scoped) to a Sponsorship Member (User, year-scoped)
* Scope the assignment to a festival Year

### Relationships

```
User (Advisor)
      │
      └── AdvisorAssignment
                │
                └── User (Sponsorship Member)
```

---

# Value Objects

The following concepts are immutable values.

## Company Status

Represents the company's relationship history with the festival. Informed by past CompanyMaster/Company data.

Examples:

* Continuing
* New
* DoNotContact (連絡NG)

When a Company (year-scoped) is generated (UC-01, both the bulk per-Year generation and individual mid-cycle registration), `companyStatus` is computed automatically:

* **Continuing** — the CompanyMaster had a Company in the immediately preceding Year, and a ConfirmedSponsorship was created for it.
* **New** — every other case, including a company that was contacted in a previous Year but never reached a ConfirmedSponsorship.

**Exception: history from before AdAdd.** The first Year operated in AdAdd has no preceding Year inside AdAdd, so the rule above would make every company New. For that first load, the Company CSV import carries the fact "had a sponsorship contract in the preceding Year" per row (`previousYearContract`, `spec/api.md#Bulk Import Companies`). The server derives the status from that fact: あり → Continuing, otherwise New. The status itself is still never accepted from input. From the second Year on, the preceding Year exists in AdAdd and the automatic rule applies. The procedure is in `spec/operations.md#Initial Data Migration`.

**DoNotContact is never auto-assigned at generation.** It is only ever set by a manual reclassification during UC-02 (e.g. the company could not be reached, or has gone out of business) — see the existing inline-editable `companyStatus` on the Company List (`spec/frontend.md`).

---

## Sponsorship Phase

Represents the outreach priority ranking assigned to a Company (year-scoped) by a Sponsorship Member during the Year preparation period (see UC-02). Independent of Company Status — a Continuing company and a New company can both be assigned any Sponsorship Phase.

Examples:

* Phase 1 (highest priority)
* Phase 2
* Phase 3
* Phase 4 (lowest priority)

The business has always used four levels. What each level means is decided for each Year; only their order is fixed.

---

## Sponsorship Progress

Typical values:

* Not Contacted
* Materials Sent
* Sponsorship Confirmed
* Invoice Sent
* Payment Received
* Receipt Sent
* Declined
* Pending

---

## Production Source

Applies only when the referenced Sponsorship Menu requires submission. The company chooses between Company Production and Committee Production, and the choice determines what the company submits — a finished product, or raw material for the committee to build from.

* Company — the company submits a finished, ready-to-use product (完成品).
* Committee — the company submits raw material (素材, e.g. logo, text/copy), and the committee produces the finished product from it. The producing department is held in `SponsorshipContent.productionDepartmentId` (see Production Department below).
* Continued — the ad data from a previous Year is continued as it is (UI label 継続). The SponsorshipContent starts at Waiting, has no producing department. As production is already complete, it proceeds through review to completion.

Committee is what the business calls 委員会 (UI label 委員). A Sponsorship Member sets the production source, including Committee.

A SponsorshipContent whose Sponsorship Menu does not require submission has no production source.

---

## Production Department

Which committee department produces a Committee-produced SponsorshipContent. It is a breakdown of Committee production, not another production source: the production source stays Committee, and the department is held beside it.

ProductionDepartment is a **year master choice** — a year-scoped editable choice list copied from the previous year at year creation. No independent Master entity exists. Initial values include:

* Document Creation Department（資料作成部門）
* Production Bureau（制作局）
* Social Media Department（SNS部門）

Rules:

* Only Committee-produced SponsorshipContent have a production department. For any other production source (Company, Continued, or none when the menu does not require submission) it is always empty.
* At most one department per SponsorshipContent. Empty means not assigned yet — the normal state right after a Sponsorship Member sets Committee production.
* Only the Advertisement Manager Role (and Administrator, as superuser) assigns, changes, or clears it. A Sponsorship Member cannot.
* When the production source changes away from Committee, the department is cleared in the same change. A department cannot stay on a SponsorshipContent that is no longer Committee-produced.
* Filtering by Committee production matches every Committee SponsorshipContent, whatever its department. A separate department filter matches only that department.
* The department does not change the Drive upload filename prefix: a Committee file keeps the `委員_<企業名>` naming form.

This is the production destination of the advertisement. It is unrelated to the Company's assigned Sponsorship Member (`CompanyAssignment`), which the 広告管理 list shows as 担当者 (Issue #128).

---

## SponsorshipContent Status

* Waiting
* ProvisionalSubmitted
* MaterialCompleted
* Requested
* CompanyReviewing
* Producing (deprecated, read-compatible)
* Completed
* Submitted (deprecated, read-compatible)

---

## Payment Status

Examples:

* Waiting
* Confirmed

---

# Relationships

```
Master Data                              Year-Variable Data
──────────                               ───────────────────
CompanyMaster ───────copy──────────→     Company
UserMaster ──────────copy──────────→     User
SponsorshipMenuMaster ──copy───────→     SponsorshipMenu
Role (fixed)
                                         ProductionDepartment (prev year copy)
                                         AdDataChecklist (prev year copy)

Year
    │
    ├──── User ──→ UserMaster
    │
    ├──── SponsorshipMenu ──→ SponsorshipMenuMaster
    │
    ├──── ProductionDepartment (year master choice)
    │
    ├──── AdDataChecklist (year master choice)
    │
    ├──── AdvisorAssignment ──→ User (Advisor) × User (Member)
    │
    └──── Company ──→ CompanyMaster
               │
               ├──── CompanyAssignment (0..1) ──→ User
               ├──── ActivityLog ──→ User
               └──── ConfirmedSponsorship (0..1)
                            │
                            ├──── SponsorshipContent ──→ SponsorshipMenu
                            │           └──── AdData (0..1)
                            │                   ├──── AdDataSubmission
                            │                   │       ├──── AdDataFile
                            │                   │       └──── AdDataReview (0..1)
                            │                   │               └──── AdDataReviewItem
                            │                   └──── AdDataEvent
                            └──── Payment (0..1)
```

The Advisor–Member relationship is independent of the Company aggregate. A Company never references an Advisor directly. All actor references (assignee, activity author, payment confirmer, etc.) point to User (year-scoped), not UserMaster directly.

---

# Lifecycle

## CompanyMaster

```
Create

↓

Update

↓

Reuse every year
```

CompanyMasters are never recreated every year.

---

## Company (Year-scoped)

```
Create Year

↓

Assign Members

↓

Manage Sponsorship

↓

Archive
```

A new Company is created every festival year for each CompanyMaster.

---

## Confirmed Sponsorship

A ConfirmedSponsorship is created only once an agreement is actually reached — there is no separate draft state. A ConfirmedSponsorship may be created directly when an agreement is reached through any channel.

Overall progress toward completing the engagement (materials sent, invoice sent, payment received, receipt sent) is tracked on `Company.progress`, not as a separate lifecycle on the ConfirmedSponsorship.

Creating a ConfirmedSponsorship sets `Company.progress` to Confirmed (協賛確定) automatically — the ConfirmedSponsorship's existence *is* what "confirmed" means, so this isn't a manual step performed separately. A `Payment` (`spec/model.md#Payment`) is created separately when the payment is registered for a ConfirmedSponsorship whose `totalAmount > 0`; a goods-sponsorship-only ConfirmedSponsorship (`totalAmount = 0`) gets no Payment, since no money changes hands.

A ConfirmedSponsorship can be created whether or not a member is assigned to the Company (see ConfirmedSponsorship → Assignee).

---

## Sponsorship Progress Consistency

`Company.progress` is set by members, but it must not contradict the ConfirmedSponsorship and the Payment. In particular, the payment stages of progress always match the Payment's status. The server enforces these rules:

| Situation | Rule |
| --------- | ---- |
| Setting progress to 協賛確定 (`CONFIRMED`) while the Company has no ConfirmedSponsorship | Rejected (409). Creating the ConfirmedSponsorship is what sets 協賛確定. |
| Setting progress to a pre-sponsorship stage — 未連絡 (`NOT_CONTACTED`), 資料送付 (`MATERIALS_SENT`), 見送り (`DECLINED`), 保留 (`PENDING`) — while a ConfirmedSponsorship exists | Rejected (409). If the company declines after confirmation, the ConfirmedSponsorship must be deleted first. |
| Setting progress to 請求書送付 (`INVOICE_SENT`) while a ConfirmedSponsorship exists | Allowed. It is a post-confirmation stage, used while the Payment is still Waiting. |
| Setting progress to 協賛金入金 (`PAYMENT_RECEIVED`) unless the ConfirmedSponsorship's Payment is Confirmed (including when there is no ConfirmedSponsorship or no Payment) | Rejected (409). 協賛金入金 can only be reached by confirming the Payment. |
| Setting progress to 領収書送付 (`RECEIPT_SENT`) when there is no ConfirmedSponsorship, or while the Payment is not Confirmed | Rejected (409). For a goods-only ConfirmedSponsorship (no Payment), see the undecided points below. |
| The ConfirmedSponsorship's Payment becomes Confirmed | Progress moves to 協賛金入金 (`PAYMENT_RECEIVED`) automatically — unless it is already 領収書送付 (`RECEIPT_SENT`), which is kept. |
| The Payment moves back from Confirmed to Waiting | If progress is 協賛金入金 or 領収書送付, it moves back to 協賛確定 (`CONFIRMED`) automatically. Other values are kept. |

The automatic changes are part of the payment confirmation itself. They apply only while the Payment belongs to the active Year; past-Year payments cannot be confirmed or reverted (see Active Year and Past Years). Each automatic change is recorded in the Activity Log like a manual one.

### Why the receipt stage follows confirmation

The order in which things happen in the field varies:

* Face-to-face contracts: the member brings both the invoice and the receipt, and is paid on the spot.
* Email contracts: the receipt is usually sent after the payment is confirmed, but not always.

So a receipt PDF can be generated while the Payment is still Waiting (decided in Issue #170 / #171, which changes the earlier rule from Issue #159). Progress, however, is recorded in a fixed order: the Finance Department confirms the Payment in AdAdd (progress becomes 協賛金入金), and only then does progress move to 領収書送付. Even when the receipt was handed over on the spot, 領収書送付 is recorded only after Finance has confirmed the Payment.

### Goods-only contracts

A goods-sponsorship-only ConfirmedSponsorship (`totalAmount = 0`) has no Payment, so the payment stages (協賛金入金, 領収書送付) never apply. After 協賛確定, there is no further progress specific to goods-only ConfirmedSponsorships.

Not decided yet (Issue #172):

* Whether 領収書送付 can be set for a goods-only ConfirmedSponsorship, which has no Payment to confirm
* How a ConfirmedSponsorship is deleted (needed when a company declines after confirmation) — deletion is not specified yet
* Whether the automatic move back to 協賛確定 sends the Slack mention (FR-014)

---

## Sponsorship Content

The following is the usual lifecycle for menus that do not require submission;
it is not a required path, and a Drive file still makes the status `Submitted`:

```
Waiting

↓

Requested

↓

Producing

↓

Completed

↓

Submitted
```

For menus that do not require submission (e.g. company booth), the existing lifecycle remains unchanged. Submission-required menus use these state machines:

```
COMPANY / CONTINUED:
WAITING -> PROVISIONAL_SUBMITTED -> COMPLETED
   ^                |
   +-- changes -----+

COMMITTEE:
WAITING -> PROVISIONAL_SUBMITTED -> MATERIAL_COMPLETED
   ^                |                       |
   +-- changes -----+                       v
                                  REQUESTED <-> COMPANY_REVIEWING
                                                     |
                                              final upload
                                                     v
                                                 COMPLETED
```

One upload request creates one submission containing one or more files. Every file uses the checklist for its submission kind. Every item is reviewed as `PASS`, `FAIL`, or `NOT_APPLICABLE`; all items must be `PASS` or `NOT_APPLICABLE` to complete. A review may also contain one optional free-text note for unexpected findings outside the checklist. A non-empty note is an additional failed finding: even when every checklist item passes, the review returns to `WAITING` instead of completing. A rejected review keeps the reviewed submission and files as history and sends the `FAIL` items plus the note in a standard Slack mention to the assigned Sponsorship Member. A later upload creates a new pending submission and returns to `PROVISIONAL_SUBMITTED`.

All statuses remain manually selectable by Advertisement Manager / Administrator for exceptional recovery. Moving manually into a normally automatic state (`PROVISIONAL_SUBMITTED`, `MATERIAL_COMPLETED`, or `COMPLETED`) requires explicit acknowledgement and is recorded in workflow history. Past Years are read-only.

The Material checklist contains the four items from the 45th festival checklist: outlined text, CMYK color mode, embedded photos when present, and transparent logo background. The Ad Data checklist adds the contracted medium's size, ratio, and file-count requirement. The logo item explicitly accepts PDF or PNG and is `NOT_APPLICABLE` when no logo data is present. Upload accepts any file extension without an extension/MIME error; the reviewer uses `NOT_APPLICABLE` for conditions that do not apply. Labels are snapshotted into each review.

Slack delivery is attempted after the review transaction when at least one item is `FAIL` or the trimmed review note is non-empty. A delivery failure does not roll back the review/status; success or failure, failed item labels, and the note are appended to workflow history and the API returns the delivery result. Review history therefore identifies the reviewer and gives a compact explanation of the inappropriate items and/or additional feedback. Drive folder movement is deferred until the Drive integration exposes an atomic move operation; completion events already contain the submission needed by that follow-up.

The previous file-count table and `SUBMITTED` derivation are deprecated. `isSubmitted` remains a separate indication that active Drive references exist.

Manual status changes and reviews are limited to Advertisement Manager / Administrator. Sponsorship Member and Advisor may upload, resubmit, register, update, and delete production files and may read review history. The `COMMITTEE` final-artwork upload remains limited to Advertisement Manager / Administrator. The API, not only the UI, enforces these permissions.

A homepage banner requires submission (`requiresSubmission = true`) — the company provides banner artwork/logo data — and follows the full submission lifecycle, the same as a print advertisement.

---

## Payment

```
Waiting

↓

Confirmed
```

Confirmation is performed manually by the Finance Department. Confirming the Payment, and moving it back to Waiting, also moves `Company.progress` so that it matches the Payment (see Sponsorship Progress Consistency above).

The received amount may be updated while Waiting (each transfer of a split payment) and while Confirmed (corrections). There is no intermediate status between Waiting and Confirmed (see Payment → Amount Differences).

---

# Domain Rules

## Rule 1 — Master Data Independence

Master data (CompanyMaster, UserMaster, SponsorshipMenuMaster, Role) exists independently of festival years. It is the persistent source of truth that survives across years.

---

## Rule 2 — Year-Variable Data Belongs to a Year

Every year-variable entity (Company, User, SponsorshipMenu, ProductionDepartment, AdDataChecklist, ConfirmedSponsorship, SponsorshipContent, AdData, Payment, CompanyAssignment, AdvisorAssignment, ActivityLog) belongs to exactly one Year.

---

## Rule 3 — Copy on Creation, Write-back on Finalization

Year-variable data is copied from master data at year creation. Changes during the year do not propagate to master data. Master data is updated only at year finalization (when the next year is created).

---

## Rule 4 — Past Years Are Read-only

A past Year and all its year-variable data become read-only when the next Year is created. No exceptions.

---

## Rule 5 — Company References CompanyMaster

A Company (year-scoped) references exactly one CompanyMaster. Contact fields on Company are a per-year working copy, not a live reference.

---

## Rule 6 — User References UserMaster

A User (year-scoped) references exactly one UserMaster. Name, slackId, and roles on User are per-year snapshots.

---

## Rule 7 — SponsorshipMenu References SponsorshipMenuMaster

A Sponsorship Menu references exactly one Sponsorship Menu Master. Attributes are copied and may be adjusted for the year.

---

## Rule 8 — Actor References Use User

All actor references within year-variable data (CompanyAssignment, AdvisorAssignment, ActivityLog, Payment confirmation, submission/review actors) point to year-scoped User, not UserMaster directly. This preserves the actor's identity as it was during that year.

---

## Rule 9

A Company may exist without any ConfirmedSponsorship.

---

## Rule 10

A ConfirmedSponsorship belongs to exactly one Company. A Company has at most one ConfirmedSponsorship.

---

## Rule 11

A ConfirmedSponsorship may contain multiple SponsorshipContent.

---

## Rule 12

Every Payment belongs to exactly one ConfirmedSponsorship.

---

## Rule 13

活動記録 (Activity Logs) are append-only. System-generated entries are immutable. Manual notes may be edited or deleted by their author.

---

## Rule 14

A Sponsorship Advisor is assigned to Sponsorship Members (User), not to Companies or CompanyMasters. A Company must never store a direct reference to an Advisor.

---

## Rule 15

A Sponsorship Menu belongs to exactly one Year. It is year-scoped reference data (copied from master), not a specific Company's or ConfirmedSponsorship's property.

---

## Rule 16

A SponsorshipContent belongs to exactly one ConfirmedSponsorship and references exactly one SponsorshipMenu.

---

## Rule 17

A Company's progress must not contradict its ConfirmedSponsorship and Payment (see Lifecycle → Sponsorship Progress Consistency). The server enforces this, not the frontend.

---

## Rule 18

The assignee of a ConfirmedSponsorship and its SponsorshipContent is the Company's CompanyAssignment (which references a User). Neither the ConfirmedSponsorship nor a SponsorshipContent stores an assignee of its own.

---

# Aggregate Boundaries

The aggregate roots are:

Master aggregates:
* CompanyMaster
* UserMaster
* SponsorshipMenuMaster

Year-variable aggregates:
* Year
* Company
* User
* SponsorshipMenu

Everything else belongs to one of these aggregates.

Business operations should begin from an Aggregate Root whenever possible.

---

# Domain Principles

The Company is the center of the domain.

Business logic should be implemented around business concepts rather than database tables.

The domain model should remain stable even if the database schema or frontend implementation changes.

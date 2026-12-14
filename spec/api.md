# API Design

## Purpose

This document defines the API interface of AdAdd.

The API provides access to sponsorship management functions based on the domain model.

The API layer must follow these principles:

* MySQL is the single source of truth.
* External services such as Google Forms, Google Sheets, Gmail, and Google Drive are integration targets, not primary data stores.
* API design follows business use cases rather than database tables.
* Authorization rules are applied based on user roles and responsibilities.

---

# API Conventions

## Base URL

Development:

```
http://localhost:8080/api/v1
```

Production:

```
https://{domain}/api/v1
```

---

# Authentication

## Overview

All APIs except authentication endpoints require user authentication.

Authentication information is provided through:

```
Authorization: Bearer {token}
```

`{token}` is an AdAdd-issued JWT, not a Google token — see Login below.

On every request, the server verifies the token, then reads the `User` it names and that User's Roles from MySQL (`spec/decisions/0004-development-modes-and-sessions.md`):

* The User no longer exists, or `isActive = false`: `401 Unauthorized`, `error.code = "UNAUTHORIZED"`.
* Role checks use the User's current roles at that moment, so deactivating a User or revoking a Role takes effect on the next request.
* Session renewal: when the token was issued more than one day ago, the response carries a new token in the `X-Session-Token` header. The caller replaces its stored token with it. The frontend's BFF proxy does this and never passes the header on to the browser (`spec/frontend.md#Login`). A token that is not renewed expires 30 days after it was issued.

There is no other way to authenticate, in any environment. The former development header stub (`X-User-ID` / `X-User-Roles`, `DEV_AUTH_ENABLED`) was removed (`spec/decisions/0004-development-modes-and-sessions.md` Decision 7, Issue #156); those headers are ignored.

The token is signed with `JWT_SECRET`. The server refuses to start when it is empty, in every environment.

Without a session, only `GET /health` and `POST /auth/google` are reachable. Every other path, including any later route under `/auth/`, requires a session.

## Login

```
POST /auth/google
```

Exchanges a Google-issued `id_token` (obtained by the frontend via the standard OAuth Authorization Code flow with Google — see `spec/frontend.md#Login`) for an AdAdd session.

Request:

```json
{
  "idToken": "..."
}
```

The server verifies the token's signature against Google's public keys, then looks up a `User` by the token's `email` claim (exact match, case-insensitive). There is no Google Workspace / hosted-domain restriction — AdAdd committee members sign in with ordinary personal `@gmail.com` accounts, so the only gate is whether that exact email was pre-registered by an Administrator (`spec/model.md` → Business Invariants).

Response (email found):

```json
{
  "data": {
    "token": "...",
    "user": {
      "id": "user_id",
      "name": "山田太郎",
      "roles": ["SPONSORSHIP_MEMBER"]
    }
  },
  "message": "success"
}
```

`token` is a signed JWT containing only the User's ID (`sub`), its issue time, and its expiry (30 days; renewed while in use, see Overview above). It carries no Role codes; Roles are read from MySQL on every request (see Overview above). `user.roles` in the response is the User's Roles at sign-in, for the frontend's convenience. Every subsequent request must send this token as `Authorization: Bearer {token}`.

If the email has no matching `User`: `403 Forbidden`, `error.code = "FORBIDDEN"`, message indicating the email is not registered — the frontend must not create a session.

If the User has `isActive = false`: `403 Forbidden`, `error.code = "FORBIDDEN"`, handled by the frontend the same way. AdAdd does not rely on the OAuth client's test-user list to stop deactivated members.

---

# Common Response Format

## Success

```json
{
  "data": {},
  "message": "success"
}
```

## Error

```json
{
  "error": {
    "code": "NOT_FOUND",
    "message": "Company not found"
  }
}
```

The fixed set of `error.code` values is `INVALID_REQUEST`, `UNAUTHORIZED`, `FORBIDDEN`, `NOT_FOUND`, `CONFLICT`, `INTERNAL_ERROR` (`apps/api/internal/handler/error.go`). A request body that exceeds its limit returns HTTP `413 Request Entity Too Large` with `error.code = "INVALID_REQUEST"`; parser details are not returned to the caller.

## Request Body Limits

JSON and other non-file request bodies are limited to 1 MiB. The multipart upload endpoints `POST /sponsorship-contents/{id}/drive-upload`, `POST /companies/bulk`, and `POST /users/bulk` are limited to 50 MiB for the entire request, including multipart overhead and the combined size of all files. The limit is enforced both from `Content-Length` and while reading requests without a declared length.

---

# User Management API

## Get Current User

Returns the authenticated user's information.

```
GET /users/me
```

Response:

```json
{
  "id": "user_id",
  "name": "山田太郎",
  "roles": [
    "SPONSORSHIP_MEMBER"
  ]
}
```

`roles` is the User's current role grants, by Role `code` (`spec/model.md#Role`) — never a client-supplied value.

---

## List Users

Returns every system user (see `spec/usecase.md` UC-12).

```
GET /users
```

Permission:

* Admin

---

## Create User

Registers a new system user.

```
POST /users
```

Request:

```json
{
  "studentId": "b1234567",
  "name": "田中",
  "email": "tanaka@example.com",
  "slackId": null
}
```

Permission:

* Admin

---

## Bulk Import Users

Creates many Users from a CSV in one request (Year-turnover pre-registration, `spec/frontend.md#CSV Import / Export`). Existing one-by-one `POST /users` stays for mid-cycle additions.

```
POST /users/bulk
```

`multipart/form-data` with file field `file`. Form field `dryRun=true` validates and returns the preview without writing. Omit or `false` to create the valid rows.

CSV is UTF-8 (BOM allowed). Header row required. Columns (names are exact):

| Header    | Required | Notes |
| --------- | -------- | ----- |
| studentId |          | |
| name      | yes      | |
| email     | yes      | unique vs existing Users and within the file |
| slackId   |          | |
| roles     |          | comma-separated Role `code`s (`spec/model.md#Role`); empty = no Role |

Each row is independent. Invalid / duplicate rows are returned in `errors` and skipped; valid rows are created (`isActive` true). Unknown Role codes fail that row.

Response:

```json
{
  "totalCount": 100,
  "successCount": 97,
  "errorCount": 3,
  "successfulRows": [],
  "errors": [
    { "rowNumber": 12, "message": "すでに登録されているメールアドレスです" }
  ]
}
```

`rowNumber` is 1-based including the header (first data row is 2). HTTP 400 if the file is missing, not CSV, or has no data rows.

Permission:

* Admin

---

## Update User

Edits a user's profile, or activates/deactivates them.

```
PATCH /users/{userId}
```

Example (deactivation):

```json
{
  "isActive": false
}
```

Role assignment is a separate call — see Grant Role / Revoke Role below (`spec/usecase.md` UC-12).

Permission:

* Admin

---

## List Roles

Returns the fixed set of 5 Roles (`spec/model.md#Role`) — master data, not user-creatable.

```
GET /roles
```

Permission:

* Admin

---

## Grant Role

Grants a Role to a User (adds to the User's roles).

```
POST /users/{userId}/roles
```

Request:

```json
{
  "roleId": "role_id"
}
```

Returns `409 Conflict` if the User already holds that Role (`userId` + `roleId` must be unique, `spec/model.md#Role`).

Permission:

* Admin

---

## Revoke Role

Removes a Role from a User (removes from the User's roles).

```
DELETE /users/{userId}/roles/{roleId}
```

Permission:

* Admin

---

# Festival Year API

## List Years

Returns every festival Year.

```
GET /years
```

Each Year includes its document issuer information (`spec/model.md#Year`): `issuerName`, `issuerPostalCode`, `issuerAddressLine1`, `issuerAddressLine2`, `issuerEmail`, `bankName`, `bankBranchName`, `bankAccountType`, `bankAccountNumber`, `bankAccountHolderName`. The frontend reads these when it generates an invoice or receipt (FR-015). The seal image is not Year data and has no API; it stays a static file in the repository (`apps/web/public/images/43rd_Stamp.png`, Issue #176).

---

## Past Years Are Read-Only

Only the active Year accepts changes. Every write to a record that belongs to a past Year, including `PATCH /payments/{paymentId}`, is rejected — see `spec/domain.md#Active Year and Past Years`.

Writes to a past Year are rejected with HTTP 409 `CONFLICT` and the message 過去の年度は閲覧のみです. The Year of a record is resolved through its owner:

| Endpoint | Year comes from |
| -------- | --------------- |
| `PATCH /years/{yearId}` | the Year itself |
| `POST /years/{yearId}/companies`, `POST /years/{yearId}/sponsorship-menus`, `POST /years/{yearId}/sponsorship-menus/copy-from-previous-year`, `PATCH /years/{yearId}/document-issuer` | `yearId` |
| `PATCH /companies/{id}/…` (company-status, phase, progress, company-contact), `POST /companies/{id}/assignments`, `POST /companies/{id}/confirmed-sponsorship` | the Company |
| `PATCH /confirmed-sponsorships/{confirmedSponsorshipId}`, `POST /confirmed-sponsorships/{confirmedSponsorshipId}/sponsorship-contents`, `POST /confirmed-sponsorships/{confirmedSponsorshipId}/payment` | the Contract's Company |
| `PATCH` / `DELETE /sponsorship-contents/{id}` and its `status`, `production-department`, `production`, `drive-upload` | the Sponsorship Content's Contract |
| `PATCH` / `DELETE /sponsorship-menus/{menuId}` | the Sponsorship Menu |
| `POST /advisor-assignments`, `DELETE /advisor-assignments/{id}` | `yearId` of the Advisor Assignment |

The check is enforced in the backend, regardless of Role (Administrator included). Reads (`GET`) are not restricted. Year-independent data — Companies, Users, Roles — is not affected.

Updating a Payment in the active Year may also change that Company's `progress` (see Update Payment Status). Past-Year Payments cannot be updated, so their related progress remains unchanged.

---

## Create Year

Creates a new festival Year and makes it the active Year (`isActive`). All other Years are deactivated.

```
POST /years
```

Request:

```json
{
  "name": "2027",
  "startDate": "2027-04-01",
  "endDate": "2027-11-30",
  "editionNumber": 46
}
```

`editionNumber` (optional integer) is the festival edition number (回数, e.g. 46 for the 46th festival). Used in Drive file naming (`spec/domain.md#Drive File Naming`). When omitted, it is copied from the previous Year along with issuer/bank attributes. The first Year, with no previous Year, starts null.

Side effect: bulk-generates a year-scoped `Company` for every existing `CompanyMaster` (see `spec/usecase.md` UC-01, `spec/domain.md#Company`). For each Company, `companyStatus` is computed automatically (Continuing/New — never Do Not Contact, see `spec/model.md#Value Objects` → `CompanyStatus`), `phase` defaults to `PHASE_3`, `progress` defaults to `NOT_CONTACTED`, and contact fields (`postalCode`, `address`, `phoneNumber`, `website`, `contactPersonName`, `contactEmailOrForm`, `memo`) are copied from that Company.

`startDate` and `endDate` are plain `YYYY-MM-DD` dates, the same format as the response.

Permission:

* Administrator

Side effect: the new Year's document issuer information (`issuer*`, `bank*`) and `editionNumber` are copied from the previous Year (`spec/model.md#Year`). The Administrator then edits them with Update Year / Update Document Issuer Information below.

---

## Update Document Issuer Information

Updates the issuer information and bank transfer account printed on the Year's invoices and receipts (FR-015, Issue #170). Replaces the constants that used to be hard-coded in `apps/web/src/lib/pdf/constants.ts`, so a change does not need a redeploy.

```
PATCH /years/{yearId}/document-issuer
```

Request (every field optional; omitted fields are unchanged):

```json
{
  "issuerName": "長岡技術科学大学 技大祭実行委員会",
  "issuerPostalCode": "〒940-2188",
  "issuerAddressLine1": "新潟県長岡市上富岡町1603-1",
  "issuerAddressLine2": "長岡技術科学大学内",
  "issuerEmail": "sponsorship-group@example.com",
  "bankName": "○○銀行（金融機関コード : 0000）",
  "bankBranchName": "○○支店（支店コード : 000）",
  "bankAccountType": "普通預金",
  "bankAccountNumber": "0000000",
  "bankAccountHolderName": "サンプル実行委員会"
}
```

Values are plain text and are printed as entered. Returns the updated Year.

A past Year is rejected like any other past-Year write (Past Years Are Read-Only above).

Permission:

* Administrator

---

## Update Year

Corrects a Year's name or period, e.g. after it was created with a typo (`spec/domain.md#Correcting a Year`).

```
PATCH /years/{yearId}
```

Request (all fields optional):

```json
{
  "name": "2027",
  "startDate": "2027-04-01",
  "endDate": "2027-11-30",
  "editionNumber": 46
}
```

`name`, `startDate`, `endDate`, and `editionNumber` use the same format as Create Year. `editionNumber` may be set to `null` to clear it. `isActive` is not accepted; it changes only through Create Year. Nothing the Year owns is changed.

A past Year is rejected with `409 CONFLICT` (see Past Years Are Read-Only). Whether a past Year's name should become correctable is not decided (Issue #172). An unknown `yearId` returns `404`.

Permission:

* Administrator

---

## No Year Deletion

There is no `DELETE /years/{yearId}`. A Year is never deleted, by any Role (`spec/domain.md#Year`). It owns that cycle's Companies, Sponsorship Menus, Contracts, and Payments, and the next Year's `companyStatus` is computed from it. A mistakenly created Year is corrected with Update Year instead.

---

# CompanyMaster API

## List Companies

Returns company master data.

```
GET /companies
```

Query:

| Parameter | Description          |
| --------- | -------------------- |
| keyword   | Company name search  |

Company status and sponsorship phase are per-Year attributes of `Company`, not `Company` — filter by them via `GET /years/{yearId}/companies` instead.

Example response item:

```json
{
  "id": "company_id",
  "companyName": "株式会社長岡テクノ",
  "companyNameKana": "ナガオカテクノ",
  "postalCode": "940-2188",
  "address": "新潟県長岡市上富岡町1603-1",
  "phoneNumber": "0258-00-0000",
  "website": "https://example.com",
  "contactPersonName": "山田太郎",
  "contactEmailOrForm": "yamada@example.com",
  "firstSponsorshipYear": "2015",
  "memo": ""
}
```

---

## Get Company

Returns a single Company (used by Company Form edit — `spec/frontend.md#Company Management`).

```
GET /companies/{id}
```

Same item shape as List Companies.

---

## Create Company

Creates new company master data.

```
POST /companies
```

Permission:

* Sponsorship Member / Administrator

---

## Bulk Import Companies

Creates many Companies from a CSV in one request (`spec/frontend.md#CSV Import / Export`). When a Year is active, each created Company is also registered into that Year as a Company, in the same operation. Existing one-by-one `POST /companies` stays for individual registration.

```
POST /companies/bulk
```

`multipart/form-data` with file field `file`. Form field `dryRun=true` validates and returns the preview without writing. Omit or `false` to create the valid rows.

CSV is UTF-8 (BOM allowed). Header row required. Columns (names are exact):

| Header               | Required | Notes |
| -------------------- | -------- | ----- |
| companyName          | yes      | unique vs existing Companies and within the file |
| companyNameKana      |          | |
| postalCode           |          | |
| address              |          | |
| phoneNumber          |          | |
| website              |          | |
| contactPersonName    |          | |
| contactEmailOrForm   |          | |
| firstSponsorshipYear |          | |
| memo                 |          | |
| previousYearContract |          | `あり` / `なし` / empty (= `なし`). Whether the company had a sponsorship contract in the Year before the active one. Any other value is an error row. |

Each row is independent. Invalid / duplicate rows are returned in `errors` and skipped; valid rows are created. Same response shape as Bulk Import Users (`totalCount` / `successCount` / `errorCount` / `successfulRows` / `errors`). HTTP 400 if the file is missing, not CSV, or has no data rows.

Duplicate `companyName` is an exact match: the database collation distinguishes every character difference, including dakuten, kana type, full/half width, and letter case (`spec/database.md#Character Set and Collation`). Normalize names before importing.

Company registration (when a Year is active):

* Every created Company gets a Company in the active Year. `phase` = `PHASE_3`, `progress` = `NOT_CONTACTED`, contact fields copied from the Company — the same defaults as Create Year.
* `companyStatus` is derived from `previousYearContract`: `あり` → `CONTINUING`, otherwise `NEW`. This is the input for history from before AdAdd (`spec/domain.md#Company Status`). The status itself is not accepted.
* Each item in `successfulRows` is the Company plus `companyStatus`, the status it will get (preview) or got (confirm) in the active Year.

When no Year is active, Companies are created without Companies, and `companyStatus` is omitted. A row with `previousYearContract` = `あり` is then an error row, so the fact is not lost: create the Year first (`spec/operations.md#Initial Data Migration`).

Confirm (`dryRun=false`) writes all valid rows in one transaction. If any write fails, nothing is created and the API returns an error. A success response means every row in `successfulRows` was created.

Permission:

* Sponsorship Member / Administrator

---

## Update Company

Updates company master data.

```
PATCH /companies/{companyId}
```

Updates the Company master only. Existing Company contact snapshots are not rewritten (`spec/model.md#Company`).

---

## Delete Company

Removes a Company from the master data.

```
DELETE /companies/{id}
```

Deletion is for removing a mistaken or duplicate registration. A Company that has a Company in any Year is rejected with `409 Conflict` — its sponsorship history (Companies, Contracts, Payments, Activity Logs) must not be lost (`spec/business.md` "History should never be deleted"). An unknown `id` returns `404`.

Permission:

* Administrator only — see Authorization Matrix (deletion is Administrator-only system-wide). Sponsorship Member's "Manage company master data" access is create/update only.

---

# Company API (Year-scoped)

## List Companies

Returns companies participating in a specific year.

```
GET /years/{yearId}/companies
```

Query:

| Parameter      | Description |
| -------------- | ----------- |
| keyword        | Company-name search (typo-tolerant / similar-term; not limited to exact substring) |
| companyStatus  | Company relationship history |
| phase          | Sponsorship outreach priority (this Year) |
| assigneeUserId | Sponsorship member |
| advisorUserId  | Advisor (match Companies whose assignee is supervised by this advisor in the same Year) |
| progress       | Sponsorship progress |
| hasContract    | Contract existence filter (`true` / `false`) |

The response joins `Company.companyName` / `companyNameKana` and the assigned member (`CompanyAssignment`, see Company Assignment API below) so each item is self-contained for list display. Contact fields on the item are this Year's Company snapshot, not a live join of the Company master:

```json
{
  "id": "company_id",
  "yearId": "year_id",
  "companyId": "company_id",
  "companyName": "株式会社長岡テクノ",
  "companyNameKana": "ナガオカテクノ",
  "companyStatus": "CONTINUING",
  "phase": "PHASE_1",
  "progress": "INVOICE_SENT",
  "assignedMemberId": "user_id",
  "assignedMemberName": "田中",
  "contractTotalAmount": 95000,
  "postalCode": "940-2188",
  "address": "新潟県長岡市上富岡町1603-1",
  "phoneNumber": "0258-00-0000",
  "website": "https://example.com",
  "contactPersonName": "山田太郎",
  "contactEmailOrForm": "yamada@example.com",
  "memo": "継続協賛企業",
  "notes": ""
}
```

`assignedMemberId`/`assignedMemberName` surface the Company's `CompanyAssignment`, which is domain-modeled as 0..1 (`spec/model.md#CompanyAssignment`) — there is at most one assignee, never a list.

`contractTotalAmount` is joined from the Company's `ConfirmedSponsorship` (0..1, 1:1 per `spec/model.md`) — `null` when no contract exists yet. Included so Dashboard-style aggregate views (spec/frontend.md#Dashboard) can sum contract amounts across a Year from this single list call, without an additional per-company round trip.

`advisorUserId` filtering is derived via `AdvisorAssignment` for the same `yearId`; Advisor names are not stored on Company itself (see `spec/requirements.md` FR-003 / FR-013).

---

## Create Company

Creates a year-scoped company record (the individual, mid-cycle registration path — see `spec/usecase.md` UC-01 Notes; bulk generation happens automatically via `POST /years`).

```
POST /years/{yearId}/companies
```

Request:

```json
{
  "companyId": "company_id"
}
```

`companyStatus` is computed server-side (Continuing/New, based on whether the CompanyMaster had a Company with a ConfirmedSponsorship in the immediately preceding Year — see `spec/model.md#Value Objects` → `CompanyStatus`) and must not be accepted from the request body. `phase` defaults to `PHASE_3`; `progress` defaults to `NOT_CONTACTED`. Contact snapshot fields are copied from the Company at creation.

---

## Get Company (Year-scoped)

Returns a single year-scoped Company (used by Company Detail — `spec/frontend.md#Company Detail`).

```
GET /years/{yearId}/companies/{id}
```

Same item shape as List Companies.

---

## Update Company Status

Updates the company's relationship history classification.

```
PATCH /years/{yearId}/companies/{companyId}/company-status
```

Example:

```json
{
  "companyStatus": "CONTINUING"
}
```

---

## Update Sponsorship Phase

Updates the outreach priority ranking for the current Year (see UC-02).

```
PATCH /companies/{companyId}/phase
```

Example:

```json
{
  "phase": "PHASE_1"
}
```

---

## Update Company Contact

Updates this Year's contact snapshot and overwrites the same fields on the Company master. Other Companies for that Company are not updated (`spec/model.md#Company`).

Writes a `COMPANY_CONTACT_UPDATED` Activity Log when at least one field actually changes.

```
PATCH /companies/{companyId}/company-contact
```

Request:

```json
{
  "postalCode": "940-2188",
  "address": "新潟県長岡市上富岡町1603-1",
  "phoneNumber": "0258-00-0000",
  "website": "https://example.com",
  "contactPersonName": "山田太郎",
  "contactEmailOrForm": "yamada@example.com",
  "memo": "継続協賛企業"
}
```

Permission:

* Sponsorship Member / Administrator

---

# Company Assignment API

## Assign Sponsorship Member

Assigns a sponsorship member to a company.

```
POST /companies/{id}/assignments
```

Request:

```json
{
  "userId": "user_id"
}
```

The body is `userId` only (`null` to clear). `CompanyAssignment` does not store a Role — the assignee's permissions come from their roles (`spec/model.md#Role`).

`CompanyAssignment` is domain-modeled as 0..1 per Company (`spec/model.md#CompanyAssignment`), so this endpoint always replaces any existing `CompanyAssignment` for the Company rather than adding a second row — sending `userId: null` clears the assignment.

Response status:

* `201` — a member is assigned, or the assignee changes.
* `200` — the assignment is cleared, or nothing changes (the current assignee is sent again, or `null` is sent when there is no assignee). Nothing changing writes no Activity Log (Issue #167).

Permission:

* Administrator

---

# Advisor Assignment API

## Assign Advisor

Adds an advisor to a sponsorship member for a given Year. A Sponsorship Member may have multiple Advisors within the same Year (no upper bound — `spec/model.md` constraint: Year + memberId + advisorId must be unique). This always creates a new `AdvisorAssignment` row; it never replaces an existing one. Assigning the same Advisor to the same Member in the same Year twice returns `409 Conflict` (see `spec/usecase.md` UC-03).

```
POST /advisor-assignments
```

Request:

```json
{
  "yearId": "year_id",
  "advisorUserId": "advisor_id",
  "memberUserId": "member_id"
}
```

Permission:

* Administrator

---

## Remove Advisor

Removes a single advisor assignment.

```
DELETE /advisor-assignments/{id}
```

Permission:

* Administrator

---

## List Advisor Assignments

Returns every AdvisorAssignment for a Year (used to build the member↔advisor table — see `spec/frontend.md#Advisor Assignment`). A single member may appear multiple times, once per Advisor.

```
GET /advisor-assignments?yearId={yearId}
```

---

# Confirmed Sponsorship API

## Get Confirmed Sponsorship

Returns confirmed sponsorship information. A Company has at most one confirmed sponsorship.

```
GET /companies/{id}/confirmed-sponsorship
```

Example response:

```json
{
  "id": "contract_id",
  "companyId": "company_id",
  "confirmedDate": "2026-06-01",
  "totalAmount": 100000,
  "remarks": ""
}
```

The contract has no assignee field. The assignee is the Company's current assignment — `assignedMemberId` / `assignedMemberName` on Get Company (`spec/domain.md#Confirmed Sponsorship`).

---

## Create Confirmed Sponsorship

Creates a confirmed sponsorship together with its Sponsorship Contents. A Company has at most one confirmed sponsorship — a second `POST` for the same Company returns `409 Conflict`.

```
POST /companies/{id}/confirmed-sponsorship
```

Request:

```json
{
  "confirmedDate": "2026-06-01",
  "remarks": "",
  "sponsorshipContents": [
    {
      "sponsorshipMenuId": "menu_id",
      "quantity": 1,
      "unitPrice": 80000,
      "isGoodsSponsorship": false,
      "productionSource": "COMPANY"
    },
    {
      "sponsorshipMenuId": "menu_id_2",
      "quantity": 1,
      "isGoodsSponsorship": true,
      "productionSource": null
    }
  ]
}
```

`sponsorshipContents` is required and must contain at least one item — an agreement always covers at least one Sponsorship Menu. Each item has the same fields, defaults, and rules as Add Sponsorship Content below (`unitPrice` defaulting, goods sponsorship forcing `0`, same Year, `isActive`). The contract and all of its Sponsorship Contents are created in one transaction: if any item is rejected, nothing is created, and the request can be sent again as it is.

`totalAmount` is not part of the request. The server calculates it as the sum of `quantity * unitPrice` across the created Sponsorship Contents (`spec/model.md#ConfirmedSponsorship`); a `totalAmount` sent by a client is ignored. Response: the created contract, including the calculated `totalAmount`.

The request has no assignee. A contract never introduces an assignment of its own; the assignee is always the Company's current `CompanyAssignment` (`spec/model.md#ConfirmedSponsorship`). A contract can be created while the Company has no assignee.

Errors:

* `404 Not Found` — the Company does not exist.
* `400 Bad Request` — `sponsorshipContents` is missing or empty; an item has no `sponsorshipMenuId`, `quantity < 1`, a negative `unitPrice`, or a `productionSource` that does not match its Sponsorship Menu's `requiresSubmission`; an item's Sponsorship Menu does not exist or belongs to a different Year.
* `409 Conflict` — the Company already has a contract; an item's Sponsorship Menu has `isActive = false`.

Writes one `CONTRACT_CREATED` Activity Log whose actor is the authenticated user who created the contract. Its message lists the Sponsorship Contents and the total, e.g. `契約を作成（パンフレット広告1P ×1、ホームページバナー広告 ×1（物品協賛）、合計 ¥80,000）`. The Sponsorship Contents created by this request do not write separate `CONTRACT_MENU_ADDED` entries.

Side effect: sets `Company.progress` to `CONFIRMED` (the contract's existence *is* what "confirmed" means — `spec/domain.md#Confirmed Sponsorship`), and writes a `PROGRESS_UPDATED` Activity Log when this actually changes the value. If previous progress was not already `CONFIRMED`, also sends a Slack mention to the assigned Sponsorship Member (UC-16, FR-014). Slack failure does not fail this request.

Trigger (why the member creates the contract — not an automated import):

* Google Forms submission (read by the member, transcribed by hand — UC-06)
* Manual registration by sponsorship member (email / face-to-face agreement)

---

## Update Confirmed Sponsorship

Updates confirmed sponsorship information.

```
PATCH /confirmed-sponsorships/{confirmedSponsorshipId}
```

Request: `confirmedDate` and/or `remarks`. Only the fields sent are changed. `totalAmount` is not accepted.

Writes one `CONTRACT_UPDATED` Activity Log when `confirmedDate` or `remarks` actually changes. The message names what changed: `契約日を「2026-06-01」から「2026-06-10」に更新`, `契約の備考を更新` (the remarks text itself is not copied into the log), or both joined with `、`.

`totalAmount` is maintained only by the server, as the sum of `quantity * unitPrice` across the contract's Sponsorship Contents (`spec/model.md#SponsorshipContent`). It is calculated when the contract is created and recalculated whenever Sponsorship Contents are added, updated, or removed (see Add Sponsorship Content below). Clients never send it; after a Sponsorship Content change they read the contract and Payment again instead of calculating the total themselves.

Payment synchronization, applied in the same transaction as every Sponsorship Content change:

* `WAITING` Payment, new total `> 0` — the Payment's `amount` is set to the new total.
* `WAITING` Payment, new total `= 0` (every remaining Sponsorship Content is goods sponsorship, or none remain) — a goods-sponsorship-only contract has no Payment (`spec/model.md#Payment`), so:
  * `receivedAmount` is `null` — the Payment is deleted and a `PAYMENT_REMOVED` Activity Log is written (`契約金額が0円になったため入金を削除（請求額 ¥80,000）`).
  * `receivedAmount` is set — money has already arrived, so the Sponsorship Content change is rejected with `409 Conflict`. The Finance Department sorts out the received money first.
* `CONFIRMED` Payment and the new total differs from the confirmed `amount` — the Sponsorship Content change is rejected with `409 Conflict`; AdAdd must not silently leave a confirmed payment inconsistent with the contract.

---

# Sponsorship Menu API

## List Sponsorship Menus

Returns available sponsorship menus for a year.

```
GET /years/{yearId}/sponsorship-menus
```

Example response:

```json
[
  {
    "id": "menu_id",
    "name": "パンフレット広告1P",
    "requiresSubmission": true,
    "defaultPrice": 80000,
    "maxQuantity": null
  }
]
```

`maxQuantity` is an optional sponsorship cap (`null` = unlimited) — see `spec/model.md#SponsorshipMenu`. Accepted on Create/Update; omitted or `null` means unlimited. Values must be an integer ≥ 1. Surfaced as a fill-ratio on `spec/frontend.md#Ad Material Progress`.

---

## Create Sponsorship Menu

Creates a new yearly sponsorship menu.

```
POST /years/{yearId}/sponsorship-menus
```

Permission:

* Sponsorship Member / Administrator

Example request:

```json
{
  "name": "企業ブース",
  "defaultPrice": 50000,
  "requiresSubmission": false,
  "isActive": true,
  "maxQuantity": 8
}
```

Omit `maxQuantity` (or send `null`) for an unlimited menu.

---

## Update Sponsorship Menu

```
PATCH /sponsorship-menus/{menuId}
```

Accepts the same fields as Create, including `maxQuantity` (`null` clears the cap).

Changing `requiresSubmission` does not rewrite existing Sponsorship Contents that reference this menu; their `productionSource` and `status` stay as stored. Such a Sponsorship Content may then no longer match the `productionSource` rule; it is kept, and is corrected only when `productionSource` is sent again (`spec/model.md#ProductionSource`). Setting `isActive` to `false` stops the menu from being added to contracts (see Add Sponsorship Content) without touching existing Sponsorship Contents.

---

## Copy Sponsorship Menus from the Previous Year

Copies the Sponsorship Menus of the Year immediately preceding `yearId` into `yearId` (`spec/domain.md#Copying Menus from the Previous Year`). It is run by hand after a new Year is created; Create Year never copies menus. The copied menus are then edited as usual (Update Sponsorship Menu), e.g. to change prices.

```
POST /years/{yearId}/sponsorship-menus/copy-from-previous-year
```

No request body. Each source menu becomes a new Sponsorship Menu in `yearId` with the same `name`, `defaultPrice`, `requiresSubmission`, `isActive`, and `maxQuantity`. The source Year's menus are not changed.

`yearId` must be the active Year — a past Year is rejected with `409 CONFLICT` (see Past Years Are Read-Only). A Year with no preceding Year returns `409 CONFLICT`.

Not decided yet (Issue #172): what happens when the target Year already has a menu with the same name (menu names are unique within a Year), and whether menus with `isActive = false` are copied.

Permission:

* Sponsorship Member / Administrator — the same as Create Sponsorship Menu

---

## Delete Sponsorship Menu

```
DELETE /sponsorship-menus/{menuId}
```

Deletion is for removing a mistaken registration. A Sponsorship Menu referenced by any Sponsorship Content is rejected with `409 Conflict`; to stop offering such a menu, set `isActive` to `false` instead. An unknown `menuId` returns `404`.

Permission:

* Administrator only — see Authorization Matrix (deletion is Administrator-only system-wide). Sponsorship Member's "Manage menus" access is create/update only.

---

# Sponsorship Content API

## List Sponsorship Contents

Returns the Sponsorship Contents belonging to a contract.

```
GET /confirmed-sponsorships/{confirmedSponsorshipId}/sponsorship-contents
```

Example response:

```json
[
  {
    "id": "sponsorship_content_id",
    "sponsorshipMenuId": "menu_id",
    "quantity": 1,
    "unitPrice": 80000,
    "isGoodsSponsorship": false,
    "productionSource": "COMPANY",
    "productionDepartment": null,
    "status": "WAITING",
    "files": [],
    "fileCount": 0,
    "isSubmitted": false,
    "allowUpload": true,
    "allowDelete": true,
    "allowReview": false,
    "allowStatusChange": false,
    "driveUrl": null,
    "driveFileName": null,
    "remarks": ""
  }
]
```

`files` contains every undeleted `AdDataFile`, ordered by creation time and ID. `fileCount` is `files.length`; `isSubmitted` is true when `fileCount > 0` and is independent of workflow status. Each file includes `submissionId`, uploader metadata, and current review state. `currentSubmission`, `reviewIndicator` (`NONE`, `UNREVIEWED`, or `REVIEWED`), `allowReview`, and `allowStatusChange` are also returned. `driveUrl` and `driveFileName` remain deprecated read-only compatibility fields.

`status` is one of `WAITING / PROVISIONAL_SUBMITTED / MATERIAL_COMPLETED / REQUESTED / COMPANY_REVIEWING / COMPLETED / SUBMITTED`; `PRODUCING` is accepted only as a legacy stored value when reading old data and cannot be written. `productionSource` is `COMPANY / COMMITTEE / CONTINUED`, or `null` when the referenced Sponsorship Menu has `requiresSubmission = false` (`spec/model.md#ProductionSource`). `productionDepartment` is `DOCUMENT_CREATION_DEPARTMENT / PRODUCTION_BUREAU / SOCIAL_MEDIA_DEPARTMENT`, or `null` — always `null` unless `productionSource` is `COMMITTEE` (`spec/model.md#ProductionDepartment`).

---

## List Sponsorship Contents Across a Year

Returns every Sponsorship Content contracted during a Year, joined with its Company / Contract for cross-contract views (see `spec/frontend.md#Sponsorship Content List` — used by Sponsorship Members to track production/submission status across all companies at once, UC-07/UC-08).

```
GET /years/{yearId}/sponsorship-contents
```

Query:

| Parameter          | Description                    |
| ------------------- | ------------------------------- |
| companyName         | Company name search (substring) |
| sponsorshipMenuId   | Filter by Sponsorship Menu       |
| status              | Filter by Sponsorship Content status   |
| productionSource      | Filter by production type        |
| productionDepartment | Filter by `COMMITTEE` production department |

`productionSource=COMMITTEE` matches every `COMMITTEE` Sponsorship Content, whether or not `productionDepartment` is assigned and whichever department it is. `productionDepartment` matches only `COMMITTEE` Sponsorship Contents assigned to that department.
An unsupported `productionDepartment` code returns `400 Bad Request`.

Each item additionally includes `productionDepartment`, `companyName`, `companyId`, `assignedMemberId`, and `assignedMemberName` (joined from the owning Contract's Company and its CompanyAssignment), and `sponsorshipMenuName` (joined from the referenced Sponsorship Menu) so the list doesn't require a second round trip per row. A Sponsorship Menu referenced by a Sponsorship Content cannot be deleted; a delete attempt returns `409 Conflict` (see Delete Sponsorship Menu).

---

## Add Sponsorship Content

Adds a sponsorship menu to a contract.

```
POST /confirmed-sponsorships/{confirmedSponsorshipId}/sponsorship-contents
```

Request:

```json
{
  "sponsorshipMenuId": "menu_id",
  "quantity": 1,
  "unitPrice": 80000,
  "isGoodsSponsorship": false,
  "productionSource": "COMPANY"
}
```

`unitPrice` defaults to the referenced `SponsorshipMenu.defaultPrice` when omitted (`spec/model.md#SponsorshipContent`). When `isGoodsSponsorship` is true, `unitPrice` is forced to `0` (goods sponsorship must not inherit `defaultPrice`). `sponsorshipMenuId` must belong to the same Year as the contract's Company. A Sponsorship Menu with `isActive = false` is rejected with `409 CONFLICT`. `productionSource` is required (`COMPANY` / `COMMITTEE` / `CONTINUED`) when the Sponsorship Menu has `requiresSubmission = true`, and must be omitted or `null` when it is `false` (`spec/model.md#ProductionSource`). A new Sponsorship Content starts with `status = WAITING` for every production type (`spec/model.md#SponsorshipContent`). `productionDepartment` is not part of this request — a new Sponsorship Content always starts with `productionDepartment = null`, and the department is assigned afterwards (Assign Sponsorship Content Production Department below). The quantity is not checked against `SponsorshipMenu.maxQuantity`: the cap is a guide shown on the screens (`spec/model.md#SponsorshipMenu`). Adding a Sponsorship Content recalculates the parent Contract's `totalAmount` (see Update Contract above) and applies the Payment synchronization / confirmed-payment conflict rule described there.

Errors: `404 Not Found` when the contract does not exist; `400 Bad Request` when `sponsorshipMenuId` is missing, the Sponsorship Menu does not exist or belongs to a different Year, `quantity < 1`, `unitPrice` is negative, or `productionSource` breaks the rule above; `409 Conflict` for an inactive Sponsorship Menu or a Payment conflict (Update Contract above).

Writes a `CONTRACT_MENU_ADDED` Activity Log: `「パンフレット広告1P」を追加（数量 1、単価 ¥80,000）`, or `「パンフレット広告1P」を物品協賛として追加（数量 1）` for goods sponsorship.

---

## Update Sponsorship Content

Edits an existing Sponsorship Content (e.g. quantity, goods-sponsorship flag, production type — corrected after creation, distinct from the status/production sub-resources below).

```
PATCH /sponsorship-contents/{id}
```

Request (all fields optional):

```json
{
  "quantity": 2,
  "unitPrice": 80000,
  "isGoodsSponsorship": false,
  "productionSource": "COMPANY"
}
```

Same `unitPrice`/`isGoodsSponsorship` defaulting rule as Add Sponsorship Content. Recalculates the parent Contract's `totalAmount` and applies the Payment synchronization / confirmed-payment conflict rule described in Update Contract above.

When `productionSource` is sent, it must satisfy the rule in Add Sponsorship Content against the Sponsorship Menu's current `requiresSubmission`, or the request returns `400 Bad Request`. Sending `null` explicitly clears it (allowed only when the menu does not require submission); omitting it leaves the stored value. An update that does not send `productionSource` is accepted even when the stored value no longer matches the menu (`spec/model.md#ProductionSource`). When it changes on a submission-required menu, the server clears `productionDepartment` if the new value is not `COMMITTEE` and resets `status` to `WAITING` when there are no active files; active files keep it `SUBMITTED`. Clearing `productionSource` for a menu that no longer requires submission retains the existing status.

`productionDepartment` and `status` are not part of this request; they have their own endpoints below, with narrower permissions. When this request changes `productionSource` from `COMMITTEE` to another value, the server sets `productionDepartment` to `null` in the same update (`spec/model.md#SponsorshipContent`).

Writes one `CONTRACT_MENU_UPDATED` Activity Log when `quantity` or `unitPrice` actually changes (including a `unitPrice` forced to `0` by `isGoodsSponsorship`): `「パンフレット広告1P」の数量を「1」から「2」に更新`, `「パンフレット広告1P」の単価を「¥80,000」から「¥0」に更新`, or both joined with `、`.
If changing `productionSource` also changes `status`, it additionally writes the usual `CONTRACT_MENU_STATUS_UPDATED` Activity Log for that transition.

Permission:

* Sponsorship Member / Administrator — every field
* Advertisement Manager — `403 Forbidden` (production type selection remains Sponsorship Member work; department assignment has its own endpoint).

---

## Delete Sponsorship Content

Removes a Sponsorship Content and recalculates the parent Contract's `totalAmount`, applying the Payment synchronization / confirmed-payment conflict rule described in Update Contract.

```
DELETE /sponsorship-contents/{id}
```

Writes a `CONTRACT_MENU_REMOVED` Activity Log: `「パンフレット広告1P」を削除`. When the deletion brings the total to `0`, the Payment rule in Update Contract above applies (the Payment may be removed, with its own `PAYMENT_REMOVED` entry).

Permission:

* Administrator only — see Authorization Matrix (deletion is Administrator-only system-wide). Exposed as a per-line UI action on Company Detail, shown only to Administrator and guarded by a confirmation step (`spec/frontend.md#Company Detail`).

---

## Update Sponsorship Content Status

Updates production progress.

```
PATCH /sponsorship-contents/{id}/status
```

Example:

```json
{
  "status": "REQUESTED",
  "acknowledgeAutomaticState": false
}
```

Advertisement Manager / Administrator may select every current workflow status for recovery except deprecated `SUBMITTED` and obsolete `PRODUCING`. Sending `PRODUCING` returns `400 Bad Request`; existing stored values remain readable. Setting a normally automatic state (`PROVISIONAL_SUBMITTED`, `MATERIAL_COMPLETED`, or `COMPLETED`) requires `acknowledgeAutomaticState: true`; otherwise the API returns `409 Conflict` with code `AUTOMATIC_STATUS_CONFIRMATION_REQUIRED`. Every actual change appends a workflow event. Past Years return `409 Conflict`.

For a menu that does not require submission (`productionSource = null`), any non-`SUBMITTED` `SponsorshipContentStatus` may be set while no active files exist. For a submission-required menu, allowed manual states are:

| `productionSource` | `productionDepartment` | Allowed manual status |
| --- | --- | --- |
| `COMPANY` / `CONTINUED` | `null` | `WAITING` only |
| `COMMITTEE` | `null` | No status changes |
| `COMMITTEE` | assigned | `WAITING` / `REQUESTED` |

`SUBMITTED` cannot be set directly: adding the first file sets it, and deleting the last active file resets it to `WAITING`. A status that is not allowed for the current production type or conflicts with the file-derived state returns `409 Conflict`.

Permission:

* Advertisement Manager / Administrator (superuser)

Every other Role, Sponsorship Member included, receives `403 Forbidden`. The restriction is enforced in the backend, not only by hiding the control (Issue #126).

For a new Sponsorship Content, `status` is `WAITING` for all production types. When changing `productionSource` on a submission-required menu, the status is reset to `WAITING` if there are no active files; otherwise it remains `SUBMITTED`. Existing data is normalized once: active files set `SUBMITTED`; every fileless `COMPANY` / `CONTINUED` / `COMMITTEE` menu becomes `WAITING`. Existing `COMMITTEE` rows cannot be assigned to a production department automatically, so they remain unassigned until an Advertisement Manager selects the department and may then move them to `REQUESTED`.

---

## Assign Sponsorship Content Production Department

Assigns, changes, or clears the committee department that produces a `COMMITTEE` Sponsorship Content (`spec/domain.md#Sponsorship Content Production Department`, Issue #127).

```
PATCH /sponsorship-contents/{id}/production-department
```

Request:

```json
{
  "productionDepartment": "PRODUCTION_BUREAU"
}
```

`productionDepartment` is one of `DOCUMENT_CREATION_DEPARTMENT / PRODUCTION_BUREAU / SOCIAL_MEDIA_DEPARTMENT`, or `null` to clear it. `productionSource` is not changed — it stays `COMMITTEE`.

Validation:

* The Sponsorship Content's `productionSource` must be `COMMITTEE`. Otherwise (`COMPANY`, `CONTINUED`, or `null` because the menu does not require submission) the request returns `400 Bad Request` — a department cannot be assigned. Clearing with `null` follows the same rule.
* An unknown value returns `400 Bad Request`.

Does not change `totalAmount` and does not create an Activity Log entry (production changes are outside the recorded scope; whether to record them is undecided — Issue #172). Rejected for a past Year like every other Sponsorship Content write (Past Years Are Read-Only above).

Permission:

* Advertisement Manager / Administrator (superuser)

Every other Role, Sponsorship Member included, receives `403 Forbidden`.

---

## Legacy Production Information (compatibility)

Registers production remarks and, when `driveFolderUrl` is supplied, appends one Drive-file reference. This endpoint remains for old clients; new clients use the files sub-resource below.

```
PATCH /sponsorship-contents/{id}/production
```

Request:

```json
{
  "driveFolderUrl": "https://drive.google.com/...",
  "driveFileName": "広告資料.pdf",
  "remarks": "企業確認済み"
}
```

When a file URL is supplied, the write follows the same rules as Add Sponsorship Content Files and sets the file-derived submitted state. `driveFileName` is optional only for compatibility and defaults to `資料`.

Permission (both calls):

* Sponsorship Member / Advisor / Advertisement Manager / Administrator

Both operations are rejected with `409 Conflict` for a past Year.

---

## List Sponsorship Content Files

```
GET /sponsorship-contents/{id}/production/files
```

Returns active file references ordered by `createdAt`, then `id`. Reading is available to every authenticated User.

## Add Sponsorship Content Files

```
POST /sponsorship-contents/{id}/production/files
```

One request appends one or more references:

```json
{
  "files": [
    { "driveUrl": "https://drive.google.com/file/d/1/view", "driveFileName": "表面.pdf" },
    { "driveUrl": "https://drive.google.com/file/d/2/view", "driveFileName": "裏面.pdf" }
  ]
}
```

`files` must contain at least one item and every URL/name must be non-empty. The operation is transactional and creates one `AdDataSubmission`. `COMPANY` / `CONTINUED` uploads and `COMMITTEE` material uploads set `PROVISIONAL_SUBMITTED`. A `COMMITTEE` upload with `category=完成` is a final-data upload, is allowed only to Advertisement Manager / Administrator after the production flow, skips review, and sets `COMPLETED`. Permission for normal material upload: Sponsorship Member / Advisor / Advertisement Manager / Administrator; active Year only.

## Get Sponsorship Content Review Workflow

```
GET /sponsorship-contents/{id}/review-workflow
```

Returns the checklist definition for the current submission kind, current and historical submissions with their files/reviews, and the append-only event timeline. Material has four checklist items; Ad Data adds the medium-specific size/ratio/count item. Every authenticated User may read it.

## Review Sponsorship Content Submission

```
POST /sponsorship-contents/{id}/submissions/{submissionId}/review
```

Request contains one entry for every active file and one result (`PASS`, `FAIL`, or `NOT_APPLICABLE`) for every checklist code. It may also contain an optional review-wide `note` for checklist-external findings; the server trims it and rejects more than 2,000 characters. The current submission only may be reviewed. Omitted files/codes, unknown codes/results, or already-reviewed submissions return `409 Conflict`. Completion requires every value to be `PASS` or `NOT_APPLICABLE` **and** an empty note; then `COMPANY` / `CONTINUED` becomes `COMPLETED` and `COMMITTEE` becomes `MATERIAL_COMPLETED`. Any `FAIL` value or non-empty note makes the status `WAITING`. In that case, the API builds a message containing the failed items and/or note and mentions the Company's assigned Sponsorship Member using their `User.slackId`. Slack success/failure and the sent feedback are recorded in workflow history and returned as `slackDelivery`; failure does not roll back the review. Permission: Advertisement Manager / Administrator; active Year only.

```json
{
  "note": "ロゴの余白も確認してください。",
  "files": [{
    "fileId": "file-id",
    "items": {
      "TEXT_OUTLINED": "PASS",
      "COLOR_MODE_CMYK": "PASS",
      "PHOTOS_EMBEDDED": "NOT_APPLICABLE",
      "LOGO_BACKGROUND_TRANSPARENT": "PASS",
      "MEDIA_REQUIREMENTS_MET": "FAIL"
    }
  }]
}
```

Upload does not reject a file because of its extension or MIME type. The logo item explains that PDF and PNG are both accepted.

The existing multipart `POST /sponsorship-contents/{id}/drive-upload` remains compatible with a single `file` part and additionally accepts repeated `files` parts. The request contains `folderId` and file bodies; it does not contain a Google access token. The API uploads as the configured dedicated Google account and persists each returned `driveFileId`. Every successfully uploaded Drive file is appended as a separate reference in one database transaction. If the dedicated integration is unavailable, the endpoint returns `503 Service Unavailable` without adding a reference.

Each uploaded file is renamed in Drive as `<edition>_<company name>_<sponsorship menu name>_<production type>_<data category><extension>` (`spec/domain.md#Drive File Naming`):

* `<edition>` — the Year's `editionNumber` (回数). When the Year has no edition number, the naming falls back to the legacy format: `<folders>_<production type>_<company name><extension>` (folder names from root to upload folder joined with `_`).
* `<company name>` — the Company's company name.
* `<sponsorship menu name>` — the referenced Sponsorship Menu's name.
* `<production type>` — the Sponsorship Content's production type label: `企業` (`COMPANY`), `委員` (`COMMITTEE`), `継続` (`CONTINUED`). A Sponsorship Content with no production type (its Sponsorship Menu does not require submission) omits this part.
* `<data category>` — the data category (データ区分): `素材`, `仮完成`, or `完成`, provided in the `category` form field. Present only when the field is sent (auto-upload mode). Omitted otherwise (manual-upload mode).
* When a file with the same generated name already exists in the target folder, a sequential number is appended before the extension: `_2`, `_3`, etc. Example: `45_企業名A_パンフレット広告_委員_素材.png`, then `45_企業名A_パンフレット広告_委員_素材_2.png`.
* When one request uploads several files, each name also gets `_<two-digit sequence>_<original file name without extension>` before the extension, e.g. `45_企業名A_パンフレット広告_企業_完成_01_表面.pdf`.

Every body is created as a new Drive file even when another file in the folder has the same display name. If a later upload or the database transaction fails, the API makes a best-effort attempt to move the files created by that request to trash; no incomplete reference is committed.

## Update Sponsorship Content File

```
PATCH /sponsorship-contents/{id}/production/files/{fileId}
```

Updates `driveUrl` and/or `driveFileName` on the named active reference. At least one field is required. Permission: Sponsorship Member / Advisor / Advertisement Manager / Administrator; active Year only.

## Delete Sponsorship Content File

```
DELETE /sponsorship-contents/{id}/production/files/{fileId}
```

Moves the Google Drive body to trash (`trashed = true`) as the dedicated Google account, then soft-deletes the reference. If Drive rejects the operation, AdAdd leaves the reference active and returns an error. If it was the final active file, the Sponsorship Content leaves the submitted state and returns to `WAITING` — also for a `CONTINUED` Sponsorship Content: its design is complete, but whether it is submitted is decided only by its Drive files. Permanent Drive deletion is never used. Permission: Sponsorship Member / Advisor / Advertisement Manager / Administrator; active Year only. This exception does not weaken Administrator-only deletion of Company, Sponsorship Menu, or Sponsorship Content records.

---

# Payment API

## Get Payment Status

```
GET /confirmed-sponsorships/{confirmedSponsorshipId}/payment
```

Example response:

```json
{
  "id": "payment_id",
  "confirmedSponsorshipId": "confirmed_sponsorship_id",
  "amount": 100000,
  "receivedAmount": 99340,
  "remarks": "振込手数料 660 円を差し引いて入金",
  "status": "WAITING",
  "confirmedAt": null,
  "confirmedById": null,
  "confirmedByName": null
}
```

`amount` is the billed amount (the contract total). `receivedAmount` is the amount actually received, `null` until the Finance Department records it. The difference is not returned; clients compute `receivedAmount − amount` for display (`spec/model.md#Payment`).

Returns `404` if the contract has no Payment (e.g. a goods-sponsorship-only contract with `totalAmount = 0` — see Create Payment below).

---

## List Payments Across a Year

Returns every Payment for a Year's Contracts, joined with Company / Company / confirming User for cross-contract views (see `spec/frontend.md#Finance Management` — used by the Finance Department to track income confirmation across every Company at once, UC-09; also the data source for Dashboard's payment counts, spec/frontend.md#Dashboard).

```
GET /years/{yearId}/payments
```

Query:

| Parameter | Description            |
| --------- | ----------------------- |
| status    | Filter by Payment status |

Each item additionally includes `companyName`, `companyNameKana` (for bank-transfer-record matching, see `spec/frontend.md#Payment List`) and `companyId` (joined from the owning Contract's Company), `assignedMemberName` (joined from the Company's `CompanyAssignment`), and `confirmedByName` (joined from the confirming User, when set) so the list doesn't require a second round trip per row. `receivedAmount` and `remarks` are included as on Get Payment Status. Companies cannot be deleted through the API, so their Payments are not omitted on that basis.

---

## Create Payment

Creates the Payment record for a contract, once its Sponsorship Contents are in place and `totalAmount > 0` (`spec/domain.md#Confirmed Sponsorship`). `amount` defaults to the contract's current `totalAmount`. A contract has at most one Payment — a second `POST` returns `409 Conflict`; a contract with no Sponsorship Content, or with `totalAmount = 0` (goods-sponsorship-only), is rejected with `409 Conflict`. An unknown `confirmedSponsorshipId` returns `404`.

While the Payment remains `WAITING`, later Sponsorship Content changes keep `Payment.amount` synchronized with the contract total. After the Payment is `CONFIRMED`, Sponsorship Content changes that would alter the total return `409 Conflict` until Finance moves the Payment back to `WAITING`.

```
POST /confirmed-sponsorships/{confirmedSponsorshipId}/payment
```

Response `status` starts at `WAITING`, with `receivedAmount` `null` and `remarks` empty.


---

## Update Payment Status

```
PATCH /payments/{paymentId}
```

Permission:

* Finance Department

Confirms a payment once the Finance Department has verified the bank transfer (see `spec/usecase.md` UC-09). `confirmedAt`/`confirmedById` are set server-side from the authenticated user and current timestamp — not part of the request body. `status` is one of `WAITING / CONFIRMED` only (no `CANCELLED`). Moving `status` back to `WAITING` clears `confirmedAt`/`confirmedById` server-side.

Side effects on `Company.progress`, in the same transaction, so that progress always matches the Payment (`spec/domain.md` → Lifecycle → Sponsorship Progress Consistency):

* `status` becomes `CONFIRMED` → `progress` becomes `PAYMENT_RECEIVED` (協賛金入金). If `progress` is already `RECEIPT_SENT` (領収書送付), it is kept.
* `status` moves from `CONFIRMED` back to `WAITING` → if `progress` is `PAYMENT_RECEIVED` or `RECEIPT_SENT`, it becomes `CONFIRMED` (協賛確定). Other values are kept.

Each actual progress change writes a `PROGRESS_UPDATED` Activity Log, in addition to `PAYMENT_STATUS_UPDATED`. The rule follows the `status` change however it is triggered, including when the actual received amount decides it (Issue #171). Whether the move back to `CONFIRMED` sends the Slack mention (FR-014) is not decided (Issue #172).

Example:

```json
{
  "status": "CONFIRMED"
}
```

The request may also carry `receivedAmount` and `remarks` (each optional; omitted fields are unchanged), with or without a `status` change (Issue #171):

```json
{
  "receivedAmount": 99340,
  "remarks": "振込手数料 660 円を差し引いて入金",
  "status": "CONFIRMED"
}
```

* `receivedAmount` may differ from `amount`. A difference does not reject the request — confirming with a bank-fee deduction or an overpayment is allowed, with the reason in `remarks`.
* For a split payment, `receivedAmount` is sent as the cumulative total received so far, with `status` left `WAITING` until the full amount is in. There is no partial-payment status.
* `amount` is not part of this request. It stays synchronized from the contract total (Create Payment above).
* **`receivedAmount` is required to confirm.** A change to `CONFIRMED` is rejected with HTTP 400 if, after applying the request, `receivedAmount` would be `null`. The UI pre-fills the input with `amount` (the billed amount).
* `receivedAmount` and `remarks` can be changed while the Payment stays `CONFIRMED` — send them without `status`. The Payment does not need to go back to `WAITING`.
* Moving `status` back to `WAITING` keeps `receivedAmount`.
* Every change of `receivedAmount` or `remarks` is recorded in 活動記録 as `PAYMENT_DETAILS_UPDATED` (event type defined with Issue #172).

Errors: `404 Not Found` when the Payment does not exist; `400 Bad Request` for a `status` other than `WAITING` / `CONFIRMED`, a negative or malformed `receivedAmount`, an empty update, or confirming while `receivedAmount` is `null`.

---

# Progress API

## Get Sponsorship Progress

Returns the Company's current sponsorship progress.

```
GET /companies/{id}/progress
```

Example:

```json
{
  "progress": "PAYMENT_RECEIVED"
}
```

`progress` is one of `NOT_CONTACTED / MATERIALS_SENT / CONFIRMED / INVOICE_SENT / PAYMENT_RECEIVED / RECEIPT_SENT / DECLINED / PENDING` (`spec/model.md#Enumerations` → `SponsorshipProgress`). This endpoint returns only the current value; historical events are handled by Activity Log APIs below.

---

## Update Sponsorship Progress

```
PATCH /companies/{id}/progress
```

Example:

```json
{
  "progress": "MATERIALS_SENT"
}
```

Consistency with the contract (`spec/domain.md` → Lifecycle → Sponsorship Progress Consistency) — rejected with `409 CONFLICT`:

* `progress` = `CONFIRMED` while the Company has no contract. Create the contract instead; that sets `CONFIRMED`.
* `progress` = `NOT_CONTACTED`, `MATERIALS_SENT`, `DECLINED`, or `PENDING` (pre-contract stages) while a contract exists. If the company declines after contracting, the contract must be deleted first. `INVOICE_SENT` is a post-contract stage and is allowed while a contract exists.
* `progress` = `PAYMENT_RECEIVED` unless the contract's Payment is `CONFIRMED` (also when there is no contract or no Payment). It is reached only by confirming the Payment (Update Payment Status).
* `progress` = `RECEIPT_SENT` when there is no contract, or while the contract's Payment is not `CONFIRMED`. Whether a goods-only contract (no Payment) may use `RECEIPT_SENT` is not decided (Issue #172).
Side effect: when `progress` changes to `CONFIRMED` from any other value, send a Slack mention to the assigned Sponsorship Member (UC-16, FR-014). A no-op if Slack is not configured, if nobody is assigned, or if they have no `slackId`. Slack failure does not fail this request.

Writes a `PROGRESS_UPDATED` Activity Log only when the value actually changes.

---

# Activity Log API（活動記録）

## List Activity Logs for a Company

Returns 活動記録 entries for the target Company, newest first.

```
GET /companies/{id}/activity-logs
```

Response item example:

```json
{
  "id": "activity_log_id",
  "companyId": "company_id",
  "eventType": "PROGRESS_UPDATED",
  "message": "進捗を「資料送付」から「請求書送付」に更新",
  "createdAt": "2026-07-28T07:20:00Z",
  "createdById": "user_id",
  "createdByName": "田中"
}
```

Permission:

* Sponsorship Member
* Advisor
* Advertisement Manager
* Administrator

活動記録 is sales history. A User whose only Role is Finance, or who has no Role, receives `403` (UC-14, Authorization Matrix "View 活動記録"; Issue #167). Such a User still opens the Company itself.

Most entries are system-generated. `MANUAL_NOTE` entries are created, edited, or deleted by users (see Create / Update / Delete Manual Note below).

`message` is written in Japanese using the same business labels as the UI (`spec/frontend.md` Principle 2). Legacy English messages (`Progress changed from …`, `Member assigned to Company`, …) and raw-enum Japanese (`進捗を MATERIALS_SENT から …`) are normalized to business labels on read — rows are not UPDATEd. `createdAt` is ISO-8601; the UI always displays it in JST (Asia/Tokyo).

`eventType` is one of:

| eventType | Written when |
| --- | --- |
| `PROGRESS_UPDATED` | `Company.progress` changes, by hand or as a side effect of Create Contract / Update Payment Status |
| `COMPANY_STATUS_UPDATED` | `Company.companyStatus` changes |
| `PHASE_UPDATED` | `Company.phase` changes |
| `COMPANY_CONTACT_UPDATED` | the Company's contact information changes (Update Company Contact) |
| `ASSIGNMENT_UPDATED` | CompanyAssignment is set or cleared |
| `CONTRACT_CREATED` | a Confirmed Sponsorship is created (actor = who made the contract) |
| `CONTRACT_UPDATED` | a contract's `confirmedDate` or `remarks` changes |
| `CONTRACT_MENU_ADDED` | a Sponsorship Content is added |
| `CONTRACT_MENU_UPDATED` | a Sponsorship Content's `quantity` or `unitPrice` changes |
| `CONTRACT_MENU_REMOVED` | a Sponsorship Content is deleted |
| `CONTRACT_MENU_STATUS_UPDATED` | a Sponsorship Content's status changes |
| `AD_MATERIAL_UPLOADED` | an ad-material Drive reference is registered or uploaded |
| `AD_MATERIAL_TRASHED` | its Drive file is moved to trash and the reference is soft-deleted |
| `PAYMENT_STATUS_UPDATED` | a Payment is confirmed, or moved back from `CONFIRMED` to `WAITING` |
| `PAYMENT_REMOVED` | a `WAITING` Payment is deleted because its contract's total became `0` (Update Contract → Payment synchronization) |
| `PAYMENT_DETAILS_UPDATED` | a Payment's actual received amount or remarks change (the fields are defined by Issue #170 / #171) |
| `MANUAL_NOTE` | a user records an interaction that happened outside AdAdd (see Create Manual Note below) |

An entry is written only when the value actually changes; saving the same value writes nothing. The `message` names what changed in business language (e.g. `「パンフレット広告1P」の数量を「1」から「2」に更新`, `入金確認を取り消し`). An `ASSIGNMENT_UPDATED` message names the members: `担当メンバーを「鈴木」に設定`, `担当メンバーを「鈴木」から「田中」に更新`, `担当メンバー「田中」を解除`.

Not recorded: Sponsorship Content `productionSource`, production-department changes, and `PATCH /companies/{companyId}` (Company master only — there is no Company to attach the entry to). Drive-file registration/upload and trash are recorded by the two ad-material events above.

`MANUAL_NOTE` entries carry two additional fields in the response:

* `contactMethod` — `EMAIL` / `PHONE` / `VISIT` / `OTHER` (always present on `MANUAL_NOTE`; `null` on other event types).
* `nextContactDate` — ISO-8601 date or `null`.
* `updatedAt` — ISO-8601 datetime or `null`. Set when the note has been edited.

These fields are `null` on all other event types.

Persistence columns remain `action` / `description` / `user_id` (`spec/model.md#ActivityLog`). This endpoint maps them to `eventType` / `message` / `createdById`, and joins `createdByName`. Legacy `action` values (`UPDATE_PROGRESS`, `ASSIGNED_MEMBER`, `CONTRACT_MENU_SUBMITTED`, …) are normalized to the table above on read.

## Create Manual Note

Creates a `MANUAL_NOTE` activity log entry for the target Company.

```
POST /companies/{id}/activity-logs
```

Request body:

```json
{
  "contactMethod": "PHONE",
  "message": "電話で担当者に確認、決裁に1週間かかるとのこと",
  "nextContactDate": "2026-07-15"
}
```

| Field | Type | Required | Notes |
| --- | --- | --- | --- |
| `contactMethod` | string | yes | `EMAIL` / `PHONE` / `VISIT` / `OTHER` |
| `message` | string | yes | 1–500 characters |
| `nextContactDate` | string (date) | no | ISO-8601 date. Must be today or later. |

Response: `201 Created` with the created entry in the same shape as the list API item.

Permission: Sponsorship Member, Advisor, Advertisement Manager, Administrator (same as list). The `createdById` is always the authenticated user.

Validation errors:

* `400` — missing or invalid `contactMethod`, empty `message`, `message` exceeding 500 characters, or `nextContactDate` in the past.
* `404` — Company not found.

The Company must belong to the active Year. Creating a manual note on a past-Year Company is rejected by the Past Year Write Guard (`403`).

## Update Manual Note

Edits a `MANUAL_NOTE` entry. Only the user who created the note may edit it.

```
PATCH /activity-logs/{id}
```

Request body — all fields optional; at least one must be present:

```json
{
  "contactMethod": "EMAIL",
  "message": "メールで資料を送付した",
  "nextContactDate": "2026-07-20"
}
```

To clear `nextContactDate`, send `"nextContactDate": null`.

Response: `200 OK` with the updated entry.

Validation errors:

* `400` — same validations as Create.
* `403` — the entry is not `MANUAL_NOTE`, or the authenticated user is not the author.
* `404` — entry not found.

The Company must belong to the active Year (Past Year Write Guard).

## Delete Manual Note

Soft-deletes a `MANUAL_NOTE` entry. Only the user who created the note may delete it.

```
DELETE /activity-logs/{id}
```

Response: `204 No Content`.

Validation errors:

* `403` — the entry is not `MANUAL_NOTE`, or the authenticated user is not the author.
* `404` — entry not found.

The Company must belong to the active Year (Past Year Write Guard).

---

# Integration API

The following bulk Google Workspace gateways are **not implemented**. They are Future Extensions (see below). Day-to-day Google usage goes through other paths.

* Google Forms — members transcribe responses into AdAdd (UC-06). There is no `POST /integrations/google/forms/import`.
* Google Sheets — Company and User bulk load is CSV Preview → Confirm (`spec/frontend.md#CSV Import / Export`), not a live Sheets connection. There is no `POST /integrations/google/sheets/import`.
* Google Drive — Sponsorship Content submission uses `PATCH /sponsorship-contents/{id}/production` (URL) and `POST /sponsorship-contents/{id}/drive-upload` (file). There is no `POST /integrations/google/drive/link`.

Slack mentions (UC-16) are not an Integration REST resource. They are a side effect of progress becoming Confirmed — see Update Sponsorship Progress and Create Confirmed Sponsorship above.

---

# Drive Folder API

## List Drive Folders

```
GET /drive/folders?parent={folderId}
```

Lists subfolders of a folder in the ad material Drive hierarchy. The API accesses Google Drive as the dedicated account (ADR-0006); no Google credentials are needed from the browser.

This endpoint replaces the browser-side Google Picker that previously required the committee member's own Google OAuth consent and a Picker API Key (Issue #225).

### Parameters

| Parameter | Required | Description |
| --------- | -------- | ----------- |
| `parent` | no | Drive ID of the parent folder. When omitted, lists the children of the root folder (`GOOGLE_DRIVE_ROOT_FOLDER_ID`). |

### Authorization

Sponsorship Member / Advisor / Advertisement Manager / Administrator. No active-Year restriction because this operation is read-only.

### Response (200)

```json
{
  "current": {
    "id": "current-folder-id",
    "name": "企業名A"
  },
  "ancestors": [
    { "id": "root-id", "name": "2026年度_広告データ" },
    { "id": "menu-id", "name": "パンフレット広告" }
  ],
  "folders": [
    { "id": "folder-1", "name": "素材" },
    { "id": "folder-2", "name": "完成" }
  ]
}
```

| Field | Description |
| ----- | ----------- |
| `current` | The folder being listed. When `parent` is omitted, this is the root folder. |
| `ancestors` | Path from the root folder to `current`'s parent, root first. Empty when `current` is the root folder. Each entry has `id` and `name`. Used for breadcrumb navigation. |
| `folders` | Immediate subfolders of `current`, sorted by name ascending. Files are not included. Each entry has `id` and `name`. |

### Errors

| Situation | Response |
| --------- | -------- |
| `parent` is not a descendant of the root folder | `400 Bad Request` — `"folder is outside the root folder"` |
| `parent` does not exist or is not a folder | `404 Not Found` |
| Drive integration is not configured | `503 Service Unavailable` (ADR-0006) |
| Drive API returns an error | `502 Bad Gateway` |

### Implementation notes

The ancestor path is built by traversing from `current` to the root folder via `parents`, the same technique `DriveService.UploadFile` uses to validate the upload destination. If the traversal does not reach the root folder, the request is rejected with `400`.

### Optional `hasChildren` flag

When the query parameter `hasChildren=true` is passed, each entry in `folders` includes a boolean `hasChildren` field indicating whether the subfolder contains its own subfolders. This is used by the tree sidebar to show expand/collapse icons before the children are fetched. When the parameter is omitted, `hasChildren` is not included (to avoid extra Drive API calls).

---

## Auto-generate Drive Folder Structure

```
POST /sponsorship-contents/{id}/drive-folder
```

Creates the Drive folder hierarchy for the Sponsorship Content's ad material, following the convention in `spec/domain.md#Drive Folder Structure`. Existing folders are reused by name; only missing folders are created. Only the requested data category subfolder is created.

### Request Body (JSON)

```json
{ "category": "素材" }
```

`category` (required) — the data category (データ区分) subfolder to create: `素材`, `仮完成`, or `完成`.

The endpoint resolves the folder names from the Sponsorship Content's relationships:

* `SponsorshipMenu.name` → first-level folder under root
* `Company.companyName` (via Contract → Company → Company) → second-level folder
* `category` → the single leaf subfolder

### Authorization

Sponsorship Member / Advisor / Advertisement Manager / Administrator. Active Year only. A past-Year Sponsorship Content returns `409 CONFLICT`.

### Response (200)

```json
{
  "companyFolderId": "company-folder-id",
  "categoryFolders": {
    "素材": "folder-id-1"
  }
}
```

### Errors

| Situation | Response |
| --------- | -------- |
| Sponsorship Content not found | `404 Not Found` |
| Past Year | `409 Conflict` |
| Drive integration not configured | `503 Service Unavailable` |
| Drive API error | `502 Bad Gateway` |

---

# Authorization Matrix

| Function                        | (no Role) | Sponsorship Member | Advisor | Finance | Advertisement Manager    | Administrator |
| -------------------------------- | --------- | ------------------- | ------- | ------- | ------------------------ | -------------- |
| View assigned companies         | ○         | ○                   | ○       | △       | ○                        | ○              |
| View 活動記録 (Activity Logs)    | -         | ○                   | ○       | -       | ○                        | ○              |
| Manage company master data      | -         | ○                   | -       | -       | -                        | ○              |
| Create Year                     | -         | -                   | -       | -       | -                        | ○              |
| Update document issuer information (Year) | - | -             | -       | -       | -                        | ○              |
| Assign companies / advisors     | -         | -                   | -       | -       | -                        | ○              |
| Update Year (name / period, active Year only) | - | -         | -       | -       | -                        | ○              |
| Manage Sponsorship Menus, add Sponsorship Contents — create/update only | - | ○ | - | - | - | ○ |
| Copy Sponsorship Menus from the previous Year | - | ○         | -       | -       | -                        | ○              |
| Edit Sponsorship Content quantity / unit price / goods sponsorship | - | ○ | - | - | -  | ○ |
| Edit Sponsorship Content production type | -       | ○                   | -       | -       | ○                        | ○              |
| List Drive folders               | -         | ○                   | ○       | -       | ○                        | ○              |
| Add/update production files / Drive upload | - | ○ | ○ | - | ○ | ○ |
| Delete a production file reference | - | ○ | ○ | - | ○ | ○ |
| Review a production submission | - | - | - | - | ○ | ○ |
| Change Sponsorship Content workflow status | - | - | - | - | ○ | ○ |
| Update Sponsorship Content status     | -         | -                   | -       | -       | ○                        | ○              |
| Assign Sponsorship Content production department | - | -             | -       | -       | ○                        | ○              |
| Create payment                  | -         | ○                   | -       | ○       | -                        | ○              |
| Update payment status            | -         | -                   | -       | ○       | -                        | ○              |
| Manage users / Roles            | -         | -                   | -       | -       | -                        | ○              |
| Delete an entity record (Company, Sponsorship Menu, Sponsorship Content, AdvisorAssignment, ...) | - | - | - | - | - | ○ |

Entity deletion is Administrator-only system-wide. A production file reference is managed as submitted material and follows its dedicated row above; it is not permission to delete the Sponsorship Content, Sponsorship Menu, or Company.

Sponsorship Content status and production department belong to Advertisement Manager (`ADVERTISEMENT_MANAGER`, 広告管理部門) and Administrator only; a Sponsorship Member receives `403` for both (Issue #126, #127). On its own, Advertisement Manager covers the 広告管理 screen's status, production-department assignment, production information, and Drive upload; production type selection remains Sponsorship Member / Administrator work and is read-only on the 広告管理 list. A User may hold Advertisement Manager without Sponsorship Member (cooperation with other bureaus such as the SNS部門). Usually it is held together with Sponsorship Member.

Money-related Sponsorship Content edits — `quantity`, `unitPrice`, `isGoodsSponsorship`, which change `totalAmount` and a Waiting Payment's amount — are not part of Advertisement Manager. A User holding Advertisement Manager alone receives `403` for them.

These 5 columns are the canonical Role set — see `spec/domain.md#Role` and `spec/model.md#Role`. Holding none of them (the "(no Role)" column) is the view-only baseline that replaced the earlier General Member Role. Company Management Department and Sponsorship Menu Management Team, previously separate columns, were removed — their responsibilities folded into Sponsorship Member (company/menu master data) and Administrator (Year creation, company/advisor assignment).

---

# API Design Rules

## Rule 1

Do not expose database tables directly.

Bad:

```
GET /sponsorship_contents
```

Good:

```
GET /contracts/{id}/menus
```

---

## Rule 2

Business operations should be represented as APIs.

Example:

Bad:

```
PATCH /company/status
```

Good:

```
PATCH /companies/{id}/phase
```

---

## Rule 3

All domain changes must update:

* domain.md
* model.md
* database.md
* api.md

Update `frontend.md` as well when the change affects user-facing behavior. `database.md` documents both entity relationships and database implementation.

---

# Future Extensions

Potential future APIs:

* Google Forms application import (`POST /integrations/google/forms/import`) — blocked on company-name matching between Forms and Company master
* Google Sheets live import (`POST /integrations/google/sheets/import`) — CSV bulk import already covers initial load
* Gmail communication history integration
* Automatic bank transfer confirmation
* Dashboard analytics

Invoice/Receipt PDF generation (FR-015, UC-17, UC-10) needs no generation endpoint — it is generated client-side from data already returned by the existing Confirmed Sponsorship / Sponsorship Content / Payment / Company / Year GET endpoints above. The issuer information and bank transfer account come from `GET /years` (Year fields). The receipt's seal image is a static frontend file, not an API resource.

---

# Implementation Status (2026-12-11)

This section tracks alignment between this specification and the current implementation (`refactor/model-redesign-2026` branch).

## Path mapping (spec → current implementation)

| Spec path | Implementation path | Notes |
| --------- | ------------------- | ----- |
| `/companies` (CompanyMaster) | `/company-masters` | Implementation uses explicit name |
| `/companies/{id}/...` (year-scoped) | `/companies/:id/...` | Renamed |
| `/confirmed-sponsorships/...` | `/confirmed-sponsorships/...` | Renamed |
| `/sponsorship-contents/...` | `/sponsorship-contents/...` | Renamed |

## New entity APIs (implemented, not yet documented above)

| Entity | Routes | Authorization |
| ------ | ------ | ------------- |
| SponsorshipMenuMaster | `GET/POST /sponsorship-menu-masters`, `GET/PATCH/DELETE /sponsorship-menu-masters/:id` | AD_MANAGER / ADMIN |
| YearlyUser | `GET /years/:yearId/yearly-users`, `POST /years/:yearId/yearly-users`, `GET/PATCH /yearly-users/:id`, `PUT /yearly-users/:id/roles` | ADMIN |
| ProductionDepartment | `GET /years/:yearId/production-departments`, `POST /years/:yearId/production-departments`, `PATCH/DELETE /production-departments/:id` | AD_MANAGER / ADMIN |
| AdDataChecklist | `GET /years/:yearId/ad-data-checklists`, `POST /years/:yearId/ad-data-checklists`, `PATCH/DELETE /ad-data-checklists/:id` | AD_MANAGER / ADMIN |

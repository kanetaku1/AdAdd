# Frontend Design

## Purpose

This document defines the frontend structure and user interface design of AdAdd.

The frontend provides interfaces for sponsorship management based on user roles and business responsibilities.

The frontend design follows these principles:

* Display information according to user responsibilities.
* Do not expose unauthorized operations.
* Reflect business workflows rather than database structures.
* Keep complex sponsorship operations understandable for committee members.

---

# Frontend Architecture

## Application Structure

```text
Frontend

├── Authentication
│
├── Dashboard
│
├── Company Management
│
├── Sponsorship Management
│
├── Sponsorship Menu Management
│
├── Advertisement / Production Management
│
├── Finance Management
│
└── System Administration
```

---

# User Roles

The Role set was reduced from 7 to 4 canonical Roles (plus a no-Role
baseline) — Company Management Department and Sponsorship Menu Management
Team were removed as separate Roles; their responsibilities (Company/Year
master data, Sponsorship Menu management) moved to Sponsorship Member
(Year creation stays Administrator-only). General Member was removed too —
holding no Role at all is now the baseline, view-only state.

Advertisement Manager (`ADVERTISEMENT_MANAGER`, 広告管理部門) was then added as a 5th Role
(Issue #126, #127): SponsorshipContent status and the production department of
委員 SponsorshipContent belong to the 広告管理部門 alone.

## (No Role)

Purpose:

* View-only baseline for any authenticated User before an Administrator
  grants a Role

Accessible features:

* Assigned company list, Company detail (view only)
* Confirmed sponsorship information view
* Sponsorship progress view

Restrictions:

* Cannot update sponsorship progress, confirmed sponsorships, sponsorship content, or any
  master data — these require the Sponsorship Member Role

---

## Sponsorship Member

Purpose:

* Manage assigned companies and day-to-day sponsorship operations

Accessible features:

* Assigned company dashboard
* Company communication history
* Company master management (create/edit Company)
* Year-scoped company creation and phase management
* Confirmed sponsorship management
* SponsorshipContent quantity, production source (including 委員), and Drive
  submission — status and production department are read-only (see
  Advertisement Manager below)
* Sponsorship menu management
* Payment record creation

---

## Advisor

Purpose:

* Support and monitor sponsorship members

Accessible features:

* Assigned member list
* Member progress dashboard
* Member's assigned companies
* Sponsorship progress overview

Restrictions:

* Cannot modify member assignments
* Cannot modify finance information

---

## Finance Department

Purpose:

* Manage sponsorship payments

Accessible features:

* Payment record creation
* Payment status management
* Income confirmation
* Payment history

Restrictions:

* Cannot modify sponsorship progress
* Cannot modify confirmed sponsorships

---

## Advertisement Manager

Display name 広告管理部門 (`ADVERTISEMENT_MANAGER`).

Purpose:

* Manage the progress and production destination of each confirmed
  advertisement (広告管理部門)

Accessible features:

* 広告管理 (SponsorshipContent List)
* SponsorshipContent status change
* Production department assignment for 委員 SponsorshipContent — 資料作成部門 /
  制作局 / SNS部門
* Production information (remarks, Drive URL) and Drive upload on the 広告管理
  screen

Production source is set by Sponsorship Members and Administrators. It is
read-only on the 広告管理 list; only the production department of a `COMMITTEE`
SponsorshipContent is editable there by Advertisement Manager / Administrator.

Usually held together with Sponsorship Member, but may be held alone
(cooperation with other bureaus such as the SNS部門). On its own it covers
the 広告管理 screen only. Confirmed sponsorships, companies, and payments need
Sponsorship Member.

Restrictions:

* Cannot edit quantity, unit price, or goods sponsorship — they change the
  ConfirmedSponsorship's amount and stay Sponsorship Member / Administrator work. On
  the 広告管理 screen, a User holding this Role alone sees quantity
  read-only; the API returns `403` if such a User sends those fields.

---

## Administrator

Purpose:

* Manage system configuration and hold every permission as a superuser

Accessible features:

* Every Sponsorship Member / Advisor / Finance Department / Advertisement
  Management Department feature
* Year creation
* Sponsorship member assignment
* Advisor assignment
* User management
* Role management
* System settings

---

# Screen Structure

## Login

Purpose:

Authenticate the user via Google, and gate every other screen behind a valid session.

Flow (BFF pattern — the Next.js frontend and Go API run on separate domains in production, so the frontend, not the browser, holds the session):

1. Unauthenticated visitor is redirected to `/login`, which starts Google's OAuth Authorization Code flow. There is no Google Workspace / hosted-domain restriction (see `spec/api.md#Login`) — committee members sign in with ordinary personal Google accounts, so this step only proves the visitor controls that email address, nothing more.
2. Google redirects back to a Next.js route handler, which exchanges the code for a Google `id_token` server-side and posts it to `POST /auth/google` (`spec/api.md#Login`).
3. On success, Next.js stores the returned AdAdd JWT as an httpOnly, Secure cookie on its own origin — the browser never has direct access to the raw token. Next.js's server-side code (Route Handlers / Server Actions) attaches it as `Authorization: Bearer` when calling the Go API on the user's behalf; the browser never calls the Go API directly for authenticated requests.
4. On failure (email not pre-registered, or the User is inactive, per `spec/model.md` → Business Invariants), show "このメールアドレスは登録されていません。管理者に連絡してください" and do not create a session.

Navigation/action visibility is driven by the signed-in User's Roles from `GET /users/me` (`spec/api.md#Get Current User`) — see Navigation Structure below.

Session lifetime (`spec/decisions/0004-development-modes-and-sessions.md`):

* Google is used only at sign-in. Afterwards the AdAdd session keeps the member signed in, and it is renewed while in use: when the API returns a renewed token (`X-Session-Token`, `spec/api.md#Authentication`), `/api/proxy` stores it in the session cookie and drops the header. A member who uses AdAdd at least once every 30 days stays signed in; 30 days without use, or logging out, ends the session.
* Deactivating the User or revoking a Role takes effect on the next request (`spec/api.md#Authentication`).

Re-login:

* The Google authorization request does not force the account chooser. After a successful sign-in, Next.js keeps the signed-in email in an httpOnly cookie (`adadd_login_hint`, 180 days) and sends it to Google as `login_hint`, so a browser still signed in to that Google account comes straight back. The hint is kept after logging out, and removed when sign-in fails because the email is not registered.
* `/login` never redirects to Google by itself; the member presses the button.

Every screen fetches data from the browser through `/api/proxy`, so the session is attached in one place. An API call returns `401` when the session is missing, expired (30 days without use), or invalid (e.g. `JWT_SECRET` was changed), or the User was deactivated. `/api/proxy` then removes the rejected session cookie, and the screen reacts by the kind of request (Issue #168):

* Reading (`GET`), e.g. opening a screen — the browser is sent to `/login`. Nothing entered is lost at this point.
* Writing (`POST` / `PATCH` / `PUT` / `DELETE`), e.g. saving a form — the screen stays as it is, so what the member entered is not lost, and a dialog says so: `ログインの有効期限が切れたため、保存できませんでした。入力中の内容はこの画面に残っています。新しいタブでログインし直してから、この画面でもう一度操作してください。` It offers `新しいタブでログイン` (opens `/login` in a new tab) and `閉じる`. After signing in in the other tab, the new session cookie is used by this screen too, so the member saves again here. A deactivated User cannot sign in again; `/login` shows that the account is not registered.

`/api/proxy` forwards only to the Go API (`NEXT_PUBLIC_API_BASE_URL`), because it attaches the session (Issue #157):

* The path after `/api/proxy/` must be a path on the Go API. A path segment that is empty, `.`, contains `..`, `/`, or `\` (including encoded forms such as `%2F`, `%5C`) is rejected with `400 INVALID_REQUEST` and nothing is forwarded. (A whole `..` or `%2E%2E` segment is already resolved by URL normalization before routing, so it never reaches the proxy as a segment.) The target URL is built from the API base URL and must have the same origin; otherwise the request is rejected the same way.
* Only `Accept` and `Content-Type` are forwarded from the browser's request. `Authorization` is never taken from the browser: the proxy sets it from the session cookie. Cookies and every other header are not forwarded.
* `X-User-ID` / `X-User-Roles` are never forwarded, with or without a session (Issue #156). There is no development header stub (`spec/decisions/0004-development-modes-and-sessions.md` Decision 7).
* When the Go API cannot be reached, the proxy returns `502` without the API URL or the error detail. Both are logged on the server.

There is no way around this flow in any environment. To check a Role's screens against MySQL, sign in with Google as a User that has the Role; mock mode covers every Role without MySQL (Mock mode login below).

The session cookie (`adadd_session`) is `Secure` in every production build (`next build` / `next start`), so production must serve the web app over HTTPS. Browsers also accept `Secure` cookies on `http://localhost`, which is how E2E tests run the production build. `next dev` does not set `Secure`.

### Mock mode login

When `NEXT_PUBLIC_API_BASE_URL` is unset (in-memory mock mode: `npm run dev:mock`, and the committee Preview on Vercel), there is no backend to mint a session. Instead (`spec/decisions/0004-development-modes-and-sessions.md`):

* `/login` shows one button per active mock User with a Role, labeled with the name and the Role (for example "田中（管理者）"). There is no Google button and no password.
* Choosing a User signs in as that User: the login guard, Role gating, and Navigation Structure apply exactly as in API mode, using the mock User's Roles. Mock writes that record who did it (Activity Logs, payment confirmation) use this User.
* Logging out returns to `/login`, where another User can be chosen.
* A persistent banner states that data is not saved and is not production. This configuration is not a production deployment.

---

## Dashboard

## Purpose

Provide users with an overview of their responsibilities.

---

### Sponsorship Member Dashboard

Display:

* 自分の担当企業 (my assigned companies) — every `Company` assigned to the
  signed-in Member (`CompanyAssignment`), always scoped (no unscoped
  "全件" fallback — this is the Member's own working list for planning next
  actions, not a shared aggregate; see Company List / Ad Material
  Progress for the all-companies view). One row per company:
  * 進捗 (`Company.progress`) — sorted with action-needed stages
    (未連絡/保留) first, then business pipeline order, 見送り(DECLINED) last.
  * 広告進捗 — aggregate submitted/total SponsorshipContent count for the company
    (e.g. "2/5"), from the same SponsorshipContent data source as Ad Material
    Progress. "契約なし" when the company has no SponsorshipContent yet.
  * 入金状況 — `Payment.status` badge. "-" when the ConfirmedSponsorship has no Payment
    record (no confirmed sponsorship yet, or goods-sponsorship-only with `totalAmount = 0`).

---

### Advisor Dashboard

Display:

* 自分の担当企業 — same as Sponsorship Member Dashboard above, plus every
  company assigned to a Member the Advisor supervises (`AdvisorAssignment`;
  spec/domain.md Rule 9 — an Advisor is never assigned to a Company
  directly, only indirectly through the Members they supervise). Each row
  also shows 担当メンバー so companies from different supervised Members are
  distinguishable.

Data source (both Dashboards): `GET /years/{yearId}/companies` joined
client-side with `GET /years/{yearId}/sponsorship-content` and
`GET /years/{yearId}/payments` on `companyId`, and with
`GET /advisor-assignments?yearId={yearId}` for the signed-in User's
supervised Members — no additional backend endpoint required. Same
member-scoping join as Ad Material Progress's default follow-up view
(`spec/frontend.md#Ad Material Progress`), factored out as
`getMyScopeMemberIds` (`apps/web/src/lib/assignment-scope.ts`) and shared
with that screen's 自分の担当のみ/全件 toggle.

---

### Administrator Dashboard

Display:

* Overall sponsorship status across every Sponsorship Member
* Outstanding tasks
* System-wide progress

---

### Ad Material Progress

Purpose:

Track SponsorshipContent production/submission status across every Sponsorship
Menu for the active Year, and surface which Sponsorship Members to follow
up with (UC-07/UC-08). Not restricted to a specific Role — any Sponsorship
Member or Advisor can use it to track their own or their supervised
Members' follow-ups (main users in practice: Sponsorship Members doing
ad-material management, and Advisors).

Display:

* Status summary — count of SponsorshipContents per `SponsorshipContentStatus`,
  across all Sponsorship Menus.
* Per-menu breakdown — one row per Sponsorship Menu (master data for the
  active Year, spec/model.md#SponsorshipMenu), with a count per
  `SponsorshipContentStatus` and a submitted/total ratio. Sorted by submitted
  ratio ascending (menus needing the most attention first). Each non-zero
  status count links to SponsorshipContent List (see SponsorshipContent Management
  below), pre-filtered to that Sponsorship Menu + `SponsorshipContentStatus`.
  For a menu with `maxQuantity` set (`spec/model.md#SponsorshipMenu`),
  additionally show confirmed-quantity-so-far (sum of `SponsorshipContent.quantity`
  for that menu, not the row count) vs. `maxQuantity` (fill ratio), so
  approaching-capacity menus are visible before they're full.
  A Slack alert when a capped menu nears capacity is a Future Extension
  (see below), not implemented now.
* Follow-up list — every Company with at least one SponsorshipContent not yet
  `SUBMITTED`, along with that SponsorshipContent's `SponsorshipContentStatus`,
  grouped by the assigned Sponsorship Member
  (`Company.assignedMemberId`/`assignedMemberName`, see Company
  Assignment API). A Company with multiple pending items appears once,
  listing each. Companies with no assigned Member are grouped separately,
  last.
  By default, scoped to the signed-in User: their own assigned Companies,
  plus — for a Sponsorship Advisor — every Company assigned to a Member
  they supervise (`AdvisorAssignment`; an Advisor is never assigned to a
  Company directly, only indirectly through a supervised Member — see
  spec/domain.md Rule 9). A "自分の担当のみ / 全件" toggle switches to the
  unscoped view showing every Member's group; the default is the scoped
  view only if the signed-in User has a stake (an assignment, or a
  supervised Member) in the active Year, otherwise the unscoped view.

Data source: `GET /years/{yearId}/sponsorship-content` (see spec/api.md)
joined client-side with `GET /years/{yearId}/companies` on
`companyId` for the assigned Member, and with
`GET /advisor-assignments?yearId={yearId}` for the signed-in User's
supervised Members — no additional backend endpoint required. The
signed-in User's identity comes from `GET /users/me`
(spec/api.md#Get Current User).

---

# CompanyMaster Management

## CompanyMaster List

Purpose:

Manage company master data.

Display:

| Information                             |
| ---------------------------------------- |
| Company name                            |
| Contact person (company-side)           |
| Contact email or inquiry form            |
| Phone number / address                  |
| First sponsorship year                  |

Filters:

* Company name (search, substring match)

Actions:

* Create company
* CSV bulk import (toolbar — Preview → Confirm; `spec/frontend.md#CSV Import / Export`)
* CSV export (toolbar, next to company-name search) writes the currently filtered rows (`visibleCompanies` — substring company-name search; no query means every Company). Japanese headers matching the import template keys. UTF-8 with BOM. Built client-side from the already-loaded list — no extra fetch, no export API (`spec/frontend.md#CSV Import / Export`).
* Edit company
* View sponsorship history (past Companies)
* Register the company into the active Year as a Company (per row, only shown when it isn't already registered for that Year) — the individual registration path noted in `spec/usecase.md` UC-01 Notes.
* Delete company (per row, shown only to Administrator, guarded by a confirmation step — `DELETE /companies/{id}`). A CompanyMaster with an existing year-scoped Company is rejected (`409`) and the reason is shown.

---

# Year-scoped Company Management

## Company List (Year-scoped)

Purpose:

Manage companies participating in the current festival year.

Display:

| Information      |
| ---------------- |
| Company name     |
| Company status (Continuing/New/Do Not Contact) |
| Sponsorship phase (Phase1–4) |
| Assigned member  |
| Progress         |

Filters:

* Company name (FR-010) — typo-tolerant / similar-term search (not only exact substring), so users can find targets that plain browser `Ctrl+F` misses
* Company status
* Sponsorship phase
* Assigned member (FR-010)
* Advisor (FR-010; matches if the assigned member has the selected Advisor among their `AdvisorAssignment` rows for the active Year — a member may have more than one)
* Sponsorship Progress (FR-010)
* Confirmed sponsorship existence (FR-010; has confirmed sponsorship / none)

Filter UX for operational scale (about 20 committee members, about 500 companies):

* Prioritize exploratory filtering over single-value selectors. Use faceted controls that can narrow candidates quickly (multi-select chips + candidate counts) instead of only opening long dropdown lists.
* Advisor/Member filters should be searchable pickers with ranking by relevance and recent usage, so users can discover targets quickly even when they do not remember the exact display name.
* Company-name filtering should support approximate matching (e.g., notation differences, partial typo, close token) and show matched-highlight snippets to explain why each row matched.
* Keep the list optimized for "filter first, inspect later": filters stay visible while scrolling, and active conditions are always shown as removable chips.

Confirmed sponsorship existence is used only as a filter condition; it is not shown as a dedicated column in the table.

CSV export (toolbar) writes the currently filtered rows (`visibleRows` — including Advisor / confirmed-sponsorship-existence filters, which affect which rows are exported but are not themselves CSV columns). Japanese headers. Columns: company name, company status, sponsorship phase, assigned member, progress, confirmed sponsorship existence (契約あり / 契約なし), confirmed sponsorship amount (empty when none), plus CompanyMaster postal code, address, phone, website, and memo (引継ぎ事項). Advisor, company-name kana, company-side contact person, contact email/form, and first sponsorship year are omitted. UTF-8 with BOM. Built client-side from the filtered list joined with `GET /companies` on `companyId` — no export API (`spec/frontend.md#CSV Import / Export`).

The Assigned Member column/edit surfaces and edits the Company's single assignee (inline, cell-level, per Principle 4). `CompanyAssignment` is domain-modeled as 0..1 per Company (`spec/model.md#CompanyAssignment`) — a Company has at most one assigned member, so this is the actual cardinality, not a UI simplification.

Company status, Sponsorship phase, and Progress are each editable inline (cell-level, per Principle 4) directly from this list, the same as on Company Detail — there is no separate "actions" column, since the only other per-row action (viewing/creating the ConfirmedSponsorship) is already reachable via the Company name link. CSV export is a toolbar action, not a per-row action.

---

## Company Detail (Year-scoped)

Main operation screen — the single working surface for a Sponsorship Member handling one company, consolidating everything previously spread across separate screens (company info, assignment, confirmed sponsorship, SponsorshipContent, status history, invoice/receipt generation).

Display order:

```text
Identity (company name, kana, website)

↓

Company Information (contact card, editable)

↓

Assignment (担当 — member + advisor + company status + phase + progress, compact)

↓

SponsorshipContent (editable)

↓

ConfirmedSponsorship (payment status + total, invoice/receipt actions)

↓

活動記録 (collapsible)
```

### Identity

Heading is `companyName` with `companyNameKana` and the snapshot `website` as a link. Company name is not edited here (uniqueness lives on Company master / Company Form).

### Company Information

One consolidated card, inline-editable (Principle 4), from this Year's Company snapshot (`spec/model.md#Company`): address (`postalCode` + `address`), phone, company-side contact person, contact (email or form URL), and `memo` (引継ぎ事項). Website is edited in the identity heading.

Saving a field calls `PATCH /companies/{id}/company-contact` (writes this snapshot and the Company master; other Years are unchanged). Read-only for Roles that cannot update Company master.

### Assignment (担当)

Compact — not full sub-sections: assigned Sponsorship Member (`CompanyAssignment`), the same company's Sponsorship Advisor(s) (derived client-side via `AdvisorAssignment` on the assigned member, same join as `spec/frontend.md#Ad Material Progress`), `companyStatus`, `phase`, and `progress`, together in one row/strip rather than stacked sections. Company status, phase, and progress are each inline-editable here the same as on Company List (Principle 4), for `SPONSORSHIP_MEMBER` / `ADMINISTRATOR`. A progress value that contradicts the confirmed sponsorship or Payment (協賛確定 without a confirmed sponsorship; 未連絡 / 資料送付 / 見送り / 保留 with one — delete the confirmed sponsorship first if the company declines after contracting; 協賛金入金 / 領収書送付 before the Payment is confirmed) is rejected by the API with 409, and the reason is shown at the progress cell (Principle 6). Progress also changes on its own when the Payment is confirmed or reverted (`spec/domain.md` → Lifecycle → Sponsorship Progress Consistency).

The assigned member shown here is also the assignee of the confirmed sponsorship and every SponsorshipContent; the confirmed sponsorship has no assignee of its own (`spec/model.md#ConfirmedSponsorship`).

### SponsorshipContent (editable)

Shown before ConfirmedSponsorship (production/status work happens more often than sponsorship-level edits). The SponsorshipContent table is both the creation point (no confirmed sponsorship yet — see below) and the ongoing edit point for a ConfirmedSponsorship's SponsorshipContents:

* No confirmed sponsorship yet — a "契約を作成" action expands an inline creation form (contract date, remarks, one or more SponsorshipContent line items) in place; no page navigation. Each line item's production source offers 委員 the same as the other values. The form has no production department field — a new SponsorshipContent starts unassigned, and the department is assigned later by the Advertisement Management Department. Creating a confirmed sponsorship also sets `Company.progress` to Confirmed. The form requires at least one line item and sends the confirmed sponsorship and its lines in one request; if it fails, nothing is created and the form can be submitted again. The total shown in the form is a preview only — the saved `totalAmount` is calculated by the server. A `Payment` record is created separately once a SponsorshipContent exists and `totalAmount > 0`; goods-sponsorship-only confirmed sponsorships (`totalAmount = 0`) get no Payment record. Field-level validation errors are highlighted at the specific field, not just a generic banner (see UI Design Principles below).
* A confirmed sponsorship exists — each line is editable in place (quantity, production source, status, production department, Drive submission). Files use the same compact `資料 N件` summary as SponsorshipContent List; opening it shows file names/links and per-file delete actions. Upload/delete controls follow the API-provided `allowUpload` / `allowDelete` flags, so they disappear for past Years. Upload opens the Drive Upload Dialog (see below), which presents an in-app folder browser instead of Google Picker — no member Google token or OAuth consent is involved. File deletion moves the Drive body to trash before disappearing from AdAdd; a Drive failure is shown and the item remains. `isGoodsSponsorship` is set only at creation or when adding a menu line. SponsorshipContent entity deletion remains Administrator-only and separate from file-reference deletion. After any line is added, edited, or deleted, the screen reads the confirmed sponsorship and Payment again from the API rather than recalculating the total in the browser (the Payment may have been resynchronized or removed).
* Menu choices — when creating a confirmed sponsorship or adding a line, only Sponsorship Menus with `isActive = true` are offered. The API also rejects an inactive menu (`spec/api.md#Add SponsorshipContent`). Existing lines that reference a menu turned inactive later stay as they are.
* Production source — offered only for a Sponsorship Menu with `requiresSubmission = true`, with the choices 企業 / 委員 / 継続. For a menu that does not require submission, the line has no production source: the creation form shows no production source field, and an existing line shows `-` and cannot be edited. An existing line whose menu has since stopped requiring submission shows its stored production source read-only; one whose menu now requires submission but has no production source offers the choices (`spec/model.md#SponsorshipContentProductionType`).
* Capacity warning — for a Sponsorship Menu with `maxQuantity`, the creation form and "メニューを追加" show a warning beside the quantity when the Year's confirmed quantity for that menu plus the quantity being entered would exceed `maxQuantity` (e.g. `上限 8 のうち 7 が契約済みです。この数量で上限を超えます`). It is a warning only: the line can still be saved (`spec/model.md#SponsorshipMenu`).

### ConfirmedSponsorship

Below SponsorshipContent. Shows payment status and `totalAmount` only (line-item detail already lives in SponsorshipContent above) — status changes themselves happen on Finance (read-only here). Invoice/receipt generation actions (FR-015) sit next to this summary.

`contractDate` is shown as a caption under `totalAmount`. It is not part of the summary proper, but Company Detail is the only screen that surfaces it at all, so dropping it entirely would make the agreed contract date unreachable from the UI. `remarks` is not shown here — it is carried into the generated invoice (FR-015) and does not drive day-to-day work on this screen. The ConfirmedSponsorship's committee assignee is not repeated either; it is the Company's assignment already shown in the Assignment strip above.

When a Payment exists, the summary also shows its received amount (実入金額) and, when it differs from the billed amount, the difference and the payment remarks (備考) — read-only here, as with the status.

### Invoice and Receipt Documents

Rules for the generation actions next to the ConfirmedSponsorship summary (FR-015 → Document Format, Issue #170):

* **Invoice action** — shown only when the ConfirmedSponsorship's `totalAmount > 0`. A goods-sponsorship-only confirmed sponsorship gets no invoice.
* **Receipt action** — shown whenever a Payment exists, `WAITING` or `CONFIRMED` (FR-015 → Receipt Timing). This replaces the earlier "`CONFIRMED` only" rule (Issue #159): in a face-to-face sponsorship the member hands over the receipt when receiving the money, before Finance confirms it.
  * `CONFIRMED` — amount defaults to `Payment.receivedAmount`; payment date (入金日) defaults to `Payment.confirmedAt`.
  * `WAITING` — amount defaults to `Payment.amount` (billed amount); payment date has no default and must be entered before download.
  * The amount stays editable in the dialog in both cases.
* **Addressee** — the company name followed by `御中`, underlined; on the line below, in smaller text and not underlined, the company-side contact person (`Company.contactPersonName`) as `ご担当： <contact person> 様`. Both are pre-filled in the dialog and can be overwritten there, like the other fields. When the contact person is empty, that line is not printed (Issue #168).
* **Invoice line items** — the SponsorshipContents with `isGoodsSponsorship = false`. Goods sponsorship lines are not printed.
* **No document number, no consumption-tax breakdown, no revenue stamp field.** The documents print amounts only.
* **Issuer block and bank transfer account** — read from the ConfirmedSponsorship's Year (`GET /years`, `spec/model.md#Year`), not from constants in the frontend source.
* **Missing issuer information** — if a field the document requires is empty (`spec/model.md#Year` → Required fields for document generation), generation is blocked and the dialog lists the missing fields by their Japanese labels, so the user can ask an Administrator to fill them in under Settings → Document Issuer Information.
* **Seal image** — the receipt keeps using the static file `apps/web/public/images/43rd_Stamp.png`, as today (Issue #176, the user's decision).

When a `WAITING` Payment already has a `receivedAmount` (part of a split payment), whether the receipt amount should default to it instead of the billed amount is TBD (FR-015).

### 活動記録

Shown only to Sponsorship Member, Advisor, Advertisement Manager, and Administrator (`spec/api.md#List Activity Logs for a Company`). For a User whose only Role is Finance, or who has no Role, the block is not shown and its data is not requested; the rest of Company Detail opens as usual (Finance reaches it from Payment List). Issue #167.

Collapsed by default (expand on demand) — degrade to hidden entirely if rendering it costs noticeable load time, since it is a supplementary view, not a primary one. System-generated only (the operations listed in `spec/domain.md#Activity Log` — status changes, assignment, confirmed sponsorship and SponsorshipContent changes, payment confirmation and its revert, contact changes); there is no manual entry action. A handover note that isn't one of those recorded changes belongs on the Company's contact `memo` (copied to `Company.memo` on save), not 活動記録.

The heading and empty state use 活動記録. Each row shows `eventType` as a Japanese badge, `message` (already Japanese business language), `createdAt` in JST (`ja-JP` / `Asia/Tokyo`), and the actor's name.

---

# Sponsorship Progress Management

## Progress Timeline

Purpose:

Visualize sponsorship status.

Status:

```text
未連絡
 ↓
資料送付
 ↓
協賛確定
 └─ 請求書送付 → 協賛金入金 → 領収書送付
```

協賛金入金 is reached only by confirming the Payment, and 領収書送付 only after that (`spec/domain.md` → Lifecycle → Sponsorship Progress Consistency). Goods-sponsorship-only confirmed sponsorships (`totalAmount = 0`) have no Payment, so the payment stages do not apply.

Display:

* Current status
* History
* Updated user
* Updated date

---

# Ad Data Management

## SponsorshipContent List

Purpose:

Manage each confirmed sponsorship content — the primary working screen for Sponsorship Members handling ad-material production/collection (informally "広告管理") across every company at once. The Advertisement Manager Role (`spec/business.md#Roles`) works here too: it alone changes status and assigns the production department.

Quantity is edited inline on this list (`spec/api.md#Update SponsorshipContent`). The production source is read-only. For an `COMMITTEE` SponsorshipContent, Advertisement Manager / Administrator may assign, change, or clear the production department in the same cell; all other users see it read-only. `COMPANY` and `CONTINUED` are also read-only. Submission is derived from active Drive-file references: `fileCount > 0` is submitted. The list never renders long file names in the table cell; it shows `資料 N件` (or `未提出`) and exposes names/links in a compact detail/popover.

Display:

| Information     |
| ---------------- |
| Company name    |
| Assignee        |
| Menu name       |
| Quantity        |
| Production source |
| Status          |
| Materials count |

Scoped to the active Year (`GET /years/{yearId}/sponsorship-content`, see
spec/api.md#List SponsorshipContents Across a Year).

Filters:

* Company name (search, substring match)
* Sponsorship Menu
* Status — the choices follow the current review workflow. Obsolete `PRODUCING` is not offered in the filter, progress dashboard, or status editor. A legacy row that already stores it remains readable as `制作中` until moved to a current status.
* Production source

The production source filter keeps `委員` as the aggregate filter for all `COMMITTEE` rows. Hovering or focusing `委員` opens department-specific filters for 資料作成部門 / 制作局 / SNS部門. The aggregate includes unassigned `COMMITTEE` rows; department filters include only rows assigned to that department.

Sponsorship Menu and Status accept an initial value from the URL
(`?menuId=&status=`), so the per-menu status breakdown on Ad Material
Progress (see above) can link directly into this list pre-filtered to a
given Sponsorship Menu + `SponsorshipContentStatus` cell.

Status is editable via `PATCH /sponsorship-content/{id}/status` only by Advertisement Manager / Administrator (Issue #126), subject to the production-type rules in `spec/api.md#Update SponsorshipContent Status`. `COMPANY` / `CONTINUED` show a read-only `広告データ提出待ち` badge until Drive files make them `提出済み`. An `COMMITTEE` row without a production department has a read-only status; when a department is assigned, its status can be changed between `広告データ提出待ち` and `制作依頼済み`. `SUBMITTED` is not manually selectable. Other Roles see the same status label and color without an editor. When the production source is `null` and the producer cell displays `-`, the status cell and CSV status value also display `-`; the stored status remains unchanged. The API enforces the same rules.

The producer cell shows `企業`, `継続`, or `委員` with its assigned department (Issue #127). Production source itself is not editable on the 広告管理 list. For Advertisement Manager / Administrator, an `COMMITTEE` row's cell offers exactly one department choice — 資料作成部門 / 制作局 / SNS部門, or unassigned (`PATCH /sponsorship-content/{id}/production-department`). Other Roles see the value read-only. Changing `productionSource` through its existing API clears `productionDepartment` when the type changes away from `COMMITTEE` (`spec/api.md#Update SponsorshipContent`). The department does not change the Drive-upload filename, which continues to use the `委員` production-type prefix.

These frontend changes apply only to the 広告管理 SponsorshipContent List. Other pages, including Company Detail and confirmed sponsorship creation, keep their existing UI in this Issue.

This production department is the production destination. It is separate
from the Assignee column (the Company's assigned Sponsorship Member,
Issue #128).

Quantity and production
type are editable inline via `PATCH /sponsorship-content/{id}`
(`spec/api.md#Update SponsorshipContent`) — the same cell-level pattern as
status (Principle 4). Quantity is editable for Sponsorship Member /
Administrator only; a User holding Advertisement Manager alone sees it
read-only. Production source is editable for Sponsorship Member,
Advertisement Manager, and Administrator. Production source is only editable when the referenced
Sponsorship Menu has `requiresSubmission = true` (otherwise it stays
null/`-`). Adding a new reviewable submission changes the displayed state to
`PROVISIONAL_SUBMITTED`; deleting the final active reference returns it to `WAITING`.
Upload/delete controls are driven by `allowUpload` / `allowDelete` and are
therefore unavailable for past Years. Sponsorship Members, Advisors,
Advertisement Managers, and Administrators may upload or update file references
in the active Year. The `COMMITTEE` final-artwork upload remains limited to
Advertisement Manager / Administrator. SponsorshipContent entity deletion stays
Administrator-only.

CSV export uses the same summary instead of concatenating file names: the
資料列 is `資料N件` when `fileCount > 0`, otherwise `未提出`. The status column
uses the same file-derived state as the screen and Company Detail.

---

## Ad Material Review Workflow

The file cell remains count-first (`資料 N件`) and exposes links in a compact popover. Beside it, Advertisement Manager / Administrator sees a Review button for the current reviewable submission. Every other Role may see the review-state dot but does not receive the Review button and cannot open the review operation. The API independently rejects their review request with `403 Forbidden`. A red dot means the current submission has not been reviewed; green means it was reviewed; no dot is shown before any submission. The same count and state are used in SponsorshipContent List, Company Detail, and CSV.

The Review modal shows one checklist card per file and a commit-history-style timeline. Every item requires one explicit choice: 適合 (`PASS`), 不適合 (`FAIL`), or 対象外 (`NOT_APPLICABLE`). A separate `その他（チェックリスト外の不適合）` control is collapsed by default; selecting it expands the optional free-text note field (maximum 2,000 characters), so the field does not occupy space during ordinary reviews. Submit is disabled until every checklist item has a choice and, when `その他` is selected, the note is non-empty. `FAIL` items and a non-empty note appear in the Slack preview. A note may be sent by itself when all items are `PASS` or `NOT_APPLICABLE`; because the note represents a checklist-external problem, that review requests changes and does not complete the stage. The logo item states that PDF and PNG are accepted. The timeline identifies uploader, reviewer, manual status changer, timestamps, affected files, result, Slack delivery result, and a compact summary of failed items and/or the note. Reviewed historical submissions remain readable.

Status filters include the context-sensitive labels 広告データ提出待ち, 広告データ仮提出済み, 素材データ提出待ち, 素材データ仮提出済み, 素材データ完成, 制作依頼済み, 企業への確認中, and 完成. `制作中` (`PRODUCING`) is not displayed as a filter or selectable state. Advertisement Manager / Administrator may manually select every current state. Selecting a normally automatic state shows a warning and sends explicit acknowledgement; normal manual states change immediately. Past-Year controls are hidden and remain rejected by the API.

## Drive Upload Dialog

The dialog for uploading ad material files to Google Drive. It is opened from the SponsorshipContent line in Company Detail and from SponsorshipContent List (wherever the upload action icon appears). It replaces the former Google Picker–based dialog (Issue #225).

### Two upload modes

The dialog supports two modes:

* **Auto mode** (default) — the folder is determined automatically from the SponsorshipContent's context. The member only selects a data category (データ区分).
* **Manual mode** — the member navigates a full folder browser to pick any folder under the root. A toggle ("フォルダを手動で選択" / "自動選択に戻る") switches between modes.

### Auto mode flow

1. The dialog opens. It shows a file dropzone.
2. The member drops or selects files.
3. A data category selector appears: **素材** / **仮完成** / **完成**.
4. On category selection, the dialog calls `POST /sponsorship-content/{id}/drive-folder` (`spec/api.md#Auto-generate Drive Folder Structure`) to ensure the folder hierarchy exists, then auto-selects the matching subfolder.
5. The member presses "アップロード".
6. The upload is sent to the API (`POST /sponsorship-content/{id}/drive-upload` with `folderId` and file bodies).
7. After success, the full breadcrumb path from root to the upload folder is displayed.

### Manual mode flow

1. The member switches to manual mode via the toggle link.
2. A Linux-style folder browser appears (see layout below).
3. The member navigates and selects a folder.
4. The member presses "このフォルダにアップロード".
5. The upload proceeds as in auto mode.

### Folder browser layout (manual mode)

The folder browser uses a three-pane layout inspired by Linux file managers:

```
+--------------------------------------------------------------+
| [←] [→] [↑]  root > メニュー名 > 企業名                     |  Header
+--------------------------------------------------------------+
| ▸ root            |  📁 素材                                  |
|   ▾ メニュー名    |  📁 仮完成                                |  Body
|     ▾ 企業名      |  📁 完成                                  |
|       素材         |                                           |
+--------------------------------------------------------------+
| 選択中: 素材                       [このフォルダを選択]        |  Footer
+--------------------------------------------------------------+
```

| Element | Behavior |
| ------- | -------- |
| Header — navigation buttons | Back (←), Forward (→), Up (↑). Back/Forward use browser-style history. Up navigates to the parent folder. |
| Header — breadcrumb | Shows the path from root to the current folder. Each segment is clickable. |
| Left pane — tree sidebar | Displays the folder hierarchy as an expandable tree. Root is always visible and auto-expanded. Clicking a tree node navigates the right pane to that folder. The expand arrow (▸/▾) triggers lazy loading of children via `GET /drive/folders?parent={id}&hasChildren=true`. |
| Right pane — folder list | Lists subfolders of the current folder. Single click highlights (selects). Double click opens (navigates into). Files are not shown. |
| Footer — selection display | Shows the currently selected folder name. |
| Footer — confirm button | "このフォルダを選択" — confirms the selection and returns the folder ID to the caller. |
| Loading state | While `GET /drive/folders` is in flight, the affected pane shows a skeleton loader. |
| Error state | A Drive API error shows an error banner inside the dialog. The member can retry by navigating again. |

### Lazy loading

Only the root folder's children are fetched on initial load. Children of other folders are fetched on demand — when a tree node is expanded or a folder is double-clicked in the right pane. Fetched children are cached in component state for the duration of the dialog session.

### What changes from the former dialog

| Before (Google Picker) | After |
| ----------------------- | ----- |
| Pressing "フォルダを選択してアップロード" opened Google Picker (external Google UI) with a possible OAuth consent popup | Default: auto mode with data category selection. Optional: inline Linux-style folder browser. No OAuth popup. |
| Picker showed the member's own Google Drive view, scoped to the root folder but navigable beyond it | The folder browser shows only the root folder's subtree. Folders outside the root are unreachable. |
| Picker used `NEXT_PUBLIC_GOOGLE_CLIENT_ID` and `NEXT_PUBLIC_GOOGLE_API_KEY` | No browser-side Google credentials are needed. The API uses the dedicated account. |
| Member had to manually navigate to the correct subfolder every time | Auto mode determines the correct folder from the SponsorshipContent context. |

### Removed browser-side environment variables

After this change, the following are no longer used by the frontend and can be removed:

* `NEXT_PUBLIC_GOOGLE_CLIENT_ID` (was derived from `GOOGLE_CLIENT_ID` in `next.config.ts`)
* `NEXT_PUBLIC_GOOGLE_API_KEY` (was derived from `GOOGLE_API_KEY` in `next.config.ts`)

`GOOGLE_CLIENT_ID` / `GOOGLE_CLIENT_SECRET` remain as server-only variables for the login OAuth flow. `NEXT_PUBLIC_GOOGLE_DRIVE_ROOT_FOLDER_ID` is no longer needed in the frontend either: the root folder is configured on the API side only, and `GET /drive/folders` defaults to it when `parent` is omitted.

---

## SponsorshipContent Detail

Display depends on production source.

---

### Company Production

Display:

* Company submission status
* Submitted data
* Confirmation status

---

### Committee Production

Display:

* Assigned production department (`SponsorshipContent.productionDepartment` — 資料作成部門 / 制作局 / SNS部門, or unassigned)
* Request status
* Completion status

---

# Sponsorship Menu Management

## Menu Master List

Purpose:

Manage yearly sponsorship offerings.

Display:

| Information         |
| -------------------- |
| Menu name           |
| Price               |
| Submission required |
| Max quantity (optional) |
| Active status       |

Actions:

* Copy from the previous Year (前年度からコピー — toolbar, Sponsorship Member / Administrator, active Year only). Calls `POST /years/{yearId}/sponsorship-menus/copy-from-previous-year`; the list then shows the copied menus for editing (e.g. prices). It is never run automatically.
* Delete menu (per row, shown only to Administrator, guarded by a confirmation step — `DELETE /sponsorship-menus/{menuId}`). A menu used by a SponsorshipContent is rejected (`409`) and the reason is shown; turn off Active status instead.

Turning off Active status keeps the menu out of new confirmed sponsorships; existing SponsorshipContents are unaffected. Changing Submission required does not change existing SponsorshipContents either (`spec/domain.md#Sponsorship Menu`).

---

## Menu Creation

Input:

* Name
* Default price
* Required submission
* Max quantity (optional — leave blank for unlimited; see `spec/model.md#SponsorshipMenu`)

---

# Finance Management

## Payment List

Purpose:

Manage received sponsorship payments. Main editors: Finance Department (status confirmation) and Sponsorship Member (payment creation, per `spec/api.md#Authorization Matrix` — day-to-day company handling folded into this Role, see `spec/business.md#Roles`).

Display:

| Information             |
| ------------------------ |
| Company (+ companyNameKana, カタカナ表記 — for matching against bank passbook records) |
| Assigned Sponsorship Member |
| Confirmed sponsorship amount (billed amount, `Payment.amount`) |
| Payment status          |
| Payment confirmation date |
| Confirmed by             |
| Receipt PDF action       |

Data source: `GET /years/{yearId}/payments` (`spec/api.md`), which already joins `companyNameKana` and `assignedMemberName`.

Actions:

* Confirm payment — Finance Department / Administrator can change the status. When confirming a Payment that has no recorded received amount, the frontend submits the billed amount as the default. The finance list does not display or edit the received amount, difference, or remarks.
* Update status — moving back to 入金待ち keeps any existing received amount.
* Confirmation step — choosing a new payment status does not save it at once. A dialog names the company, the amount, and the change (e.g. `〇〇株式会社の入金（¥95,000）を確認済みにします。よろしいですか？`, or `…を入金待ちに戻します。…` when reverting), and the change is saved only after the user confirms. Both directions are confirmed, because both move the company's progress (below) and decide what a receipt shows. Cancelling leaves the status as it was (Issue #168).

The Finance Payment List does not provide a separate payment-details update dialog or action button.

There is no partial-payment status. A split payment stays 入金待ち until the full amount has arrived (`spec/domain.md#Payment`).

Confirming a payment moves the company's progress to 協賛金入金 (領収書送付 is kept). Moving it back to waiting moves 協賛金入金 / 領収書送付 back to 協賛確定. The server does both (`spec/api.md#Update Payment Status`); the list and Company views show the new progress after refetching.

---

# External Data Integration

## CSV Import / Export

Purpose:

Support existing spreadsheet operations (UC-12 pre-registration at Year
turnover; Company master load). Import is create-only — duplicates are
rejected per row, never updated. Existing one-by-one create/edit stays
for mid-cycle additions.

Flow (Preview → Confirm; valid rows only are created):

```text
Select CSV
  ↓
Preview (dry-run — nothing is saved)
  ↓
Confirm (valid rows only are created)
  ↓
List refreshes
```

UTF-8 (BOM allowed). Shift-JIS is not accepted. A downloadable template
with the exact header row is offered on the import dialog.

### User import

Actor: Administrator. Entry: User List toolbar (`spec/frontend.md#User List`).
`POST /users/bulk` (`spec/api.md#Bulk Import Users`).

Headers: `studentId`, `name` (required), `email` (required), `slackId`,
`roles` (comma-separated Role `code`s — `SPONSORSHIP_MEMBER` /
`ADVISOR` / `FINANCE_DEPARTMENT` / `ADVERTISEMENT_MANAGER` /
`ADMINISTRATOR`; empty means no Role,
which is the view-only baseline).

Duplicate `email` (in the file or already in AdAdd) and unknown Role
codes become error rows. Valid rows are still created.

### Company import

Actor: Sponsorship Member / Administrator. Entry: Company List toolbar
(`spec/frontend.md#Company List`). `POST /companies/bulk`
(`spec/api.md#Bulk Import Companies`).

Headers: `companyName` (required), `companyNameKana`, `postalCode`,
`address`, `phoneNumber`, `website`, `contactPersonName`,
`contactEmailOrForm`, `firstSponsorshipYear`, `memo`,
`previousYearContract` (`あり` / `なし` / empty).

Duplicate `companyName` (in the file or already in AdAdd) becomes an
error row. The match is exact — every character difference counts
(`spec/database.md#Character Set and Collation`).

When a Year is active, each imported Company is also registered into
that Year, with `companyStatus` derived from `previousYearContract`
(`spec/api.md#Bulk Import Companies`). The preview shows that status
(継続 / 新規) per row. When no Year is active, only Companies are
created, and a row with `previousYearContract` = `あり` is an error.

The Company data export keeps its ten columns.
`previousYearContract` is an import-only fact for the first load.

### Preview

Shows total / will-create / error counts, each error with its CSV row
number and Japanese reason, and a compact table of the rows that will
be created. Confirm is disabled when there are no valid rows.

Export (client-side, UTF-8 BOM; Shift-JIS is not produced):

### Company List export

Actor: anyone who can open Company List. Entry: toolbar on
`spec/frontend.md#Company List`.

Writes the currently filtered rows (active Year). Filters including
Advisor and confirmed sponsorship existence narrow the row set; those two are not CSV
columns. Japanese labels, not enum tokens.

Columns: 会社名, 企業ステータス, 協賛フェーズ, 担当者, 進捗, 協賛可否
(契約あり / 契約なし), 契約金額, 郵便番号, 住所, 電話番号, Webサイト,
引継ぎ事項.

Not exported: アドバイザー, 会社名カナ, 企業担当者名, 連絡先, 初回協賛年.
No empty checkbox columns — those are added in the spreadsheet.

Joined client-side with `GET /companies` on `companyId`. No export API.
Filename: `協賛企業-{Year.name}.csv`. A filtered set of zero rows still
downloads a header-only file.

### Company data export

Actor: anyone who can open Company List. Entry: toolbar next to
company-name search on `spec/frontend.md#Company List`.

Writes the currently filtered rows (substring company-name search; no
query means every Company). Year-independent master dump — not the
Company List export above. Japanese labels, not API header
tokens.

Columns: 会社名, 会社名カナ, 郵便番号, 住所, 電話番号, Webサイト,
企業担当者名, 連絡先, 初回協賛年, 引継ぎ事項.

Same ten keys as Company import, in that order. Not exported: `id`,
`createdAt`, `updatedAt`. No empty checkbox columns.

Built client-side from the already-loaded Company list. No extra
`GET /companies` on click, no export API. Filename: `企業一覧.csv`.
A filtered set of zero rows still downloads a header-only file.

---

# Year Management

## Year List

Purpose:

Create and switch between festival years (UC-01). Actor: Administrator.

Display:

| Information         |
| -------------------- |
| Name (e.g. 2026)     |
| Edition (回次, e.g. 第45回 — display-only, computed client-side as `name`(西暦) − 1981; 2026 → 45th, 2027 → 46th) |
| Start date / End date |
| Active (運用中)      |

Actions:

* Create a new Year — copies every Company forward as a Company for the new Year (`companyStatus` auto-computed, see `spec/domain.md` → Company Status), and makes the new Year active in place of whichever Year was active before. The issuer information and bank transfer account are copied from the previous Year.
* Correct the active Year's name, start date, and end date (Administrator — `PATCH /years/{yearId}`, `spec/domain.md#Correcting a Year`). Past Years are not editable (see Viewing a Past Year).
* Click a Year name to open that Year's Company List (`/companies?yearId=`, current or past), scoped to that Year regardless of which Year is active. The selected Year is carried only between year-scoped pages. Navigating to a page that is not filtered by Year clears the selection and returns to the active Year context.
* The Year List does not show document issuer status or a Settings action. Administrators manage year-scoped settings from Settings after selecting a Year.

There is no seal-image action; the seal stays a static file in the repository (Issue #176).

Only one Year is active at a time. `/companies` and `/sponsorship-menus` scope to the active Year (or the clicked-through Year, per above).

### Viewing a Past Year

A past Year is read-only, including its Payments (`spec/domain.md#Active Year and Past Years`, `spec/api.md#Past Years Are Read-Only`).

* Dashboard, Company List, Company Detail, Sponsorship Menu, SponsorshipContent List, Advertisement Progress, Payment List, and year-scoped Settings can show any Year. They default to the active Year. Clicking a Year name in Year List switches to that Year; the `yearId` query is preserved between these pages, including Advisor and Document Issuer Settings. Navigating to Company List or Year List clears the past-Year filter.
* On a year-scoped page showing a past Year, a fixed notice says: 過去の年度（{name}）を表示しています。変更できません。
* The sidebar shows the selected Year while a past-Year filter is active, and uses a blue accent for year-scoped navigation items only while a past-Year notice is displayed. Outside a year-scoped page the filter is cleared; Company List and Year List use the normal active-Year context. Year List marks its active Year in the table.
* Every edit control is hidden, including inline-editable cells, Payment status and details controls, Administrator-only delete actions, and all Year-scoped Settings actions. Year-scoped Settings can display past-Year Advisor Assignments and document issuer information read-only. The Finance Payment List shows past-Year Payment data read-only. The Company Detail keeps payment status read-only.
* Invoice / receipt PDF and CSV export stay available.
* The backend rejects past-Year changes on its own. Hiding the controls is for clarity, not the enforcement.

---

# System Administration

## Settings

Settings is Administrator-only and has three top-level tabs:

* **Users** — global user and Role management; this tab is not Year-scoped.
* **Advisors** — Advisor Assignments for the Year in the shared `yearId` context. It defaults to the active Year and writes only to that Year.
* **Document Issuer Information** — issuer and bank information for the Year in the shared `yearId` context. It defaults to the active Year and writes only to that Year.

The year-scoped Settings tabs use the same selected-Year context as other year-scoped pages; they do not have a separate Year selector. The `yearId` query is carried between year-scoped navigation links. Past Years show recorded settings read-only, with no add, remove, edit, or save controls. Changing the selected Year changes the view only and does not change which Year is active. Advertisement Management settings are not included until their requirements are defined.

Only Administrators can edit settings. The Administrator Role is the responsible operator for user administration, Advisor Assignments, and document issuer information.

## User List

Purpose:

Manage system users (UC-12). Actor: System Administrator.

Display, one always-editable row per user (Principle 4):

| Information  |
| ------------ |
| Student ID   |
| Name         |
| Email        |
| Slack ID     |
| Active       |
| Roles        |

Actions:

* Add user (new row, mostly blank) — this is also how a User is pre-registered before they can ever log in (`spec/model.md` → Business Invariants: no self-service signup).
* CSV bulk import (toolbar — Preview → Confirm; `spec/frontend.md#CSV Import / Export`). Year-turnover scale is about 100 Users.
* Edit any field inline
* Disable / re-enable (Active toggle)
* Roles cell: chips, one per granted Role, matching the Advisor Assignment pattern below — a "+" opens a dropdown of the 5 fixed Roles (`GET /roles`, `spec/api.md#List Roles`) not already granted; clicking a chip's "×" revokes that Role. A User may hold zero Roles (e.g. immediately after being added, before an Administrator grants one) — they can still authenticate but see none of the role-gated navigation (Navigation Structure below).

---

## Advisor Assignment

Purpose:

Assign one or more Sponsorship Advisors to each Sponsorship Member (UC-03, FR-013). A Member may have multiple Advisors at once. Actor: Administrator.

Display, one row per User. Holding the Advisor Role (`spec/domain.md#Role`) is what qualifies a User to be picked as an advisor, but the dropdown does not yet filter by it — any User may currently be picked as a Sponsorship Member or an Advisor here (see User List above); restricting the picker to Advisor-Role holders is a possible future enhancement, not yet implemented.

| Information                          |
| ------------------------------------- |
| Sponsorship Member (name)            |
| Advisors (chips, one per assignment) |

Actions:

* The Advisors cell shows one chip per `AdvisorAssignment` in the selected Year (`AdvisorAssignment.yearId`).
* For the active Year, a "+" control on the cell opens a dropdown to add another Advisor (Principle 4) — a User cannot be selected as their own Advisor, and an Advisor already present as a chip is excluded from the dropdown.
* For the active Year, clicking a chip's "×" removes that single advisor assignment (`DELETE /advisor-assignments/{id}`) without affecting the Member's other Advisors. Past-Year assignments are displayed without mutation controls.

Below the table, a read-only summary groups members by their current Advisor(s) — a member with multiple Advisors appears under each — covering FR-013's "view the members supervised by a given Advisor." Viewing the companies an Advisor's members handle (FR-013's 4th bullet) is not built here — that belongs to a future Advisor Dashboard, out of scope for now (see Dashboard → Department view decision).

Assignments do not carry over when a new Year is created — reassignment is a fresh per-Year action, same as the Company assigned-member picker. The Administrator is the responsible operator for these assignments.

## Document Issuer Information

The document issuer and bank transfer information are edited on the Document Issuer Information Settings tab, not in an action or modal on the Year List. All fields required by the relevant document are visible and marked. A past Year displays its saved values read-only.

---

# Navigation Structure

```text
サイドバー

├── ダッシュボード         Dashboard
│
├── 企業一覧               Companies
│
├── 協賛企業(年度別)        Companies (year-scoped)
│
├── 協賛メニュー           Sponsorship Menus
│
├── 広告管理               SponsorshipContent
│
├── 広告進捗               Ad Material Progress
│
├── 財務                   Finance
│
├── 年度                   Years
│
└── 設定                   Settings
      ├── ユーザー           Users
      ├── アドバイザー       Advisors
      └── 書類発行情報       Document Issuer Information
```

Sidebar labels are Japanese (right column above is the internal/route name only, not shown to users). Items are ordered by expected frequency of use for the broadest role (Sponsorship Member) first, admin-only items last.

`広告進捗` sits with `広告管理` because both are daily production work (UC-07/UC-08), not master-data management. Users, Advisors, and Document Issuer Information are Settings tabs, not top-level sidebar items — one Administrator-only entry keeps the sidebar short. Users is global; year-scoped Settings tabs preserve the selected Year context.

Each item is shown only to the Roles that can use it (`spec/frontend.md` → User Roles, `spec/domain.md#Role`) — e.g. Finance is hidden unless the signed-in User holds the Finance Department Role, 広告管理 is shown to Sponsorship Member and Advertisement Manager, Settings (and its Users / Advisors / Document Issuer Information tabs) unless they hold Administrator. Administrator sees everything (superuser, `spec/model.md#Role`). This gating, and read-vs-edit restriction within a visible page, is implemented (`apps/web/src/components/app-sidebar.tsx` `allowedRoles` + `canAccess`, matching backend `RequireRoles`).

When a past Year is selected on a year-scoped page, the sidebar displays its name and gives year-scoped items (Dashboard, Companies, Sponsorship Menus, SponsorshipContents, Advertisement Progress, Finance, and Advisor / Document Issuer Settings) a blue accent. The `yearId` is carried only between these scoped pages. Navigating to Company List or Year List clears the past-Year filter and returns to the active Year context. The Years table marks the active Year, and clicking a Year name explicitly selects that Year again.

---

# UI Design Principles

## Principle 1: Show Required Information Only

Users should not see unnecessary information.

Example:

Finance users do not need sales communication details.

---

## Principle 2: Use Workflow-Based UI

Avoid displaying raw database entities.

Example:

Instead of:

```text
SponsorshipContent.status = WAITING
```

Display:

```text
広告データ提出待ち
```

---

## Principle 3: Preserve History

Important actions should be visible through timelines.

Examples:

* Progress changes
* Assignment changes
* Payment updates

---

## Principle 4: Editing Should Feel Like a Spreadsheet, Not a Form

AdAdd replaces a spreadsheet-based workflow. If editing business data in AdAdd is harder than editing the spreadsheet was, people will keep using the spreadsheet instead.

* Prefer inline, cell-level editing over full-page forms with a separate save step, for list/table screens (e.g. Company list).
* New rows may be created mostly blank and filled in over time. Only validate the field(s) that would otherwise break data integrity (e.g. Company name uniqueness) — do not require an entire row to be complete before it can be saved.
* Bulk initial data entry should go through CSV Import (see CSV Import / Export above), not one-by-one UI entry.
* Keep permission restrictions limited to what business rules actually require (see `spec/business.md` Organization, `spec/api.md` Authorization Matrix). Do not add new restrictions beyond documented business rules for the sake of caution.
* Where a user can view a field but not edit it, show it (e.g. read-only/greyed out) rather than hiding it.
* Rely on 活動記録 (append-only Activity Log, see `spec/domain.md` Rule 8) as the safety net for mistakes, instead of confirmation dialogs or overly cautious permission gates that slow down everyday editing.

---

## Principle 5: Actions Are Icons, Not Text Buttons

Row-level and toolbar actions (edit, delete, add, upload, etc.) use icons with a tooltip label, not text buttons — keeps dense tables (Company List, SponsorshipContent List) scannable at the ~500-company/20-member scale noted above.

---

## Principle 6: Point at the Error, Not Just at the Form

When a submission is rejected (e.g. Create ConfirmedSponsorship validation), highlight the specific invalid field(s) inline, not just a generic top-of-form error banner — the user should not have to guess which of several inputs is wrong.

Error messages are Japanese business language, never a developer-facing or English string (Principle 2). In particular (Issue #168):

* The web app cannot reach the API (`502 BAD_GATEWAY` from `/api/proxy`) — `サーバーに接続できませんでした。時間をおいて再度お試しください。` The developer-facing cause (which URL, which setting) goes to the server log only.
* The browser cannot reach the web app at all (offline, network error; e.g. `Failed to fetch`) — `サーバーに接続できませんでした。通信環境を確認してください。`

---

# Future Extensions

Potential improvements:

* Mobile-friendly sponsorship member interface
* Automatic sponsorship application import from external sources (members transcribe today — UC-06)
* A Slack alert when a capped Sponsorship Menu (`maxQuantity`) nears capacity, see Ad Material Progress above
* Analytics dashboard
* Calendar integration

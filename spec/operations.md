# Production Operations

## Purpose

How AdAdd is set up and run for real operation: the production database, the first Administrator, loading the existing business data, and upgrading to a new version.

This is a handover document. A new Administrator should be able to repeat every step from here alone.

Hosting is decided: all three services (web, API, MySQL) run in one Docker Compose project on a persistent server, exposed via Cloudflare Tunnel — see `spec/decisions/0008-hosting-cloudflare-tunnel.md`.

---

# Production Database

The production database is a separate MySQL database. It is never shared with development, test, or E2E data.

It also runs in its own MySQL container with its own volume, separate from the development `adadd-mysql` container (see Backup → Production container).

## Create the database

MySQL 8.4. Create the database and a user that can reach only that database. Replace `adadd_prod` and the password with your own values.

```sql
CREATE DATABASE adadd_prod CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_bin;
CREATE USER 'adadd_prod'@'%' IDENTIFIED BY '<long random password>';
GRANT ALL PRIVILEGES ON adadd_prod.* TO 'adadd_prod'@'%';
```

The collation is `utf8mb4_0900_bin` (`spec/database.md#Character Set and Collation`). The baseline migration (`0001_baseline.up.sql`) sets it as well, so a database created with another default is corrected when the baseline is applied (`cmd/migrate up`, below).

## Start the API against it

Point the API at the database with environment variables (`apps/api/.env.example`):

| Variable | Value |
| -------- | ----- |
| `DB_HOST` / `DB_PORT` | MySQL host and port |
| `DB_USER` / `DB_PASSWORD` | the user created above |
| `DB_NAME` | `adadd_prod` |
| `MIGRATE_ON_START` | `false` (the default) — production never changes its schema just by starting |

Migrations are applied as an explicit step with `cmd/migrate`, after a backup (see Upgrading Production). Create the schema of the new, empty database the same way:

```bash
# from apps/api, with the DB_* settings above
go run ./cmd/migrate status
go run ./cmd/migrate up -database adadd_prod
```

In the Docker image the same command is `./migrate`.

The API checks the database on start and refuses to start when its schema does not match the code: a pending migration, a `dirty` state, or a version with no migration file. The error names the state; `cmd/migrate status` shows the details. New code therefore never runs against an old schema because the apply step was forgotten.

Run it with the production configuration below, never with the development `docker-compose.yml`. It must be in place before real data is loaded.

## Production Configuration

Production runs from its own Compose file, `compose.production.yml` (Issue #156). It contains MySQL, the API, and the web app (`spec/decisions/0008-hosting-cloudflare-tunnel.md`).

| Setting | Production value |
| ------- | ---------------- |
| Compose project | `adadd-prod` — its own containers (`adadd-prod-mysql`, `adadd-prod-api`) and named volume. `docker compose down -v` in the development project never touches it |
| `APP_ENV` | `production`. Unset means `development`, so it is always set explicitly |
| `JWT_SECRET` | A long random value, e.g. `openssl rand -base64 48`. The API refuses to start without it (in every environment). Never reuse the development value |
| Database user and passwords | `DB_USER` / `DB_PASSWORD` and the MySQL root password: long random values of their own. Never the development values written in `docker-compose.yml` |
| MySQL port | Not published. Only the API container reaches MySQL, over the Compose network |
| API port | Published on `127.0.0.1:8080` only, never on every interface |
| `ALLOWED_ORIGINS` | The origin of the production web app |
| Authentication | AdAdd session JWTs only. There is no development authentication to switch off (`spec/api.md#Authentication`) |
| Dedicated Drive account | `GOOGLE_DRIVE_CLIENT_ID`, `GOOGLE_DRIVE_CLIENT_SECRET`, and `GOOGLE_DRIVE_REFRESH_TOKEN` are required secrets — all three must be set. They belong to a separate Google Cloud project from the login client (ADR-0007). `GOOGLE_DRIVE_CLIENT_ID` does not default to `GOOGLE_CLIENT_ID`. `GOOGLE_DRIVE_ACCOUNT_EMAIL` identifies the authorized account for operators. |

The values come from `.env.production` at the repository root. Copy `.env.production.example` and fill it in. The file is gitignored and is never committed: the repository is public. Every required value is checked by Compose (`${VAR:?}`), so a missing value stops `up` instead of starting with an empty one.

Generate the dedicated account's refresh token on an administrator's trusted machine using `go run ./cmd/drive-auth -env-file <gitignored-env-file>` as described in `spec/development.md#environment-variables`, then place it in the production secret manager. Do not copy it into a deployment log, ticket, database, or browser setting. When the integration administrator changes, first authorize the successor-controlled account recovery/passkeys, then revoke the old OAuth grant and generate a replacement token during a planned maintenance window.

```bash
# from the repository root
docker compose -f compose.production.yml --env-file .env.production up -d --build
docker compose -f compose.production.yml --env-file .env.production ps
```

On its first start, the MySQL container creates the database and the user from `DB_NAME`, `DB_USER`, and `DB_PASSWORD`, with the collation set by its server options. The SQL in Create the database above is then not needed; it is for a MySQL outside Compose.

The web app:

* `NEXT_PUBLIC_API_BASE_URL` must be set when building it for production. Without it, the build runs in mock mode with fictitious data. After every deployment, sign in and check that the mock-mode banner is not shown.
* The session cookie is `Secure` in a production build, so the web app must be served over HTTPS (`spec/frontend.md#Login`).
* `APP_ORIGIN` should be set to the public HTTPS origin members use (e.g. `https://adadd.example`). Google sign-in builds its redirect URI from it, and `<APP_ORIGIN>/api/auth/google/callback` must be registered as an authorized redirect URI on the OAuth client. Without it, the origin of the request that reaches Next.js is used, which may be an internal host behind a reverse proxy (`spec/development.md#Environment variables`).

## Never run against the production database

* `go run ./cmd/seed` — it creates fictional companies, users, and Years (`spec/development.md#Development Seed`). It refuses to run unless `APP_ENV=development` and the database is `adadd` or `adadd_e2e`, but do not rely on that.
* Go integration tests and Playwright E2E — they empty tables. Their database names must end with `_test` / be the dedicated E2E database.

---

# First Administrator

An empty production database has no User, so nobody can sign in. Users and Roles are normally granted from User List, which only an Administrator can open. The very first Administrator is therefore inserted directly with SQL.

This is the only direct write to the production database allowed by this document (`spec/development.md#Migration First`). Every later User, including more Administrators, is added from User List.

## Steps

1. Apply the migrations (`go run ./cmd/migrate up -database adadd_prod`, above), so the tables and the fixed Roles exist.
2. Connect to the production database and run (replace the three values):

```sql
SET @user_id = UUID();

INSERT INTO users (id, student_id, name, email, is_active)
VALUES (@user_id, '<student id>', '<full name>', '<Google account email>', TRUE);

INSERT INTO user_roles (id, user_id, role_id)
SELECT UUID(), @user_id, id FROM roles WHERE code = 'ADMINISTRATOR';
```

`email` must be the Google account used to sign in. Case does not matter (`users.email` is case-insensitive). `roles.id` differs per database, so the Role is looked up by `code`, never copied from another database.

3. Check the result. It must return exactly one row with `ADMINISTRATOR`:

```sql
SELECT u.name, u.email, u.is_active, r.code
FROM users u
JOIN user_roles ur ON ur.user_id = u.id AND ur.deleted_at IS NULL
JOIN roles r ON r.id = ur.role_id
WHERE u.email = '<Google account email>';
```

4. Sign in from the web app with that Google account. User List must be visible.

## Handing over

When the Administrator changes (e.g. at the turn of the festival year), the current Administrator adds the successor from User List and grants `ADMINISTRATOR` there. SQL is used again only when no active Administrator remains.

---

# Initial Data Migration

Moving the existing business from spreadsheets into AdAdd. Done once, for the first Year operated in AdAdd.

## What is migrated

| Data | Migrated | How |
| ---- | -------- | --- |
| Companies (master) | yes | Company CSV import |
| "Had a contract in the preceding Year" per company | yes | `previousYearContract` column of the same CSV |
| Users and Roles | yes | User CSV import |
| Sponsorship Menus of the first Year | yes | Sponsorship Menu screen |
| Past Years' contracts, payments, activity logs, ad materials | **no** | stay in the existing spreadsheets / Drive as read-only reference |

Only "had a contract in the preceding Year" is carried over from the past. It is the one fact AdAdd's rules depend on: it decides Continuing / New for the first Year (`spec/domain.md#Company Status`). From the second Year on, AdAdd computes it from its own contracts.

## Order

The order matters. Step 4 must come after step 1.

```text
0. Production database + first Administrator (above)
1. Create the first Year
2. Import Users
3. Register Sponsorship Menus
4. Import the curated Company CSV
5. Verify
6. Assign members and start UC-02
```

### 1. Create the first Year

Year List → create the Year (e.g. `2026`, start and end dates). It becomes the active Year. There are no Companies yet, so no Yearly Companies are generated.

Why first: the Company import registers Companies into the **active** Year and applies `previousYearContract` there. Without an active Year, a row marked `あり` is rejected, so the fact is never silently dropped (`spec/api.md#Bulk Import Companies`).

A Year cannot be deleted (`spec/domain.md#Year`). A wrong name or date can be corrected while the Year is active (`spec/domain.md#Correcting a Year`), but not after the next Year has been created.

### 2. Import Users

User List → CSV import (`spec/frontend.md#CSV Import / Export`). Grant Roles in the same CSV. Done before step 6 so members can be assigned.

### 3. Register Sponsorship Menus

Sponsorship Menu screen, for the first Year. Needed before any contract is created. Independent of steps 2 and 4.

### 4. Import the curated Company CSV

Prepare the CSV:

* Start from the template on the import dialog (Company List → CSV import). UTF-8. Header names must match exactly.
* One row per company. Remove duplicates **by hand**: names are compared exactly — `株式会社ＡＢＣ` and `株式会社ABC`, or a trailing space, make two different companies (`spec/database.md#Character Set and Collation`). Decide one notation per company (full/half width, 株式会社 position, spaces).
* `previousYearContract`: `あり` only for companies that had a sponsorship contract in the Year before the first Year (e.g. 2025 when the first Year is 2026). `なし` or empty for everyone else, including companies contacted but not contracted.
* `firstSponsorshipYear`, contacts, and `memo` (引継ぎ事項) as known.

Import:

1. Select the CSV. The preview shows each row's status (継続 / 新規) and every error row with its row number.
2. Check the number of 継続 rows against the number of `あり` rows in the file.
3. Confirm. All valid rows are created in one transaction — either all of them or none.
4. Fix the error rows and import a CSV with only those rows. Rows already created would show as duplicates.

### 5. Verify

* Yearly Company List (active Year): the number of companies equals the number of imported rows.
* Filter by 企業ステータス = 継続: the count equals the number of `あり` rows.
* Spot-check a few companies against the source spreadsheet.
* Export the Yearly Company List CSV and keep it with the source CSV as the migration record.

### 6. Assign members and start UC-02

Company assignment, advisor assignment, and phase classification proceed as usual (`spec/usecase.md` UC-02).

## Companies found later

After the migration, companies are added from Company List one by one or by CSV. While the Year is active they are registered into it. Use `なし` (or leave it empty) unless the company really had a contract in the preceding Year.

---

# Upgrading Production

Every release that adds a migration changes the production schema. The database is never recreated, and `schema_migrations` is never edited by hand. Changes only go forward, one new migration at a time (`spec/development.md#Migration Numbering`).

## Steps

```text
1. Back up
2. Rehearse on a copy
3. Stop the API
4. Apply
5. Start the new version and verify
6. Resume work
```

### 1. Back up

Take a manual dump right before the change and upload it (see Backup → Before a risky operation below). It is the way back if anything fails. Keep it until the new version has run without problems.

### 2. Rehearse on a copy

Restore the dump into a database named `adadd_rehearsal` in the temporary `adadd-restore-check` container (Backup → Restore check below), never into the production MySQL, and run the new version against it. A migration that fails or breaks real data shows up here, not in production. This rehearsal also counts as the restore check before a production migration.

For the rehearsal, start the temporary container with its port published on localhost only (add `-p 127.0.0.1:3307:3306` to its `docker run`), and load the dump as in Restore check steps 2–3 with `adadd_rehearsal` in place of `adadd_prod`.

Then, with **`DB_HOST=127.0.0.1`, `DB_PORT=3307`, `DB_NAME=adadd_rehearsal`** (and the temporary container's credentials) in place of the production settings, so that nothing below touches `adadd_prod`:

```bash
go run ./cmd/migrate up -database adadd_rehearsal
go run ./cmd/server   # sign in and try the main screens
```

`up` refuses to run if `-database` and `DB_NAME` differ, so a forgotten `DB_NAME` stops here instead of changing production. Remove the temporary container afterwards (Restore check, last step) — it holds real data.

#### Before the foreign key migrations (Issue #175)

The release that adds the foreign keys (`spec/database.md#Referential Integrity`) fails on a row whose reference points to nothing. The migrations do not delete such rows: whether a row is wrong data or a missing parent is a decision for people. Run this on the rehearsal database before `up`. Every count must be 0.

```sql
SELECT 'yearly_companies.year_id', COUNT(*) FROM yearly_companies c LEFT JOIN years p ON p.id = c.year_id WHERE p.id IS NULL
UNION ALL SELECT 'yearly_companies.company_id', COUNT(*) FROM yearly_companies c LEFT JOIN companies p ON p.id = c.company_id WHERE p.id IS NULL
UNION ALL SELECT 'sponsorship_contracts.yearly_company_id', COUNT(*) FROM sponsorship_contracts c LEFT JOIN yearly_companies p ON p.id = c.yearly_company_id WHERE p.id IS NULL
UNION ALL SELECT 'sponsorship_menus.year_id', COUNT(*) FROM sponsorship_menus c LEFT JOIN years p ON p.id = c.year_id WHERE p.id IS NULL
UNION ALL SELECT 'contract_menus.contract_id', COUNT(*) FROM contract_menus c LEFT JOIN sponsorship_contracts p ON p.id = c.contract_id WHERE p.id IS NULL
UNION ALL SELECT 'contract_menus.sponsorship_menu_id', COUNT(*) FROM contract_menus c LEFT JOIN sponsorship_menus p ON p.id = c.sponsorship_menu_id WHERE p.id IS NULL
UNION ALL SELECT 'payments.contract_id', COUNT(*) FROM payments c LEFT JOIN sponsorship_contracts p ON p.id = c.contract_id WHERE p.id IS NULL
UNION ALL SELECT 'payments.confirmed_by_id', COUNT(*) FROM payments c LEFT JOIN users p ON p.id = c.confirmed_by_id WHERE c.confirmed_by_id IS NOT NULL AND c.confirmed_by_id <> '' AND p.id IS NULL
UNION ALL SELECT 'assignments.yearly_company_id', COUNT(*) FROM assignments c LEFT JOIN yearly_companies p ON p.id = c.yearly_company_id WHERE p.id IS NULL
UNION ALL SELECT 'assignments.user_id', COUNT(*) FROM assignments c LEFT JOIN users p ON p.id = c.user_id WHERE p.id IS NULL
UNION ALL SELECT 'advisor_assignments.year_id', COUNT(*) FROM advisor_assignments c LEFT JOIN years p ON p.id = c.year_id WHERE p.id IS NULL
UNION ALL SELECT 'advisor_assignments.advisor_id', COUNT(*) FROM advisor_assignments c LEFT JOIN users p ON p.id = c.advisor_id WHERE p.id IS NULL
UNION ALL SELECT 'advisor_assignments.member_id', COUNT(*) FROM advisor_assignments c LEFT JOIN users p ON p.id = c.member_id WHERE p.id IS NULL
UNION ALL SELECT 'activity_logs.yearly_company_id', COUNT(*) FROM activity_logs c LEFT JOIN yearly_companies p ON p.id = c.yearly_company_id WHERE p.id IS NULL
UNION ALL SELECT 'activity_logs.user_id', COUNT(*) FROM activity_logs c LEFT JOIN users p ON p.id = c.user_id WHERE p.id IS NULL;
```

If a count is not 0, list the rows (the same query with `SELECT c.*`), and agree with the members whether to restore the missing parent or remove the row. Fix it with a new migration (`spec/development.md#Writing a migration`), not by manual SQL on production, then rehearse again. An empty `payments.confirmed_by_id` is not an orphan: the release turns it into NULL first.

### 3. Stop the API

No one writes while the schema changes. A short stop is acceptable at AdAdd's scale; tell the members beforehand.

### 4. Apply

```bash
go run ./cmd/migrate status
go run ./cmd/migrate up -database adadd_prod
```

`status` lists the pending migrations. `up` refuses to run unless `-database` names the configured `DB_NAME`, and refuses a dirty or unknown state.

### 5. Start the new version and verify

* `go run ./cmd/migrate status` shows `state: clean` and `pending: none`.
* Start the new version. It refuses to start if the schema does not match (see Start the API against it).
* Sign in and check the screens the change touches.

### 6. Resume work

Tell the members they can use AdAdd again.

## When it fails

| Situation | What to do |
| --------- | ---------- |
| `up` failed; `status` shows `DIRTY` | MySQL cannot roll DDL back, so the schema may be half-changed. Restore the step 1 dump into the production database and start the **previous** version. Fix the migration in a new PR, then repeat from step 2. Never clear `dirty` by hand. |
| Applied cleanly, but the new version has a bug | Fix forward: release a correction (a new migration if the schema must change). Restore the dump only if data was damaged — writes made since the dump are lost, so agree on it with the members first. |
| `status` shows `UNKNOWN` | The database records a version with no file — the running code is older than the database. Use the matching version of the code; do not edit `schema_migrations`. |

There are no down migrations to roll back with (`spec/development.md#Up only`).

---

# Backup

Decided in `spec/decisions/0005-production-database-backup.md` (Issue #169). Points still open are listed there under Confirmation Required and marked **TBD** below.

## Overview

| What | Decision |
| ---- | -------- |
| Method | `mysqldump` of the production database. A scheduled job once a day, plus a manual dump before every risky operation |
| Storage | A folder in the festival's Google Shared Drive (共有ドライブ) that only a limited set of members can access. Never only on the production machine |
| Upload and encryption | rclone, through a `crypt` remote: dumps are encrypted before they reach the Shared Drive. The same job deletes old dumps |
| Encryption key | The `crypt` password and salt, kept separately by the Administrator |
| Retention | Daily: 30 days. The first daily dump of each month: until the end of that festival Year. Manual: at least until the operation is confirmed to have worked |
| Restore check | Each semester (学期ごと) and before every production migration, into a separate temporary container |

A dump contains real company contact data. Treat every copy — on the machine, in Drive, in a temporary container — like the production database itself, and delete local copies once they are in the Shared Drive.

## Production container

The production MySQL runs in its own Docker Compose project (its own compose file, project name, container, and named volume). It is never the development `adadd-mysql` container, which holds `adadd`, `adadd_test`, and `adadd_e2e`.

* `docker compose down -v` in the development project deletes only the development `mysql-data` volume. Production data is not affected.
* Never run `down -v` in the production project. Removing the production volume deletes the production database; only a restore from a dump brings it back.
* The production compose file itself is created with Issue #156.

The commands below use `adadd-prod-mysql` as the production container name and the root password from its `MYSQL_ROOT_PASSWORD`. Replace them with the values of the production compose file.

They copy files with `docker cp` instead of shell redirection (`>` / `<`), so they work the same on any OS. (Windows PowerShell 5.1 re-encodes redirected output and breaks a dump.)

## Take a dump

```bash
# 1. Dump inside the container
docker exec adadd-prod-mysql sh -c 'mysqldump --single-transaction --routines --no-tablespaces \
  --default-character-set=utf8mb4 -u root -p"$MYSQL_ROOT_PASSWORD" \
  --result-file=/tmp/adadd_prod-YYYYMMDD.sql adadd_prod'

# 2. Copy it out, and remove it from the container
docker cp adadd-prod-mysql:/tmp/adadd_prod-YYYYMMDD.sql .
docker exec adadd-prod-mysql rm /tmp/adadd_prod-YYYYMMDD.sql
```

`--single-transaction` gives a consistent dump without stopping the API. The dump does not contain `CREATE DATABASE`; the database name is chosen when restoring.

### Daily

A scheduled job on the production machine, once a day:

1. Takes the dump above (`adadd_prod-YYYYMMDD.sql`).
2. Uploads it through the `crypt` remote (see rclone setup below):

```bash
rclone copy adadd_prod-YYYYMMDD.sql adadd-backup:daily/
# only for the first dump of a month (no file of this month in monthly/ yet)
rclone copy adadd_prod-YYYYMMDD.sql adadd-backup:monthly/
```

3. Deletes old dumps (see Storage and retention):

```bash
rclone delete adadd-backup:daily/ --min-age 30d
# once a festival Year's end date has passed: the monthly dumps taken during that Year,
# one --include per month of the Year
rclone delete adadd-backup:monthly/ --include "adadd_prod-YYYYMM*.sql"
```

The job takes the Year's start and end dates from Year List (`years`). How it reads them is decided with the job's implementation.

4. Deletes the local dump file.

**TBD** (ADR-0005, Confirmation Required): the scheduler (cron, Task Scheduler — depends on the machine's OS, which is not recorded), the time of day and what happens when the machine is off, and how a failure is noticed.

### rclone setup

rclone is installed on the production machine with two remotes (`rclone config`):

| Remote | Type | Settings |
| ------ | ---- | -------- |
| `adadd-backup-drive` | `drive` | The festival's Shared Drive (`team_drive` = its ID), `root_folder_id` = the restricted backup folder |
| `adadd-backup` | `crypt` | `remote = adadd-backup-drive:`, password and salt from the Administrator. File names and contents encrypted |

```text
adadd-backup:            (decrypted view — always use this one)
├── daily/               adadd_prod-YYYYMMDD.sql
├── monthly/             the first daily dump of each month
└── manual/              adadd_prod-YYYYMMDD-<reason>.sql
```

* Always read and write through `adadd-backup`. Files written directly to `adadd-backup-drive` are not encrypted. Seen in the Drive web UI, the folder contains only encrypted names.
* The `crypt` password and salt are kept separately by the Administrator. They are never committed to the repository and never kept only on the production machine (rclone's config file stores them only obscured, not safely). Without them, every backup is unreadable. **TBD:** where exactly they are stored.
* Check the setup with `rclone lsl adadd-backup:` — it lists the dumps with readable names.
* On a new machine (e.g. after the production machine is lost), install rclone and configure the same two remotes with the same password and salt. The existing backups are then readable again.

**TBD:** the Google account the `adadd-backup-drive` remote signs in with.

### Before a risky operation

Take a dump by hand, right before:

* upgrading production (applying a migration)
* a CSV import
* restoring a dump into production (keeps the state you are about to overwrite)
* any direct SQL on the production database (e.g. First Administrator)

Do not rely on the last daily dump. Name the file after the reason (e.g. `adadd_prod-YYYYMMDD-before-upgrade.sql`), upload it, and delete the local copy once it is no longer needed:

```bash
rclone copy adadd_prod-YYYYMMDD-before-upgrade.sql adadd-backup:manual/
```

## Storage and retention

* **Where:** the restricted backup folder in the festival's Google Shared Drive. It belongs to the organization, so the backups survive a member's graduation.
* **Who:** only a limited set of members. Membership of another Shared Drive (e.g. ad material, ADR-0003) must not give access. When the Administrator changes, access to the folder is handed over too (see Handing over). **TBD:** exactly who, and how the folder is restricted.
* **How long:**

| Dump | Kept |
| ---- | ---- |
| Daily | 30 days |
| The first daily dump of each month | Until the end of that festival Year |
| Manual | At least until the operation is confirmed to have worked |

The daily job deletes old daily and monthly dumps (see Daily). Manual dumps are deleted by hand (`rclone delete adadd-backup:manual/<file>`) once the operation is confirmed to have worked.

## Restore

Restoring into production replaces everything written since the dump. Agree on it with the members first.

1. Copy the dump back to the production machine through the `crypt` remote, which decrypts it. Find the file with `rclone lsl adadd-backup:daily/` (or `monthly/`, `manual/`):

```bash
rclone copy adadd-backup:daily/adadd_prod-YYYYMMDD.sql .
```

2. Stop the API, so no one writes during the restore.
3. Take a manual dump of the current state (see Before a risky operation), in case the restore must be undone.
4. Recreate the database and load the dump. The `adadd_prod` user's privileges stay in place (they are granted by database name).

```bash
docker cp adadd_prod-YYYYMMDD.sql adadd-prod-mysql:/tmp/restore.sql
docker exec adadd-prod-mysql sh -c 'mysql -u root -p"$MYSQL_ROOT_PASSWORD" -e \
  "DROP DATABASE adadd_prod; CREATE DATABASE adadd_prod CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_bin;"'
docker exec adadd-prod-mysql sh -c 'mysql -u root -p"$MYSQL_ROOT_PASSWORD" \
  --default-character-set=utf8mb4 adadd_prod < /tmp/restore.sql'
docker exec adadd-prod-mysql rm /tmp/restore.sql
```

The database is dropped first, so tables created after the dump (by a later migration) do not remain.

5. Check the migration state. It must show the version of the dump and `dirty = 0`:

```sql
SELECT version, dirty FROM schema_migrations;
```

6. Start the version of AdAdd whose migrations match that version, sign in, and check the main screens (Yearly Company List, a contract, Payments).
7. Tell the members what was restored and from which date, so they can re-enter what was lost.

## Restore check

A dump is restored into a **separate, temporary container** — never into the production container — and checked:

* once per semester (学期ごと), with the latest daily dump
* before every production migration, with the manual dump taken for it (the rehearsal of the upgrade)

Copying the dump back through `adadd-backup` also confirms that the `crypt` password and salt still decrypt the backups.

```bash
# 0. Copy the dump back through the crypt remote (decrypts it)
rclone copy adadd-backup:daily/adadd_prod-YYYYMMDD.sql .

# 1. Temporary MySQL with no named volume and no published port
docker run -d --name adadd-restore-check -e MYSQL_ROOT_PASSWORD=restore_check \
  mysql:8.4 --character-set-server=utf8mb4 --collation-server=utf8mb4_0900_bin

# 2. Wait until it accepts connections (repeat until it prints "mysqld is alive")
docker exec adadd-restore-check mysqladmin ping -u root -prestore_check

# 3. Load the dump
docker cp adadd_prod-YYYYMMDD.sql adadd-restore-check:/tmp/restore.sql
docker exec adadd-restore-check sh -c 'mysql -u root -prestore_check -e \
  "CREATE DATABASE adadd_prod CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_bin;"'
docker exec adadd-restore-check sh -c 'mysql -u root -prestore_check \
  --default-character-set=utf8mb4 adadd_prod < /tmp/restore.sql'
```

4. Check, with `docker exec -it adadd-restore-check mysql -u root -prestore_check adadd_prod`:

```sql
SELECT version, dirty FROM schema_migrations;   -- the expected version, dirty = 0
SELECT COUNT(*) FROM companies;
SELECT COUNT(*) FROM yearly_companies;
SELECT COUNT(*) FROM sponsorship_contracts;
SELECT COUNT(*) FROM payments;
SELECT name FROM companies LIMIT 5;             -- Japanese text is not garbled
```

The loading must finish without errors, and the counts must match what AdAdd shows for the date of the dump (roughly, for an older dump). For the upgrade rehearsal, the new version is then run against this copy (see the upgrade procedure).

5. Remove the container. It holds real data.

```bash
docker rm -f adadd-restore-check
```

Then delete the downloaded dump file from the machine.

**TBD:** who runs the semester check, and where its date and result are recorded.

---

# Deployment and Operation

## Prerequisites

The production server needs:

* Docker Engine and Docker Compose (v2)
* `cloudflared` — Cloudflare Tunnel client, configured by the infrastructure team
* `.env.production` — copied from `.env.production.example` and filled in (gitignored, never committed)

## Starting

```bash
# From the repository root on the production server
docker compose -f compose.production.yml --env-file .env.production up -d --build
```

This builds all three images (web, api, mysql) and starts them. On subsequent starts where the code has not changed, `--build` is still safe — Docker caches unchanged layers.

Verify:

```bash
docker compose -f compose.production.yml --env-file .env.production ps
```

All three containers (`adadd-prod-web`, `adadd-prod-api`, `adadd-prod-mysql`) should show `Up`.

Then confirm that the Cloudflare Tunnel is running and routing to `http://localhost:3000`:

```bash
systemctl status cloudflared   # or however the infra team manages cloudflared
```

Open `https://adadd.nutfes` in a browser. The login page should appear without the mock-mode banner.

## Stopping

```bash
docker compose -f compose.production.yml --env-file .env.production stop
```

`stop` halts the containers without removing them or their volumes. They restart with `up -d`.

**Never run `down -v`** in the production project. That deletes the MySQL volume and all production data.

## Restarting a single service

```bash
# Restart only the web app (e.g. after changing an environment variable)
docker compose -f compose.production.yml --env-file .env.production up -d --build web

# Restart only the API
docker compose -f compose.production.yml --env-file .env.production up -d --build api
```

## Viewing logs

```bash
# All services, follow
docker compose -f compose.production.yml --env-file .env.production logs -f

# A single service, last 100 lines
docker compose -f compose.production.yml --env-file .env.production logs --tail 100 web
docker compose -f compose.production.yml --env-file .env.production logs --tail 100 api
docker compose -f compose.production.yml --env-file .env.production logs --tail 100 mysql
```

## Updating to a new version

1. `git pull` the new version on the production server.
2. If the release includes a migration, follow the upgrade procedure (Upgrading Production, above) — back up, rehearse, stop, apply, then start.
3. If no migration: rebuild and restart.

```bash
docker compose -f compose.production.yml --env-file .env.production up -d --build
```

The API checks the schema on start and refuses to start if a pending migration exists. The web app is rebuilt from source, so the new code takes effect.

## Troubleshooting

| Symptom | Likely cause | What to do |
| ------- | ------------ | ---------- |
| Browser shows Cloudflare error (502 / 522) | Web container is not running, or `cloudflared` is not running | `docker compose … ps` to check containers. `systemctl status cloudflared` to check the tunnel. Restart whichever is down. |
| Login page shows mock-mode banner | `NEXT_PUBLIC_API_BASE_URL` was not set when the web image was built | Set the variable in `.env.production` and rebuild: `docker compose … up -d --build web` |
| "Failed to connect to API" in the browser console | API container is down or unhealthy | Check `docker compose … logs api`. The API may have failed its schema check — run `docker compose … exec api ./migrate status` |
| API refuses to start: "pending migration" | Code is newer than the database schema | Follow Upgrading Production — back up, rehearse, apply the migration |
| API refuses to start: "DIRTY" | A previous migration failed partway | Restore from backup (see When it fails). Never clear `dirty` by hand. |
| Google sign-in fails with redirect error | `APP_ORIGIN` does not match the production URL, or the OAuth redirect URI is not registered | Check `.env.production` for `APP_ORIGIN=https://adadd.nutfes`. Check the Google Cloud Console for the redirect URI `https://adadd.nutfes/api/auth/google/callback`. |
| Web container starts but pages return 500 | Missing environment variables at runtime | Check `docker compose … logs web` for the error. Ensure all required vars are in `.env.production`. |

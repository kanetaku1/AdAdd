#!/usr/bin/env bash
# Initializes or resets the production database.
# See spec/operations.md#Production Database and #First Administrator.
#
# What this script does:
#   1. Drops and recreates the production database (ALL DATA IS LOST)
#   2. Applies all migrations via the API container's migrate binary
#   3. Inserts the first Administrator from the arguments
#
# Usage:
#   scripts/reset-prod-database.sh --email <google-email> --name <full-name> --student-id <student-id>
#   scripts/reset-prod-database.sh --migrate-only
#
# --migrate-only: skip the DROP/CREATE and first Administrator steps;
#   only apply pending migrations. Safe for an existing database.
#
# Requires: .env.production at the repository root (gitignored).
# Requires: compose.production.yml containers to be running.
set -euo pipefail

repository_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$repository_root"

env_file="$repository_root/.env.production"
compose_file="$repository_root/compose.production.yml"
mysql_container="adadd-prod-mysql"
api_container="adadd-prod-api"

# --- Parse arguments ----------------------------------------------------------

admin_email=""
admin_name=""
admin_student_id=""
migrate_only=false

while [[ $# -gt 0 ]]; do
  case "$1" in
    --email) admin_email="$2"; shift 2 ;;
    --name) admin_name="$2"; shift 2 ;;
    --student-id) admin_student_id="$2"; shift 2 ;;
    --migrate-only) migrate_only=true; shift ;;
    -h|--help)
      sed -n '2,16p' "$0" | sed 's/^# \{0,1\}//'
      exit 0
      ;;
    *) echo "Unknown argument: $1" >&2; exit 1 ;;
  esac
done

if [[ "$migrate_only" != true ]]; then
  if [[ -z "$admin_email" || -z "$admin_name" ]]; then
    echo "Usage: $0 --email <google-email> --name <full-name> --student-id <student-id>" >&2
    echo "       $0 --migrate-only" >&2
    exit 1
  fi
fi

# --- Load .env.production -----------------------------------------------------

if [[ ! -f "$env_file" ]]; then
  echo "$env_file not found. Copy .env.production.example and fill it in." >&2
  exit 1
fi

load_env_value() {
  local key="$1"
  grep -E "^${key}=" "$env_file" | head -1 | sed "s/^${key}=//"
}

db_name="$(load_env_value DB_NAME)"
db_user="$(load_env_value DB_USER)"
mysql_root_password="$(load_env_value MYSQL_ROOT_PASSWORD)"

if [[ -z "$db_name" || -z "$mysql_root_password" ]]; then
  echo "DB_NAME and MYSQL_ROOT_PASSWORD must be set in $env_file" >&2
  exit 1
fi

# --- Check containers ---------------------------------------------------------

if ! docker ps --format '{{.Names}}' | grep -qx "$mysql_container"; then
  echo "$mysql_container is not running." >&2
  echo "Start it with: docker compose -f $compose_file --env-file $env_file up -d" >&2
  exit 1
fi

run_mysql() {
  docker exec -i -e MYSQL_PWD="$mysql_root_password" "$mysql_container" \
    mysql -uroot --default-character-set=utf8mb4 "$@"
}

# --- Confirmation -------------------------------------------------------------

if [[ "$migrate_only" == true ]]; then
  echo "This applies pending migrations to '$db_name'."
  echo "No data is deleted."
else
  echo "╔══════════════════════════════════════════════════════════════╗"
  echo "║  WARNING: This DROPS and RECREATES the database '$db_name'."
  echo "║  ALL PRODUCTION DATA WILL BE LOST.                         ║"
  echo "╚══════════════════════════════════════════════════════════════╝"
  echo ""
  echo "First Administrator: $admin_name <$admin_email>"
fi

echo ""
read -r -p "Continue? Type 'yes' to confirm: " answer
if [[ "$answer" != "yes" ]]; then
  echo "Cancelled."
  exit 1
fi

# --- migrate-only path --------------------------------------------------------

if [[ "$migrate_only" == true ]]; then
  echo "==> Applying pending migrations"
  docker exec "$api_container" ./migrate up -database "$db_name"
  echo "==> Restarting the API"
  docker compose -f "$compose_file" --env-file "$env_file" restart api
  echo "==> Done"
  exit 0
fi

# --- Full reset path ----------------------------------------------------------

# 1. Stop the API so it cannot access the database during recreation
echo "==> Stopping the API"
docker compose -f "$compose_file" --env-file "$env_file" stop api

# 2. Drop and recreate the database
echo "==> Dropping and recreating $db_name"
run_mysql -e "
  DROP DATABASE IF EXISTS \`$db_name\`;
  CREATE DATABASE \`$db_name\` CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_bin;
  GRANT ALL PRIVILEGES ON \`$db_name\`.* TO '$db_user'@'%';
"

# 3. Start the API with MIGRATE_ON_START=true to apply all migrations
echo "==> Starting the API (applying migrations)"
docker compose -f "$compose_file" --env-file "$env_file" up -d api

# Wait for the API to become healthy (migrations applied)
echo "==> Waiting for the API to start"
api_ready=false
for _ in $(seq 1 60); do
  if docker exec "$api_container" ./migrate status -database "$db_name" 2>/dev/null | grep -q "clean"; then
    api_ready=true
    break
  fi
  sleep 3
done

if [[ "$api_ready" != true ]]; then
  echo "The API did not apply migrations in time. Check logs:" >&2
  echo "  docker compose -f $compose_file --env-file $env_file logs api" >&2
  exit 1
fi

# 4. Apply migrations explicitly (in case MIGRATE_ON_START=false)
echo "==> Applying migrations"
docker exec "$api_container" ./migrate up -database "$db_name" || true

# 5. Insert the first Administrator (spec/operations.md#First Administrator)
echo "==> Inserting first Administrator: $admin_name <$admin_email>"

student_id_value="NULL"
if [[ -n "$admin_student_id" ]]; then
  student_id_value="'$admin_student_id'"
fi

run_mysql "$db_name" -e "
  SET @user_id = UUID();

  INSERT INTO users (id, student_id, name, email, is_active)
  VALUES (@user_id, $student_id_value, '$admin_name', '$admin_email', TRUE);

  INSERT INTO user_roles (id, user_id, role_id)
  SELECT UUID(), @user_id, id FROM roles WHERE code = 'ADMINISTRATOR';
"

# 6. Verify
echo "==> Verifying"
run_mysql "$db_name" -e "
  SELECT u.name, u.email, u.is_active, r.code
  FROM users u
  JOIN user_roles ur ON ur.user_id = u.id AND ur.deleted_at IS NULL
  JOIN roles r ON r.id = ur.role_id
  WHERE u.email = '$admin_email';
"

echo "==> Done. Sign in at the web app with $admin_email to verify."

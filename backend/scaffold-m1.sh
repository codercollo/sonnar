#!/usr/bin/env bash
# Sonnar M1 Foundation scaffolder.
# Run from: ~/Desktop/sonnar/backend
# Creates only the 32 M1 entries in project-structure.txt.
# Existing files are never overwritten. No frontend or M2+ files are created.

set -Eeuo pipefail

BACKEND_DIR="$(pwd -P)"
if [[ "$(basename "$BACKEND_DIR")" != "backend" ]]; then
  echo "ERROR: Run this script from the backend directory (sonnar/backend)." >&2
  echo "Current directory: $BACKEND_DIR" >&2
  exit 1
fi

ROOT_DIR="$(dirname "$BACKEND_DIR")"

echo "=== Sonnar M1 scaffolding preflight ==="
echo "Repository root: $ROOT_DIR"
echo "Backend root:    $BACKEND_DIR"

# C-04 gate: preserve an existing module path; never invent or overwrite one.
if [[ ! -f "$BACKEND_DIR/go.mod" ]]; then
  echo
  echo "BLOCKED: backend/go.mod does not exist."
  echo "Proposed module path: github.com/codercollo/sonnar/backend"
  echo "No files were created. Confirm the module path, then rerun."
  exit 2
fi

MODULE_PATH="$(sed -nE 's/^[[:space:]]*module[[:space:]]+([^[:space:]]+).*$/\1/p' "$BACKEND_DIR/go.mod" | head -n 1)"
if [[ -z "$MODULE_PATH" ]]; then
  echo "BLOCKED: go.mod exists but has no valid module directive."
  echo "No files were created. Please inspect go.mod."
  exit 2
fi

echo "Existing module path: $MODULE_PATH"
echo "Existing go.mod will be preserved."

# Exact M1 manifest transcribed from project-structure.txt (32 entries).
M1_FILES=(
  ".github/workflows/ci.yml"
  "backend/cmd/sonnar/main.go"
  "backend/internal/config/config.go"
  "backend/internal/db/db.go"
  "backend/internal/db/seed.go"
  "backend/internal/domain/errors.go"
  "backend/internal/handler/router.go"
  "backend/internal/handler/respond.go"
  "backend/internal/handler/ops.go"
  "backend/internal/testdb/testdb.go"
  "backend/migrations/embed.go"
  "backend/migrations/001_identity.up.sql"
  "backend/migrations/001_identity.down.sql"
  "backend/migrations/002_inventory.up.sql"
  "backend/migrations/002_inventory.down.sql"
  "backend/migrations/003_sales.up.sql"
  "backend/migrations/003_sales.down.sql"
  "backend/migrations/004_billing.up.sql"
  "backend/migrations/004_billing.down.sql"
  "backend/migrations/005_operations.up.sql"
  "backend/migrations/005_operations.down.sql"
  "backend/migrations/006_row_level_security.up.sql"
  "backend/migrations/006_row_level_security.down.sql"
  "backend/Dockerfile"
  "deploy/compose.dev.yml"
  ".dockerignore"
  ".env.example"
  ".gitignore"
  "Makefile"
  "README.md"
  "backend/go.mod"
  "backend/go.sum"
)

EXPECTED_COUNT=32
ACTUAL_COUNT="${#M1_FILES[@]}"
if [[ "$ACTUAL_COUNT" -ne "$EXPECTED_COUNT" ]]; then
  echo "ERROR: Internal manifest count is $ACTUAL_COUNT; expected $EXPECTED_COUNT." >&2
  exit 1
fi

echo
echo "=== M1 file manifest ($ACTUAL_COUNT files; expected $EXPECTED_COUNT) ==="
printf '  %s\n' "${M1_FILES[@]}"

echo
echo "=== Filesystem preview ==="
for rel in "${M1_FILES[@]}"; do
  target="$ROOT_DIR/$rel"
  if [[ -e "$target" ]]; then
    printf '  KEEP existing  %s\n' "$rel"
  else
    printf '  CREATE         %s\n' "$rel"
  fi
done

if [[ "${1:-}" != "--yes" ]]; then
  echo
  echo "No files have been created yet."
  echo "Review the manifest above. To create missing files, rerun with:"
  echo "  bash scaffold-m1.sh --yes"
  exit 0
fi

created=0
kept=0

write_file() {
  local rel="$1"
  local content="$2"
  local target="$ROOT_DIR/$rel"
  mkdir -p "$(dirname "$target")"
  if [[ -e "$target" ]]; then
    echo "KEEP: $rel"
    kept=$((kept + 1))
  else
    printf '%s\n' "$content" > "$target"
    echo "CREATE: $rel"
    created=$((created + 1))
  fi
}

write_go_package() {
  local rel="$1"
  local pkg="$2"
  write_file "$rel" "package $pkg"
}

# Go source files: every file starts with the correct package clause.
write_go_package "backend/cmd/sonnar/main.go" "main"
write_go_package "backend/internal/config/config.go" "config"
write_go_package "backend/internal/db/db.go" "db"
write_go_package "backend/internal/db/seed.go" "db"
write_go_package "backend/internal/domain/errors.go" "domain"
write_go_package "backend/internal/handler/router.go" "handler"
write_go_package "backend/internal/handler/respond.go" "handler"
write_go_package "backend/internal/handler/ops.go" "handler"
write_go_package "backend/internal/testdb/testdb.go" "testdb"
write_go_package "backend/migrations/embed.go" "migrations"

# SQL migration placeholders. These are scaffolds, not executable migrations.
for rel in \
  backend/migrations/001_identity.up.sql \
  backend/migrations/001_identity.down.sql \
  backend/migrations/002_inventory.up.sql \
  backend/migrations/002_inventory.down.sql \
  backend/migrations/003_sales.up.sql \
  backend/migrations/003_sales.down.sql \
  backend/migrations/004_billing.up.sql \
  backend/migrations/004_billing.down.sql \
  backend/migrations/005_operations.up.sql \
  backend/migrations/005_operations.down.sql \
  backend/migrations/006_row_level_security.up.sql \
  backend/migrations/006_row_level_security.down.sql
do
  write_file "$rel" "-- M1 migration scaffold. Implement from db.dbml and system-design.md."
done

# Backend and repository support files. No frontend files or frontend CI jobs.
write_file ".github/workflows/ci.yml" 'name: CI
on:
  push:
    branches: [main]
  pull_request:
jobs:
  backend:
    runs-on: ubuntu-latest
    services:
      postgres:
        image: postgis/postgis:16-3.4
        env:
          POSTGRES_USER: sonnar
          POSTGRES_PASSWORD: sonnar
          POSTGRES_DB: sonnar_test
        ports:
          - 5432:5432
        options: >-
          --health-cmd "pg_isready -U sonnar -d sonnar_test"
          --health-interval 5s
          --health-timeout 5s
          --health-retries 10
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version-file: backend/go.mod
          cache-dependency-path: backend/go.sum
      - name: Vet
        working-directory: backend
        run: go vet ./...
      - name: Test
        working-directory: backend
        run: go test ./...
      - name: Build
        working-directory: backend
        run: go build ./...'
write_file "backend/Dockerfile" 'FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/sonnar ./cmd/sonnar

FROM alpine:3.21
RUN adduser -D -H -u 10001 app
COPY --from=build /out/sonnar /usr/local/bin/sonnar
USER app
EXPOSE 8080
ENTRYPOINT ["sonnar"]'
write_file "deploy/compose.dev.yml" 'services:
  db:
    image: postgis/postgis:16-3.4
    environment:
      POSTGRES_USER: sonnar
      POSTGRES_PASSWORD: sonnar
      POSTGRES_DB: sonnar
    ports:
      - "5432:5432"
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U sonnar -d sonnar"]
      interval: 5s
      timeout: 5s
      retries: 10'
write_file ".dockerignore" '.git
.env
**/*_test.go
frontend'
write_file ".env.example" 'APP_ENV=development
HTTP_ADDR=:8080
DATABASE_URL=postgres://sonnar:sonnar@localhost:5432/sonnar?sslmode=disable'
write_file ".gitignore" '.env
*.log
/backend/tmp/
/backend/bin/'
write_file "Makefile" '.PHONY: run test vet build
run:
	cd backend && go run ./cmd/sonnar api
test:
	cd backend && go test ./...
vet:
	cd backend && go vet ./...
build:
	cd backend && go build ./...'
write_file "README.md" '# Sonnar

Sonnar is a Go API and Nuxt monolith.

## Backend

The Go backend lives in `backend/`. See the project specification and system design before implementing milestones.'
# go.mod is deliberately not generated or modified; it was checked above.
# go.sum is touched only if missing, preserving any existing contents.
if [[ -e "$BACKEND_DIR/go.sum" ]]; then
  echo "KEEP: backend/go.sum"
  kept=$((kept + 1))
else
  : > "$BACKEND_DIR/go.sum"
  echo "CREATE: backend/go.sum (empty; Go tooling will populate it)"
  created=$((created + 1))
fi

echo
echo "=== Scaffolding summary ==="
echo "Manifest entries: $ACTUAL_COUNT"
echo "Created:          $created"
echo "Kept existing:    $kept"
echo "Module path:      $MODULE_PATH"
echo
echo "IMPORTANT: These are package/file scaffolds, not a completed M1."
echo "Migrations, DB access, handlers, tests, and healthcheck still require implementation and real PostgreSQL validation."

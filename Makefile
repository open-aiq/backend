ENGINE := podman
CONTAINER := openaiq-postgres
CONTAINER_VOLUME := openaiq-pgdata
DB_VERSION := 18
BACKUP_DIR ?= backups
TOOLS_DIR    := $(CURDIR)/.tools
AQUA_VERSION := v2.66.0
export AQUA_ROOT_DIR := $(TOOLS_DIR)/aqua
# The Go version comes from go.mod's go line, which CI's setup-go reads too;
# exporting it makes every go command fetch and use exactly that release.
GO_PIN               := $(shell sed -n 's/^go //p' go.mod)
export GOTOOLCHAIN   := go$(GO_PIN)
# A GOROOT exported by a version manager (e.g. mise) would override the pinned toolchain.
unexport GOROOT
export PATH          := $(AQUA_ROOT_DIR)/bin:$(TOOLS_DIR)/bin:$(PATH)
ATLAS := $(AQUA_ROOT_DIR)/bin/atlas
# CI has no aqua tools, so swag falls back to the same version through go run.
SWAG  := $(or $(wildcard $(AQUA_ROOT_DIR)/bin/swag),go run github.com/swaggo/swag/cmd/swag@v1.16.6)
AIR   := $(AQUA_ROOT_DIR)/bin/air
HL    := $(AQUA_ROOT_DIR)/bin/hl
# CI tools, pinned and run through go run, so nothing needs installing.
STATICCHECK := go run honnef.co/go/tools/cmd/staticcheck@v0.8.2
GOVULNCHECK := go run golang.org/x/vuln/cmd/govulncheck@v1.10.0
GOTESTSUM   := go run gotest.tools/gotestsum@v1.13.0
# Prints each CI step's header, command and result (scripts/ci-step.sh).
CI_STEP     := bash scripts/ci-step.sh

# Load .env so DATABASE_URL is available to the db:* and migration:* targets.
# DATABASE_URL has no fallback — it must be defined in .env (see .env.example).
-include .env

# Build version, read from VERSION (written by make release) and baked into
# the binary, where GET /api/v1/version reports it.
APP_VERSION := $(shell cat VERSION 2>/dev/null || echo dev)
LDFLAGS     := -X main.version=$(APP_VERSION)

# Release configuration.
RELEASE_BRANCH ?= main
DIST           ?= dist
BINARY         ?= server
PLATFORMS      ?= linux/amd64 linux/arm64 darwin/arm64

.PHONY: go\:check help init dev dev\:raw format\:fix format\:check lint\:check lint\:fix test verify ci ci\:format ci\:mod ci\:lint ci\:generate ci\:vuln ci\:test ci\:build ci\:readme ci\:workflows swagger\:gen build build\:run build\:clean orm\:gen erd\:gen places\:gen photos\:gen migration\:gen migration\:apply require-database-url db\:seed db\:up db\:down db\:backup db\:backups\:clean db\:clean db\:logs db\:shell release

## help: Show available commands
help:
	@echo "Available commands:"
	@echo ""
	@sed -n 's/^## //p' $(MAKEFILE_LIST) | awk '{ i = index($$0, ": "); if (i) printf "  %-20s %s\n", substr($$0, 1, i - 1), substr($$0, i + 2); else print "" }'

## init: Check Go, then download modules and install the pinned dev tools into .tools/
init:
	@$(MAKE) --no-print-directory go:check
	go mod download
	@test -x "$(TOOLS_DIR)/bin/aqua" || GOTOOLCHAIN=auto GOBIN="$(TOOLS_DIR)/bin" go install github.com/aquaproj/aqua/v2/cmd/aqua@$(AQUA_VERSION)
	@"$(TOOLS_DIR)/bin/aqua" install
	@test -f .env || echo "note: .env is missing. Copy .env.example to .env and fill it in; every value is required."
	@command -v $(ENGINE) >/dev/null 2>&1 || echo "note: $(ENGINE) isn't installed. The db:* targets need it: brew install podman (or ENGINE=docker)."
	@echo "Ready. Run make help to see what's next."

## go:check: Check Go is installed and can switch to the release go.mod pins
go\:check:
	@command -v go >/dev/null 2>&1 || { \
		echo "error: Go isn't installed. Any Go 1.21 or newer works: it downloads go$(GO_PIN) (pinned in go.mod) by itself."; \
		echo "Install it, then run make init again:"; \
		echo "  mise (recommended): mise use -g go@latest"; \
		echo "  Homebrew:           brew install go"; \
		echo "  or download it:     https://go.dev/dl/"; \
		exit 1; }
	@have="$$(go env GOVERSION 2>/dev/null)"; \
	if [ -z "$$have" ]; then \
		echo "error: go couldn't download Go $(GO_PIN) (pinned in go.mod). Check your connection, then run make init again."; \
		exit 1; \
	fi; \
	if [ "$$have" != "$(GOTOOLCHAIN)" ]; then \
		echo "error: this repo is pinned to Go $(GO_PIN) (go.mod), but go is $${have#go}."; \
		echo "Go 1.20 and older can't download the pinned release. Install a newer Go, then run make init again:"; \
		echo "  mise (recommended): mise use -g go@latest"; \
		echo "  Homebrew:           brew install go"; \
		exit 1; \
	fi; \
	echo "Go $${have#go}, as pinned."

## dev: Live reload with swagger regeneration (Swagger UI: http://localhost:8080/swagger/index.html); JSON logs are pretty-printed by hl
dev:
	@"$(AIR)" 2>&1 | "$(HL)" -P -L

## dev:raw: Same as dev, but prints the raw JSON log lines
dev\:raw:
	"$(AIR)"

## format:fix: Format Go sources with gofmt
format\:fix:
	gofmt -w cmd internal *.go

## format:check: Check Go formatting without changing files
format\:check:
	@files="$$(gofmt -l cmd internal *.go)"; [ -z "$$files" ] || { echo "not gofmt-formatted:"; echo "$$files"; exit 1; }

## lint:check: Run go vet and staticcheck
lint\:check:
	go vet ./...
	$(STATICCHECK) ./...

## lint:fix: Apply go fix's automatic modernizations
lint\:fix:
	go fix ./...

## test: Run the Go tests
test:
	go test ./...

## verify: Run format:check, lint:check and test (test includes the README check)
verify:
	@$(MAKE) --no-print-directory format:check
	@$(MAKE) --no-print-directory lint:check
	@$(MAKE) --no-print-directory test

## ci: Run every CI step, as PRs into main and make release do: ci:format, ci:readme, ci:workflows, ci:mod, ci:lint, ci:generate, ci:vuln, ci:test, ci:build
ci:
	@$(MAKE) --no-print-directory ci:format
	@$(MAKE) --no-print-directory ci:readme
	@$(MAKE) --no-print-directory ci:workflows
	@$(MAKE) --no-print-directory ci:mod
	@$(MAKE) --no-print-directory ci:lint
	@$(MAKE) --no-print-directory ci:generate
	@$(MAKE) --no-print-directory ci:vuln
	@$(MAKE) --no-print-directory ci:test
	@$(MAKE) --no-print-directory ci:build

## ci:format: CI step: check Go formatting
ci\:format:
	@$(CI_STEP) ci:format "Go formatting" "gofmt -l cmd internal *.go" \
		$(MAKE) --no-print-directory format:check

## ci:workflows: CI step: check workflows build their JSON with jq
ci\:workflows:
	@$(CI_STEP) ci:workflows "Workflow JSON is built with jq" "bash scripts/check-workflow-json.sh" \
		bash scripts/check-workflow-json.sh

## ci:readme: CI step: check README.md is the docs link stub (readme_test.go)
ci\:readme:
	@$(CI_STEP) ci:readme "README is a docs link stub" "go test -run TestReadme ." \
		go test -run TestReadme .

## ci:mod: CI step: check go.mod and go.sum are tidy and match the downloaded modules
ci\:mod:
	@$(CI_STEP) ci:mod "Go modules" "go mod tidy -diff && go mod verify" \
		sh -c 'go mod tidy -diff && go mod verify'

## ci:lint: CI step: run go vet and staticcheck
ci\:lint:
	@$(CI_STEP) ci:lint "go vet and staticcheck" "go vet ./... && staticcheck ./..." \
		$(MAKE) --no-print-directory --silent lint:check

## ci:generate: CI step: fail if the Ent client, Swagger, problems.json or erd.json are out of date
ci\:generate:
	@$(CI_STEP) ci:generate "Generated code is up to date" "make orm:gen swagger:gen erd:gen, then git status" \
		sh scripts/check-generated.sh

## ci:vuln: CI step: scan for known vulnerabilities the code can reach (govulncheck)
ci\:vuln:
	@$(CI_STEP) ci:vuln "Known vulnerabilities" "govulncheck ./..." \
		$(GOVULNCHECK) ./...

## ci:test: CI step: run the Go tests with the race detector
ci\:test:
	@$(CI_STEP) ci:test "Tests, race detector on" "go test -race ./..." \
		$(GOTESTSUM) --format pkgname-and-test-fails --format-hide-empty-pkg -- -race ./...

## ci:build: CI step: compile every package
ci\:build:
	@$(CI_STEP) ci:build "Build" "go build ./..." \
		go build ./...

## swagger:gen: Generate swagger docs
swagger\:gen:
	$(SWAG) init -g cmd/server/main.go -o docs
	go run ./cmd/problemgen -out docs/problems.json

## build: Regenerate code, generate swagger, and build the binary
build:
	@$(MAKE) --no-print-directory orm:gen
	@$(MAKE) --no-print-directory swagger:gen
	@$(MAKE) --no-print-directory erd:gen
	go build -ldflags "$(LDFLAGS)" -o bin/server ./cmd/server/

## build:run: Build and run the server
build\:run: build
	./bin/server

## build:clean: Remove build artifacts
build\:clean:
	rm -rf bin/ tmp/ $(DIST)/

## places:gen: Rebuild the embedded city list from GeoNames (internal/platform/place/places.tsv)
places\:gen:
	bash scripts/gen-places.sh

## photos:gen: Rebuild the city photo list from Wikidata and Wikipedia (internal/platform/place/photos.tsv) — make photos:gen [city=<GeoNames id>]
photos\:gen:
	go run ./cmd/photogen $(if $(city),-only $(city))

## orm:gen: Regenerate the Ent client after editing a schema (internal/platform/ent/schema/)
orm\:gen:
	go generate ./internal/platform/ent
	@# Ent runs through go run -mod=mod, which adds go.sum lines for its own
	@# tool dependencies; tidy them away so go.sum stays as ci:mod expects.
	go mod tidy

## erd:gen: Regenerate the database diagram's data (docs/erd.json) from the Ent schema; run orm:gen first
erd\:gen:
	go run ./cmd/erdgen -out docs/erd.json

## migration:gen: Generate a versioned migration from schema changes. usage: make migration:gen name=<description>
# Atlas's docker:// driver always invokes a binary named "docker". The target
# creates a temporary PATH entry with that name pointing to ENGINE (Podman by
# default), then removes it when migration generation finishes.
migration\:gen:
	@test -n "$(name)" || { echo "usage: make migration:gen name=<description>"; exit 1; }
	@command -v "$(ENGINE)" >/dev/null || { echo "container engine '$(ENGINE)' is not installed"; exit 1; }
	@set -eu; \
		cli_dir="$$(mktemp -d)"; \
		trap 'rm -rf "$$cli_dir"' EXIT; \
		ln -s "$$(command -v "$(ENGINE)")" "$$cli_dir/docker"; \
		PATH="$$cli_dir:$$PATH" "$(ATLAS)" migrate diff "$(name)" --env defaultConfig

## migration:apply: Apply all pending migrations to DATABASE_URL
migration\:apply: require-database-url
	"$(ATLAS)" migrate apply --env defaultConfig --url "$(DATABASE_URL)"

# Fail fast if DATABASE_URL isn't defined (no fallback; see .env.example).
require-database-url:
	@if [ -z "$(DATABASE_URL)" ]; then \
	  echo "DATABASE_URL is not set. Define it in .env (see .env.example)."; \
	  exit 1; \
	fi

## db:seed: Seed mock readings and map-enable a device — usage: make db:seed device=dev_<id> [map=false]
db\:seed: require-database-url
	@test -n "$(device)" || { echo "usage: make db:seed device=dev_<id>"; exit 1; }
	@DEVICE_ID="$(device)" DATABASE_URL="$(DATABASE_URL)" ENGINE="$(ENGINE)" CONTAINER="$(CONTAINER)" MAP_VISIBLE="$(if $(map),$(map),true)" bash scripts/seed_readings.sh

## db:up: Start the PostgreSQL container (creds derived from DATABASE_URL)
db\:up: require-database-url
	@set -e; \
	url="$(DATABASE_URL)"; \
	creds="$${url#*://}"; \
	user="$${creds%%:*}"; \
	rest="$${creds#*:}"; \
	pass="$${rest%%@*}"; \
	hostpart="$${rest#*@}"; \
	hostport="$${hostpart%%/*}"; \
	port="$${hostport##*:}"; \
	[ "$$port" = "$${hostport%%:*}" ] && port=5432; \
	dbq="$${hostpart#*/}"; \
	db="$${dbq%%\?*}"; \
	echo "Starting $(CONTAINER) (db=$$db, port=$$port)..."; \
	$(ENGINE) run -d \
	  --name $(CONTAINER) \
	  --restart unless-stopped \
	  -e POSTGRES_USER="$$user" \
	  -e POSTGRES_PASSWORD="$$pass" \
	  -e POSTGRES_DB="$$db" \
	  -e PGDATA=/var/lib/postgresql/data/pgdata \
	  -p 127.0.0.1:$$port:5432 \
	  -v $(CONTAINER_VOLUME):/var/lib/postgresql/data \
	  --shm-size=256m \
	  --health-cmd="pg_isready -U $$user -d $$db" \
	  --health-interval=10s --health-timeout=5s --health-retries=5 \
	  postgres:$(DB_VERSION)-alpine; \
	echo "Waiting for $(CONTAINER) to become healthy..."; \
	attempt=0; \
	while :; do \
	  health="$$( $(ENGINE) inspect --format '{{.State.Health.Status}}' $(CONTAINER) 2>/dev/null || true )"; \
	  [ "$$health" = "healthy" ] && break; \
	  if [ "$$health" = "unhealthy" ]; then \
	    echo "$(CONTAINER) failed its health check."; \
	    $(ENGINE) logs $(CONTAINER); \
	    exit 1; \
	  fi; \
	  attempt=$$((attempt + 1)); \
	  if [ "$$attempt" -ge 60 ]; then \
	    echo "Timed out waiting for $(CONTAINER) to become healthy."; \
	    $(ENGINE) logs $(CONTAINER); \
	    exit 1; \
	  fi; \
	  sleep 1; \
	done; \
	echo "$(CONTAINER) is healthy."

## db:down: Stop and remove the PostgreSQL container (data volume is kept)
db\:down:
	$(ENGINE) rm -f $(CONTAINER)

## db:backup: Back up the container database to backups/ in PostgreSQL custom format
db\:backup:
	@set -eu; \
		mkdir -p "$(BACKUP_DIR)"; \
		backup="$(BACKUP_DIR)/openaiq-backup-$$(date -u +%Y-%m-%d_%H-%M-%S_UTC).dump"; \
		temporary="$$backup.tmp"; \
		trap 'rm -f "$$temporary"' EXIT; \
		test ! -e "$$backup"; \
		$(ENGINE) exec $(CONTAINER) sh -c 'exec pg_dump --format=custom --no-owner --no-privileges --username="$$POSTGRES_USER" --dbname="$$POSTGRES_DB"' > "$$temporary"; \
		mv "$$temporary" "$$backup"; \
		trap - EXIT; \
		echo "Database backup created: $$backup"

## db:backups:clean: Delete all Open AIQ backup files after interactive confirmation
db\:backups\:clean:
	@set -eu; \
		if [ ! -d "$(BACKUP_DIR)" ]; then \
			echo "No backup directory found: $(BACKUP_DIR)"; \
			exit 0; \
		fi; \
		files="$$(find "$(BACKUP_DIR)" -maxdepth 1 -type f -name 'openaiq-*.dump' -print)"; \
		if [ -z "$$files" ]; then \
			echo "No Open AIQ backups found in $(BACKUP_DIR)."; \
			exit 0; \
		fi; \
		echo "The following backups will be permanently deleted:"; \
		printf '  %s\n' $$files; \
		printf 'Continue? [y/N] '; \
		read -r answer; \
		case "$$answer" in \
			y|Y|yes|YES) ;; \
			*) echo "Cancelled; no backups were deleted."; exit 0 ;; \
		esac; \
		find "$(BACKUP_DIR)" -maxdepth 1 -type f -name 'openaiq-*.dump' -delete; \
		echo "Open AIQ backups deleted."

## db:clean: Back up the database, recreate its container and volume, then start fresh
db\:clean: require-database-url
	@$(MAKE) db:backup
	@$(MAKE) db:down
	@$(ENGINE) volume rm $(CONTAINER_VOLUME)
	@$(MAKE) db:up
	@$(MAKE) migration:apply

## db:logs: Tail the PostgreSQL container logs
db\:logs:
	$(ENGINE) logs -f $(CONTAINER)

## db:shell: Open a psql shell in the PostgreSQL container
db\:shell: require-database-url
	@$(ENGINE) exec -it $(CONTAINER) psql -d "$(DATABASE_URL)"

## release: Cut release/vX.Y.Z, tag and draft the GitHub release; its PR into deploy ships it — make release version=<major|minor|patch|x.y.z> info="<1-3 words>" [commit=<sha>]; DRY_RUN=1 builds and tags locally, then removes it all, pushing nothing; needs an authenticated gh
release:
	@RELEASE_BRANCH="$(RELEASE_BRANCH)" RELEASE_VERSION="$(version)" RELEASE_INFO="$(info)" RELEASE_COMMIT="$(commit)" BINARY="$(BINARY)" PLATFORMS="$(PLATFORMS)" \
		bash scripts/release.sh

include scripts/cd.mk

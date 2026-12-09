.PHONY: migrate run preview test test-short vet sqlc swag check

migrate: ## Apply pending schema migrations against $DATABASE_URL (never run on app boot)
	go run ./cmd/migrate

run: ## Start the Pinalert web server (created in plan 01-03)
	go run ./cmd/server

preview: ## Local preview: made up people and their reports in a fresh local database p9_preview, served at 127.0.0.1:8788
	sh scripts/preview.sh

test: ## Full suite, requires DATABASE_URL pointing at a real Postgres
	# -p 1: packages share one Postgres DB and each calls testutil.NewTestDB's
	# TRUNCATE ... RESTART IDENTITY at test start; running packages concurrently
	# lets one package's truncate delete/recycle another's in-flight rows.
	go test ./... -v -p 1

test-short: ## Skips any test that needs DATABASE_URL
	go test ./... -short

vet:
	go vet ./...

sqlc: ## Regenerate internal/store/sqlc/ from internal/store/queries — commit the result
	sqlc generate

swag: ## Regenerate docs/ (Swagger UI + doc.json) from handler doc-comments
	swag init -g internal/api/router.go -o docs

check: vet test-short

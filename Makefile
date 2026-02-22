.PHONY: dev-frontend dev-backend db-up db-down migrate-up migrate-down lint lint-frontend lint-backend fmt fmt-frontend fmt-backend test-frontend

DATABASE_URL ?= postgres://myapp:myapp@localhost:5432/myapp_dev?sslmode=disable

dev-frontend:
	cd frontend && npm run dev

dev-backend:
	cd backend && go tool air

db-up:
	docker compose up -d db

db-down:
	docker compose down

migrate-up:
	cd backend && go run -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate -database "$(DATABASE_URL)" -path ../db/migrations up

migrate-down:
	cd backend && go run -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate -database "$(DATABASE_URL)" -path ../db/migrations down

lint: lint-frontend lint-backend

lint-frontend:
	cd frontend && npx biome check .

lint-backend:
	cd backend && go tool golangci-lint run ./...

fmt: fmt-frontend fmt-backend

fmt-frontend:
	cd frontend && npx biome check --write .

fmt-backend:
	cd backend && gofmt -w .

test-frontend:
	cd frontend && npm test

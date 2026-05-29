COMPOSE_PROJECT_NAME := ripple
COMPOSE_FILE := docker/docker-compose.yml

build:
	go build -o bin/ripple ./cmd/api

run:
	go run ./cmd/api

lint:
	golangci-lint run ./...

test:
	gotestsum --format testname -- -race ./... 2>&1 | grep -v '^EMPTY '

migrate-up:
	migrate -path db/migrations -database "postgresql://postgres:password@localhost:5432/ripple_db?sslmode=disable" up

migrate-down:
	migrate -path db/migrations -database "postgresql://postgres:password@localhost:5432/ripple_db?sslmode=disable" down

docker-up:
	docker compose -p $(COMPOSE_PROJECT_NAME) -f $(COMPOSE_FILE) up -d

docker-down:
	docker compose -p $(COMPOSE_PROJECT_NAME) -f $(COMPOSE_FILE) down

sqlc-generate:
	sqlc generate

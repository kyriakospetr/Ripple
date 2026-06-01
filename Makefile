COMPOSE_PROJECT_NAME := ripple
COMPOSE_FILE := docker/docker-compose.yml
GO_TEST_FLAGS ?= -race ./...

.PHONY: build run lint test migrate-up migrate-down docker-up docker-down sqlc-generate

build:
	go build -o bin/ripple ./cmd/api

run:
	go run ./cmd/api

lint:
	golangci-lint run ./...

test:
	@if command -v gotestsum >/dev/null 2>&1; then \
		gotestsum --format testname --format-hide-empty-pkg -- $(GO_TEST_FLAGS); \
	else \
		output_file=$$(mktemp); \
		go test $(GO_TEST_FLAGS) > $$output_file 2>&1; \
		status=$$?; \
		grep -v '\[no test files\]' $$output_file; \
		rm -f $$output_file; \
		exit $$status; \
	fi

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

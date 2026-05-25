build:
	go build -o bin/ripple ./cmd/api

run:
	go run ./cmd/api

migrate-up:
	migrate -path db/migrations -database "postgresql://postgres:password@localhost:5432/ripple_db?sslmode=disable" up

migrate-down:
	migrate -path db/migrations -database "postgresql://postgres:password@localhost:5432/ripple_db?sslmode=disable" down

docker-up:
	docker compose -f docker/docker-compose.yml up -d

docker-down:
	docker compose -f docker/docker-compose.yml down
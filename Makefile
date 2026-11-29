.PHONY: up down test fmt lint

up:
	docker compose up --build

down:
	docker compose down

test:
	docker compose run --rm app go test ./...

fmt:
	docker compose run --rm app go fmt ./...

lint:
	docker compose run --rm app go vet ./...

include .env
export

.PHONY: db-up run db-down migrate-up migrate-down migrate-status run-dev

run:
	go run ./cmd/api

db-up:
	docker compose up -d postgres --wait

db-down:
	docker compose down

migrate-up:
	goose up

migrate-down:
	goose down

migrate-status:
	goose status

run-dev:
	air

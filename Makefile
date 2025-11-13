.PHONY: dev test swag build run migrate-up migrate-down migrate-drop

dev:
	cmd /c air

test:
	go test ./...

swag:
	swag init -g cmd/api/main.go -o internal/docs

build:
	go build -o bin/multitenant-auth-service ./cmd/api

run:
	go run ./cmd/api/main.go

migrate-up:
	migrate -path ./migrations -database "postgres://postgres:postgres@localhost:5432/multitenant_auth?sslmode=disable" up

migrate-down:
	migrate -path ./migrations -database "postgres://postgres:postgres@localhost:5432/multitenant_auth?sslmode=disable" down 1

migrate-drop:
	migrate -path ./migrations -database "postgres://postgres:postgres@localhost:5432/multitenant_auth?sslmode=disable" drop

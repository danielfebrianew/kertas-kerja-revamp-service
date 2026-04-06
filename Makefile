.PHONY: build run swag migrate-up migrate-down lint tidy

build:
	go build -o bin/server ./cmd/server

run:
	go run ./cmd/server

swag:
	swag init -g cmd/server/main.go -o docs

migrate-up:
	migrate -path migrations -database "$(DATABASE_DSN)" up

migrate-down:
	migrate -path migrations -database "$(DATABASE_DSN)" down

lint:
	golangci-lint run

tidy:
	go mod tidy

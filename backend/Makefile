BINARY := ./tmp/main.exe
PKG := ./...

.PHONY: help dev build run test test-cover lint fmt vet migrate-up migrate-down tidy

help:
	@echo "targets: dev build run test test-cover lint fmt vet migrate-up migrate-down tidy"

dev:
	air -c .air.toml

build:
	go build -o $(BINARY) ./cmd/api

run:
	go run ./cmd/api

test:
	go test ./...

test-cover:
	go test -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out

lint:
	golangci-lint run $(PKG)

fmt:
	gofmt -w .

vet:
	go vet $(PKG)

migrate-up:
	goose -dir internal/db/migrations postgres "$$DATABASE_URL" up

migrate-down:
	goose -dir internal/db/migrations postgres "$$DATABASE_URL" down

tidy:
	go mod tidy

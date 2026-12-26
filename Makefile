VERSION ?= dev
DB_URL ?= postgres://sonnar:sonnar_dev_password@localhost:5432/sonnar_dev?sslmode=disable

.PHONY: run migrate seed test build

run:
	cd backend && DATABASE_URL="$(DB_URL)" go run -ldflags "-X main.version=$(VERSION)" ./cmd/sonnar api

migrate:
	cd backend && DATABASE_URL="$(DB_URL)" go run ./cmd/sonnar migrate up

seed:
	cd backend && DATABASE_URL="$(DB_URL)" go run ./cmd/sonnar seed

test:
	cd backend && go vet ./... && go test -race -v ./...

build:
	cd backend && go build -ldflags "-X main.version=$(VERSION)" -o ../bin/sonnar ./cmd/sonnar
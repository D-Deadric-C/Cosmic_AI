.PHONY: run build test tidy lint migrate-up migrate-down docker

BINARY := bin/cosmic-api
PKG := ./...
DB_URL ?= postgres://cosmic:cosmic@localhost:5432/cosmic?sslmode=disable

run:
	go run ./cmd/api

build:
	CGO_ENABLED=0 go build -o $(BINARY) ./cmd/api

test:
	go test $(PKG) -race -cover

tidy:
	go mod tidy

lint:
	go vet $(PKG)

# Requires golang-migrate (https://github.com/golang-migrate/migrate)
migrate-up:
	migrate -path migrations -database "$(DB_URL)" up

migrate-down:
	migrate -path migrations -database "$(DB_URL)" down 1

docker:
	docker build -t cosmic/backend:dev .

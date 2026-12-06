.PHONY: help generate build run seed test tidy db-up db-down db-logs clean prod-up prod-down prod-logs prod-build

TEMPL := $(shell go env GOPATH)/bin/templ

help:
	@echo "PetalStudio"
	@echo "  make db-up     pornește PostgreSQL (docker compose)"
	@echo "  make db-down   oprește PostgreSQL"
	@echo "  make generate  regenerează template-urile templ"
	@echo "  make seed      creează admin + catalog demo"
	@echo "  make run       pornește serverul"
	@echo "  make dev       generate + seed + run"
	@echo "  make test      rulează testele Go"
	@echo "  make build     compilează binarul în bin/server"
	@echo "  make prod-up   pornește stack-ul de producție (Docker Compose)"
	@echo "  make prod-down oprește stack-ul de producție"
	@echo "  make prod-logs urmărește logurile aplicației de producție"

generate:
	@$(TEMPL) generate

build: generate
	go build -o bin/server ./cmd/server

run: generate
	go run ./cmd/server

seed:
	go run ./cmd/seed

dev: generate
	go run ./cmd/seed && go run ./cmd/server

test: generate
	go test ./...

tidy:
	go mod tidy

db-up:
	docker compose up -d db

db-down:
	docker compose down

db-logs:
	docker compose logs -f db

clean:
	rm -rf bin

# Producție / Coolify. Necesită env.prod (vezi env.prod.example).
PROD_COMPOSE := docker compose --env-file env.prod -f docker-compose.prod.yml -f docker-compose.local.yml

prod-build:
	docker compose --env-file env.prod -f docker-compose.prod.yml -f docker-compose.local.yml build

prod-up:
	$(PROD_COMPOSE) up -d --build

prod-down:
	$(PROD_COMPOSE) down

prod-logs:
	$(PROD_COMPOSE) logs -f app

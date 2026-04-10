.PHONY: up down db-status migrate-diff migrate-apply build run

up:
	docker compose up -d

down:
	docker compose down

db-status:
	docker compose exec db pg_isready -U ems_user -d ems

migrate-diff:
	atlas migrate diff $(NAME) --env local

migrate-apply:
	atlas migrate apply --env local

build:
	go build -o bin/api cmd/api/main.go

run:
	go run cmd/api/main.go

generate:
	@echo "Generating Ent..."
	go run tools/entc.go
	@echo "Generating GraphQL..."
	go run github.com/99designs/gqlgen generate --config tools/gqlgen.yml
	@echo "Done."

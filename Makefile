.PHONY: run db-up db-down db-open migrate-up migrate-down migrate-status migrate-create

run:
	go run ./cmd/server

db-up:
	docker compose up -d

db-down:
	docker compose down

db-open:
	docker compose exec postgres bash

migrate-up:
	go run ./cmd/migrate up

migrate-down:
	go run ./cmd/migrate down

migrate-status:
	go run ./cmd/migrate status

ARGS := $(wordlist 2,2,$(MAKECMDGOALS))
$(eval $(ARGS):;@:)

migrate-create:
	@if [ -z "$(ARGS)" ]; then \
		echo "Error: should provide the name of migration file"; \
		exit 1; \
	fi; \
	go run ./cmd/migrate create "$(ARGS)"
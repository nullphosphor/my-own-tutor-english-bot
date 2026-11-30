include .env
export

export PROJECT_ROOT=$(shell pwd)

pg-up:
	@docker compose up -d telegram-bot-postgres

pg-down:
	@docker compose down telegram-bot-postgres

forwarder-up:
	@docker compose up -d port-forwarder

forwarder-down:
	@docker compose down port-forwarder

cleanup-volume:
	@read -p "Do you want to delete all volume files? This will delete the database! [y/N]: " ans; \
	if [ "$$ans" = "y" ]; then \
		docker compose down todoapp-postgres port_forwarder && \
		echo "Files successfully cleaned"; \
	else \
		echo "Clean files canceled"; \
	fi

# give rights linux: sudo chown -v 1000:1000 ./migrations
migrate-create:
	@if [ -z "$(name)" ]; then \
		echo "Usage: make migrate-create name=<migration_name>"; exit 1; \
	fi
	@docker compose run --rm --user $(shell id -u):$(shell id -g) telegram-bot-migrate \
	create -ext sql \
	-dir /migrations \
	-seq $(name)

migrate-up:

migrate-down:

logs-cleanup:
	@read -p "Do you want to delete all logs files? This will delete all logs! [y/N]: " ans; \
	if [ "$$ans" = "y" ]; then \
		rm -rf ${PROJECT_ROOT}/logs && \
		echo "Logs files successfully cleaned"; \
	else \
		echo "Clean logs files canceled"; \
	fi

run:
	@export LOGGER_FOLDER="${PROJECT_ROOT}/logs" && \
	go mod tidy && \
	go run cmd/bot/main.go
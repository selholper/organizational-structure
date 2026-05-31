.PHONY: help run migrate-up migrate-down migrate-status migrate-create test build up down logs tidy

ENV_FILE 	?= .env
CMD_MIGRATE = go run ./cmd/migrate
CMD_API 	= go run ./cmd/api

help: ## Показать список доступных команд
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}'

run: ## Запустить API локально
	$(CMD_API)

migrate-up: ## Применить миграции
	$(CMD_MIGRATE) up

migrate-down: ## Откатить последнюю миграцию
	$(CMD_MIGRATE) down

migrate-status: ## Показать статус миграций
	$(CMD_MIGRATE) status

migrate-create: ## Создать новую миграцию (NAME=имя)
	goose -dir migrations create $(NAME) sql

test: ## Запустить тесты
	go test ./... -count=1

build: ## Собрать бинарники
	go build -o ./bin/api ./cmd/api
	go build -o ./bin/migrate ./cmd/migrate

tidy: ## go mod tidy
	go mod tidy

up: ## Запустить весь стек через docker-compose
	docker compose up --build -d

down: ## Остановить docker-compose
	docker compose down

logs: ## Логи docker-compose
	docker compose logs -f

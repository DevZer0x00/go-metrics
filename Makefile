include .env

MIGRATION_NAME := $(word 2, $(MAKECMDGOALS))

.PHONY: migration_up migration_create test_unit test_integration coverage cover_total coverage_html gen_doc

gen_doc:
	gomarkdoc -e --output README.md ./internal/...
gen_swagger:
	swag init -g internal/routes/router.go -o api --parseInternal

test_unit:
	go test -count=1 ./...

test_integration:
	@set -a && . ./.env && set +a && go test -tags=integration -p 1 -parallel 1 -count=1 ./...

coverage:
	@set -a && . ./.env && set +a && go test -tags=integration -p 1 -parallel 1 -count=1 -coverprofile=coverage.out ./...
	grep -vE "mock|\.gen\.go" coverage.out > coverage.filtered.out

coverage_html: coverage
	go tool cover -html=coverage.filtered.out

cover_total: coverage
	@go tool cover -func=coverage.filtered.out | grep total
	@rm coverage.out coverage.filtered.out

migration_status:
	goose postgres $(DATABASE_DSN) -dir ./migrations status

migration_up:
	goose postgres $(DATABASE_DSN) -dir ./migrations up

migration_create:
	@if [ -z "$(MIGRATION_NAME)" ]; then \
		echo "Ошибка: Укажите имя миграции! Пример: make migration_create migration_name"; \
		exit 1; \
	fi
	@echo "Создаем миграцию с именем: $(MIGRATION_NAME)..."

	goose create -dir ./migrations $(MIGRATION_NAME) sql

%:
	@:
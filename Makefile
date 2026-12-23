GO ?= go

-include .env

DATABASE_URL ?= postgres://postgres:postgres@localhost:5432/go_course_notes?sslmode=disable
TEST_DATABASE_URL ?= postgres://postgres:postgres@localhost:5432/go_course_notes_test?sslmode=disable
BASE_URL ?= http://localhost:8080

.PHONY: help run db-up db-down db-reset check-start test test-unit test-repository test-race fmt fmt-check vet deps ci curl-demo

help:
	@echo "make help             Все команды"
	@echo "make run              Запустить сервер на порту 8080"
	@echo "make test             Запустить тесты без базы"
	@echo "make fmt              Отформатировать Go-код"
	@echo "make vet              Статический анализ"
	@echo "make deps             Проверить зависимости"
	@echo "make ci               Все локальные проверки без БД"
	@echo "make test-unit        Проверить UseCase и Handler"
	@echo "make test-race        Запустить тесты с детектором гонок"
	@echo "make fmt-check        Проверить форматирование"
	@echo "make curl-demo        Во втором терминале пройти сценарий HTTP"
	@echo "make check-start      Проверить заготовку до решения"
	@echo "make db-up            Создать таблицу notes"
	@echo "make db-down          Удалить таблицу notes с данными"
	@echo "make db-reset         Пересоздать notes с потерей данных"
	@echo "make test-repository  Пересоздать notes в отдельной тестовой БД и проверить SQL"

run:
	@DATABASE_URL='$(DATABASE_URL)' $(GO) run ./cmd/api

db-up:
	@psql '$(DATABASE_URL)' -v ON_ERROR_STOP=1 -f migrations/001_init.up.sql

db-down:
	@psql '$(DATABASE_URL)' -v ON_ERROR_STOP=1 -f migrations/001_init.down.sql

db-reset: db-down db-up

check-start:
	$(GO) test -run '^TestStarter' ./...
	$(GO) vet ./...

test:
	env -u TEST_DATABASE_URL $(GO) test ./...

test-unit:
	env -u TEST_DATABASE_URL $(GO) test ./internal/note ./internal/httpapi/handler

test-repository:
	@test -n "$(TEST_DATABASE_URL)" && test "$(TEST_DATABASE_URL)" != "$(DATABASE_URL)" || { echo "Укажите отдельную тестовую базу"; exit 1; }
	@psql '$(TEST_DATABASE_URL)' -v ON_ERROR_STOP=1 -f migrations/001_init.down.sql
	@psql '$(TEST_DATABASE_URL)' -v ON_ERROR_STOP=1 -f migrations/001_init.up.sql
	@TEST_DATABASE_URL='$(TEST_DATABASE_URL)' $(GO) test -count=1 -run Integration ./internal/repository/postgres

test-race:
	env -u TEST_DATABASE_URL $(GO) test -race ./...

fmt:
	gofmt -w $$(find . -type f -name '*.go')

fmt-check:
	@test -z "$$(gofmt -l $$(find . -type f -name '*.go'))" || (gofmt -l $$(find . -type f -name '*.go'); exit 1)

vet:
	$(GO) vet ./...

deps:
	$(GO) list -deps ./... >/dev/null

ci: fmt-check vet deps test test-race

curl-demo:
	BASE_URL='$(BASE_URL)' bash ./scripts/curl-demo.sh

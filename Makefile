GO ?= go

BASE_URL ?= http://localhost:8080

.PHONY: help run check-start test test-unit test-repository test-race fmt fmt-check vet deps ci curl-demo

help:
	@echo "make help             Все команды"
	@echo "make run              Запустить сервер на порту 8080"
	@echo "make test             Запустить тесты"
	@echo "make fmt              Отформатировать Go-код"
	@echo "make vet              Статический анализ"
	@echo "make deps             Проверить зависимости"
	@echo "make ci               Все локальные проверки"
	@echo "make test-unit        Проверить UseCase и Handler"
	@echo "make test-race        Запустить тесты с детектором гонок"
	@echo "make fmt-check        Проверить форматирование"
	@echo "make curl-demo        Во втором терминале пройти сценарий HTTP"
	@echo "make check-start      Проверить заготовку до решения"
	@echo "make test-repository Тесты map, порядка ID и частичного обновления"

run:
	$(GO) run ./cmd/api

check-start:
	$(GO) test -run '^TestStarter' ./...
	$(GO) vet ./...

test:
	$(GO) test ./...

test-unit:
	$(GO) test ./internal/note ./internal/usecase ./internal/httpapi/handler

test-repository:
	$(GO) test -race -count=1 -v ./internal/repository/memory

test-race:
	$(GO) test -race ./...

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

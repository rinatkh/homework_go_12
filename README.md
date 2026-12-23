# Занятие 12. Notes API и правила предметной области

Продолжаем Notes API из ДЗ 11. Раньше данные хранились в памяти. В этой заготовке добавляется PostgreSQL. Сначала можно работать без базы через `make check-start` и тесты с подменой хранилища. Все команды доступны через `make help`.

## До и после

Раньше обработчик работал с хранилищем в памяти. Теперь путь запроса такой.

```text
Handler → UseCase → Repository → PostgreSQL
```

DDD (Domain-Driven Design) — проектирование на основе предметной области. В Notes API активная заметка находится вне архива. Лимит в 50 активных заметок действует при создании и при возврате из архива. В классной работе аналогичное правило ограничивает число активных задач до 20.

## Target structure

```text
homework/
├── cmd/api/main.go
├── internal/
│   ├── note/
│   │   ├── model.go
│   │   ├── errors.go
│   │   ├── repository.go
│   │   ├── usecase.go
│   │   └── usecase_test.go
│   ├── repository/postgres/
│   │   ├── note.go
│   │   └── note_integration_test.go
│   └── httpapi/
│       ├── dto/note.go
│       ├── mapper/note.go
│       ├── handler/note.go
│       ├── handler/response.go
│       └── router.go
├── migrations/
├── scripts/
├── tasks/
└── Makefile
```

## API contract

| Endpoint | Успех | Ошибки |
|---|---:|---:|
| `GET /health` | `200` | — |
| `GET /notes` | `200` | `500` |
| `GET /notes/{id}` | `200` | `400`, `404`, `500` |
| `POST /notes` | `201` | `400`, `409`, `422`, `500` |
| `PATCH /notes/{id}` | `200` | `400`, `404`, `409`, `422`, `500` |
| `DELETE /notes/{id}` | `204` | `400`, `404`, `500` |

Правила Notes API

- Title после `TrimSpace` не пустой;
- одновременно не более 50 неархивных заметок;
- уже архивированную заметку нельзя архивировать повторно;
- PATCH без известных полей возвращает `ErrNoChanges`;
- `204 No Content` не содержит body.

## Практика

- [Задача 1. Model](tasks/01_model.md)
- [Задача 2. Repository contract](tasks/02_repository_contract.md)
- [Задача 3. PostgreSQL Repository](tasks/03_postgres_repository.md)
- [Задача 4. UseCase](tasks/04_usecase.md)
- [Задача 5. DTO](tasks/05_dto.md)
- [Задача 6. Mapper](tasks/06_mapper.md)
- [Задача 7. Handler](tasks/07_handler.md)
- [Задача 8. Router](tasks/08_router.md)
- [Задача 9. main dependency wiring](tasks/09_main_wiring.md)
- [Задача 10. UseCase tests](tasks/10_usecase_tests.md)
- [Задача 11. Handler tests](tasks/11_handler_tests.md)
- [Задача 12. Repository integration tests](tasks/12_repository_tests.md)
- [Задача 13. Возврат из архива при заполненном списке](tasks/13_restore.md)

Пример проверки ошибки в тесте после вызова Update. Можно использовать другую библиотеку проверок.

```go
if !errors.Is(err, ErrActiveLimit) {
    t.Fatalf("Update вернул %v, ожидали ErrActiveLimit", err)
}
```

## Стартовая проверка

```bash
make check-start
```

Заготовка компилируется и проходит `go vet`. До реализации TODO часть тестов в `make test` закономерно падает. Они описывают поведение готового решения.

## PostgreSQL

Для запуска сервера нужны локальный PostgreSQL, psql и createdb. Подставьте свои учётные данные в .env. Для тестов используйте отдельную пустую базу. **make test-repository удаляет таблицу notes и её данные в тестовой базе.** Проверьте, что адреса указывают на разные базы.

```bash
createdb -U postgres go_course_notes
createdb -U postgres go_course_notes_test
cp .env.example .env
make db-up
```

Для Notes API пустое название и пустой объект PATCH дают 422, конфликт состояния даёт 409. В Task API на занятии для первых двух ошибок используется 400.

## После реализации

```bash
make fmt
make test-unit
make test
make test-race
make test-repository
make ci
```

Ручной lifecycle:

```bash
make run
# второй терминал
make curl-demo
```

## Что нельзя менять

- module path;
- signatures публичных TODO-функций;
- готовые tests и ожидаемые HTTP statuses;
- migration column names;
- routes из `router.go`.

Можно добавлять небольшие private helpers, если они имеют понятную обязанность.

## Критерии архитектуры

- пакет `note` не импортирует `net/http` и pgx;
- Handler не импортирует pgx и не содержит SQL;
- PostgreSQL Repository не пишет HTTP response;
- `pgx.ErrNoRows` превращается в `note.ErrNotFound` внутри repository;
- request/response DTO остаются в HTTP boundary;
- `main.go` создаёт concrete implementations и связывает их constructor-ами;
- `r.Context()` доходит до pgx без замены на `context.Background()`.

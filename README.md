# Homework Backend API 3 — рефакторинг Notes API

В предыдущих занятиях Notes API уже умел работать с HTTP и PostgreSQL. Сейчас
нужно сохранить внешний API и разложить код по ответственностям.

## До и после

```text
до:    Handler → PostgreSQL

после: Handler → UseCase → Repository interface → PostgreSQL Repository
          │          │
          DTO        Model
```

Главная проверка: UseCase tests и Handler tests работают без PostgreSQL.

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

Business rules:

- Title после `TrimSpace` не пустой;
- одновременно не более 50 неархивных заметок;
- уже архивированную заметку нельзя архивировать повторно;
- PATCH без известных полей возвращает `ErrNoChanges`;
- `204 No Content` не содержит body.

## Порядок TODO

Читайте файлы в `tasks/` строго по номеру:

```text
01 Model
02 Repository contract
03 PostgreSQL Repository
04 UseCase
05 DTO
06 Mapper
07 Handler
08 Router
09 main wiring
10 UseCase tests
11 Handler tests
12 Repository integration test
13 Architecture questions
```

Каждая задача содержит «Что тренируем», «Что должно получиться», «Как
рассуждать», «Подсказка», «Частая ошибка» и «Как проверить».

## Стартовая проверка

```bash
make check-start
```

Starter компилируется и проходит `go vet`. Полный `make test` до реализации
TODO намеренно красный: tests уже описывают требуемое поведение.

## Database

```bash
createdb -U postgres go_course_notes
createdb -U postgres go_course_notes_test
cp .env.example .env
make db-up
```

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

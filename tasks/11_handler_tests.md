# 11 · Handler tests

## Что тренируем

HTTP contract через fake UseCase и `httptest`.

## Что должно получиться

Проверены 400, 404, 409, 422, 500, 201 и отсутствие internal fields.

## Как рассуждать

Handler test не должен знать SQL или создавать database pool.

## Подсказка

Запускайте request через настоящий Router, чтобы работал `PathValue`.

## Частая ошибка

Сравнивать текст внутренней SQL-ошибки в публичном response.

## Как проверить

```bash
go test ./internal/httpapi/handler -count=1 -v
```

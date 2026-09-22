# 10 · UseCase tests

## Что тренируем

Unit tests business rules через обычный fake Repository.

## Что должно получиться

Покрыты empty title, repository error, success, limit и already archived.

## Как рассуждать

Проверяйте не только result, но и факт, что Repository не вызван после ошибки.

## Подсказка

Function fields достаточно; mocking framework не нужен.

## Частая ошибка

Поднимать PostgreSQL для проверки `TrimSpace`.

## Как проверить

```bash
go test ./internal/note -count=1 -v
```

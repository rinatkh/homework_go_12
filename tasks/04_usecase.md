# 04 · UseCase

## Что тренируем

Business validation и orchestration без HTTP/PostgreSQL.

## Что должно получиться

Create проверяет title и лимит. Update сначала читает Note, затем запрещает
повторный archive и только после этого пишет.

## Как рассуждать

Если правило должно работать из HTTP, gRPC и job одинаково, оно относится к
UseCase.

## Подсказка

Сохраняйте error chain через `fmt.Errorf("...: %w", err)`.

## Частая ошибка

Импортировать pgx или начинать SQL transaction прямо в Handler.

## Как проверить

```bash
go test ./internal/note -v
```

# 02 · Repository contract

## Что тренируем

Минимальный interface рядом с потребителем.

## Что должно получиться

UseCase видит операции с Note, но не знает SQL и `pgx.Row`.

## Как рассуждать

Перечислите действия сценариев Create, Get, List, Update, Delete и лимит.

## Подсказка

`context.Context` не делает interface HTTP-зависимым.

## Частая ошибка

Возвращать `(Note, int)` и использовать `http.StatusNotFound`.

## Как проверить

```bash
go test -run '^TestStarter' ./internal/note
```

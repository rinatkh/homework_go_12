# Задача 2. Repository contract

Выделите `ActiveCounter` с методом CountActive, встроите его в Repository и добавьте в usecase_test.go проверку `var _ Repository = (*fakeRepository)(nil)`.

## Что тренируем

Минимальный interface рядом с потребителем.

## Что должно получиться

UseCase видит операции с Note, но не знает SQL и `pgx.Row`.

## Как рассуждать

Подсчёт нужен для создания и возврата из архива.

## Подсказка

`context.Context` не делает interface HTTP-зависимым.

## Частая ошибка

Возвращать `(Note, int)` и использовать `http.StatusNotFound`.

## Как проверить

```bash
go test -run '^TestStarter' ./internal/note
```

# Задача 2. Repository contract

В `internal/usecase/repository.go` выделите `ActiveCounter` с методом CountActive, встройте его в Repository и добавьте в `internal/usecase/repository_mock_test.go` проверку `var _ ActiveCounter = (*repositoryMock)(nil)`. Проверка полного Repository уже есть в этом файле.

## Что тренируем

Минимальный interface рядом с потребителем.

## Что должно получиться

UseCase получает заметки через интерфейс. Доступ к map остаётся в пакете memory.

## Как рассуждать

Подсчёт нужен для создания и возврата из архива.

## Подсказка

`context.Context` не делает interface HTTP-зависимым.

## Частая ошибка

Возвращать `(Note, int)` и использовать `http.StatusNotFound`.

## Как проверить

```bash
go test -run '^TestStarter' ./internal/usecase
```

# Задача 5. DTO

Создайте `internal/httpapi/dto/note_test.go`. Декодируйте `{}` и `{"archived":false}` в разные UpdateNoteRequest. Проверьте nil в первом случае и указатель на false во втором.

## Что тренируем

Отдельный внешний API contract.

## Что должно получиться

Request DTO содержит поля body. Response DTO явно исключает `UpdatedAt`.

## Как рассуждать

DTO меняется из-за API contract, Model — из-за внутренних потребностей.

## Подсказка

Указатель в PATCH отличает «поле не прислали» от `false` или пустой строки.

## Частая ошибка

Добавлять DTO для каждой private функции без отдельной причины изменения.

## Как проверить

```bash
go test ./internal/httpapi/dto -v
```

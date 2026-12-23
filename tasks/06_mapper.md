# Задача 6. Mapper

Реализуйте оба преобразования в mapper/note.go. Пустой список должен кодироваться как `[]`. Добавьте тесты на пустой список и преобразование одной заметки в `internal/httpapi/mapper/note_test.go`.

## Что тренируем

Явное преобразование Model в response DTO.

## Что должно получиться

`NoteToResponse` перечисляет public fields, `NotesToResponse` возвращает `[]`
для пустого списка.

## Как рассуждать

Mapper копирует данные, но не принимает бизнес-решения.

## Подсказка

Создайте result через `make(..., 0, len(values))`.

## Частая ошибка

В mapper проверять лимит заметок или обращаться в Repository.

## Как проверить

```bash
go test ./internal/httpapi/mapper -v
```

# 06 · Mapper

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
go test ./internal/httpapi/handler -run DTO -v
```

# Задача 7. Handler

Реализуйте обработчики и перевод ошибок в response.go. Для неожиданной ошибки запишите через slog тип ошибки без содержимого заметки и верните нейтральный 500.

## Что тренируем

HTTP lifecycle без SQL и business decisions.

## Что должно получиться

Handler декодирует DTO, парсит ID, вызывает UseCase, переводит ошибки в status
и кодирует response.

## Как рассуждать

Для каждой строки спросите: она нужна из-за HTTP или из-за бизнес-правила?

## Подсказка

Malformed JSON → 400, validation → 422, conflict → 409, not found → 404.

## Частая ошибка

Проверять `strings.TrimSpace` и лимит активных Note внутри Handler.

## Как проверить

```bash
go test ./internal/httpapi/... -v
```

# Задача 10. UseCase tests

Добавьте тесты для 50 активных заметок и ошибки CountActive. В обоих случаях Create хранилища вызываться не должен. Проверяйте причину через errors.Is.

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

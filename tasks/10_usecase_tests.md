# Задача 10. UseCase tests

Добавьте тесты для 50 активных заметок и ошибки CountActive. В обоих случаях Create хранилища вызываться не должен. Проверяйте причину через errors.Is.

## Что тренируем

Unit tests business rules через обычный repositoryMock.

## Что должно получиться

Покрыты empty title, repository error, success, limit и already archived.

## Как рассуждать

Проверяйте не только result, но и факт, что Repository не вызван после ошибки.

## Подсказка

Используйте `&repositoryMock{t: t}` из `internal/usecase/repository_mock_test.go`. Задайте countActiveFn и проверьте, что createFn не вызвана.

## Частая ошибка

Зависеть от состояния запущенного сервера при проверке TrimSpace.

## Как проверить

```bash
go test ./internal/usecase -count=1 -v
```

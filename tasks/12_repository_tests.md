# Задача 12. Repository integration tests

Дополните TestHomeworkRepositoryIntegrationLifecycle проверками CountActive до и после архивации. Ожидаемые значения — 1 и 0.

## Что тренируем

Проверку SQL и schema на настоящей PostgreSQL.

## Что должно получиться

Lifecycle Create → Get → List → Update → CountActive → Delete → NotFound.

## Как рассуждать

Unit fake не обнаружит опечатку в column name. Для этого нужен integration test.

## Подсказка

Используйте только отдельную `TEST_DATABASE_URL`.

## Частая ошибка

Запускать `TRUNCATE` в рабочей database.

## Как проверить

```bash
make test-repository
```

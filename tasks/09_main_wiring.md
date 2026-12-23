# Задача 9. main dependency wiring

Добавьте в cmd/api middleware для логирования через slog. Передайте обёрнутый router в server.Handler. Запишите метод, r.URL.Path и длительность после next.ServeHTTP. Исключите тело, заголовки и параметры запроса.

## Что тренируем

Dependency injection и composition root.

## Что должно получиться

memory.NewNoteRepository() → usecase.New(repository) → handler.NewNoteHandler(useCase) → Router → Server.

## Как рассуждать

Concrete implementations должны встретиться в одном месте сборки.

## Подсказка

Создайте хранилище один раз в main. Все запросы используют один экземпляр.

## Частая ошибка

Спрятать создание Repository внутри `usecase.New()`.

## Как проверить

```bash
make run
# Во втором терминале выполните make curl-demo и проверьте логи первого.
```

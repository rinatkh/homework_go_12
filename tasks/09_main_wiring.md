# Задача 9. main dependency wiring

Добавьте в cmd/api middleware для логирования через slog. Передайте обёрнутый router в server.Handler. Запишите метод, r.URL.Path и длительность после next.ServeHTTP. Исключите тело, заголовки, query и строку подключения.

## Что тренируем

Dependency injection и composition root.

## Что должно получиться

Pool → NoteRepository → UseCase → NoteHandler → Router → Server.

## Как рассуждать

Concrete implementations должны встретиться в одном месте сборки.

## Подсказка

UseCase не создаёт pool, Handler не создаёт UseCase.

## Частая ошибка

Спрятать создание Repository внутри `NewUseCase()`.

## Как проверить

```bash
make run
# Во втором терминале выполните make curl-demo и проверьте логи первого.
```

# 09 · main dependency wiring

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
go list -deps ./... >/dev/null
```

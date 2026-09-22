# 03 · PostgreSQL Repository

## Что тренируем

SQL/pgx implementation за repository contract.

## Что должно получиться

Реализованы CRUD и `CountActive`; `pgx.ErrNoRows` превращается в
`note.ErrNotFound`.

## Как рассуждать

Сначала определите форму результата: одна строка, несколько строк или только
RowsAffected. Затем выберите QueryRow, Query или Exec.

## Подсказка

Порядок `RETURNING` должен совпадать с порядком `Scan`.

## Частая ошибка

Склеивать title с SQL или проверять `pgx.ErrNoRows` в Handler.

## Как проверить

```bash
make test-repository
```

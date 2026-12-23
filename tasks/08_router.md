# Задача 8. Router

Напишите тест NewRouter через httptest с реальным маршрутизатором. Проверьте GET /health → 200 и PUT /notes → 405.

## Что тренируем

Связь method + path с Handler.

## Что должно получиться

Все шесть routes зарегистрированы через `http.NewServeMux`.

## Как рассуждать

Router выбирает функцию. Он не читает body и не вызывает Repository.

## Подсказка

Используйте patterns Go 1.22+: `"GET /notes/{id}"`.

## Частая ошибка

Один handler с большим `switch r.Method`.

## Как проверить

```bash
go test ./internal/httpapi/... -v
```

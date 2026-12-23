# Задача 11. Handler tests

В `internal/httpapi/handler/note_test.go` создайте `&useCaseMock{t: t}`. Назначьте полю updateFn функцию, которая возвращает note.ErrAlreadyArchive. Выполните PATCH через маршрутизатор и проверьте статус 409. Сигнатуру функции посмотрите в [usecase_mock_test.go](../internal/httpapi/handler/usecase_mock_test.go). Дополните тесты обработчиков случаями 404, 422 и 500. Убедитесь, что в ответе 500 нет исходного текста ошибки.

## Что тренируем

HTTP contract через useCaseMock и `httptest`.

## Что должно получиться

Проверены 400, 404, 409, 422, 500, 201 и отсутствие internal fields.

## Как рассуждать

Передайте обработчику подмену сценария и выполните запрос через Router.

## Подсказка

Запускайте request через настоящий Router, чтобы работал `PathValue`.

## Частая ошибка

Сравнивать текст внутренней ошибки хранилища в публичном response.

## Как проверить

```bash
go test ./internal/httpapi/handler -count=1 -v
```

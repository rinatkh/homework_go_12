# Домашняя работа 12. Рефакторинг Notes API

Продолжаем ДЗ 10 и 11. Заметки хранятся в `map[int64]note.Note` с `sync.RWMutex`. При перезапуске данные исчезают. Достаточно Go 1.22+, для ручной проверки нужны curl и Bash.

## До и после

В ДЗ 11 обработчик обращался к Store. В ДЗ 12 те же операции с map вынесены в [memory.NoteRepository](internal/repository/memory/note.go). Один экземпляр создаётся в [main](cmd/api/main.go) при запуске.

## Два интерфейса в одном запросе

```text
HTTP → Handler → [NoteUseCase] → UseCase → [Repository] → memory → map
```

В скобках указаны интерфейсы. Обработчик вызывает метод сценария, а сценарий вызывает метод хранилища.

| Кто вызывает | Где объявлен интерфейс | Что передаёт main | Подмена в тесте |
|---|---|---|---|
| Обработчик | [handler.NoteUseCase](internal/httpapi/handler/usecase.go) | [*usecase.UseCase](internal/usecase/usecase.go) | [useCaseMock](internal/httpapi/handler/usecase_mock_test.go) |
| Сценарий | [usecase.Repository](internal/usecase/repository.go) | [*memory.NoteRepository](internal/repository/memory/note.go) | [repositoryMock](internal/usecase/repository_mock_test.go) |

Каждый интерфейс объявлен в вызывающем пакете. Обработчик видит пять действий. Метод CountActive нужен только сценарию для проверки лимита. В [cmd/api/main.go](cmd/api/main.go) две строки `var _` проверяют соответствие типов интерфейсам при компиляции.

### Как использовать моки

Мок — тестовая подмена зависимости. Файлы `*_mock_test.go` компилируются только при тестировании. Строка `var _` проверяет соответствие интерфейсу. В каждом тесте задаём поле `t: t` и только те функции, которые нужны для конкретного случая.

В [тестах сценария](internal/usecase/usecase_test.go) настраивайте repositoryMock. В [тестах обработчика](internal/httpapi/handler/note_test.go) используйте useCaseMock. При вызове метода без настроенной функции тест сообщит его имя.

## Правила Notes API

Добавляем архивирование и даты. Сохраняем id, title и text. Сценарий проверяет название и лимит, репозиторий отвечает за хранение. В ответе остаются только поля NoteResponse.

`make check-start` проверяет заготовку, `make test-repository` запускает тесты хранилища. Обе команды доступны сразу. `make run` запускает сервер и готовый GET /health. До выполнения задач обработчики /notes возвращают 501. Список команд доступен через `make help`.

DDD (Domain-Driven Design) — проектирование на основе предметной области. В [модели](internal/note/model.go) реализуйте Note.ValidateArchive. Метод проверяет, можно ли отправить конкретную заметку в архив. Сценарий в пакете usecase получает заметку через Repository и вызывает этот метод. В Notes API активная заметка находится вне архива. Лимит в 50 активных заметок действует при создании и при возврате из архива. В классной работе аналогичное правило ограничивает число активных задач до 20.

## API contract

| Endpoint | Успех | Ошибки |
|---|---:|---:|
| `GET /health` | `200` | — |
| `GET /notes` | `200` | `500` |
| `GET /notes/{id}` | `200` | `400`, `404`, `500` |
| `POST /notes` | `201` | `400`, `409`, `422`, `500` |
| `PATCH /notes/{id}` | `200` | `400`, `404`, `409`, `422`, `500` |
| `DELETE /notes/{id}` | `204` | `400`, `404`, `500` |

Правила Notes API

- Title после `TrimSpace` не пустой;
- одновременно не более 50 неархивных заметок;
- уже архивированную заметку нельзя архивировать повторно;
- PATCH без известных полей возвращает `ErrNoChanges`;
- `204 No Content` не содержит body.

## Практика

- [Задача 1. Model](tasks/01_model.md)
- [Задача 2. Repository contract](tasks/02_repository_contract.md)
- [Задача 3. Хранилище заметок в памяти](tasks/03_memory_repository.md)
- [Задача 4. UseCase](tasks/04_usecase.md)
- [Задача 5. DTO](tasks/05_dto.md)
- [Задача 6. Mapper](tasks/06_mapper.md)
- [Задача 7. Handler](tasks/07_handler.md)
- [Задача 8. Router](tasks/08_router.md)
- [Задача 9. main dependency wiring](tasks/09_main_wiring.md)
- [Задача 10. UseCase tests](tasks/10_usecase_tests.md)
- [Задача 11. Handler tests](tasks/11_handler_tests.md)
- [Задача 12. Одновременная запись в map](tasks/12_repository_tests.md)
- [Задача 13. Возврат из архива при заполненном списке](tasks/13_restore.md)

Пример проверки ошибки в тесте после вызова Update. Можно использовать другую библиотеку проверок.

```go
if !errors.Is(err, note.ErrActiveLimit) {
    t.Fatalf("Update вернул %v, ожидали ErrActiveLimit", err)
}
```

Если порт 8080 занят, используйте `HTTP_ADDR=127.0.0.1:8082 make run` и `BASE_URL=http://127.0.0.1:8082 make curl-demo`.

## Проверка решения

Пустое название и пустой PATCH дают 422, конфликт состояния даёт 409. До реализации TODO часть тестов закономерно падает. Сохраните сигнатуры, готовые проверки и маршруты.

```bash
make fmt
make test-unit
make test-repository
make ci
make run
# Во втором терминале
make curl-demo
```

В журнале сервера должны быть видны метод, путь и длительность. Текст заметки в лог не включайте.

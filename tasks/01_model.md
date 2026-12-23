# Задача 1. Model

Добавьте метод `func (n Note) IsActive() bool` и табличный тест для обоих значений Archived.

Добавьте в `internal/note/model.go` метод `func (n Note) ValidateArchive() error`. Для активной заметки он возвращает nil, для архивной — ErrAlreadyArchive. В model_test.go проверьте оба случая, создавая значения Note напрямую.

## Что тренируем

Отделение внутренних данных приложения от HTTP contract.

## Что должно получиться

`note.Note`, `CreateInput` и `UpdateInput` не содержат типов HTTP и деталей хранения.

## Как рассуждать

Спросите для каждого поля: оно нужно бизнес-сценарию или только JSON-клиенту?

## Подсказка

Активная заметка находится вне архива.

## Частая ошибка

Перенести `CreateNoteRequest` в пакет `note` только потому, что поля совпадают.

## Как проверить

```bash
go test ./internal/note -run "IsActive|ValidateArchive" -v
```

Назовите тесты TestNoteIsActive и TestNoteValidateArchive.

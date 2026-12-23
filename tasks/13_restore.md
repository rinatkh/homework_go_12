# Задача 13. Возврат из архива при заполненном списке

В internal/usecase/usecase_test.go добавьте TestRestoreAtLimit. Создайте `&repositoryMock{t: t}` из [repository_mock_test.go](../internal/usecase/repository_mock_test.go). Настройте его так, чтобы Get возвращал архивную заметку, а CountActive возвращал 50. Передайте в Update указатель на false в поле Archived.

Проверьте через errors.Is, что вернулась note.ErrActiveLimit. В updateFn вызовите t.Fatal, если сценарий дошёл до записи. Добавьте второй случай с 49 активными заметками. Теперь ожидайте одну запись и активную заметку с прежним ID.

Запустите `go test -run TestRestoreAtLimit -v ./internal/usecase`. Если тест падает, исправьте Update.

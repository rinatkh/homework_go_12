# Задача 13. Возврат из архива при заполненном списке

В internal/note/usecase_test.go добавьте TestRestoreAtLimit. Настройте fakeRepository так, чтобы Get возвращал архивную заметку, а CountActive возвращал 50. Передайте в Update указатель на false в поле Archived.

Проверьте через errors.Is, что вернулась ErrActiveLimit. В updateFn вызовите t.Fatal, если сценарий дошёл до записи. Добавьте второй случай с 49 активными заметками. Теперь ожидайте одну запись и активную заметку с прежним ID.

Запустите `go test -run TestRestoreAtLimit -v ./internal/note`. Если тест падает, исправьте Update. Изменять SQL для этой проверки не требуется.

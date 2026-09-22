package note

import "errors"

var (
	ErrNotFound       = errors.New("заметка не найдена")
	ErrEmptyTitle     = errors.New("название заметки не должно быть пустым")
	ErrNoChanges      = errors.New("не указано ни одного поля для изменения")
	ErrAlreadyArchive = errors.New("заметка уже в архиве")
	ErrActiveLimit    = errors.New("достигнут лимит активных заметок")
	ErrNotImplemented = errors.New("TODO: функция пока не реализована")
)

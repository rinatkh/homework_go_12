package handler

import (
	"context"

	"github.com/rinatkh/homework_backend_3/internal/note"
)

// NoteUseCase описывает действия, которые вызывают HTTP-обработчики.
// В main сюда передают *usecase.UseCase, в тестах — useCaseMock.
// Для решения о лимите нужен CountActive, но обработчик его не вызывает.
// Поэтому этот метод есть только у следующей зависимости, usecase.Repository.
type NoteUseCase interface {
	Create(context.Context, note.CreateInput) (note.Note, error)
	Get(context.Context, int64) (note.Note, error)
	List(context.Context) ([]note.Note, error)
	Update(context.Context, int64, note.UpdateInput) (note.Note, error)
	Delete(context.Context, int64) error
}

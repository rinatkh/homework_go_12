package usecase

import (
	"context"

	"github.com/rinatkh/homework_backend_3/internal/note"
)

// TODO(02): вынеси CountActive в интерфейс ActiveCounter и встрой его в Repository.
// Оставь map и блокировки внутри пакета memory.
// Repository нужен сценарию. Реализацию для работы в памяти подключает main.
type Repository interface {
	Create(ctx context.Context, input note.CreateInput) (note.Note, error)
	Get(ctx context.Context, id int64) (note.Note, error)
	List(ctx context.Context) ([]note.Note, error)
	Update(ctx context.Context, id int64, input note.UpdateInput) (note.Note, error)
	Delete(ctx context.Context, id int64) error
	CountActive(ctx context.Context) (int, error)
}

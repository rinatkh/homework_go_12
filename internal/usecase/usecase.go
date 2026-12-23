// Package usecase координирует действия с заметками. Сценарии получают
// данные через Repository и передают решения об отдельной сущности модели.
package usecase

import (
	"context"

	"github.com/rinatkh/homework_backend_3/internal/note"
)

const maxActiveNotes = 50

type UseCase struct {
	repository Repository
}

func New(repository Repository) *UseCase {
	return &UseCase{repository: repository}
}

func (uc *UseCase) Create(ctx context.Context, input note.CreateInput) (note.Note, error) {
	// TODO(04):
	// 1. trim Title;
	// 2. пустой Title → ErrEmptyTitle и Repository не вызывается;
	// 3. CountActive >= maxActiveNotes → ErrActiveLimit;
	// 4. Create только через Repository;
	// 5. ошибку хранилища оберни через %w.
	return note.Note{}, note.ErrNotImplemented
}

func (uc *UseCase) Get(ctx context.Context, id int64) (note.Note, error) {
	// TODO(04): вызови Repository.Get и сохрани error chain через %w.
	return note.Note{}, note.ErrNotImplemented
}

func (uc *UseCase) List(ctx context.Context) ([]note.Note, error) {
	// TODO(04): передай контекст в Repository.List и сохрани причину ошибки.
	return nil, note.ErrNotImplemented
}

func (uc *UseCase) Update(
	ctx context.Context,
	id int64,
	input note.UpdateInput,
) (note.Note, error) {
	// TODO(04):
	// 1. отсутствие всех полей → ErrNoChanges;
	// 2. получи текущую Note через Repository.Get;
	// 3. trim и проверь Title, если он прислан;
	// 4. при Archived=true вызови current.ValidateArchive() и верни ошибку до записи;
	// 5. при возврате из архива проверь лимит через CountActive (задача 13);
	// 6. только затем Repository.Update.
	return note.Note{}, note.ErrNotImplemented
}

func (uc *UseCase) Delete(ctx context.Context, id int64) error {
	// TODO(04): делегируй удаление Repository и оберни неожиданную ошибку.
	return note.ErrNotImplemented
}

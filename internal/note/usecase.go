package note

import "context"

const maxActiveNotes = 50

type UseCase struct {
	repository Repository
}

func NewUseCase(repository Repository) *UseCase {
	return &UseCase{repository: repository}
}

func (uc *UseCase) Create(ctx context.Context, input CreateInput) (Note, error) {
	// TODO(04):
	// 1. trim Title;
	// 2. пустой Title → ErrEmptyTitle и Repository не вызывается;
	// 3. CountActive >= maxActiveNotes → ErrActiveLimit;
	// 4. Create только через Repository;
	// 5. database error оберни через %w.
	return Note{}, ErrNotImplemented
}

func (uc *UseCase) Get(ctx context.Context, id int64) (Note, error) {
	// TODO(04): вызови Repository.Get и сохрани error chain через %w.
	return Note{}, ErrNotImplemented
}

func (uc *UseCase) List(ctx context.Context) ([]Note, error) {
	// TODO(04): UseCase не должен писать SELECT или импортировать pgx.
	return nil, ErrNotImplemented
}

func (uc *UseCase) Update(
	ctx context.Context,
	id int64,
	input UpdateInput,
) (Note, error) {
	// TODO(04):
	// 1. отсутствие всех полей → ErrNoChanges;
	// 2. получи текущую Note через Repository.Get;
	// 3. trim и проверь Title, если он прислан;
	// 4. повторный Archived=true → ErrAlreadyArchive;
	// 5. при возврате из архива проверь лимит через CountActive (задача 13);
	// 6. только затем Repository.Update.
	return Note{}, ErrNotImplemented
}

func (uc *UseCase) Delete(ctx context.Context, id int64) error {
	// TODO(04): делегируй удаление Repository и оберни неожиданную ошибку.
	return ErrNotImplemented
}

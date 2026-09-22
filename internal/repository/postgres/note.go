// Package postgres содержит PostgreSQL implementation для Notes API.
package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/rinatkh/homework_backend_3/internal/note"
)

type DBTX interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type NoteRepository struct {
	db DBTX
}

func NewNoteRepository(db DBTX) *NoteRepository {
	return &NoteRepository{db: db}
}

func (r *NoteRepository) Create(
	ctx context.Context,
	input note.CreateInput,
) (note.Note, error) {
	// TODO(03): INSERT title/text с параметрами и RETURNING всех полей Model.
	return note.Note{}, note.ErrNotImplemented
}

func (r *NoteRepository) Get(ctx context.Context, id int64) (note.Note, error) {
	// TODO(03): SELECT по id. pgx.ErrNoRows преобразуй в note.ErrNotFound.
	return note.Note{}, note.ErrNotImplemented
}

func (r *NoteRepository) List(ctx context.Context) ([]note.Note, error) {
	// TODO(03): Query, defer rows.Close, цикл rows.Next, затем rows.Err.
	return nil, note.ErrNotImplemented
}

func (r *NoteRepository) Update(
	ctx context.Context,
	id int64,
	input note.UpdateInput,
) (note.Note, error) {
	// TODO(03): UPDATE только присланных полей и RETURNING; отсутствие → ErrNotFound.
	return note.Note{}, note.ErrNotImplemented
}

func (r *NoteRepository) Delete(ctx context.Context, id int64) error {
	// TODO(03): DELETE и проверь RowsAffected; HTTP status здесь не нужен.
	return note.ErrNotImplemented
}

func (r *NoteRepository) CountActive(ctx context.Context) (int, error) {
	// TODO(03): SELECT count(*) FROM notes WHERE archived = false.
	return 0, note.ErrNotImplemented
}

package note

import "context"

// TODO(02): оставь в contract только операции, нужные UseCase.
// Не добавляй pgx.Row, SQL strings или HTTP status.
type Repository interface {
	Create(ctx context.Context, input CreateInput) (Note, error)
	Get(ctx context.Context, id int64) (Note, error)
	List(ctx context.Context) ([]Note, error)
	Update(ctx context.Context, id int64, input UpdateInput) (Note, error)
	Delete(ctx context.Context, id int64) error
	CountActive(ctx context.Context) (int, error)
}

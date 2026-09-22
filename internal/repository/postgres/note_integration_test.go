package postgres_test

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/rinatkh/homework_backend_3/internal/note"
	"github.com/rinatkh/homework_backend_3/internal/repository/postgres"
)

func TestHomeworkRepositoryIntegrationLifecycle(t *testing.T) {
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("TEST_DATABASE_URL не задан; запустите make test-repository")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if _, err := pool.Exec(ctx, `TRUNCATE notes RESTART IDENTITY`); err != nil {
		t.Fatal(err)
	}

	repository := postgres.NewNoteRepository(pool)
	created, err := repository.Create(ctx, note.CreateInput{Title: "One", Text: "Text"})
	if err != nil || created.ID != 1 {
		t.Fatalf("created=%+v error=%v", created, err)
	}
	loaded, err := repository.Get(ctx, created.ID)
	if err != nil || loaded.Text != "Text" {
		t.Fatalf("loaded=%+v error=%v", loaded, err)
	}
	items, err := repository.List(ctx)
	if err != nil || len(items) != 1 {
		t.Fatalf("items=%+v error=%v", items, err)
	}
	archived := true
	updated, err := repository.Update(ctx, created.ID, note.UpdateInput{Archived: &archived})
	if err != nil || !updated.Archived {
		t.Fatalf("updated=%+v error=%v", updated, err)
	}
	if err := repository.Delete(ctx, created.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := repository.Get(ctx, created.ID); !errors.Is(err, note.ErrNotFound) {
		t.Fatalf("error=%v, want ErrNotFound", err)
	}
}

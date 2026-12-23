package memory

import (
	"context"
	"errors"
	"testing"

	"github.com/rinatkh/homework_backend_3/internal/note"
)

func TestNoteLifecycle(t *testing.T) {
	ctx := context.Background()
	repo := NewNoteRepository()
	items, err := repo.List(ctx)
	if err != nil || items == nil || len(items) != 0 {
		t.Fatalf("List: %v %v", items, err)
	}
	n, err := repo.Create(ctx, note.CreateInput{Title: "Go", Text: "map"})
	if err != nil || n.ID != 1 || n.CreatedAt.IsZero() {
		t.Fatalf("Create: %v %v", n, err)
	}
	archived := true
	updated, err := repo.Update(ctx, n.ID, note.UpdateInput{Archived: &archived})
	if err != nil || !updated.Archived || updated.Text != "map" {
		t.Fatalf("Update: %v %v", updated, err)
	}
	if count, err := repo.CountActive(ctx); err != nil || count != 0 {
		t.Fatalf("CountActive: %d %v", count, err)
	}
	archived = false
	if _, err = repo.Update(ctx, n.ID, note.UpdateInput{Archived: &archived}); err != nil {
		t.Fatal(err)
	}
	if count, err := repo.CountActive(ctx); err != nil || count != 1 {
		t.Fatalf("CountActive: %d %v", count, err)
	}
	if err := repo.Delete(ctx, n.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Get(ctx, n.ID); !errors.Is(err, note.ErrNotFound) {
		t.Fatal(err)
	}
}
func TestListAfterDelete(t *testing.T) {
	ctx := context.Background()
	repo := NewNoteRepository()
	for i := 0; i < 3; i++ {
		if _, err := repo.Create(ctx, note.CreateInput{Title: "Go"}); err != nil {
			t.Fatal(err)
		}
	}
	if err := repo.Delete(ctx, 2); err != nil {
		t.Fatal(err)
	}
	list, err := repo.List(ctx)
	if err != nil || len(list) != 2 || list[0].ID != 1 || list[1].ID != 3 {
		t.Fatalf("List: %v %v", list, err)
	}
}

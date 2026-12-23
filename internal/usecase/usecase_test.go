package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/rinatkh/homework_backend_3/internal/note"
)

func TestHomeworkCreateRejectsEmptyTitleBeforeRepository(t *testing.T) {
	called := false
	repository := &repositoryMock{
		t: t,
		countActiveFn: func(context.Context) (int, error) {
			called = true
			return 0, nil
		},
	}

	_, err := New(repository).Create(context.Background(), note.CreateInput{Title: "   "})
	if !errors.Is(err, note.ErrEmptyTitle) {
		t.Fatalf("error=%v, want note.ErrEmptyTitle", err)
	}
	if called {
		t.Fatal("Repository не должен вызываться для пустого title")
	}
}

func TestHomeworkCreateTrimsAndSaves(t *testing.T) {
	repository := &repositoryMock{
		t:             t,
		countActiveFn: func(context.Context) (int, error) { return 1, nil },
		createFn: func(_ context.Context, input note.CreateInput) (note.Note, error) {
			if input.Title != "Architecture notes" {
				t.Fatalf("title=%q", input.Title)
			}
			return note.Note{ID: 10, Title: input.Title, Text: input.Text}, nil
		},
	}

	result, err := New(repository).Create(context.Background(), note.CreateInput{
		Title: "  Architecture notes  ",
		Text:  "Boundaries",
	})
	if err != nil || result.ID != 10 {
		t.Fatalf("result=%+v error=%v", result, err)
	}
}

func TestHomeworkUpdateRejectsAlreadyArchived(t *testing.T) {
	archived := true
	updateCalled := false
	repository := &repositoryMock{
		t: t,
		getFn: func(context.Context, int64) (note.Note, error) {
			return note.Note{ID: 7, Archived: true}, nil
		},
		updateFn: func(context.Context, int64, note.UpdateInput) (note.Note, error) {
			updateCalled = true
			return note.Note{}, nil
		},
	}

	_, err := New(repository).Update(
		context.Background(),
		7,
		note.UpdateInput{Archived: &archived},
	)
	if !errors.Is(err, note.ErrAlreadyArchive) {
		t.Fatalf("error=%v, want note.ErrAlreadyArchive", err)
	}
	if updateCalled {
		t.Fatal("Repository.Update не должен вызываться после conflict")
	}
}

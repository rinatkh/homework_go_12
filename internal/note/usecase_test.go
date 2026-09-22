package note

import (
	"context"
	"errors"
	"testing"
)

type fakeRepository struct {
	createFn      func(context.Context, CreateInput) (Note, error)
	getFn         func(context.Context, int64) (Note, error)
	listFn        func(context.Context) ([]Note, error)
	updateFn      func(context.Context, int64, UpdateInput) (Note, error)
	deleteFn      func(context.Context, int64) error
	countActiveFn func(context.Context) (int, error)
}

func (f *fakeRepository) Create(ctx context.Context, input CreateInput) (Note, error) {
	return f.createFn(ctx, input)
}
func (f *fakeRepository) Get(ctx context.Context, id int64) (Note, error) {
	return f.getFn(ctx, id)
}
func (f *fakeRepository) List(ctx context.Context) ([]Note, error) {
	return f.listFn(ctx)
}
func (f *fakeRepository) Update(
	ctx context.Context,
	id int64,
	input UpdateInput,
) (Note, error) {
	return f.updateFn(ctx, id, input)
}
func (f *fakeRepository) Delete(ctx context.Context, id int64) error {
	return f.deleteFn(ctx, id)
}
func (f *fakeRepository) CountActive(ctx context.Context) (int, error) {
	return f.countActiveFn(ctx)
}

func TestHomeworkCreateRejectsEmptyTitleBeforeRepository(t *testing.T) {
	called := false
	repository := &fakeRepository{
		countActiveFn: func(context.Context) (int, error) {
			called = true
			return 0, nil
		},
	}

	_, err := NewUseCase(repository).Create(context.Background(), CreateInput{Title: "   "})
	if !errors.Is(err, ErrEmptyTitle) {
		t.Fatalf("error=%v, want ErrEmptyTitle", err)
	}
	if called {
		t.Fatal("Repository не должен вызываться для пустого title")
	}
}

func TestHomeworkCreateTrimsAndSaves(t *testing.T) {
	repository := &fakeRepository{
		countActiveFn: func(context.Context) (int, error) { return 1, nil },
		createFn: func(_ context.Context, input CreateInput) (Note, error) {
			if input.Title != "Architecture notes" {
				t.Fatalf("title=%q", input.Title)
			}
			return Note{ID: 10, Title: input.Title, Text: input.Text}, nil
		},
	}

	result, err := NewUseCase(repository).Create(context.Background(), CreateInput{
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
	repository := &fakeRepository{
		getFn: func(context.Context, int64) (Note, error) {
			return Note{ID: 7, Archived: true}, nil
		},
		updateFn: func(context.Context, int64, UpdateInput) (Note, error) {
			updateCalled = true
			return Note{}, nil
		},
	}

	_, err := NewUseCase(repository).Update(
		context.Background(),
		7,
		UpdateInput{Archived: &archived},
	)
	if !errors.Is(err, ErrAlreadyArchive) {
		t.Fatalf("error=%v, want ErrAlreadyArchive", err)
	}
	if updateCalled {
		t.Fatal("Repository.Update не должен вызываться после conflict")
	}
}

package handler_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/rinatkh/homework_backend_3/internal/httpapi"
	"github.com/rinatkh/homework_backend_3/internal/httpapi/handler"
	"github.com/rinatkh/homework_backend_3/internal/note"
)

type fakeUseCase struct {
	createFn func(context.Context, note.CreateInput) (note.Note, error)
	getFn    func(context.Context, int64) (note.Note, error)
	listFn   func(context.Context) ([]note.Note, error)
	updateFn func(context.Context, int64, note.UpdateInput) (note.Note, error)
	deleteFn func(context.Context, int64) error
}

func (f *fakeUseCase) Create(ctx context.Context, input note.CreateInput) (note.Note, error) {
	return f.createFn(ctx, input)
}
func (f *fakeUseCase) Get(ctx context.Context, id int64) (note.Note, error) {
	return f.getFn(ctx, id)
}
func (f *fakeUseCase) List(ctx context.Context) ([]note.Note, error) {
	return f.listFn(ctx)
}
func (f *fakeUseCase) Update(
	ctx context.Context,
	id int64,
	input note.UpdateInput,
) (note.Note, error) {
	return f.updateFn(ctx, id, input)
}
func (f *fakeUseCase) Delete(ctx context.Context, id int64) error {
	return f.deleteFn(ctx, id)
}

func TestHomeworkHandlerInvalidJSONReturns400(t *testing.T) {
	useCase := &fakeUseCase{
		createFn: func(context.Context, note.CreateInput) (note.Note, error) {
			t.Fatal("UseCase не должен вызываться")
			return note.Note{}, nil
		},
	}
	router := httpapi.NewRouter(handler.NewNoteHandler(useCase))
	request := httptest.NewRequest(http.MethodPost, "/notes", strings.NewReader(`{"title":`))
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("status=%d, want 400", response.Code)
	}
}

func TestHomeworkHandlerSuccessReturns201AndDTO(t *testing.T) {
	createdAt := time.Date(2026, 9, 22, 12, 0, 0, 0, time.UTC)
	useCase := &fakeUseCase{
		createFn: func(_ context.Context, input note.CreateInput) (note.Note, error) {
			return note.Note{
				ID:        5,
				Title:     input.Title,
				Text:      input.Text,
				CreatedAt: createdAt,
				UpdatedAt: createdAt.Add(time.Hour),
			}, nil
		},
	}
	router := httpapi.NewRouter(handler.NewNoteHandler(useCase))
	request := httptest.NewRequest(
		http.MethodPost,
		"/notes",
		strings.NewReader(`{"title":"Lesson","text":"DTO"}`),
	)
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)
	if response.Code != http.StatusCreated {
		t.Fatalf("status=%d, want 201", response.Code)
	}
	if strings.Contains(response.Body.String(), "updated_at") {
		t.Fatalf("internal field leaked: %s", response.Body.String())
	}
}

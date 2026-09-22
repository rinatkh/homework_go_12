// Package handler содержит HTTP-адаптер Notes API.
package handler

import (
	"context"
	"net/http"

	"github.com/rinatkh/homework_backend_3/internal/httpapi/dto"
	"github.com/rinatkh/homework_backend_3/internal/note"
)

type NoteUseCase interface {
	Create(context.Context, note.CreateInput) (note.Note, error)
	Get(context.Context, int64) (note.Note, error)
	List(context.Context) ([]note.Note, error)
	Update(context.Context, int64, note.UpdateInput) (note.Note, error)
	Delete(context.Context, int64) error
}

type NoteHandler struct {
	useCase NoteUseCase
}

func NewNoteHandler(useCase NoteUseCase) *NoteHandler {
	return &NoteHandler{useCase: useCase}
}

func (h *NoteHandler) Health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, dto.HealthResponse{Status: "ok"})
}

func (h *NoteHandler) Create(w http.ResponseWriter, r *http.Request) {
	// TODO(07): decode CreateNoteRequest, map в note.CreateInput, вызови UseCase,
	// обработай error и верни Location + 201 + NoteResponse.
	writeError(w, http.StatusNotImplemented, note.ErrNotImplemented.Error())
}

func (h *NoteHandler) Get(w http.ResponseWriter, r *http.Request) {
	// TODO(07): parse path id, вызови UseCase.Get, Model → DTO, верни 200.
	writeError(w, http.StatusNotImplemented, note.ErrNotImplemented.Error())
}

func (h *NoteHandler) List(w http.ResponseWriter, r *http.Request) {
	// TODO(07): вызови UseCase.List и верни JSON array, включая пустой [].
	writeError(w, http.StatusNotImplemented, note.ErrNotImplemented.Error())
}

func (h *NoteHandler) Update(w http.ResponseWriter, r *http.Request) {
	// TODO(07): parse id, decode DTO, вызови UseCase.Update и верни 200.
	writeError(w, http.StatusNotImplemented, note.ErrNotImplemented.Error())
}

func (h *NoteHandler) Delete(w http.ResponseWriter, r *http.Request) {
	// TODO(07): parse id, вызови UseCase.Delete, верни 204 без body.
	writeError(w, http.StatusNotImplemented, note.ErrNotImplemented.Error())
}

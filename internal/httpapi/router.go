// Package httpapi регистрирует HTTP routes Notes API.
package httpapi

import (
	"net/http"

	"github.com/rinatkh/homework_backend_3/internal/httpapi/handler"
)

func NewRouter(noteHandler *handler.NoteHandler) http.Handler {
	// TODO(08): Router связывает method + path с handler и не содержит SQL.
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", noteHandler.Health)
	mux.HandleFunc("GET /notes", noteHandler.List)
	mux.HandleFunc("GET /notes/{id}", noteHandler.Get)
	mux.HandleFunc("POST /notes", noteHandler.Create)
	mux.HandleFunc("PATCH /notes/{id}", noteHandler.Update)
	mux.HandleFunc("DELETE /notes/{id}", noteHandler.Delete)
	return mux
}

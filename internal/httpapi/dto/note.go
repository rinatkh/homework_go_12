// Package dto описывает внешний JSON contract Notes API.
package dto

import "time"

// TODO(05): добавь тест декодирования UpdateNoteRequest для {} и archived=false.
type CreateNoteRequest struct {
	Title string `json:"title"`
	Text  string `json:"text"`
}

type UpdateNoteRequest struct {
	Title    *string `json:"title"`
	Text     *string `json:"text"`
	Archived *bool   `json:"archived"`
}

// NoteResponse намеренно не возвращает UpdatedAt.
type NoteResponse struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Text      string    `json:"text"`
	Archived  bool      `json:"archived"`
	CreatedAt time.Time `json:"created_at"`
}

type HealthResponse struct {
	Status string `json:"status"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

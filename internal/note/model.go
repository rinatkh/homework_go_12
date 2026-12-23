// Package note содержит внутреннюю модель и бизнес-сценарии Notes API.
package note

import "time"

// TODO(01): добавь метод IsActive() bool для Note. Используй его в Update.
type Note struct {
	ID        int64
	Title     string
	Text      string
	Archived  bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

type CreateInput struct {
	Title string
	Text  string
}

type UpdateInput struct {
	Title    *string
	Text     *string
	Archived *bool
}

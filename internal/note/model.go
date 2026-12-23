// Package note содержит модель заметки и её правила.
package note

import "time"

// TODO(01): добавь методы IsActive() bool и ValidateArchive() error для Note.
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

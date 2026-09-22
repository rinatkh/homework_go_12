// Package mapper преобразует Model в HTTP DTO.
package mapper

import (
	"github.com/rinatkh/homework_backend_3/internal/httpapi/dto"
	"github.com/rinatkh/homework_backend_3/internal/note"
)

func NoteToResponse(value note.Note) dto.NoteResponse {
	// TODO(06): явно перечисли public fields. Не добавляй UpdatedAt автоматически.
	return dto.NoteResponse{}
}

func NotesToResponse(values []note.Note) []dto.NoteResponse {
	// TODO(06): создай непустой [] даже для пустого input и вызови NoteToResponse.
	return nil
}

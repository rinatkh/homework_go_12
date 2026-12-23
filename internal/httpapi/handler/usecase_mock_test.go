package handler_test

import (
	"context"
	"testing"

	"github.com/rinatkh/homework_backend_3/internal/httpapi/handler"
	"github.com/rinatkh/homework_backend_3/internal/note"
)

// Компилятор проверит, что мок реализует весь интерфейс.
var _ handler.NoteUseCase = (*useCaseMock)(nil)

// useCaseMock — тестовая реализация handler.NoteUseCase.
// Подменяем сценарий, чтобы проверить HTTP-ответ обработчика.
// Например, updateFn возвращает ошибку конфликта без обращения к хранилищу.
// Каждый тест передаёт t и задаёт только нужные ему функции.
// При неожиданном вызове тест укажет имя метода вместо паники из-за nil.
type useCaseMock struct {
	t        *testing.T
	createFn func(context.Context, note.CreateInput) (note.Note, error)
	getFn    func(context.Context, int64) (note.Note, error)
	listFn   func(context.Context) ([]note.Note, error)
	updateFn func(context.Context, int64, note.UpdateInput) (note.Note, error)
	deleteFn func(context.Context, int64) error
}

func (m *useCaseMock) Create(ctx context.Context, input note.CreateInput) (note.Note, error) {
	m.t.Helper()
	if m.createFn == nil {
		m.t.Fatal("Неожиданный вызов handler.NoteUseCase.Create. Проверьте сценарий или настройте createFn")
	}
	return m.createFn(ctx, input)
}

func (m *useCaseMock) Get(ctx context.Context, id int64) (note.Note, error) {
	m.t.Helper()
	if m.getFn == nil {
		m.t.Fatal("Неожиданный вызов handler.NoteUseCase.Get. Проверьте сценарий или настройте getFn")
	}
	return m.getFn(ctx, id)
}

func (m *useCaseMock) List(ctx context.Context) ([]note.Note, error) {
	m.t.Helper()
	if m.listFn == nil {
		m.t.Fatal("Неожиданный вызов handler.NoteUseCase.List. Проверьте сценарий или настройте listFn")
	}
	return m.listFn(ctx)
}

func (m *useCaseMock) Update(
	ctx context.Context,
	id int64,
	input note.UpdateInput,
) (note.Note, error) {
	m.t.Helper()
	if m.updateFn == nil {
		m.t.Fatal("Неожиданный вызов handler.NoteUseCase.Update. Проверьте сценарий или настройте updateFn")
	}
	return m.updateFn(ctx, id, input)
}

func (m *useCaseMock) Delete(ctx context.Context, id int64) error {
	m.t.Helper()
	if m.deleteFn == nil {
		m.t.Fatal("Неожиданный вызов handler.NoteUseCase.Delete. Проверьте сценарий или настройте deleteFn")
	}
	return m.deleteFn(ctx, id)
}

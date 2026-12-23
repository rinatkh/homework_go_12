package usecase

import (
	"context"
	"testing"

	"github.com/rinatkh/homework_backend_3/internal/note"
)

// Компилятор проверит, что мок реализует весь интерфейс.
var _ Repository = (*repositoryMock)(nil)

// repositoryMock — тестовая реализация Repository.
// Подменяем хранилище, чтобы проверить реальный сценарий без map.
// Например, getFn задаёт состояние записи, а updateFn замечает лишнюю запись.
// Каждый тест передаёт t и задаёт только нужные ему функции.
// При неожиданном вызове тест укажет имя метода вместо паники из-за nil.
type repositoryMock struct {
	t             *testing.T
	createFn      func(context.Context, note.CreateInput) (note.Note, error)
	getFn         func(context.Context, int64) (note.Note, error)
	listFn        func(context.Context) ([]note.Note, error)
	updateFn      func(context.Context, int64, note.UpdateInput) (note.Note, error)
	deleteFn      func(context.Context, int64) error
	countActiveFn func(context.Context) (int, error)
}

func (m *repositoryMock) Create(ctx context.Context, input note.CreateInput) (note.Note, error) {
	m.t.Helper()
	if m.createFn == nil {
		m.t.Fatal("Неожиданный вызов Repository.Create. Проверьте сценарий или настройте createFn")
	}
	return m.createFn(ctx, input)
}

func (m *repositoryMock) Get(ctx context.Context, id int64) (note.Note, error) {
	m.t.Helper()
	if m.getFn == nil {
		m.t.Fatal("Неожиданный вызов Repository.Get. Проверьте сценарий или настройте getFn")
	}
	return m.getFn(ctx, id)
}

func (m *repositoryMock) List(ctx context.Context) ([]note.Note, error) {
	m.t.Helper()
	if m.listFn == nil {
		m.t.Fatal("Неожиданный вызов Repository.List. Проверьте сценарий или настройте listFn")
	}
	return m.listFn(ctx)
}

func (m *repositoryMock) Update(
	ctx context.Context,
	id int64,
	input note.UpdateInput,
) (note.Note, error) {
	m.t.Helper()
	if m.updateFn == nil {
		m.t.Fatal("Неожиданный вызов Repository.Update. Проверьте сценарий или настройте updateFn")
	}
	return m.updateFn(ctx, id, input)
}

func (m *repositoryMock) Delete(ctx context.Context, id int64) error {
	m.t.Helper()
	if m.deleteFn == nil {
		m.t.Fatal("Неожиданный вызов Repository.Delete. Проверьте сценарий или настройте deleteFn")
	}
	return m.deleteFn(ctx, id)
}

func (m *repositoryMock) CountActive(ctx context.Context) (int, error) {
	m.t.Helper()
	if m.countActiveFn == nil {
		m.t.Fatal("Неожиданный вызов Repository.CountActive. Проверьте сценарий или настройте countActiveFn")
	}
	return m.countActiveFn(ctx)
}

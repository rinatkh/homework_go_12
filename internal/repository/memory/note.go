// Package memory продолжает Store из ДЗ 11. Сценарий проверяет правила,
// а репозиторий отвечает за общий доступ к заметкам.
package memory

import (
	"context"
	"github.com/rinatkh/homework_backend_3/internal/note"
	"sort"
	"sync"
	"time"
)

type NoteRepository struct {
	mu     sync.RWMutex
	items  map[int64]note.Note
	nextID int64
}

func NewNoteRepository() *NoteRepository {
	return &NoteRepository{items: make(map[int64]note.Note), nextID: 1}
}
func (r *NoteRepository) Create(ctx context.Context, in note.CreateInput) (note.Note, error) {
	if err := ctx.Err(); err != nil {
		return note.Note{}, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	now := time.Now().UTC()
	n := note.Note{ID: r.nextID, Title: in.Title, Text: in.Text, CreatedAt: now, UpdatedAt: now}
	r.items[n.ID] = n
	r.nextID++
	return n, nil
}
func (r *NoteRepository) Get(ctx context.Context, id int64) (note.Note, error) {
	if err := ctx.Err(); err != nil {
		return note.Note{}, err
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	n, ok := r.items[id]
	if !ok {
		return note.Note{}, note.ErrNotFound
	}
	return n, nil
}
func (r *NoteRepository) List(ctx context.Context) ([]note.Note, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.mu.RLock()
	result := make([]note.Note, 0, len(r.items))
	for _, n := range r.items {
		result = append(result, n)
	}
	r.mu.RUnlock()
	// Сортируем копию. Порядок обхода map может меняться.
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result, nil
}
func (r *NoteRepository) Update(ctx context.Context, id int64, in note.UpdateInput) (note.Note, error) {
	if err := ctx.Err(); err != nil {
		return note.Note{}, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	n, ok := r.items[id]
	if !ok {
		return note.Note{}, note.ErrNotFound
	}
	if in.Title != nil {
		n.Title = *in.Title
	}
	if in.Text != nil {
		n.Text = *in.Text
	}
	if in.Archived != nil {
		n.Archived = *in.Archived
	}
	n.UpdatedAt = time.Now().UTC()
	r.items[id] = n
	return n, nil
}
func (r *NoteRepository) Delete(ctx context.Context, id int64) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.items[id]; !ok {
		return note.ErrNotFound
	}
	delete(r.items, id)
	return nil
}
func (r *NoteRepository) CountActive(ctx context.Context) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	count := 0
	for _, n := range r.items {
		// TODO(03): вызови здесь метод IsActive из задачи 1.
		if !n.Archived {
			count++
		}
	}
	return count, nil
}

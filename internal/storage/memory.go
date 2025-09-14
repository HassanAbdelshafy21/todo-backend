package storage

import (
	"fmt"
	"sync"
	"time"

	"github.com/yourname/todo-backend/internal/todo"
)

type MemoryRepository struct {
	mu    sync.RWMutex
	todos map[int]*todo.Todo
	nextID int
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		todos:  make(map[int]*todo.Todo),
		nextID: 1,
	}
}

func (r *MemoryRepository) GetAll() ([]todo.Todo, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	todos := make([]todo.Todo, 0, len(r.todos))
	for _, t := range r.todos {
		todos = append(todos, *t)
	}

	return todos, nil
}

func (r *MemoryRepository) GetByID(id int) (*todo.Todo, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if t, exists := r.todos[id]; exists {
		todoCopy := *t
		return &todoCopy, nil
	}

	return nil, nil
}

func (r *MemoryRepository) Create(t *todo.Todo) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	t.ID = r.nextID
	t.CreatedAt = time.Now()
	r.todos[r.nextID] = t
	r.nextID++

	return nil
}

func (r *MemoryRepository) Update(t *todo.Todo) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.todos[t.ID]; !exists {
		return fmt.Errorf("todo with ID %d not found", t.ID)
	}

	r.todos[t.ID] = t
	return nil
}

func (r *MemoryRepository) Delete(id int) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.todos[id]; !exists {
		return fmt.Errorf("todo with ID %d not found", id)
	}

	delete(r.todos, id)
	return nil
}
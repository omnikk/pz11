package store

import (
	"fmt"
	"sync"
)

// Task — внутренняя модель хранилища.
type Task struct {
	ID          string
	Title       string
	Description *string
	Done        bool
}

func strPtr(s string) *string { return &s }

// Store — потокобезопасное in-memory хранилище задач.
type Store struct {
	mu    sync.RWMutex
	tasks []*Task
	next  int
}

// New создаёт хранилище с тестовыми данными.
func New() *Store {
	return &Store{
		tasks: []*Task{
			{ID: "t_001", Title: "Первая задача", Description: strPtr("Учебный пример"), Done: false},
			{ID: "t_002", Title: "Вторая задача", Description: strPtr("GraphQL API"), Done: true},
		},
		next: 3,
	}
}

// List возвращает копию слайса задач.
func (s *Store) List() []*Task {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*Task, len(s.tasks))
	copy(out, s.tasks)
	return out
}

// GetByID возвращает задачу по ID или nil.
func (s *Store) GetByID(id string) *Task {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, t := range s.tasks {
		if t.ID == id {
			return t
		}
	}
	return nil
}

// Create добавляет новую задачу и возвращает её.
func (s *Store) Create(title string, description *string) *Task {
	s.mu.Lock()
	defer s.mu.Unlock()
	t := &Task{
		ID:          fmt.Sprintf("t_%03d", s.next),
		Title:       title,
		Description: description,
		Done:        false,
	}
	s.tasks = append(s.tasks, t)
	s.next++
	return t
}

// Update изменяет поля задачи. Возвращает ошибку, если задача не найдена.
func (s *Store) Update(id string, title *string, description *string, done *bool) (*Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, t := range s.tasks {
		if t.ID == id {
			if title != nil {
				t.Title = *title
			}
			if description != nil {
				t.Description = description
			}
			if done != nil {
				t.Done = *done
			}
			return t, nil
		}
	}
	return nil, fmt.Errorf("task not found: %s", id)
}

// Delete удаляет задачу. Возвращает true при успехе.
func (s *Store) Delete(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, t := range s.tasks {
		if t.ID == id {
			s.tasks = append(s.tasks[:i], s.tasks[i+1:]...)
			return true
		}
	}
	return false
}

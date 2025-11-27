package main

import (
	"sort"
	"strings"
	"sync"
)

// TodoStore defines the operations needed by handlers. This allows swapping
// the in-memory store with a SQL-backed implementation (SQLite) while
// keeping the handler code generic.
type TodoStore interface {
	Create(t Todo) (Todo, error)
	// List returns todos applying optional search query and pagination.
	List(limit, offset int, q string) ([]Todo, error)
	Get(id int) (Todo, bool, error)
	Update(id int, t Todo) (Todo, bool, error)
	Delete(id int) (bool, error)
}

// Store is a simple in-memory store for Todos.
type Store struct {
	mu     sync.Mutex
	nextID int
	todos  map[int]Todo
}

// NewStore creates a new in-memory store.
func NewStore() *Store {
	return &Store{
		nextID: 1,
		todos:  make(map[int]Todo),
	}
}

// Create adds a new Todo and returns it.
func (s *Store) Create(t Todo) (Todo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t.ID = s.nextID
	s.nextID++
	s.todos[t.ID] = t
	return t, nil
}

// List returns todos optionally filtered by q and paginated via limit/offset.
// If limit is 0 it returns all matches.
func (s *Store) List(limit, offset int, q string) ([]Todo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	res := make([]Todo, 0, len(s.todos))
	for _, t := range s.todos {
		if q == "" || strings.Contains(strings.ToLower(t.Title), strings.ToLower(q)) {
			res = append(res, t)
		}
	}
	// sort by ID to provide deterministic ordering
	sort.Slice(res, func(i, j int) bool { return res[i].ID < res[j].ID })
	// simple pagination
	if offset >= len(res) {
		return []Todo{}, nil
	}
	if limit <= 0 {
		return res[offset:], nil
	}
	end := offset + limit
	if end > len(res) {
		end = len(res)
	}
	return res[offset:end], nil
}

// Get returns a todo by id and a bool telling if it exists.
func (s *Store) Get(id int) (Todo, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.todos[id]
	return t, ok, nil
}

// Update updates an existing todo; returns updated todo and bool whether it existed.
func (s *Store) Update(id int, t Todo) (Todo, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.todos[id]
	if !ok {
		return Todo{}, false, nil
	}
	t.ID = id
	s.todos[id] = t
	return t, true, nil
}

// Delete removes a todo by id; returns whether it existed.
func (s *Store) Delete(id int) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.todos[id]
	if ok {
		delete(s.todos, id)
	}
	return ok, nil
}

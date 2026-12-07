package main

import "sync"

// Todo is one task as it appears in the JSON API.
type Todo struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

type store struct {
	mu     sync.Mutex
	todos  []Todo
	nextID int
}

func newStore() *store {
	return &store{}
}

// add appends a new, not-done task with the next sequential ID.
func (s *store) add(title string) Todo {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nextID++
	t := Todo{ID: s.nextID, Title: title}
	s.todos = append(s.todos, t)
	return t
}

// list returns a copy of all tasks, oldest first; never nil.
func (s *store) list() []Todo {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Todo, len(s.todos))
	copy(out, s.todos)
	return out
}

// complete marks the task with the given ID done (idempotent) and returns it.
func (s *store) complete(id int) (Todo, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.todos {
		if s.todos[i].ID == id {
			s.todos[i].Done = true
			return s.todos[i], true
		}
	}
	return Todo{}, false
}

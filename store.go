package main

import (
	"errors"
	"slices"
	"strings"
	"sync"
)

var (
	errNotFound  = errors.New("not found")
	errNameTaken = errors.New("name taken")
)

// Todo is one task as it appears in the JSON API.
type Todo struct {
	ID      int    `json:"id"`
	Title   string `json:"title"`
	Done    bool   `json:"done"`
	GroupID *int   `json:"groupId"`
}

// Group is one task group as it appears in the JSON API.
type Group struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type store struct {
	mu          sync.Mutex
	todos       []Todo
	nextID      int
	groups      []Group
	nextGroupID int
}

func newStore() *store {
	return &store{}
}

// add appends a new, not-done task with the next sequential ID. It returns
// false, storing nothing, when groupID names no group; the check and insert
// share one lock.
func (s *store) add(title string, groupID *int) (Todo, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if groupID != nil && s.groupIndex(*groupID) < 0 {
		return Todo{}, false
	}
	s.nextID++
	t := Todo{ID: s.nextID, Title: title, GroupID: groupID}
	s.todos = append(s.todos, t)
	return t, true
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

// hasTodo reports whether a task has the given ID.
func (s *store) hasTodo(id int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, t := range s.todos {
		if t.ID == id {
			return true
		}
	}
	return false
}

// setTitle changes only the title of the task with the given ID and returns
// the task; false when no task has the ID.
func (s *store) setTitle(id int, title string) (Todo, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.todos {
		if s.todos[i].ID == id {
			s.todos[i].Title = title
			return s.todos[i], true
		}
	}
	return Todo{}, false
}

// deleteTodo removes the task with the given ID and returns it; false when no
// task has the ID. The others keep their order, and the ID is not used again.
func (s *store) deleteTodo(id int) (Todo, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, t := range s.todos {
		if t.ID == id {
			s.todos = slices.Delete(s.todos, i, i+1)
			return t, true
		}
	}
	return Todo{}, false
}

// addGroup adds a group with the next sequential ID. It returns false when
// the name is taken (ignoring case); the check and insert share one lock.
func (s *store) addGroup(name string) (Group, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, g := range s.groups {
		if strings.EqualFold(g.Name, name) {
			return Group{}, false
		}
	}
	s.nextGroupID++
	g := Group{ID: s.nextGroupID, Name: name}
	s.groups = append(s.groups, g)
	return g, true
}

// groupIndex returns the position in s.groups of the group with the given ID,
// or -1. The caller must hold s.mu.
func (s *store) groupIndex(id int) int {
	for i, g := range s.groups {
		if g.ID == id {
			return i
		}
	}
	return -1
}

// hasGroup reports whether a group has the given ID.
func (s *store) hasGroup(id int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.groupIndex(id) >= 0
}

// renameGroup changes the name of the group with the given ID and returns the
// group. It returns errNotFound when no group has the ID and errNameTaken when
// another group has the name (ignoring case); the check and rename share one
// lock.
func (s *store) renameGroup(id int, name string) (Group, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := s.groupIndex(id)
	if i < 0 {
		return Group{}, errNotFound
	}
	for _, g := range s.groups {
		if g.ID != id && strings.EqualFold(g.Name, name) {
			return Group{}, errNameTaken
		}
	}
	s.groups[i].Name = name
	return s.groups[i], nil
}

// deleteGroup removes the group with the given ID and every task in it, and
// returns the group; false when no group has the ID. Both go under one lock, so
// no caller sees a task whose group is gone. The IDs are not used again.
func (s *store) deleteGroup(id int) (Group, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := s.groupIndex(id)
	if i < 0 {
		return Group{}, false
	}
	g := s.groups[i]
	s.groups = slices.Delete(s.groups, i, i+1)
	s.todos = slices.DeleteFunc(s.todos, func(t Todo) bool {
		return t.GroupID != nil && *t.GroupID == id
	})
	return g, true
}

// listGroups returns a copy of all groups, oldest first; never nil.
func (s *store) listGroups() []Group {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Group, len(s.groups))
	copy(out, s.groups)
	return out
}

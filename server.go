package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/rivo/uniseg"
)

// validTitle trims raw and reports whether it is 1-200 grapheme clusters.
func validTitle(raw string) (string, bool) {
	t := strings.TrimSpace(raw)
	n := uniseg.GraphemeClusterCount(t)
	return t, n >= 1 && n <= 200
}

// validGroupName trims raw and reports whether it is 1-50 grapheme clusters.
func validGroupName(raw string) (string, bool) {
	t := strings.TrimSpace(raw)
	n := uniseg.GraphemeClusterCount(t)
	return t, n >= 1 && n <= 50
}

// readJSON reads a body of at most 1 MiB and decodes it into v.
func readJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	return err == nil && json.Unmarshal(body, v) == nil
}

func newHandler() *http.ServeMux {
	s := newStore()
	mux := http.NewServeMux()
	mux.HandleFunc("POST /todos", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Title *string `json:"title"`
		}
		if !readJSON(w, r, &in) || in.Title == nil {
			writeError(w, http.StatusBadRequest, "title must be 1-200 characters")
			return
		}
		title, ok := validTitle(*in.Title)
		if !ok {
			writeError(w, http.StatusBadRequest, "title must be 1-200 characters")
			return
		}
		writeJSON(w, http.StatusCreated, s.add(title))
	})
	mux.HandleFunc("GET /todos", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, s.list())
	})
	mux.HandleFunc("POST /todos/{id}/complete", func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			writeError(w, http.StatusNotFound, "not found")
			return
		}
		t, ok := s.complete(id)
		if !ok {
			writeError(w, http.StatusNotFound, "not found")
			return
		}
		writeJSON(w, http.StatusOK, t)
	})
	mux.HandleFunc("POST /groups", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Name *string `json:"name"`
		}
		if !readJSON(w, r, &in) || in.Name == nil {
			writeError(w, http.StatusBadRequest, "group name must be 1-50 characters")
			return
		}
		name, ok := validGroupName(*in.Name)
		if !ok {
			writeError(w, http.StatusBadRequest, "group name must be 1-50 characters")
			return
		}
		g, ok := s.addGroup(name)
		if !ok {
			writeError(w, http.StatusConflict, "group already exists")
			return
		}
		writeJSON(w, http.StatusCreated, g)
	})
	mux.HandleFunc("GET /groups", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, s.listGroups())
	})
	// Method-less fallbacks: wrong method on a known path -> JSON 405.
	mux.HandleFunc("/todos", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Allow", "GET, HEAD, POST")
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	})
	mux.HandleFunc("/groups", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Allow", "GET, HEAD, POST")
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	})
	mux.HandleFunc("/todos/{id}/complete", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Allow", "POST")
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "not found")
	})
	return mux
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	b := bytes.TrimSuffix(buf.Bytes(), []byte("\n"))
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(b)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

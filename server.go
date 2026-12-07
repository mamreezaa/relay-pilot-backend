package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/rivo/uniseg"
)

// validTitle trims raw and reports whether it is 1-200 grapheme clusters.
func validTitle(raw string) (string, bool) {
	t := strings.TrimSpace(raw)
	n := uniseg.GraphemeClusterCount(t)
	return t, n >= 1 && n <= 200
}

func newHandler() *http.ServeMux {
	s := newStore()
	mux := http.NewServeMux()
	mux.HandleFunc("POST /todos", func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
		var in struct {
			Title *string `json:"title"`
		}
		if err != nil || json.Unmarshal(body, &in) != nil || in.Title == nil {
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

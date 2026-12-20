package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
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

// parseGroupID reads a task's groupId. Absent or null means no group; an
// integer is returned as a pointer; anything else is not ok.
func parseGroupID(raw json.RawMessage) (id *int, ok bool) {
	if len(raw) == 0 || string(raw) == "null" {
		return nil, true
	}
	var n int
	if json.Unmarshal(raw, &n) != nil {
		return nil, false
	}
	return &n, true
}

// readJSON reads a body of at most 1 MiB and decodes it into v.
func readJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	return err == nil && json.Unmarshal(body, v) == nil
}

// requireTitle returns the trimmed title, or writes the 400 and reports false
// when the body was not read or the title is missing or invalid. Call readJSON
// in its own statement first: Go does not order it against reading the title
// within one call's arguments.
func requireTitle(w http.ResponseWriter, read bool, raw *string) (string, bool) {
	if read && raw != nil {
		if title, ok := validTitle(*raw); ok {
			return title, true
		}
	}
	writeError(w, http.StatusBadRequest, "title must be 1-200 characters")
	return "", false
}

// requireGroupName is requireTitle for a group name; the same rule about
// calling readJSON first applies.
func requireGroupName(w http.ResponseWriter, read bool, raw *string) (string, bool) {
	if read && raw != nil {
		if name, ok := validGroupName(*raw); ok {
			return name, true
		}
	}
	writeError(w, http.StatusBadRequest, "group name must be 1-50 characters")
	return "", false
}

// byID handles a route that needs only the {id} in its path: it answers 200 with
// op's result, or 404 when the id is not a number or op does not find it. It
// never reads the request body.
func byID[T any](op func(int) (T, bool)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			writeError(w, http.StatusNotFound, "not found")
			return
		}
		v, ok := op(id)
		if !ok {
			writeError(w, http.StatusNotFound, "not found")
			return
		}
		writeJSON(w, http.StatusOK, v)
	}
}

// localOnly passes a request to next only when it comes from a loopback address
// and its Host names this machine: localhost or a loopback address. The API has
// no login and listens on every address, so the caller's address keeps the
// network out. A web page can point its own name at 127.0.0.1 (DNS rebinding) to
// call from this machine, but the browser then sends that name as Host.
func localOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		caller, _, _ := net.SplitHostPort(r.RemoteAddr) // empty, so refused, when unreadable
		host := (&url.URL{Host: r.Host}).Hostname()     // without port and brackets
		if !net.ParseIP(caller).IsLoopback() ||
			!strings.EqualFold(host, "localhost") && !net.ParseIP(host).IsLoopback() {
			writeError(w, http.StatusForbidden, "forbidden")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func newHandler() *http.ServeMux {
	s := newStore()
	mux := http.NewServeMux()
	mux.HandleFunc("POST /todos", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Title   *string         `json:"title"`
			GroupID json.RawMessage `json:"groupId"`
		}
		read := readJSON(w, r, &in)
		title, ok := requireTitle(w, read, in.Title)
		if !ok {
			return
		}
		groupID, ok := parseGroupID(in.GroupID)
		if !ok {
			writeError(w, http.StatusBadRequest, "group not found")
			return
		}
		t, ok := s.add(title, groupID)
		if !ok {
			writeError(w, http.StatusBadRequest, "group not found")
			return
		}
		writeJSON(w, http.StatusCreated, t)
	})
	mux.HandleFunc("GET /todos", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, s.list())
	})
	mux.HandleFunc("POST /todos/{id}/complete", byID(s.complete))
	mux.HandleFunc("PATCH /todos/{id}", func(w http.ResponseWriter, r *http.Request) {
		// The id is checked before the body: an unknown id is 404 whatever the body is.
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil || !s.hasTodo(id) {
			writeError(w, http.StatusNotFound, "not found")
			return
		}
		var in struct {
			Title *string `json:"title"`
		}
		read := readJSON(w, r, &in)
		title, ok := requireTitle(w, read, in.Title)
		if !ok {
			return
		}
		t, ok := s.setTitle(id, title)
		if !ok {
			writeError(w, http.StatusNotFound, "not found")
			return
		}
		writeJSON(w, http.StatusOK, t)
	})
	mux.HandleFunc("DELETE /todos/{id}", byID(s.deleteTodo))
	mux.HandleFunc("POST /groups", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Name *string `json:"name"`
		}
		read := readJSON(w, r, &in)
		name, ok := requireGroupName(w, read, in.Name)
		if !ok {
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
	mux.HandleFunc("PATCH /groups/{id}", func(w http.ResponseWriter, r *http.Request) {
		// The id is checked before the body, as in PATCH /todos/{id}.
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil || !s.hasGroup(id) {
			writeError(w, http.StatusNotFound, "not found")
			return
		}
		var in struct {
			Name *string `json:"name"`
		}
		read := readJSON(w, r, &in)
		name, ok := requireGroupName(w, read, in.Name)
		if !ok {
			return
		}
		g, err := s.renameGroup(id, name)
		if errors.Is(err, errNameTaken) {
			writeError(w, http.StatusConflict, "group already exists")
			return
		}
		if err != nil {
			writeError(w, http.StatusNotFound, "not found")
			return
		}
		writeJSON(w, http.StatusOK, g)
	})
	mux.HandleFunc("DELETE /groups/{id}", byID(s.deleteGroup))
	// Method-less fallbacks: wrong method on a known path -> JSON 405.
	mux.HandleFunc("/todos", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Allow", "GET, HEAD, POST")
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	})
	mux.HandleFunc("/groups", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Allow", "GET, HEAD, POST")
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	})
	mux.HandleFunc("/todos/{id}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Allow", "DELETE, PATCH")
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	})
	mux.HandleFunc("/groups/{id}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Allow", "DELETE, PATCH")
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
	if _, err := w.Write(b); err != nil {
		log.Printf("write response: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

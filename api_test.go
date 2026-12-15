package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func TestAC4CreateReturns201AndTask(t *testing.T) {
	h := newHandler()
	rec := doRequest(t, h, "POST", "/todos", `{"title":"Buy milk"}`)
	if rec.Code != 201 {
		t.Fatalf("status = %d, want 201", rec.Code)
	}
	if got, want := rec.Body.String(), `{"id":1,"title":"Buy milk","done":false,"groupId":null}`; got != want {
		t.Fatalf("body = %q, want %q", got, want)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Fatalf("Content-Type = %q", ct)
	}
}

func TestAC10UnknownFieldsAreIgnored(t *testing.T) {
	h := newHandler()
	rec := doRequest(t, h, "POST", "/todos", `{"title":"x","done":true,"id":7}`)
	if rec.Code != 201 {
		t.Fatalf("status = %d, want 201", rec.Code)
	}
	if got, want := rec.Body.String(), `{"id":1,"title":"x","done":false,"groupId":null}`; got != want {
		t.Fatalf("body = %q, want %q", got, want)
	}
}

func TestAC12EmptyListIsBrackets(t *testing.T) {
	h := newHandler()
	rec := doRequest(t, h, "GET", "/todos", "")
	if rec.Code != 200 {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if got := rec.Body.String(); got != `[]` {
		t.Fatalf("body = %q, want []", got)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Fatalf("Content-Type = %q", ct)
	}
}

func TestListReturnsCreatedTasksOldestFirst(t *testing.T) {
	h := newHandler()
	doRequest(t, h, "POST", "/todos", `{"title":"A"}`)
	doRequest(t, h, "POST", "/todos", `{"title":"B"}`)
	rec := doRequest(t, h, "GET", "/todos", "")
	want := `[{"id":1,"title":"A","done":false,"groupId":null},{"id":2,"title":"B","done":false,"groupId":null}]`
	if got := rec.Body.String(); got != want {
		t.Fatalf("body = %q, want %q", got, want)
	}
}

func TestCreateKeepsHTMLCharactersReadable(t *testing.T) {
	h := newHandler()
	rec := doRequest(t, h, "POST", "/todos", `{"title":"Tom & Jerry <3"}`)
	if rec.Code != 201 {
		t.Fatalf("status = %d, want 201", rec.Code)
	}
	if got, want := rec.Body.String(), `{"id":1,"title":"Tom & Jerry <3","done":false,"groupId":null}`; got != want {
		t.Fatalf("body = %q, want %q", got, want)
	}
}

func TestConcurrentCreatesGetUniqueSequentialIDs(t *testing.T) {
	h := newHandler()
	const n = 50
	ids := make([]int, n)
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			req := httptest.NewRequest("POST", "/todos", strings.NewReader(`{"title":"t"}`))
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			var td Todo
			if rec.Code != http.StatusCreated || json.Unmarshal(rec.Body.Bytes(), &td) != nil {
				return
			}
			ids[i] = td.ID
		}(i)
	}
	wg.Wait()
	seen := map[int]bool{}
	for _, id := range ids {
		if id == 0 || seen[id] {
			t.Fatalf("missing or duplicate id %d in %v", id, ids)
		}
		seen[id] = true
	}
	rec := doRequest(t, h, "GET", "/todos", "")
	var list []Todo
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	if len(list) != n {
		t.Fatalf("len = %d, want %d", len(list), n)
	}
	for i, td := range list {
		if td.ID != i+1 {
			t.Fatalf("list[%d].ID = %d, want %d", i, td.ID, i+1)
		}
	}
}

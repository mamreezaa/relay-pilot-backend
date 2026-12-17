package main

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// oversizedNameBody is valid apart from its size, so only the 1 MiB cap can
// reject it.
var oversizedNameBody = `{"name":"x","pad":"` + strings.Repeat("a", 2<<20) + `"}`

func TestAC128RenameGroupInPlace(t *testing.T) {
	h := newHandler()
	doRequest(t, h, "POST", "/groups", `{"name":"Groceries"}`)
	doRequest(t, h, "POST", "/groups", `{"name":"Work"}`)
	doRequest(t, h, "POST", "/todos", `{"title":"Buy milk","groupId":1}`)
	wantResp(t, doRequest(t, h, "PATCH", "/groups/1", `{"name":" Food "}`), 200, `{"id":1,"name":"Food"}`)
	wantResp(t, doRequest(t, h, "GET", "/groups", ""), 200, `[{"id":1,"name":"Food"},{"id":2,"name":"Work"}]`)
	wantResp(t, doRequest(t, h, "GET", "/todos", ""), 200,
		`[{"id":1,"title":"Buy milk","done":false,"groupId":1}]`)
	wantResp(t, doRequest(t, h, "PATCH", "/groups/1", `{"name":"Food"}`), 200, `{"id":1,"name":"Food"}`)
}

func TestAC129BadNameReturns400AndChangesNothing(t *testing.T) {
	h := newHandler()
	doRequest(t, h, "POST", "/groups", `{"name":"Groceries"}`)
	for _, b := range []string{
		`{"name":""}`, `{"name":"   "}`, `{}`, `{"name":null}`, `{"name":42}`,
		`{"name":`, `null`, `[]`, `{"name":"x"} {}`, ``,
		`{"name":"` + strings.Repeat("👍", 51) + `"}`,
		oversizedNameBody,
	} {
		wantResp(t, doRequest(t, h, "PATCH", "/groups/1", b), 400, groupNameErr)
	}
	wantResp(t, doRequest(t, h, "GET", "/groups", ""), 200, `[{"id":1,"name":"Groceries"}]`)
	name := strings.Repeat("👍", 50)
	wantResp(t, doRequest(t, h, "PATCH", "/groups/1", `{"name":"`+name+`"}`), 200, `{"id":1,"name":"`+name+`"}`)
}

func TestAC130NameOfAnotherGroupReturns409OwnNameDoesNot(t *testing.T) {
	h := newHandler()
	doRequest(t, h, "POST", "/groups", `{"name":"Groceries"}`)
	doRequest(t, h, "POST", "/groups", `{"name":"Work"}`)
	wantResp(t, doRequest(t, h, "PATCH", "/groups/1", `{"name":"work"}`), 409, groupExistsErr)
	wantResp(t, doRequest(t, h, "GET", "/groups", ""), 200, `[{"id":1,"name":"Groceries"},{"id":2,"name":"Work"}]`)
	wantResp(t, doRequest(t, h, "PATCH", "/groups/1", `{"name":"groceries"}`), 200, `{"id":1,"name":"groceries"}`)

	// Case is ignored outside ASCII too, accents are not.
	h = newHandler()
	doRequest(t, h, "POST", "/groups", `{"name":"École"}`)
	doRequest(t, h, "POST", "/groups", `{"name":"Work"}`)
	wantResp(t, doRequest(t, h, "PATCH", "/groups/2", `{"name":"ÉCOLE"}`), 409, groupExistsErr)
	wantResp(t, doRequest(t, h, "PATCH", "/groups/2", `{"name":"Ecole"}`), 200, `{"id":2,"name":"Ecole"}`)
	wantResp(t, doRequest(t, h, "PATCH", "/groups/1", `{"name":"ÉCOLE"}`), 200, `{"id":1,"name":"ÉCOLE"}`)
	// The old name is free again.
	wantResp(t, doRequest(t, h, "POST", "/groups", `{"name":"Work"}`), 201, `{"id":3,"name":"Work"}`)
}

func TestAC131ConcurrentRenamesNeverCreateADuplicate(t *testing.T) {
	h := newHandler()
	const n = 50
	for id := 1; id <= n; id++ {
		rec := doRequest(t, h, "POST", "/groups", fmt.Sprintf(`{"name":"G%d"}`, id))
		wantResp(t, rec, 201, fmt.Sprintf(`{"id":%d,"name":"G%d"}`, id, id))
	}
	recs := make([]*httptest.ResponseRecorder, n)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			req := httptest.NewRequest("PATCH", fmt.Sprintf("/groups/%d", i+1), strings.NewReader(`{"name":"Food"}`))
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			recs[i] = rec
		}()
	}
	close(start)
	wg.Wait()
	renamed, conflicts := 0, 0
	for i, rec := range recs {
		t.Logf(`qa: PATCH /groups/%d {"name":"Food"} → %d %s`, i+1, rec.Code, rec.Body.String())
		switch rec.Code {
		case 200:
			renamed++
		case 409:
			conflicts++
		}
	}
	if renamed != 1 || conflicts != n-1 {
		t.Fatalf("got %d 200 and %d 409, want 1 and %d", renamed, conflicts, n-1)
	}

	var groups []Group
	rec := doRequest(t, h, "GET", "/groups", "")
	if err := json.Unmarshal(rec.Body.Bytes(), &groups); err != nil {
		t.Fatal(err)
	}
	if len(groups) != n {
		t.Fatalf("got %d groups, want %d", len(groups), n)
	}
	food := 0
	for i, g := range groups {
		if g.ID != i+1 {
			t.Errorf("group at index %d has id %d, want %d", i, g.ID, i+1)
		}
		if g.Name == "Food" {
			food++
		} else if want := fmt.Sprintf("G%d", i+1); g.Name != want {
			t.Errorf("group %d is named %q, want %q or Food", g.ID, g.Name, want)
		}
	}
	if food != 1 {
		t.Errorf("%d groups are named Food, want 1", food)
	}
}

func TestAC132PatchUnknownGroupReturns404WhateverTheBody(t *testing.T) {
	h := newHandler()
	doRequest(t, h, "POST", "/groups", `{"name":"Groceries"}`)
	for _, id := range []string{"99", "abc", "0", "-1", "1.5", "99999999999999999999"} {
		for _, b := range []string{`{"name":"x"}`, `not json`, `{"name":""}`, ``} {
			wantResp(t, doRequest(t, h, "PATCH", "/groups/"+id, b), 404, notFoundErr)
		}
	}
	wantResp(t, doRequest(t, h, "PATCH", "/groups/99", oversizedNameBody), 404, notFoundErr)
	wantResp(t, doRequest(t, h, "GET", "/groups", ""), 200, `[{"id":1,"name":"Groceries"}]`)
}

func TestAC133OtherMethodsOnAGroupReturn405(t *testing.T) {
	h := newHandler()
	doRequest(t, h, "POST", "/groups", `{"name":"x"}`)
	for _, path := range []string{"/groups/1", "/groups/99", "/groups/abc"} {
		for _, m := range []string{"GET", "HEAD", "POST", "PUT", "DELETE", "OPTIONS"} {
			rec := doRequest(t, h, m, path, "")
			wantResp(t, rec, 405, methodErr)
			if a := rec.Header().Get("Allow"); a != "PATCH" {
				t.Errorf("%s %s: Allow = %q, want PATCH", m, path, a)
			}
		}
	}
	for _, m := range []string{"GET", "PATCH"} {
		wantResp(t, doRequest(t, h, m, "/groups/", ""), 404, notFoundErr)
	}
	wantResp(t, doRequest(t, h, "GET", "/groups", ""), 200, `[{"id":1,"name":"x"}]`)
}

func TestAC128RenameGroupKeepsHTMLCharactersReadable(t *testing.T) {
	h := newHandler()
	doRequest(t, h, "POST", "/groups", `{"name":"x"}`)
	wantResp(t, doRequest(t, h, "PATCH", "/groups/1", `{"name":"Home & <Garden>"}`), 200,
		`{"id":1,"name":"Home & <Garden>"}`)
}

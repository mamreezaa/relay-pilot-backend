package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

const (
	groupNameErr   = `{"error":"group name must be 1-50 characters"}`
	groupExistsErr = `{"error":"group already exists"}`
	jsonType       = "application/json"
)

// wantResp checks status, exact body and the JSON content type.
func wantResp(t *testing.T, rec *httptest.ResponseRecorder, status int, body string) {
	t.Helper()
	if rec.Code != status || rec.Body.String() != body {
		t.Fatalf("got %d %q, want %d %q", rec.Code, rec.Body.String(), status, body)
	}
	if ct := rec.Header().Get("Content-Type"); ct != jsonType {
		t.Fatalf("Content-Type = %q, want %q", ct, jsonType)
	}
}

func TestAC80CreateGroupReturns201AndTrimmedGroup(t *testing.T) {
	h := newHandler()
	rec := doRequest(t, h, "POST", "/groups", `{"name":"  Groceries  ","id":7}`)
	wantResp(t, rec, 201, `{"id":1,"name":"Groceries"}`)
}

func TestAC81BadGroupNameRejected(t *testing.T) {
	h := newHandler()
	bodies := []string{
		`{"name":""}`, `{"name":"   "}`, `{}`, `{"name":42}`, `{"name":null}`,
		`{"name":`, `null`, `[]`, `{"name":"x"} {}`, ``,
		`{"name":"` + strings.Repeat("👍", 51) + `"}`,
	}
	for _, b := range bodies {
		rec := doRequest(t, h, "POST", "/groups", b)
		wantResp(t, rec, 400, groupNameErr)
	}
	wantResp(t, doRequest(t, h, "GET", "/groups", ""), 200, `[]`)
	name := strings.Repeat("👍", 50)
	rec := doRequest(t, h, "POST", "/groups", `{"name":"`+name+`"}`)
	wantResp(t, rec, 201, `{"id":1,"name":"`+name+`"}`)
}

func TestAC81FamilyEmojiCountsAsOneCluster(t *testing.T) {
	const family = "\U0001F468‍\U0001F469‍\U0001F467‍\U0001F466"
	h := newHandler()
	rec := doRequest(t, h, "POST", "/groups", `{"name":"`+strings.Repeat(family, 51)+`"}`)
	wantResp(t, rec, 400, groupNameErr)
	wantResp(t, doRequest(t, h, "GET", "/groups", ""), 200, `[]`)
	name := strings.Repeat(family, 50)
	rec = doRequest(t, h, "POST", "/groups", `{"name":"`+name+`"}`)
	wantResp(t, rec, 201, `{"id":1,"name":"`+name+`"}`)
}

func TestAC82DuplicateGroupNameReturns409(t *testing.T) {
	h := newHandler()
	steps := []struct {
		name   string
		status int
	}{
		{"Groceries", 201}, {" groceries ", 409}, {"Cafe", 201},
		{"Café", 201}, {"École", 201}, {"ÉCOLE", 409},
	}
	for _, s := range steps {
		rec := doRequest(t, h, "POST", "/groups", `{"name":"`+s.name+`"}`)
		if rec.Code != s.status {
			t.Fatalf("%q: status = %d, want %d", s.name, rec.Code, s.status)
		}
		if s.status == 409 {
			wantResp(t, rec, 409, groupExistsErr)
		}
	}
}

func TestAC83GroupIDsAreSequentialAndSeparateFromTaskIDs(t *testing.T) {
	h := newHandler()
	wantResp(t, doRequest(t, h, "POST", "/groups", `{"name":"Groceries"}`), 201, `{"id":1,"name":"Groceries"}`)
	wantResp(t, doRequest(t, h, "POST", "/groups", `{"name":""}`), 400, groupNameErr)
	wantResp(t, doRequest(t, h, "POST", "/groups", `{"name":"groceries"}`), 409, groupExistsErr)
	wantResp(t, doRequest(t, h, "POST", "/groups", `{"name":"Work"}`), 201, `{"id":2,"name":"Work"}`)
	rec := doRequest(t, h, "POST", "/todos", `{"title":"Buy milk"}`)
	var got struct{ ID int }
	if rec.Code != 201 || json.Unmarshal(rec.Body.Bytes(), &got) != nil || got.ID != 1 {
		t.Fatalf("todo: got %d %q, want 201 with id 1", rec.Code, rec.Body.String())
	}
}

func TestAC84ConcurrentSameNameCreatesOneGroup(t *testing.T) {
	h := newHandler()
	const n = 50
	recs := make([]*httptest.ResponseRecorder, n)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			req := httptest.NewRequest("POST", "/groups", strings.NewReader(`{"name":"Groceries"}`))
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			recs[i] = rec
		}()
	}
	close(start)
	wg.Wait()
	counts := map[int]int{}
	for _, rec := range recs {
		t.Logf(`qa: POST /groups {"name":"Groceries"} → %d %s`, rec.Code, rec.Body.String())
		counts[rec.Code]++
	}
	if counts[201] != 1 || counts[409] != n-1 {
		t.Fatalf("status counts = %v, want one 201 and %d 409", counts, n-1)
	}
	wantResp(t, doRequest(t, h, "GET", "/groups", ""), 200, `[{"id":1,"name":"Groceries"}]`)
}

func TestAC85WrongMethodAndUnknownGroupPathReturnJSON(t *testing.T) {
	h := newHandler()
	for _, m := range []string{"DELETE", "PUT", "PATCH"} {
		rec := doRequest(t, h, m, "/groups", "")
		wantResp(t, rec, 405, `{"error":"method not allowed"}`)
		if a := rec.Header().Get("Allow"); a != "GET, HEAD, POST" {
			t.Fatalf("%s Allow = %q", m, a)
		}
	}
	for _, m := range []string{"GET", "POST"} {
		rec := doRequest(t, h, m, "/groups/1", "")
		wantResp(t, rec, 405, `{"error":"method not allowed"}`)
		if a := rec.Header().Get("Allow"); a != allowItem {
			t.Fatalf("%s /groups/1 Allow = %q", m, a)
		}
	}
	wantResp(t, doRequest(t, h, "GET", "/groups/", ""), 404, `{"error":"not found"}`)
}

func TestAC86GroupListIsOldestFirstAndBracketsWhenEmpty(t *testing.T) {
	h := newHandler()
	wantResp(t, doRequest(t, h, "GET", "/groups", ""), 200, `[]`)
	doRequest(t, h, "POST", "/groups", `{"name":"Groceries"}`)
	doRequest(t, h, "POST", "/groups", `{"name":"Work"}`)
	wantResp(t, doRequest(t, h, "GET", "/groups", ""), 200, `[{"id":1,"name":"Groceries"},{"id":2,"name":"Work"}]`)
}

func TestAC90GroupsDoNotSurviveRestart(t *testing.T) {
	s1 := httptest.NewServer(newHandler())
	resp, err := http.Post(s1.URL+"/groups", jsonType, strings.NewReader(`{"name":"Groceries"}`))
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	t.Logf(`qa: POST /groups {"name":"Groceries"} → %d %s`, resp.StatusCode, b)
	if resp.StatusCode != 201 {
		t.Fatalf("create status = %d", resp.StatusCode)
	}
	code, body := getLogged(t, s1.URL, "/groups")
	if code != 200 || body != `[{"id":1,"name":"Groceries"}]` {
		t.Fatalf("before restart got %d %q", code, body)
	}
	s1.Close()

	s2 := httptest.NewServer(newHandler())
	defer s2.Close()
	code, body = getLogged(t, s2.URL, "/groups")
	if code != 200 || body != "[]" {
		t.Fatalf("after restart got %d %q, want 200 []", code, body)
	}
}

func TestGroupNameKeepsHTMLCharactersReadable(t *testing.T) {
	rec := doRequest(t, newHandler(), "POST", "/groups", `{"name":"Home & <Garden>"}`)
	wantResp(t, rec, 201, `{"id":1,"name":"Home & <Garden>"}`)
}

func TestOversizedGroupBodyIsRejected(t *testing.T) {
	body := `{"name":"x","pad":"` + strings.Repeat("a", 2<<20) + `"}`
	rec := doRequest(t, newHandler(), "POST", "/groups", body)
	wantResp(t, rec, 400, groupNameErr)
}

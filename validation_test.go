package main

import (
	"net/http"
	"strings"
	"testing"
)

const titleErr = `{"error":"title must be 1-200 characters"}`

func postTitle(t *testing.T, h http.Handler, title string) (int, string, string) {
	t.Helper()
	rec := doRequest(t, h, "POST", "/todos", `{"title":"`+title+`"}`)
	return rec.Code, rec.Body.String(), rec.Header().Get("Content-Type")
}

func expectRejected(t *testing.T, code int, body, ct string) {
	t.Helper()
	if code != 400 || body != titleErr || ct != "application/json" {
		t.Errorf("got %d %q %q, want 400 %s application/json", code, body, ct, titleErr)
	}
}

func expectEmptyList(t *testing.T, h http.Handler) {
	t.Helper()
	rec := doRequest(t, h, "GET", "/todos", "")
	if rec.Code != 200 {
		t.Errorf("list status = %d, want 200", rec.Code)
	}
	if got := rec.Body.String(); got != "[]" {
		t.Errorf("list = %q, want []", got)
	}
}

func TestAC5EmptyOrWhitespaceTitleRejected(t *testing.T) {
	h := newHandler()
	for _, b := range []string{`{"title":""}`, `{"title":"   "}`} {
		rec := doRequest(t, h, "POST", "/todos", b)
		expectRejected(t, rec.Code, rec.Body.String(), rec.Header().Get("Content-Type"))
	}
	expectEmptyList(t, h)
}

func TestAC6TwoHundredCharsAcceptedTwoHundredOneRejected(t *testing.T) {
	h := newHandler()
	ok := strings.Repeat("a", 200)
	code, body, _ := postTitle(t, h, ok)
	if code != 201 || body != `{"id":1,"title":"`+ok+`","done":false,"groupId":null}` {
		t.Errorf("200 chars: got %d %q", code, body)
	}
	code, body, ct := postTitle(t, h, strings.Repeat("a", 201))
	expectRejected(t, code, body, ct)
	doRequest(t, h, "GET", "/todos", "") // final state, logged for QA
}

func TestAC7LengthCountsGraphemeClusters(t *testing.T) {
	h := newHandler()
	for _, g := range []string{"👍", "👍🏽"} {
		code, body, _ := postTitle(t, h, strings.Repeat(g, 200))
		if code != 201 || !strings.Contains(body, strings.Repeat(g, 200)) {
			t.Errorf("200 x %q: got %d", g, code)
		}
	}
	code, body, ct := postTitle(t, h, strings.Repeat("👍", 201))
	expectRejected(t, code, body, ct)
	doRequest(t, h, "GET", "/todos", "") // final state, logged for QA
}

func TestAC8TitleIsTrimmed(t *testing.T) {
	h := newHandler()
	rec := doRequest(t, h, "POST", "/todos", `{"title":"  Buy milk  "}`)
	if rec.Code != 201 || rec.Body.String() != `{"id":1,"title":"Buy milk","done":false,"groupId":null}` {
		t.Errorf("got %d %q", rec.Code, rec.Body.String())
	}
	if got := doRequest(t, h, "GET", "/todos", "").Body.String(); !strings.Contains(got, `"title":"Buy milk"`) {
		t.Errorf("list = %q", got)
	}
	rec = doRequest(t, h, "POST", "/todos", `{"title":"\tLine 1\nLine 2\n"}`)
	if rec.Code != 201 || rec.Body.String() != `{"id":2,"title":"Line 1\nLine 2","done":false,"groupId":null}` {
		t.Errorf("got %d %q", rec.Code, rec.Body.String())
	}
}

func TestAC9MalformedMissingOrNonStringTitleRejected(t *testing.T) {
	h := newHandler()
	for _, b := range []string{`{"title":`, `{}`, `{"title":42}`, `{"title":null}`, `null`, `[]`, `{"title":"x"} {}`, ``} {
		rec := doRequest(t, h, "POST", "/todos", b)
		expectRejected(t, rec.Code, rec.Body.String(), rec.Header().Get("Content-Type"))
	}
	expectEmptyList(t, h)
}

func TestAC11IDsAreSequentialAndNotUsedByRejects(t *testing.T) {
	h := newHandler()
	for _, c := range []struct {
		title string
		want  string
	}{{"A", `{"id":1,"title":"A","done":false,"groupId":null}`}, {"B", `{"id":2,"title":"B","done":false,"groupId":null}`}} {
		if _, body, _ := postTitle(t, h, c.title); body != c.want {
			t.Errorf("got %q want %q", body, c.want)
		}
	}
	code, body, ct := postTitle(t, h, "")
	expectRejected(t, code, body, ct)
	if _, body, _ := postTitle(t, h, "C"); body != `{"id":3,"title":"C","done":false,"groupId":null}` {
		t.Errorf("got %q", body)
	}
	doRequest(t, h, "GET", "/todos", "") // final state, logged for QA
}

func TestOversizedBodyIsRejected(t *testing.T) {
	h := newHandler()
	rec := doRequest(t, h, "POST", "/todos", `{"title":"`+strings.Repeat("a", 2<<20)+`"}`)
	expectRejected(t, rec.Code, rec.Body.String(), rec.Header().Get("Content-Type"))
}

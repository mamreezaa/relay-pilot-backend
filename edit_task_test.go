package main

import (
	"strings"
	"testing"
)

const (
	notFoundErr = `{"error":"not found"}`
	methodErr   = `{"error":"method not allowed"}`
)

// oversizedTitleBody is valid apart from its size, so only the 1 MiB cap can
// reject it.
var oversizedTitleBody = `{"title":"x","pad":"` + strings.Repeat("a", 2<<20) + `"}`

func TestAC125PatchTitleIsTrimmedAndSavedInPlace(t *testing.T) {
	h := newHandler()
	doRequest(t, h, "POST", "/groups", `{"name":"Groceries"}`)
	doRequest(t, h, "POST", "/todos", `{"title":"Buy milk","groupId":1}`)
	doRequest(t, h, "POST", "/todos", `{"title":"Call mom"}`)
	oat := `{"id":1,"title":"Oat milk","done":false,"groupId":1}`
	wantResp(t, doRequest(t, h, "PATCH", "/todos/1", `{"title":"  Oat milk  "}`), 200, oat)
	wantResp(t, doRequest(t, h, "GET", "/todos", ""), 200,
		`[`+oat+`,{"id":2,"title":"Call mom","done":false,"groupId":null}]`)
}

func TestAC126PatchTaskIgnoresOtherFields(t *testing.T) {
	h := newHandler()
	doRequest(t, h, "POST", "/groups", `{"name":"Groceries"}`)
	doRequest(t, h, "POST", "/groups", `{"name":"Work"}`)
	doRequest(t, h, "POST", "/todos", `{"title":"Buy milk","groupId":1}`)
	wantResp(t, doRequest(t, h, "PATCH", "/todos/1", `{"title":"Oat milk","done":true,"groupId":2,"id":9}`), 200,
		`{"id":1,"title":"Oat milk","done":false,"groupId":1}`)
	doRequest(t, h, "POST", "/todos/1/complete", "")
	soy := `{"id":1,"title":"Soy milk","done":true,"groupId":1}`
	wantResp(t, doRequest(t, h, "PATCH", "/todos/1", `{"title":"Soy milk","done":false}`), 200, soy)
	wantResp(t, doRequest(t, h, "GET", "/todos", ""), 200, `[`+soy+`]`)
}

func TestAC127BadTitleReturns400AndChangesNothing(t *testing.T) {
	h := newHandler()
	doRequest(t, h, "POST", "/todos", `{"title":"Buy milk"}`)
	for _, b := range []string{
		`{"title":""}`, `{"title":"   "}`, `{}`, `{"title":null}`, `{"title":42}`,
		`{"title":`, `null`, `[]`, `{"title":"x"} {}`, ``,
		`{"title":"` + strings.Repeat("👍", 201) + `"}`,
		oversizedTitleBody,
	} {
		wantResp(t, doRequest(t, h, "PATCH", "/todos/1", b), 400, titleErr)
	}
	wantResp(t, doRequest(t, h, "GET", "/todos", ""), 200,
		`[{"id":1,"title":"Buy milk","done":false,"groupId":null}]`)
	title := strings.Repeat("👍", 200)
	wantResp(t, doRequest(t, h, "PATCH", "/todos/1", `{"title":"`+title+`"}`), 200,
		`{"id":1,"title":"`+title+`","done":false,"groupId":null}`)
}

func TestAC132PatchUnknownTaskReturns404WhateverTheBody(t *testing.T) {
	h := newHandler()
	doRequest(t, h, "POST", "/todos", `{"title":"Buy milk"}`)
	for _, id := range []string{"99", "abc", "0", "-1", "1.5", "99999999999999999999"} {
		for _, b := range []string{`{"title":"x"}`, `not json`, `{"title":""}`, ``} {
			wantResp(t, doRequest(t, h, "PATCH", "/todos/"+id, b), 404, notFoundErr)
		}
	}
	wantResp(t, doRequest(t, h, "PATCH", "/todos/99", oversizedTitleBody), 404, notFoundErr)
	wantResp(t, doRequest(t, h, "GET", "/todos", ""), 200,
		`[{"id":1,"title":"Buy milk","done":false,"groupId":null}]`)
}

func TestAC133OtherMethodsOnATaskReturn405(t *testing.T) {
	h := newHandler()
	doRequest(t, h, "POST", "/todos", `{"title":"x"}`)
	for _, path := range []string{"/todos/1", "/todos/99", "/todos/abc"} {
		for _, m := range []string{"GET", "HEAD", "POST", "PUT", "DELETE", "OPTIONS"} {
			rec := doRequest(t, h, m, path, "")
			wantResp(t, rec, 405, methodErr)
			if a := rec.Header().Get("Allow"); a != "PATCH" {
				t.Errorf("%s %s: Allow = %q, want PATCH", m, path, a)
			}
		}
	}
	for _, m := range []string{"GET", "PATCH"} {
		wantResp(t, doRequest(t, h, m, "/todos/", ""), 404, notFoundErr)
	}
	wantResp(t, doRequest(t, h, "GET", "/todos", ""), 200,
		`[{"id":1,"title":"x","done":false,"groupId":null}]`)
}

func TestAC125PatchTitleKeepsHTMLCharactersReadable(t *testing.T) {
	h := newHandler()
	doRequest(t, h, "POST", "/todos", `{"title":"x"}`)
	wantResp(t, doRequest(t, h, "PATCH", "/todos/1", `{"title":"Tom & Jerry <3"}`), 200,
		`{"id":1,"title":"Tom & Jerry <3","done":false,"groupId":null}`)
}

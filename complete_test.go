package main

import (
	"net/http"
	"testing"
)

func TestAC13ListIsOldestFirstAndDoneKeepsPlace(t *testing.T) {
	h := newHandler()
	for _, title := range []string{"A", "B", "C"} {
		doRequest(t, h, "POST", "/todos", `{"title":"`+title+`"}`)
	}
	if rec := doRequest(t, h, "POST", "/todos/1/complete", ""); rec.Code != http.StatusOK {
		t.Fatalf("complete status = %d", rec.Code)
	}
	rec := doRequest(t, h, "GET", "/todos", "")
	if rec.Code != 200 {
		t.Fatalf("list status = %d", rec.Code)
	}
	want := `[{"id":1,"title":"A","done":true,"groupId":null},{"id":2,"title":"B","done":false,"groupId":null},{"id":3,"title":"C","done":false,"groupId":null}]`
	if rec.Body.String() != want {
		t.Fatalf("body = %s, want %s", rec.Body.String(), want)
	}
}

func TestAC14CompleteReturnsDoneTaskAndIsIdempotent(t *testing.T) {
	h := newHandler()
	doRequest(t, h, "POST", "/todos", `{"title":"Buy milk"}`)
	want := `{"id":1,"title":"Buy milk","done":true,"groupId":null}`
	for i := 0; i < 2; i++ {
		rec := doRequest(t, h, "POST", "/todos/1/complete", "")
		if rec.Code != http.StatusOK || rec.Body.String() != want {
			t.Fatalf("call %d: %d %s", i+1, rec.Code, rec.Body.String())
		}
	}
}

func TestAC15UnknownOrNonNumericIDReturns404(t *testing.T) {
	h := newHandler()
	for _, id := range []string{"99", "abc", "0", "-1"} {
		rec := doRequest(t, h, "POST", "/todos/"+id+"/complete", "")
		if rec.Code != http.StatusNotFound || rec.Body.String() != `{"error":"not found"}` {
			t.Errorf("id %s: %d %s", id, rec.Code, rec.Body.String())
		}
		if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
			t.Errorf("id %s: Content-Type = %q", id, ct)
		}
	}
}

package main

import "testing"

// allowItem is the Allow header of a 405 on one task or group.
const allowItem = "DELETE, PATCH"

func TestAC182DeleteTaskReturnsItAndKeepsTheOthersInOrder(t *testing.T) {
	h := newHandler()
	doRequest(t, h, "POST", "/groups", `{"name":"Groceries"}`)
	doRequest(t, h, "POST", "/todos", `{"title":"Buy milk","groupId":1}`)
	doRequest(t, h, "POST", "/todos", `{"title":"Call mom"}`)
	doRequest(t, h, "POST", "/todos", `{"title":"Eggs","groupId":1}`)
	doRequest(t, h, "POST", "/todos/3/complete", "")
	mom := `{"id":2,"title":"Call mom","done":false,"groupId":null}`
	eggs := `{"id":3,"title":"Eggs","done":true,"groupId":1}`
	wantResp(t, doRequest(t, h, "DELETE", "/todos/1", ""), 200,
		`{"id":1,"title":"Buy milk","done":false,"groupId":1}`)
	wantResp(t, doRequest(t, h, "GET", "/todos", ""), 200, `[`+mom+`,`+eggs+`]`)
	wantResp(t, doRequest(t, h, "DELETE", "/todos/3", ""), 200, eggs)
	wantResp(t, doRequest(t, h, "DELETE", "/todos/2", ""), 200, mom)
	wantResp(t, doRequest(t, h, "GET", "/todos", ""), 200, `[]`)
	wantResp(t, doRequest(t, h, "GET", "/groups", ""), 200, `[{"id":1,"name":"Groceries"}]`)
}

func TestAC185DeleteUnknownTaskReturns404AndChangesNothing(t *testing.T) {
	h := newHandler()
	doRequest(t, h, "POST", "/todos", `{"title":"Buy milk"}`)
	doRequest(t, h, "POST", "/todos", `{"title":"Call mom"}`)
	wantResp(t, doRequest(t, h, "DELETE", "/todos/1", ""), 200,
		`{"id":1,"title":"Buy milk","done":false,"groupId":null}`)
	for _, id := range []string{"1", "99", "abc", "0", "-1", "1.5", "99999999999999999999"} {
		wantResp(t, doRequest(t, h, "DELETE", "/todos/"+id, ""), 404, notFoundErr)
	}
	wantResp(t, doRequest(t, h, "PATCH", "/todos/1", `{"title":"x"}`), 404, notFoundErr)
	wantResp(t, doRequest(t, h, "POST", "/todos/1/complete", ""), 404, notFoundErr)
	wantResp(t, doRequest(t, h, "GET", "/todos", ""), 200,
		`[{"id":2,"title":"Call mom","done":false,"groupId":null}]`)
}

func TestAC186DeleteTaskIgnoresTheBody(t *testing.T) {
	for _, b := range []string{`not json`, `{"id":2}`, oversizedTitleBody} {
		h := newHandler()
		doRequest(t, h, "POST", "/todos", `{"title":"Buy milk"}`)
		doRequest(t, h, "POST", "/todos", `{"title":"Call mom"}`)
		wantResp(t, doRequest(t, h, "DELETE", "/todos/1", b), 200,
			`{"id":1,"title":"Buy milk","done":false,"groupId":null}`)
		wantResp(t, doRequest(t, h, "GET", "/todos", ""), 200,
			`[{"id":2,"title":"Call mom","done":false,"groupId":null}]`)
	}
}

func TestAC187DeletedTaskIDIsNotUsedAgain(t *testing.T) {
	h := newHandler()
	for range 3 {
		doRequest(t, h, "POST", "/todos", `{"title":"x"}`)
	}
	wantResp(t, doRequest(t, h, "DELETE", "/todos/3", ""), 200,
		`{"id":3,"title":"x","done":false,"groupId":null}`)
	wantResp(t, doRequest(t, h, "POST", "/todos", `{"title":"x"}`), 201,
		`{"id":4,"title":"x","done":false,"groupId":null}`)
	for _, id := range []string{"1", "2", "4"} {
		wantResp(t, doRequest(t, h, "DELETE", "/todos/"+id, ""), 200,
			`{"id":`+id+`,"title":"x","done":false,"groupId":null}`)
	}
	wantResp(t, doRequest(t, h, "GET", "/todos", ""), 200, `[]`)
	wantResp(t, doRequest(t, h, "POST", "/todos", `{"title":"x"}`), 201,
		`{"id":5,"title":"x","done":false,"groupId":null}`)
}

func TestAC188OtherMethodsOnATaskReturn405WithDeleteAndPatch(t *testing.T) {
	h := newHandler()
	doRequest(t, h, "POST", "/todos", `{"title":"x"}`)
	for _, path := range []string{"/todos/1", "/todos/abc"} {
		for _, m := range []string{"GET", "POST", "PUT"} {
			rec := doRequest(t, h, m, path, "")
			wantResp(t, rec, 405, methodErr)
			if a := rec.Header().Get("Allow"); a != allowItem {
				t.Errorf("%s %s: Allow = %q, want %q", m, path, a, allowItem)
			}
		}
	}
	rec := doRequest(t, h, "DELETE", "/todos", "")
	wantResp(t, rec, 405, methodErr)
	if a := rec.Header().Get("Allow"); a != "GET, HEAD, POST" {
		t.Errorf("DELETE /todos: Allow = %q, want GET, HEAD, POST", a)
	}
	wantResp(t, doRequest(t, h, "GET", "/todos", ""), 200,
		`[{"id":1,"title":"x","done":false,"groupId":null}]`)
}

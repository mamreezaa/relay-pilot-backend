package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func TestAC183DeleteGroupDeletesItsTasksAndReturnsIt(t *testing.T) {
	h := newHandler()
	doRequest(t, h, "POST", "/groups", `{"name":"Groceries"}`)
	doRequest(t, h, "POST", "/todos", `{"title":"Buy milk","groupId":1}`)
	doRequest(t, h, "POST", "/todos", `{"title":"Call mom"}`)
	doRequest(t, h, "POST", "/todos", `{"title":"Eggs","groupId":1}`)
	doRequest(t, h, "POST", "/todos/3/complete", "")
	wantResp(t, doRequest(t, h, "DELETE", "/groups/1", ""), 200, `{"id":1,"name":"Groceries"}`)
	wantResp(t, doRequest(t, h, "GET", "/groups", ""), 200, `[]`)
	wantResp(t, doRequest(t, h, "GET", "/todos", ""), 200,
		`[{"id":2,"title":"Call mom","done":false,"groupId":null}]`)
}

func TestAC183DeleteGroupKeepsOtherGroupsAndTheirTasks(t *testing.T) {
	h := newHandler()
	doRequest(t, h, "POST", "/groups", `{"name":"Groceries"}`)
	doRequest(t, h, "POST", "/groups", `{"name":"Home"}`)
	doRequest(t, h, "POST", "/groups", `{"name":"Work"}`)
	doRequest(t, h, "POST", "/todos", `{"title":"Buy milk","groupId":1}`)
	doRequest(t, h, "POST", "/todos", `{"title":"Clean","groupId":2}`)
	doRequest(t, h, "POST", "/todos", `{"title":"Report","groupId":3}`)
	groups := `[{"id":1,"name":"Groceries"},{"id":3,"name":"Work"}]`
	todos := `[{"id":1,"title":"Buy milk","done":false,"groupId":1},` +
		`{"id":3,"title":"Report","done":false,"groupId":3}]`
	wantResp(t, doRequest(t, h, "DELETE", "/groups/2", ""), 200, `{"id":2,"name":"Home"}`)
	wantResp(t, doRequest(t, h, "GET", "/groups", ""), 200, groups)
	wantResp(t, doRequest(t, h, "GET", "/todos", ""), 200, todos)

	// A group without tasks is deleted too.
	doRequest(t, h, "POST", "/groups", `{"name":"Empty"}`)
	wantResp(t, doRequest(t, h, "DELETE", "/groups/4", ""), 200, `{"id":4,"name":"Empty"}`)
	wantResp(t, doRequest(t, h, "GET", "/groups", ""), 200, groups)
	wantResp(t, doRequest(t, h, "GET", "/todos", ""), 200, todos)
}

func TestAC183ForeignHostCannotDelete(t *testing.T) {
	const forbidden = `{"error":"forbidden"}`
	port := freePort(t)
	p, _ := startServer(t, buildServer(t), port)
	if _, _, err := p.awaitAnswer(port, answerWait); err != nil {
		t.Fatal(err)
	}
	// send always connects to 127.0.0.1; only the Host header differs.
	send := func(method, path, host, body string) *httptest.ResponseRecorder {
		t.Helper()
		req, err := http.NewRequest(method, "http://127.0.0.1:"+port+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Host = host
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		rec := httptest.NewRecorder()
		rec.Header().Set("Content-Type", resp.Header.Get("Content-Type"))
		rec.WriteHeader(resp.StatusCode)
		if _, err := io.Copy(rec, resp.Body); err != nil {
			t.Fatal(err)
		}
		t.Logf("qa: %s %s (Host: %s) %s → %d %s", method, path, host, body, rec.Code, rec.Body)
		return rec
	}

	local := "127.0.0.1:" + port
	wantResp(t, send("POST", "/groups", local, `{"name":"Groceries"}`), 201, `{"id":1,"name":"Groceries"}`)
	wantResp(t, send("POST", "/todos", local, `{"title":"Buy milk","groupId":1}`), 201,
		`{"id":1,"title":"Buy milk","done":false,"groupId":1}`)

	for _, host := range []string{
		"evil.example:" + port, "evil.example", "localhost.evil.example", "127.0.0.1.evil.example", "0.0.0.0:" + port,
	} {
		wantResp(t, send("DELETE", "/groups/1", host, ""), 403, forbidden)
		wantResp(t, send("DELETE", "/todos/1", host, ""), 403, forbidden)
	}
	wantResp(t, send("GET", "/todos", "evil.example", ""), 403, forbidden)

	todos := `[{"id":1,"title":"Buy milk","done":false,"groupId":1}]`
	wantResp(t, send("GET", "/groups", local, ""), 200, `[{"id":1,"name":"Groceries"}]`)
	wantResp(t, send("GET", "/todos", local, ""), 200, todos)
	for _, host := range []string{
		"localhost:" + port, "localhost", "LOCALHOST:" + port, "127.0.0.1", "127.0.0.2:" + port, "[::1]:" + port, "[::1]",
	} {
		wantResp(t, send("GET", "/todos", host, ""), 200, todos)
	}
}

func TestAC184GroupAndItsTasksGoInOneStep(t *testing.T) {
	// With fewer rounds or readers the test often misses a gap between the two deletes.
	const rounds, tasks, posts, readers = 200, 20, 50, 64
	const post = `{"title":"x","groupId":1}`
	created, rejected := 0, 0 // over all rounds
	for round := 1; round <= rounds; round++ {
		h := newHandler()
		serve := func(method, path, body string) *httptest.ResponseRecorder {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
			return rec
		}
		wantResp(t, serve("POST", "/groups", `{"name":"Groceries"}`), 201, `{"id":1,"name":"Groceries"}`)
		for range tasks {
			if rec := serve("POST", "/todos", post); rec.Code != 201 {
				t.Fatalf("setup: POST /todos → %d %s", rec.Code, rec.Body)
			}
		}

		var deleted *httptest.ResponseRecorder
		posted := make([]*httptest.ResponseRecorder, posts)
		seen := make([]*httptest.ResponseRecorder, readers) // GET /todos after the group was gone
		start, written := make(chan struct{}), make(chan struct{})
		var writing, reading sync.WaitGroup
		for i := range posts {
			writing.Go(func() {
				<-start
				posted[i] = serve("POST", "/todos", post)
			})
		}
		writing.Go(func() {
			<-start
			deleted = serve("DELETE", "/groups/1", "")
		})
		for i := range readers {
			reading.Go(func() {
				<-start
				for last := false; !last; {
					select {
					case <-written: // one more read, so a failed DELETE cannot loop forever
						last = true
					default:
					}
					if serve("GET", "/groups", "").Body.String() == `[]` {
						seen[i] = serve("GET", "/todos", "")
						return
					}
				}
			})
		}
		close(start)
		writing.Wait()
		close(written)
		reading.Wait()

		for _, rec := range posted {
			if round == 1 {
				t.Logf("qa: POST /todos %s → %d %s", post, rec.Code, rec.Body)
			}
			switch {
			case rec.Code == 201:
				created++
			case rec.Code == 400 && rec.Body.String() == groupNotFound:
				rejected++
			default:
				t.Errorf("round %d: POST /todos → %d %s", round, rec.Code, rec.Body)
			}
		}
		if round == 1 {
			t.Logf("qa: DELETE /groups/1 → %d %s", deleted.Code, deleted.Body)
		}
		wantResp(t, deleted, 200, `{"id":1,"name":"Groceries"}`)
		// Every task was in group 1, so once it is gone the list must be empty.
		for i, rec := range seen {
			if rec == nil {
				t.Errorf("round %d: reader %d never saw group 1 gone", round, i)
			} else if rec.Code != 200 || rec.Body.String() != `[]` {
				t.Errorf("round %d: reader %d saw group 1 gone, then GET /todos → %d with %d tasks of group 1",
					round, i, rec.Code, strings.Count(rec.Body.String(), `"groupId":1}`))
			}
		}
		wantResp(t, serve("GET", "/todos", ""), 200, `[]`)
	}
	t.Logf("qa: total over %d rounds: POST /todos → %d × 201, %d × 400", rounds, created, rejected)
}

func TestAC185DeleteUnknownGroupReturns404AndChangesNothing(t *testing.T) {
	h := newHandler()
	doRequest(t, h, "POST", "/groups", `{"name":"Groceries"}`)
	doRequest(t, h, "POST", "/groups", `{"name":"Home"}`)
	doRequest(t, h, "POST", "/todos", `{"title":"Buy milk","groupId":2}`)
	wantResp(t, doRequest(t, h, "DELETE", "/groups/1", ""), 200, `{"id":1,"name":"Groceries"}`)
	for _, id := range []string{"1", "99", "abc", "0", "-1", "1.5", "99999999999999999999"} {
		wantResp(t, doRequest(t, h, "DELETE", "/groups/"+id, ""), 404, notFoundErr)
	}
	wantResp(t, doRequest(t, h, "PATCH", "/groups/1", `{"name":"x"}`), 404, notFoundErr)
	wantResp(t, doRequest(t, h, "POST", "/todos", `{"title":"x","groupId":1}`), 400, groupNotFound)
	wantResp(t, doRequest(t, h, "GET", "/groups", ""), 200, `[{"id":2,"name":"Home"}]`)
	wantResp(t, doRequest(t, h, "GET", "/todos", ""), 200,
		`[{"id":1,"title":"Buy milk","done":false,"groupId":2}]`)
}

func TestAC186DeleteGroupIgnoresTheBody(t *testing.T) {
	for _, b := range []string{`{"id":2}`, `not json`, oversizedNameBody} {
		h := newHandler()
		doRequest(t, h, "POST", "/groups", `{"name":"Groceries"}`)
		doRequest(t, h, "POST", "/groups", `{"name":"Home"}`)
		wantResp(t, doRequest(t, h, "DELETE", "/groups/1", b), 200, `{"id":1,"name":"Groceries"}`)
		wantResp(t, doRequest(t, h, "GET", "/groups", ""), 200, `[{"id":2,"name":"Home"}]`)
	}
}

func TestAC187DeletedGroupIDIsNotUsedAgain(t *testing.T) {
	h := newHandler()
	doRequest(t, h, "POST", "/groups", `{"name":"Groceries"}`)
	doRequest(t, h, "POST", "/groups", `{"name":"Home"}`)
	wantResp(t, doRequest(t, h, "DELETE", "/groups/2", ""), 200, `{"id":2,"name":"Home"}`)
	wantResp(t, doRequest(t, h, "POST", "/groups", `{"name":"Work"}`), 201, `{"id":3,"name":"Work"}`)

	// A task deleted with its group does not free its id either.
	doRequest(t, h, "POST", "/todos", `{"title":"x","groupId":1}`)
	wantResp(t, doRequest(t, h, "DELETE", "/groups/1", ""), 200, `{"id":1,"name":"Groceries"}`)
	wantResp(t, doRequest(t, h, "POST", "/todos", `{"title":"x"}`), 201,
		`{"id":2,"title":"x","done":false,"groupId":null}`)
}

func TestAC188OtherMethodsOnAGroupReturn405WithDeleteAndPatch(t *testing.T) {
	h := newHandler()
	doRequest(t, h, "POST", "/groups", `{"name":"x"}`)
	for _, path := range []string{"/groups/1", "/groups/abc"} {
		for _, m := range []string{"GET", "POST", "PUT"} {
			rec := doRequest(t, h, m, path, "")
			wantResp(t, rec, 405, methodErr)
			if a := rec.Header().Get("Allow"); a != allowItem {
				t.Errorf("%s %s: Allow = %q, want %q", m, path, a, allowItem)
			}
		}
	}
	rec := doRequest(t, h, "DELETE", "/groups", "")
	wantResp(t, rec, 405, methodErr)
	if a := rec.Header().Get("Allow"); a != "GET, HEAD, POST" {
		t.Errorf("DELETE /groups: Allow = %q, want GET, HEAD, POST", a)
	}
	wantResp(t, doRequest(t, h, "GET", "/groups", ""), 200, `[{"id":1,"name":"x"}]`)
}

func TestAC181NameOfADeletedGroupIsFreeAgain(t *testing.T) {
	h := newHandler()
	doRequest(t, h, "POST", "/groups", `{"name":"Groceries"}`)
	wantResp(t, doRequest(t, h, "DELETE", "/groups/1", ""), 200, `{"id":1,"name":"Groceries"}`)
	wantResp(t, doRequest(t, h, "POST", "/groups", `{"name":"Groceries"}`), 201, `{"id":2,"name":"Groceries"}`)
}

package main

import "testing"

const groupNotFound = `{"error":"group not found"}`

func TestAC87TaskKeepsItsGroupIDInEveryResponse(t *testing.T) {
	h := newHandler()
	doRequest(t, h, "POST", "/groups", `{"name":"Groceries"}`)
	milk := `{"id":1,"title":"Buy milk","done":false,"groupId":1}`
	done := `{"id":1,"title":"Buy milk","done":true,"groupId":1}`
	wantResp(t, doRequest(t, h, "POST", "/todos", `{"title":"Buy milk","groupId":1}`), 201, milk)
	wantResp(t, doRequest(t, h, "GET", "/todos", ""), 200, `[`+milk+`]`)
	wantResp(t, doRequest(t, h, "POST", "/todos/1/complete", ""), 200, done)
	wantResp(t, doRequest(t, h, "GET", "/todos", ""), 200, `[`+done+`]`)

	doRequest(t, h, "POST", "/groups", `{"name":"Work"}`)
	wantResp(t, doRequest(t, h, "POST", "/todos", `{"title":"Report","groupId":2}`), 201,
		`{"id":2,"title":"Report","done":false,"groupId":2}`)
	wantResp(t, doRequest(t, h, "GET", "/todos", ""), 200,
		`[`+done+`,{"id":2,"title":"Report","done":false,"groupId":2}]`)
}

func TestAC88TaskWithoutGroupHasNullGroupID(t *testing.T) {
	h := newHandler()
	wantResp(t, doRequest(t, h, "POST", "/todos", `{"title":"Call mom"}`), 201,
		`{"id":1,"title":"Call mom","done":false,"groupId":null}`)
	wantResp(t, doRequest(t, h, "POST", "/todos", `{"title":"Call dad","groupId":null}`), 201,
		`{"id":2,"title":"Call dad","done":false,"groupId":null}`)
	wantResp(t, doRequest(t, h, "POST", "/todos/1/complete", ""), 200,
		`{"id":1,"title":"Call mom","done":true,"groupId":null}`)
	wantResp(t, doRequest(t, h, "GET", "/todos", ""), 200,
		`[{"id":1,"title":"Call mom","done":true,"groupId":null},{"id":2,"title":"Call dad","done":false,"groupId":null}]`)
}

func TestAC89UnknownGroupIDIsRejectedAfterTitleCheck(t *testing.T) {
	h := newHandler()
	doRequest(t, h, "POST", "/groups", `{"name":"Groceries"}`)
	for _, g := range []string{`99`, `"1"`, `0`, `-1`, `1.5`, `true`, `[1]`, `{}`, `""`, `99999999999999999999`} {
		rec := doRequest(t, h, "POST", "/todos", `{"title":"Buy milk","groupId":`+g+`}`)
		wantResp(t, rec, 400, groupNotFound)
	}
	for _, b := range []string{`{"title":"","groupId":99}`, `{"groupId":99}`, `{"title":"","groupId":"1"}`} {
		wantResp(t, doRequest(t, h, "POST", "/todos", b), 400, titleErr)
	}
	wantResp(t, doRequest(t, h, "GET", "/todos", ""), 200, `[]`)
	wantResp(t, doRequest(t, h, "POST", "/todos", `{"title":"Buy milk","groupId":1}`), 201,
		`{"id":1,"title":"Buy milk","done":false,"groupId":1}`)
}

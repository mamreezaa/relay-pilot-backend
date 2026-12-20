# relay-pilot-backend

Go backend for the Relay pilot (to-do list). Built by Relay's dev agent.
The issue and the spec wiki live on `mamreezaa/relay-pilot`.

## Run

```
go run .              # listens on 127.0.0.1:8090
PORT=9000 go run .    # listens on 127.0.0.1:9000
```

The API has no login, so the server takes requests from the same machine only.
The host in the URL must be `localhost` or a loopback address such as `127.0.0.1`.

Tasks and groups are kept in memory only; they are gone when the server stops.

## Endpoints

Create a task:

```
curl -i -d '{"title":"Buy milk"}' localhost:8090/todos
```

List tasks (oldest first):

```
curl -i localhost:8090/todos
```

Complete a task:

```
curl -i -X POST localhost:8090/todos/1/complete
```

Change a task's title (only the title changes):

```
curl -i -X PATCH -d '{"title":"Oat milk"}' localhost:8090/todos/1
```

Delete a task (the answer is the deleted task; its id is not used again):

```
curl -i -X DELETE localhost:8090/todos/1
```

Create a group (a name of 1-50 characters, unique ignoring case):

```
curl -i -d '{"name":"Groceries"}' localhost:8090/groups
```

List groups (oldest first):

```
curl -i localhost:8090/groups
```

Rename a group (same rules as a new name; the group may keep its own name or change only its case):

```
curl -i -X PATCH -d '{"name":"Food"}' localhost:8090/groups/1
```

Delete a group and all its tasks, open and done (the answer is the deleted group; its id is not used again):

```
curl -i -X DELETE localhost:8090/groups/1
```

Create a task in a group (`groupId` is optional; every task in a response has `groupId`, `null` when it has no group):

```
curl -i -d '{"title":"Buy milk","groupId":1}' localhost:8090/todos
```

Errors:

- `400 {"error":"title must be 1-200 characters"}` when a title is missing, empty or too long.
- `400 {"error":"group name must be 1-50 characters"}` when a group name is missing, empty or too long.
- `409 {"error":"group already exists"}` when another group already has the name, on create or rename.
- `400 {"error":"group not found"}` when a task's `groupId` names no group.
- `403 {"error":"forbidden"}` when the request does not come from this machine or names another host.
- `404 {"error":"not found"}` when a path or id does not exist.
- `405 {"error":"method not allowed"}` when a path does not take the method, with the methods it takes in `Allow`.

## CI

`ci/test.sh` runs `go vet ./...` and `go test -v ./...`.

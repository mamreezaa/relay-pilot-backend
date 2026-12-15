# relay-pilot-backend

Go backend for the Relay pilot (to-do list). Built by Relay's dev agent.
The issue and the spec wiki live on `mamreezaa/relay-pilot`.

## Run

```
go run .              # listens on :8090
PORT=9000 go run .    # listens on :9000
```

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

Create a group (a name of 1-50 characters, unique ignoring case):

```
curl -i -d '{"name":"Groceries"}' localhost:8090/groups
```

List groups (oldest first):

```
curl -i localhost:8090/groups
```

Create a task in a group (`groupId` is optional; every task in a response has `groupId`, `null` when it has no group):

```
curl -i -d '{"title":"Buy milk","groupId":1}' localhost:8090/todos
```

Errors:

- `400 {"error":"group name must be 1-50 characters"}` when a group name is missing, empty or too long.
- `409 {"error":"group already exists"}` when a group name is already used.
- `400 {"error":"group not found"}` when a task's `groupId` names no group.

## CI

`.github/workflows/ci.yml` runs `ci/test.sh` (`go vet ./...`, `go test -v ./...`) on every pull request.

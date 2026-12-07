# relay-pilot-backend

Go backend for the Relay pilot (to-do list). Built by Relay's dev agent.
The issue and the spec wiki live on `mamreezaa/relay-pilot`.

## Run

```
go run .              # listens on :8090
PORT=9000 go run .    # listens on :9000
```

Tasks are kept in memory only; they are gone when the server stops.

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

## CI

`.github/workflows/ci.yml` runs `ci/test.sh` (`go vet ./...`, `go test -v ./...`) on every pull request.

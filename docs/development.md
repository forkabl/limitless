# Development

Limitless uses Go, urfave/cli v3, and the pure-Go `modernc.org/sqlite` driver.

Run `mise install` to install the pinned Go version. Prefix Go commands with
`mise exec --` when shell activation is unavailable.

Run the greeting:

```sh
go run ./cmd/limitless --greet
# hello world
```

Build and run the CLI:

```sh
go build -o bin/limitless ./cmd/limitless
./bin/limitless --greet
```

Run checks:

```sh
go test ./...
go vet ./...
```

Running without flags displays help. The greeting does not create a database.
`internal/storage.Open` provides the SQLite connection for future persistence
commands; its caller supplies the database path. No application schema is defined
yet.

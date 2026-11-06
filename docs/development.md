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
The `session record` command stores coding agent sessions in the workspace's
SQLite database. See [session hook setup](session-hooks.md) to enable it for Codex
and Claude Code.

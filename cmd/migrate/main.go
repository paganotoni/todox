package main

import (
	"fmt"
	"os"

	"todox/internal"
	"todox/internal/migrations"

	_ "github.com/mattn/go-sqlite3" // sqlite3 driver
	"go.leapkit.dev/core/db"
	"go.leapkit.dev/core/env"
)

// The migrate command ships our application with the latest
// embedded database schema migrator, which can be invoked
// by running `migrate` (or `go run ./cmd/migrate`).
// During development, you can also use `go tool db migrate`.
func main() {
	if err := env.Load(); err != nil {
		fmt.Fprintln(os.Stderr, "Error loading .env file:", err)
	}

	conn, err := internal.DBFn()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error connecting to the database:", err)
		os.Exit(1)
	}

	err = db.RunMigrations(migrations.All, conn)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error running migrations:", err)
		os.Exit(1)
	}
}

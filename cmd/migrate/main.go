package main

import (
	"fmt"

	"todox/internal"
	"todox/internal/migrations"

	_ "github.com/mattn/go-sqlite3" // sqlite3 driver
	"go.leapkit.dev/core/db"
)

// The migrate command ships our application with the latest
// embedded database schema migrator, which can be invoked
// by running `migrate` (or `go run ./cmd/migrate`).
// During development, you can also use `go tool db migrate`.
func main() {
	conn, err := internal.DBFn()
	if err != nil {
		fmt.Println("Error connecting to the database: ", err)
	}

	err = db.RunMigrations(migrations.All, conn)
	if err != nil {
		fmt.Println("Error running migrations: ", err)
	}
}

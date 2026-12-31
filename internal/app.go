package internal

import (
	"cmp"
	"database/sql"
	"os"
	"sync"

	"todox/internal/system"
	"todox/internal/todos"

	"go.leapkit.dev/core/db"
	"go.leapkit.dev/core/server"
)

var (
	dbFnOnce sync.Once
	dbFn     db.ConnFn
)

// DBFn is the database connection builder function
// that will be used by the application based on the driver and
// connection string. Resolved lazily so explicit env.Load() in main
// takes effect before reading DATABASE_URL.
func DBFn() (*sql.DB, error) {
	dbFnOnce.Do(func() {
		dbFn = db.ConnectionFn(
			cmp.Or(os.Getenv("DATABASE_URL"), "database.db"),
			db.WithDriver("sqlite3"),

			db.Params(
				"_busy_timeout", "5000",
				"_journal_mode", "WAL",
				"_sync", "1",
				"_cache_size", "8192",
				"_txlock", "deferred",
			),
		)
	})

	return dbFn()
}

// New mounts the routes for the application and attaches shared services.
func New() *server.Server {
	services := server.NewServices(
		todos.ServiceKey.Bind(todos.NewService(DBFn)),
	)

	r := server.New(
		server.WithHost(cmp.Or(os.Getenv("HOST"), "0.0.0.0")),
		server.WithPort(cmp.Or(os.Getenv("PORT"), "3000")),
		server.WithAssets(system.Assets, "/assets"),
		server.WithServices(services),
	)

	r.HandleFunc("GET /{$}", todos.Index)
	r.HandleFunc("GET /up", health)

	r.Group("/todos", func(r server.Router) {
		r.HandleFunc("GET /search", todos.SearchItem)
		r.HandleFunc("POST /{$}", todos.Create)
		r.HandleFunc("GET /{id}/edit", todos.Edit)
		r.HandleFunc("GET /{id}/show", todos.Show)
		r.HandleFunc("DELETE /{id}/{$}", todos.Delete)
		r.HandleFunc("PUT /{id}/{$}", todos.Update)
		r.HandleFunc("PUT /{id}/complete", todos.Complete)
	})

	return r
}

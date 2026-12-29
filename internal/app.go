package internal

import (
	"cmp"
	"context"
	"database/sql"
	"net/http"
	"os"
	"sync"

	"todox/internal/todos"
	"todox/public"

	"go.leapkit.dev/core/db"
	"go.leapkit.dev/core/server"
)

// Server is the runnable HTTP server returned by New.
type Server interface {
	Addr() string
	Handler() http.Handler
	ListenAndServe(ctx context.Context) error
}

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
func New() Server {
	services := server.NewServices(
		todos.ServiceKey.Bind(todos.NewService(DBFn)),
	)

	r := server.New(
		server.WithHost(cmp.Or(os.Getenv("HOST"), "0.0.0.0")),
		server.WithPort(cmp.Or(os.Getenv("PORT"), "3000")),
		server.WithAssets(public.Files, "/public/"),
		server.WithServices(services),

		server.WithSession(
			cmp.Or(os.Getenv("SESSION_SECRET"), "secret_key"),
			cmp.Or(os.Getenv("SESSION_NAME"), "todox_session"),
		),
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

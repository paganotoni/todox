module todox

go 1.27

require (
	github.com/gofrs/uuid/v5 v5.4.0
	github.com/jmoiron/sqlx v1.4.0
	github.com/mattn/go-sqlite3 v1.14.55
	go.leapkit.dev/core v0.5.2
	maragu.dev/gomponents v1.2.0
	maragu.dev/gomponents-htmx v0.6.1
)

require (
	github.com/fsnotify/fsnotify v1.10.1 // indirect
	github.com/lib/pq v1.12.3 // indirect
	go.leapkit.dev/tools v0.2.3 // indirect
	golang.org/x/sys v0.51.0 // indirect
)

tool (
	go.leapkit.dev/tools/db
	go.leapkit.dev/tools/dev
)

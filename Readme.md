# TODOx

TODOx is a todo list app built with Go, HTMX, CSS, and SQLite to store the data. The original goal of this app is to try HTMX and see how it can be used to build a simple app.

## Features

- Create, Read, Update, and Delete TODOs
- Searching TODOs
- Complete/Reopen TODOs

## Stack

The stack aims to be as simple as possible. It consists of:

- Go (1.27+) is the main language.
- Leapkit (`go.leapkit.dev/core` and `go.leapkit.dev/tools`) for routing, server/database utilities, migrations, and live reload.
- Gomponents to render our HTML on the server.
- HTMX for the interactions with the user.
- Plain CSS for styling.
- SQLite as the database.

## Architecture

The application is mostly written in Go and HTML. HTMX facilitates a lot of the interaction with the user on the frontend and the backend endpoints process requests and return HTML served by Go into the client side.
The storage of the application is a shiny SQLite database.

## Running in development

### Prerequisites

- Go 1.27 or newer (with CGO enabled for `go-sqlite3`).

### Setup

Download the Go modules and run the database migrations using Leapkit's Go tool directives:

```sh
go mod download
go tool db migrate
```

Other available database tool commands:

```sh
go tool db create                       # Create the database
go tool db drop                         # Drop the database
go tool db reset                        # Drop, create, and migrate the database
go tool db generate_migration <name>    # Generate a new SQL migration in internal/migrations
```

You can also run the embedded migrator directly with `go run ./cmd/migrate`.

### Running

To run the app in development mode (with hot recompile via `Procfile`), run:

```sh
go tool dev
```

Or run the server directly without hot reload:

```sh
go run ./cmd/app
```

Then visit http://localhost:3000 to see the app running. Environment variables from a local `.env` file are loaded automatically on startup.

## Running E2E tests

End-to-end browser tests live in `tests/` using [e2e](https://e2e.com/). The runner automatically creates a temporary SQLite database, runs migrations, and starts the Go app on a free port:

```sh
cd tests
npm install
npm run test:e2e
```

## Deploying

The app contains a `Dockerfile` (multi-stage build using `golang:1.27-trixie` and `debian:trixie-slim`) that builds the `migrate` and `app` binaries and runs `migrate && exec app` on startup, ready to deploy to any container platform or with Kamal (`config/deploy.yml`).

Environment variables supported by the application:

```
HOST            - The host to bind to (default: "0.0.0.0")
PORT            - The port the app will run on (default: "3000")
DATABASE_URL    - SQLite database file path (default: "database.db")
SESSION_SECRET  - Secret key for session cookies (default: "secret_key")
SESSION_NAME    - Session cookie name (default: "todox_session")
GO_ENV          - The environment the app is running in (default: "development")
```

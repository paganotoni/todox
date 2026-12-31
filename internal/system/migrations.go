package system

import (
	"embed"
	"io/fs"
)

//go:embed migrations/*.sql
var rawMigrations embed.FS

// Migrations contains the embedded SQL migration files from internal/system/migrations.
var Migrations, _ = fs.Sub(rawMigrations, "migrations")

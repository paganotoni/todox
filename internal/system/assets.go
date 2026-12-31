package system

import (
	"embed"
	"io/fs"
)

//go:embed assets/*
var rawAssets embed.FS

// Assets contains the embedded static files from internal/system/assets.
var Assets, _ = fs.Sub(rawAssets, "assets")

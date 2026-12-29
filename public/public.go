package public

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"sync"
)

var (
	//go:embed *
	Files embed.FS

	paths sync.Map
)

// Path returns the public URL path for an embedded asset with a content-hash
// query string so CDN and browser caches invalidate automatically on change.
func Path(name string) string {
	if cached, ok := paths.Load(name); ok {
		return cached.(string)
	}

	url := "/public/" + name
	if data, err := Files.ReadFile(name); err == nil {
		sum := sha256.Sum256(data)
		url += "?v=" + hex.EncodeToString(sum[:4])
	}

	paths.Store(name, url)
	return url
}

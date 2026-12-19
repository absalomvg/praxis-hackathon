package app

import (
	"bytes"
	"io/fs"
	"net/http"
	"os"
	"path"
	"strings"
	"time"
)

// WrapStatic serves compiled SPA assets from dir on non-backend routes, falling back to
// index.html for client-side routes. Requests to /api, /api/*, /internal and /internal/* always go to api.
func WrapStatic(api http.Handler, dir string) http.Handler {
	if strings.TrimSpace(dir) == "" {
		return api
	}
	return WrapStaticFS(api, os.DirFS(dir))
}

// WrapStaticFS is the fs.FS variant of WrapStatic for deterministic testing.
func WrapStaticFS(api http.Handler, fsys fs.FS) http.Handler {
	fileServer := http.FileServerFS(fsys)
	return WrapSecurity(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if isBackendRoute(request.URL.Path) {
			api.ServeHTTP(writer, request)
			return
		}
		if request.Method != http.MethodGet && request.Method != http.MethodHead {
			http.Error(writer, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
			return
		}

		cleaned := strings.TrimPrefix(path.Clean("/"+request.URL.Path), "/")
		if cleaned != "" && fs.ValidPath(cleaned) {
			if info, err := fs.Stat(fsys, cleaned); err == nil {
				if !info.IsDir() {
					if strings.HasPrefix(cleaned, "assets/") {
						writer.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
					} else if cleaned == "manifest.webmanifest" {
						writer.Header().Set("Content-Type", "application/manifest+json; charset=utf-8")
						writer.Header().Set("Cache-Control", "no-cache")
					} else if cleaned == "sw.js" {
						writer.Header().Set("Content-Type", "application/javascript; charset=utf-8")
						writer.Header().Set("Cache-Control", "no-cache")
					}
					fileServer.ServeHTTP(writer, request)
					return
				}
				subIndex := path.Join(cleaned, "index.html")
				if subBytes, subErr := fs.ReadFile(fsys, subIndex); subErr == nil {
					writer.Header().Set("Content-Type", "text/html; charset=utf-8")
					writer.Header().Set("Cache-Control", "no-cache")
					http.ServeContent(writer, request, "index.html", time.Time{}, bytes.NewReader(subBytes))
					return
				}
			}
			if isMissingStaticAsset(cleaned) {
				http.NotFound(writer, request)
				return
			}
		}

		indexBytes, err := fs.ReadFile(fsys, "index.html")
		if err != nil {
			http.NotFound(writer, request)
			return
		}
		writer.Header().Set("Content-Type", "text/html; charset=utf-8")
		writer.Header().Set("Cache-Control", "no-cache")
		http.ServeContent(writer, request, "index.html", time.Time{}, bytes.NewReader(indexBytes))
	}))
}

func isBackendRoute(p string) bool {
	return p == "/api" || strings.HasPrefix(p, "/api/") || p == "/internal" || strings.HasPrefix(p, "/internal/")
}

func isMissingStaticAsset(cleaned string) bool {
	ext := strings.ToLower(path.Ext(cleaned))
	switch ext {
	case ".ico", ".png", ".jpg", ".jpeg", ".svg", ".webp", ".js", ".css", ".map", ".json", ".webmanifest", ".woff2", ".woff":
		return true
	default:
		return false
	}
}

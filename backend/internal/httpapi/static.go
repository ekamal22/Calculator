package httpapi

import (
	"io"
	"io/fs"
	"net/http"
	"os"
	"path"
	"strings"

	"github.com/ekamal22/Calculator/backend/internal/apperr"
)

// staticHandler serves the built single-page app from dir. Unknown paths that
// are not API paths fall back to index.html so a reload on any route works.
// Hashed assets under /assets/ are cached for a year; everything else must be
// revalidated.
func staticHandler(dir string) http.Handler {
	root := os.DirFS(dir)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			writeError(w, apperr.New(apperr.KindMethodNotAllowed, apperr.CodeMethodNotAllowed,
				"Method not allowed; use GET, HEAD"))
			return
		}
		name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		if name == "" {
			name = "index.html"
		}

		if info, err := fs.Stat(root, name); err != nil || info.IsDir() {
			if strings.HasPrefix(name, "assets/") || path.Ext(name) != "" {
				writeError(w, apperr.New(apperr.KindNotFound, apperr.CodeNotFound, "Not found"))
				return
			}
			name = "index.html" // single-page app fallback
		}
		serveFile(w, r, root, name)
	})
}

func serveFile(w http.ResponseWriter, r *http.Request, root fs.FS, name string) {
	f, err := root.Open(name)
	if err != nil {
		writeError(w, apperr.New(apperr.KindNotFound, apperr.CodeNotFound, "Not found"))
		return
	}
	defer f.Close()
	info, err := f.Stat()
	rs, ok := f.(io.ReadSeeker)
	if err != nil || !ok {
		writeError(w, apperr.New(apperr.KindInternal, apperr.CodeInternal, "Cannot read file"))
		return
	}
	if strings.HasPrefix(name, "assets/") {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		w.Header().Set("Cache-Control", "no-cache")
	}
	http.ServeContent(w, r, name, info.ModTime(), rs)
}

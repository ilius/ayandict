package webserver

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"path"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/ilius/ayandict/v3/web"
)

type staticAsset struct {
	data        []byte
	etag        string
	contentType string
}

type webStaticHandler struct {
	mu    sync.RWMutex
	cache map[string]staticAsset
}

func newWebStaticHandler() http.Handler {
	return &webStaticHandler{
		cache: make(map[string]staticAsset),
	}
}

func staticContentType(name string) string {
	switch strings.ToLower(path.Ext(name)) {
	case ".html":
		return "text/html; charset=utf-8"
	case ".css":
		return "text/css; charset=utf-8"
	case ".js":
		return "text/javascript; charset=utf-8"
	case ".json":
		return "application/json; charset=utf-8"
	case ".svg":
		return "image/svg+xml"
	case ".png":
		return "image/png"
	default:
		return "application/octet-stream"
	}
}

func isCompressible(name string) bool {
	switch strings.ToLower(path.Ext(name)) {
	case ".html", ".css", ".js", ".json", ".svg", ".txt":
		return true
	default:
		return false
	}
}

func acceptsGzip(header string) bool {
	wildcardAllowed := false
	for _, item := range strings.Split(header, ",") {
		parts := strings.Split(strings.TrimSpace(item), ";")
		if len(parts) == 0 {
			continue
		}
		coding := strings.ToLower(strings.TrimSpace(parts[0]))
		if coding == "" {
			continue
		}
		q := 1.0
		for _, param := range parts[1:] {
			key, value, ok := strings.Cut(strings.TrimSpace(param), "=")
			if !ok || !strings.EqualFold(strings.TrimSpace(key), "q") {
				continue
			}
			parsed, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
			if err == nil {
				q = parsed
			}
		}
		if coding == "gzip" {
			return q > 0
		}
		if coding == "*" && q > 0 {
			wildcardAllowed = true
		}
	}
	return wildcardAllowed
}

func (h *webStaticHandler) load(name string, gzipped bool) (staticAsset, bool) {
	key := name
	if gzipped {
		key += "\x00gzip"
	}
	h.mu.RLock()
	asset, ok := h.cache[key]
	h.mu.RUnlock()
	if ok {
		return asset, true
	}

	raw, err := web.FS.ReadFile(name)
	if err != nil {
		return staticAsset{}, false
	}
	data := raw
	if gzipped {
		var buf bytes.Buffer
		writer := gzip.NewWriter(&buf)
		_, writeErr := writer.Write(raw)
		closeErr := writer.Close()
		if writeErr != nil || closeErr != nil {
			return h.load(name, false)
		}
		data = buf.Bytes()
	}

	sum := sha256.Sum256(data)
	asset = staticAsset{
		data:        data,
		etag:        `"` + hex.EncodeToString(sum[:16]) + `"`,
		contentType: staticContentType(name),
	}
	h.mu.Lock()
	h.cache[key] = asset
	h.mu.Unlock()
	return asset, true
}

func (h *webStaticHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(
			w,
			http.StatusText(http.StatusMethodNotAllowed), // error
			http.StatusMethodNotAllowed,                  // code
		)
		return
	}

	cleaned := path.Clean("/" + r.URL.Path)
	if !strings.HasPrefix(cleaned, "/web/") {
		http.NotFound(w, r)
		return
	}
	name := strings.TrimPrefix(cleaned, "/")

	compressible := isCompressible(name)
	useGzip := compressible && acceptsGzip(r.Header.Get("Accept-Encoding"))
	asset, ok := h.load(name, useGzip)
	if !ok {
		http.NotFound(w, r)
		return
	}

	header := w.Header()
	header.Set("Content-Type", asset.contentType)
	header.Set("ETag", asset.etag)
	header.Set("Cache-Control", "no-cache")
	if compressible {
		header.Add("Vary", "Accept-Encoding")
	}
	if useGzip {
		header.Set("Content-Encoding", "gzip")
	}
	http.ServeContent(
		w,
		r, // req
		name,
		time.Time{},                 // modtime
		bytes.NewReader(asset.data), // content
	)
}

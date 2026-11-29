// Package server is BlobCDN's HTTP API. GET /blob.svg reproduces the original
// Express app (running on Bun) byte for byte, including its headers and
// conditional GET handling; /favicon.ico is served from the binary.
package server

import (
	"bytes"
	_ "embed"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

//go:embed favicon.ico
var favicon []byte

var faviconETag = entityTag(string(favicon))

// Config configures the server.
type Config struct {
	// Hostname and PopID build the Blob-Version header.
	Hostname string
	PopID    string
	// Random stands in for Math.random.
	Random func() float64
	// Logger receives error logs; nil means the standard logger.
	Logger *log.Logger
}

// Server serves BlobCDN.
type Server struct {
	cfg Config
}

// New returns a server for cfg.
func New(cfg Config) *Server {
	if cfg.Logger == nil {
		cfg.Logger = log.Default()
	}
	return &Server{cfg: cfg}
}

// exchange is one request/response pair, standing in for Express's req/res.
// Headers accumulate in the response header map exactly like Node's
// res.setHeader, so later steps see what earlier ones set.
type exchange struct {
	w      http.ResponseWriter
	r      *http.Request
	h      http.Header
	status int

	path  string // raw (still percent-encoded) pathname
	query string // raw query string, without '?'

}

func (x *exchange) head() bool { return x.r.Method == http.MethodHead }

// set stores a header under its exact name (Go would canonicalise "ETag" to
// "Etag").
func (x *exchange) set(name, value string) { x.h[name] = []string{value} }

func (x *exchange) get(name string) string {
	if v := x.h[name]; len(v) > 0 {
		return v[0]
	}
	return ""
}

func (x *exchange) del(name string) { delete(x.h, name) }

// end writes the status, headers and body.
func (x *exchange) end(body []byte) {
	x.w.WriteHeader(x.status)
	if len(body) > 0 && !x.head() {
		x.w.Write(body)
	}
}

func newExchange(w http.ResponseWriter, r *http.Request) *exchange {
	target := r.RequestURI
	if !strings.HasPrefix(target, "/") {
		// absolute-form or "*": fall back to the parsed URL
		target = r.URL.EscapedPath()
		if r.URL.ForceQuery || r.URL.RawQuery != "" {
			target += "?" + r.URL.RawQuery
		}
	}
	p, q, _ := strings.Cut(target, "?")
	return &exchange{
		w:      w,
		r:      r,
		h:      w.Header(),
		status: http.StatusOK,
		path:   p,
		query:  q,
	}
}

// ServeHTTP routes a request.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	x := newExchange(w, r)
	readOnly := r.Method == http.MethodGet || r.Method == http.MethodHead

	isFavicon := matchRoute(x.path, "/favicon.ico")

	switch {
	case !isFavicon && !matchRoute(x.path, "/blob.svg"):
		s.plain(x, http.StatusNotFound)
	case !readOnly:
		x.set("Allow", "GET, HEAD")
		s.plain(x, http.StatusMethodNotAllowed)
	case isFavicon:
		s.favicon(x)
	default:
		s.blob(x)
	}
}

func (s *Server) favicon(x *exchange) {
	x.set("Content-Type", "image/x-icon")
	x.set("Cache-Control", "public, max-age=86400")
	// ServeContent handles HEAD, ranges and If-None-Match; it reads the
	// canonical "Etag" key.
	x.h.Set("ETag", faviconETag)
	http.ServeContent(x.w, x.r, "", time.Time{}, bytes.NewReader(favicon))
}

// plain answers with the status text as a plain-text body.
func (s *Server) plain(x *exchange, status int) {
	x.status = status
	body := http.StatusText(status)
	x.set("Content-Type", "text/plain; charset=utf-8")
	x.set("X-Content-Type-Options", "nosniff")
	x.set("Content-Length", strconv.Itoa(len(body)))
	x.end([]byte(body))
}

// matchRoute matches like Express's app.get(route): case-insensitive, with an
// optional trailing slash, compared against the raw path.
func matchRoute(p, route string) bool {
	return strings.EqualFold(p, route) || strings.EqualFold(p, route+"/")
}

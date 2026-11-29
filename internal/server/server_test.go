package server

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/upsetdev/blobcdn/internal/golden"
)

type recorded struct {
	Primed   string
	Hostname string
	Env      struct{ POP_ID string }
	Results  []struct {
		Method          string
		Target          string
		Headers         map[string]string
		Status          int
		ResponseHeaders map[string]string
		Body            string
	}
}

func newTestServer(t *testing.T, cfg Config) string {
	t.Helper()
	if cfg.Random == nil {
		cfg.Random = golden.LCG(12345)
	}
	cfg.Logger = log.New(io.Discard, "", 0)
	ts := httptest.NewServer(New(cfg))
	t.Cleanup(ts.Close)
	return ts.Listener.Addr().String()
}

// rawRequest sends a request exactly as gen-http.js does.
func rawRequest(t *testing.T, addr, method, target string, headers map[string]string) (*http.Response, []byte) {
	t.Helper()
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	var b strings.Builder
	b.WriteString(method + " " + target + " HTTP/1.1\r\n")
	host := "localhost"
	if h, ok := headers["Host"]; ok {
		host = h
	}
	b.WriteString("Host: " + host + "\r\n")
	for k, v := range headers {
		if k != "Host" {
			b.WriteString(k + ": " + v + "\r\n")
		}
	}
	b.WriteString("Connection: close\r\n")
	if method == "POST" {
		b.WriteString("Content-Length: 0\r\n")
	}
	b.WriteString("\r\n")
	if _, err := conn.Write([]byte(golden.Latin1(b.String()))); err != nil {
		t.Fatal(err)
	}

	resp, err := http.ReadResponse(bufio.NewReader(conn), &http.Request{Method: method})
	if err != nil {
		t.Fatalf("%s %s: %v", method, target, err)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp, body
}

func responseHeaders(resp *http.Response) map[string]string {
	got := map[string]string{}
	for k, v := range resp.Header {
		switch k = strings.ToLower(k); k {
		case "date", "connection", "keep-alive", "transfer-encoding":
		default:
			got[k] = strings.Join(v, ", ")
		}
	}
	return got
}

// TestMatchesExpress replays the blob requests recorded from the original
// Express app and compares status, headers and body byte for byte.
func TestMatchesExpress(t *testing.T) {
	for _, group := range []string{"dev", "pop"} {
		t.Run(group, func(t *testing.T) {
			var rec recorded
			golden.Load(t, "http-"+group+".json", &rec)
			if len(rec.Results) < 50 {
				t.Fatalf("only %d recorded responses", len(rec.Results))
			}
			addr := newTestServer(t, Config{Hostname: rec.Hostname, PopID: rec.Env.POP_ID})

			// The recorder fetched this once to learn the blob's ETag.
			rawRequest(t, addr, "GET", rec.Primed, nil)

			for _, want := range rec.Results {
				name := want.Method + " " + want.Target
				if len(want.Headers) > 0 {
					name += fmt.Sprintf(" %q", want.Headers)
				}
				resp, body := rawRequest(t, addr, want.Method, want.Target, want.Headers)

				if resp.StatusCode != want.Status {
					t.Errorf("%s: status %d, want %d", name, resp.StatusCode, want.Status)
				}
				if got, wantBody := string(body), golden.Latin1(want.Body); got != wantBody {
					t.Errorf("%s: body\n got: %q\nwant: %q", name, got, wantBody)
				}
				got := responseHeaders(resp)
				for k, v := range want.ResponseHeaders {
					if v = golden.Latin1(v); got[k] != v {
						t.Errorf("%s: header %s = %q, want %q", name, k, got[k], v)
					}
					delete(got, k)
				}
				for k, v := range got {
					t.Errorf("%s: unexpected header %s: %q", name, k, v)
				}
			}
		})
	}
}

func TestFavicon(t *testing.T) {
	addr := newTestServer(t, Config{})

	for _, target := range []string{"/favicon.ico", "/FAVICON.ICO", "/favicon.ico/", "/favicon.ico?v=2"} {
		resp, body := rawRequest(t, addr, "GET", target, nil)
		if resp.StatusCode != http.StatusOK || !bytes.Equal(body, favicon) {
			t.Fatalf("GET %s: %d, %d bytes", target, resp.StatusCode, len(body))
		}
		if ct := resp.Header.Get("Content-Type"); ct != "image/x-icon" {
			t.Errorf("GET %s: Content-Type %q", target, ct)
		}
	}

	resp, body := rawRequest(t, addr, "HEAD", "/favicon.ico", nil)
	if resp.StatusCode != http.StatusOK || len(body) != 0 || resp.ContentLength != int64(len(favicon)) {
		t.Errorf("HEAD: %d, body %d bytes, Content-Length %d", resp.StatusCode, len(body), resp.ContentLength)
	}

	etag := resp.Header["Etag"]
	if len(etag) != 1 || etag[0] != faviconETag {
		t.Fatalf("ETag = %q, want %q", etag, faviconETag)
	}
	resp, body = rawRequest(t, addr, "GET", "/favicon.ico", map[string]string{"If-None-Match": faviconETag})
	if resp.StatusCode != http.StatusNotModified || len(body) != 0 {
		t.Errorf("conditional GET: %d, %d bytes", resp.StatusCode, len(body))
	}
}

func TestOtherRoutes(t *testing.T) {
	addr := newTestServer(t, Config{})

	cases := []struct {
		method, target string
		status         int
		allow          string
	}{
		{"GET", "/", 404, ""},
		{"GET", "/index.html", 404, ""},
		{"GET", "/_next/static/chunk.js", 404, ""},
		{"GET", "/img/og-image.png", 404, ""},
		{"GET", "/robots.txt", 404, ""},
		{"GET", "/blob.svgx", 404, ""},
		{"GET", "/blob%2Esvg", 404, ""},
		{"HEAD", "/nope", 404, ""},
		{"POST", "/blob.svg", 405, "GET, HEAD"},
		{"OPTIONS", "/blob.svg", 405, "GET, HEAD"},
		{"DELETE", "/favicon.ico", 405, "GET, HEAD"},
		{"POST", "/nope", 404, ""},
		{"GET", "/nope", 404, ""},
	}
	for _, c := range cases {
		resp, body := rawRequest(t, addr, c.method, c.target, nil)
		if resp.StatusCode != c.status {
			t.Errorf("%s %s: status %d, want %d", c.method, c.target, resp.StatusCode, c.status)
		}
		if got := resp.Header.Get("Allow"); got != c.allow {
			t.Errorf("%s %s: Allow %q, want %q", c.method, c.target, got, c.allow)
		}
		wantBody := http.StatusText(c.status)
		if c.method == "HEAD" {
			wantBody = ""
		}
		if string(body) != wantBody || resp.Header.Get("Content-Type") != "text/plain; charset=utf-8" {
			t.Errorf("%s %s: %q (%s)", c.method, c.target, body, resp.Header.Get("Content-Type"))
		}
	}
}

func TestRandomBlobs(t *testing.T) {
	addr := newTestServer(t, Config{Random: golden.LCG(1)})

	seen := map[string]bool{}
	for i := 0; i < 20; i++ {
		resp, body := rawRequest(t, addr, "GET", "/blob.svg", nil)
		if resp.StatusCode != http.StatusOK || !strings.HasPrefix(string(body), "<svg ") {
			t.Fatalf("got %d %q", resp.StatusCode, body)
		}
		path := resp.Header.Get("Blob-Path")
		if !strings.HasPrefix(path, "/blob.svg?seed=0.") || seen[path] {
			t.Fatalf("unexpected or repeated Blob-Path %q", path)
		}
		seen[path] = true
	}
}

func TestNoHostRedirect(t *testing.T) {
	addr := newTestServer(t, Config{})
	resp, body := rawRequest(t, addr, "GET", "/blob.svg?seed=1", map[string]string{"Host": "blobcdn.fly.dev"})
	if resp.StatusCode != http.StatusOK || resp.Header.Get("Location") != "" || !strings.HasPrefix(string(body), "<svg ") {
		t.Errorf("blobcdn.fly.dev: %d, Location %q", resp.StatusCode, resp.Header.Get("Location"))
	}
}

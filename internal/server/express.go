package server

import (
	"crypto/sha1"
	"encoding/base64"
	"math"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// sendText mirrors res.send(string): it fills in the charset, Content-Length
// and a weak ETag, and answers 304 when the request is fresh.
func (s *Server) sendText(x *exchange, defaultType, body string) {
	ct := x.get("Content-Type")
	if ct == "" {
		ct = defaultType
	}
	x.set("Content-Type", setCharset(ct))
	x.set("Content-Length", strconv.Itoa(len(body)))
	if x.get("ETag") == "" {
		x.set("ETag", "W/"+entityTag(body))
	}
	if s.requestFresh(x) {
		x.status = http.StatusNotModified
	}
	if x.status == http.StatusNoContent || x.status == http.StatusNotModified {
		x.del("Content-Type")
		x.del("Content-Length")
		x.del("Transfer-Encoding")
		body = ""
	}
	x.end([]byte(body))
}

// setCharset sets charset=utf-8 on a media type, like Express's setCharset.
func setCharset(ct string) string {
	mediaType, _, _ := strings.Cut(ct, ";")
	params := map[string]string{}
	var order []string
	if _, rest, ok := strings.Cut(ct, ";"); ok {
		for _, p := range strings.Split(rest, ";") {
			k, v, _ := strings.Cut(strings.TrimSpace(p), "=")
			k = strings.ToLower(k)
			if k == "" {
				continue
			}
			if _, seen := params[k]; !seen {
				order = append(order, k)
			}
			params[k] = v
		}
	}
	if _, seen := params["charset"]; !seen {
		order = append(order, "charset")
	}
	params["charset"] = "utf-8"
	out := strings.ToLower(strings.TrimSpace(mediaType))
	sort.Strings(order) // content-type's format() sorts parameters
	for _, k := range order {
		out += "; " + k + "=" + params[k]
	}
	return out
}

// entityTag mirrors the etag package for strings: "<len hex>-<sha1 base64>".
func entityTag(body string) string {
	if body == "" {
		return `"0-2jmj7l5rSw0yVb/vlWAYkK/YBwk"`
	}
	sum := sha1.Sum([]byte(body))
	hash := base64.StdEncoding.EncodeToString(sum[:])[:27]
	return `"` + strconv.FormatInt(int64(len(body)), 16) + "-" + hash + `"`
}

// requestFresh mirrors req.fresh.
func (s *Server) requestFresh(x *exchange) bool {
	if x.r.Method != http.MethodGet && x.r.Method != http.MethodHead {
		return false
	}
	if (x.status >= 200 && x.status < 300) || x.status == http.StatusNotModified {
		return fresh(x.r, x.get("ETag"), x.get("Last-Modified"))
	}
	return false
}

var noCacheRegexp = regexp.MustCompile(`(?:^|,)\s*?no-cache\s*?(?:,|$)`)

// fresh is the fresh package: is the client's cached copy still valid?
func fresh(r *http.Request, etag, lastModified string) bool {
	modifiedSince := reqHeader(r, "If-Modified-Since")
	noneMatch := reqHeader(r, "If-None-Match")
	if modifiedSince == "" && noneMatch == "" {
		return false
	}
	if cc := reqHeader(r, "Cache-Control"); cc != "" && noCacheRegexp.MatchString(cc) {
		return false
	}
	if noneMatch != "" && noneMatch != "*" {
		if etag == "" {
			return false
		}
		stale := true
		for _, match := range parseTokenList(noneMatch) {
			if match == etag || match == "W/"+etag || "W/"+match == etag {
				stale = false
				break
			}
		}
		if stale {
			return false
		}
	}
	if modifiedSince != "" {
		if lastModified == "" || !(parseHTTPDate(lastModified) <= parseHTTPDate(modifiedSince)) {
			return false
		}
	}
	return true
}

func parseTokenList(str string) []string {
	var list []string
	start, end := 0, 0
	for i := 0; i < len(str); i++ {
		switch str[i] {
		case ' ':
			if start == end {
				start = i + 1
				end = start
			}
		case ',':
			list = append(list, str[start:end])
			start = i + 1
			end = start
		default:
			end = i + 1
		}
	}
	return append(list, str[start:end])
}

// parseHTTPDate mirrors Date.parse for HTTP dates, returning NaN when the
// value cannot be parsed.
func parseHTTPDate(s string) float64 {
	if s == "" {
		return math.NaN()
	}
	t, err := http.ParseTime(strings.TrimSpace(s))
	if err != nil {
		return math.NaN()
	}
	return float64(t.UnixMilli())
}

// singleValueHeaders are the request headers Node keeps only the first value
// of; every other repeated header is joined with ", ".
var singleValueHeaders = map[string]bool{
	"Authorization": true, "Content-Length": true, "Content-Type": true,
	"If-Modified-Since": true, "If-Unmodified-Since": true, "Referer": true,
	"User-Agent": true,
}

func reqHeader(r *http.Request, name string) string {
	values := r.Header.Values(name)
	if len(values) == 0 {
		return ""
	}
	if singleValueHeaders[name] {
		return values[0]
	}
	return strings.Join(values, ", ")
}

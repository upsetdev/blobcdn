package server

import (
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/upsetdev/blobcdn/internal/blobs"
	"github.com/upsetdev/blobcdn/internal/js"
	"github.com/upsetdev/blobcdn/internal/randomcolor"
)

var digitsRegexp = regexp.MustCompile(`[0-9]+`)

// getInt mirrors the original validator: undefined (ok == false) unless the
// value contains a digit, in which case parseInt decides (possibly NaN).
func getInt(q *js.Object, key string) (float64, bool) {
	v, _ := q.Get(key)
	s := js.ToString(v)
	if !digitsRegexp.MatchString(s) {
		return 0, false
	}
	return js.ParseInt(s), true
}

func intOr(q *js.Object, key string, def float64) float64 {
	if v, ok := getInt(q, key); ok {
		return v
	}
	return def
}

// blob serves GET /blob.svg.
func (s *Server) blob(x *exchange) {
	query := js.ParseQuery(x.query)
	color := randomcolor.Generate(s.cfg.Random)
	random := s.cfg.Random()

	seed := js.FormatNumber(random)
	seedValue, hasSeed := query.Get("seed")
	if hasSeed {
		seed = js.ToString(seedValue)
	}
	extraPoints := intOr(query, "extraPoints", 4)
	randomness := intOr(query, "randomness", 6)
	size := intOr(query, "size", 256)
	fill := color
	if v, _ := query.Get("fill"); js.Truthy(v) {
		fill = "#" + js.ToString(v)
	}
	stroke := "none"
	if v, _ := query.Get("stroke"); js.Truthy(v) {
		stroke = "#" + js.ToString(v)
	}
	strokeWidth := intOr(query, "strokeWidth", 0)

	err := s.writeBlob(x, hasSeed, seedValue, blobs.Options{
		Seed:        seed,
		ExtraPoints: extraPoints,
		Randomness:  randomness,
		Size:        size,
	}, blobs.SVGOptions{
		Fill:        fill,
		Stroke:      stroke,
		StrokeWidth: strokeWidth,
	})
	if err != nil {
		s.cfg.Logger.Print(err)
		x.status = http.StatusInternalServerError
		x.set("Content-Type", "text/plain; charset=utf-8")
		s.sendText(x, "", "Failed to generate a blob SVG image.")
	}
}

func (s *Server) writeBlob(x *exchange, hasSeed bool, seedValue js.Value, o blobs.Options, so blobs.SVGOptions) error {
	if _, isString := seedValue.(string); hasSeed && !isString {
		return blobs.ErrSeedType
	}
	blob, err := blobs.SVG(o, so)
	if err != nil {
		return err
	}

	// Headers are set one by one, like the Express chain: when one holds an
	// invalid character the ones before it stay on the 500 response.
	x.set("Content-Disposition", `filename="blob.svg"`)
	x.set("Content-Type", "image/svg+xml")
	x.set("Cache-Control", "public, max-age=0, must-revalidate")
	x.set("ETag", entityTag(blob))

	version := "1.0-dev"
	if s.cfg.PopID != "" {
		version = s.cfg.Hostname + "-" + s.cfg.PopID
	}
	if err := s.setChecked(x, "Blob-Version", version); err != nil {
		return err
	}
	num := js.FormatNumber
	blobPath := "/blob.svg?seed=" + o.Seed +
		"&extraPoints=" + num(o.ExtraPoints) +
		"&randomness=" + num(o.Randomness) +
		"&size=" + num(o.Size) +
		"&fill=" + strings.Replace(so.Fill, "#", "", 1) +
		"&stroke=" + strings.Replace(so.Stroke, "#", "", 1) +
		"&strokeWidth=" + num(so.StrokeWidth)
	if err := s.setChecked(x, "Blob-Path", blobPath); err != nil {
		return err
	}

	s.sendText(x, "", blob)
	return nil
}

// setChecked mirrors Node's res.setHeader validation: values may only hold
// tab, printable ASCII and U+0080–U+00FF, which go out as single Latin-1
// bytes.
func (s *Server) setChecked(x *exchange, name, value string) error {
	b := make([]byte, 0, len(value))
	for _, r := range value {
		if r != '\t' && (r < 0x20 || r == 0x7f || r > 0xff) {
			return errors.New(`Invalid character in header content [` + strconv.Quote(name) + `]`)
		}
		b = append(b, byte(r))
	}
	x.set(name, string(b))
	return nil
}

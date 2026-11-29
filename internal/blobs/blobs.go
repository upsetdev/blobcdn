// Package blobs is a port of the parts of the blobs npm package (v2.3.0-beta.2,
// "blobs/v2") used by BlobCDN: seeded blob generation and SVG rendering.
//
// Output is byte-for-byte identical to the JavaScript library running on Bun
// in Alpine Linux: trig goes through musl ports, numbers are formatted like
// JavaScript, and products feeding additions are explicitly rounded so the
// compiler cannot fuse them into FMA instructions.
package blobs

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"unicode/utf16"

	"github.com/upsetdev/blobcdn/internal/js"
	"github.com/upsetdev/blobcdn/internal/libm"
)

// Options mirrors BlobOptions.
type Options struct {
	Seed        string
	ExtraPoints float64
	Randomness  float64
	Size        float64
}

// SVGOptions mirrors SvgOptions (every field is always provided by BlobCDN).
type SVGOptions struct {
	Fill        string
	Stroke      string
	StrokeWidth float64
}

type handle struct{ angle, length float64 }

type point struct {
	x, y                float64
	handleIn, handleOut handle
}

type coord struct{ x, y float64 }

// SVG renders a blob, like blobs2.svg(blobOptions, svgOptions).
func SVG(o Options, s SVGOptions) (string, error) {
	if err := checkOptions(o, s); err != nil {
		return "", err
	}
	path := renderPath(genFromOptions(o))
	size := js.FormatNumber(math.Floor(o.Size))
	return `<svg width="` + size + `" height="` + size + `" viewBox="0 0 ` + size + ` ` + size + `" xmlns="http://www.w3.org/2000/svg">
    <path stroke="` + s.Stroke + `" stroke-width="` + js.FormatNumber(s.StrokeWidth) + `" fill="` + s.Fill + `" d="` + path + `"/>
</svg>`, nil
}

// checkOptions mirrors checkBlobOptions and checkSvgOptions for the numeric
// fields; string types are guaranteed by the Go signature.
func checkOptions(o Options, s SVGOptions) error {
	checks := []struct {
		name  string
		value float64
		min   bool
	}{
		{"blobOptions.extraPoints", o.ExtraPoints, true},
		{"blobOptions.randomness", o.Randomness, true},
		{"blobOptions.size", o.Size, true},
		{"svgOptions.strokeWidth", s.StrokeWidth, false},
	}
	for _, c := range checks {
		if math.IsNaN(c.value) {
			return fmt.Errorf(`(blobs2): "%s" should have type "number" but was "NaN".`, c.name)
		}
		if c.min && c.value < 0 {
			return fmt.Errorf(`(blobs2): %s is invalid "%s".`, c.name, js.FormatNumber(c.value))
		}
	}
	return nil
}

// ErrSeedType is the error blobs2 raises when the seed is not a string or
// number (for example an array produced by a repeated query parameter).
var ErrSeedType = errors.New(`(blobs2): "blobOptions.seed" should have type "string|number" but was "object".`)

func genFromOptions(o Options) []point {
	rgen := rand(o.Seed)

	// Scale of random movement increases as randomness approaches infinity.
	rangeStart := 1 / (1 + o.Randomness/10)

	points := genBlob(3+o.ExtraPoints, func() float64 {
		return (rangeStart + float64(rgen()*(1-rangeStart))) / 2
	})

	for i := range points {
		p := &points[i]
		p.x *= o.Size
		p.y *= o.Size
		p.handleIn.length *= o.Size
		p.handleOut.length *= o.Size
	}
	return points
}

func genBlob(pointCount float64, offset func() float64) []point {
	return smoothBlob(genBlobygon(pointCount, offset))
}

func genBlobygon(pointCount float64, offset func() float64) []point {
	angle := (math.Pi * 2) / pointCount
	var points []point
	for i := 0.0; i < pointCount; i++ {
		randPointOffset := offset()
		pointX := libm.Sin(float64(i * angle))
		pointY := libm.Cos(float64(i * angle))
		points = append(points, point{
			x: 0.5 + float64(pointX*randPointOffset),
			y: 0.5 + float64(pointY*randPointOffset),
		})
	}
	return points
}

func smoothBlob(blobygon []point) []point {
	// https://math.stackexchange.com/a/873589/235756
	angle := (math.Pi * 2) / float64(len(blobygon))
	strength := float64((4.0/3.0)*libm.Tan(angle/4)) / libm.Sin(angle/2) / 2
	return smooth(blobygon, strength)
}

// smooth replaces the handles of every point so the path flows smoothly.
func smooth(points []point, strength float64) []point {
	out := make([]point, len(points))
	n := len(points)
	for i, curr := range points {
		prev := points[mod(i-1, n)]
		next := points[mod(i+1, n)]
		angle := angleOf(coord{prev.x, prev.y}, coord{next.x, next.y})
		out[i] = point{
			x: curr.x,
			y: curr.y,
			handleIn: handle{
				angle:  angle + math.Pi,
				length: float64(strength * distance(coord{curr.x, curr.y}, coord{prev.x, prev.y})),
			},
			handleOut: handle{
				angle:  angle,
				length: float64(strength * distance(coord{curr.x, curr.y}, coord{next.x, next.y})),
			},
		}
	}
	return out
}

func mod(a, n int) int { return ((a % n) + n) % n }

func angleOf(a, b coord) float64 {
	dx := b.x - a.x
	dy := -b.y + a.y
	angle := libm.Atan2(dy, dx)
	if angle < 0 {
		return math.Abs(angle)
	}
	return 2*math.Pi - angle
}

func distance(a, b coord) float64 {
	dx, dy := a.x-b.x, a.y-b.y
	return math.Sqrt(float64(dx*dx) + float64(dy*dy))
}

func expandHandle(p point, h handle) coord {
	return coord{
		x: p.x + float64(h.length*libm.Cos(h.angle)),
		y: p.y + float64(h.length*libm.Sin(h.angle)),
	}
}

func renderPath(points []point) string {
	var b strings.Builder
	num := js.FormatNumber
	b.WriteString("M" + num(points[0].x) + "," + num(points[0].y))
	for i, curr := range points {
		next := points[mod(i+1, len(points))]
		cc := expandHandle(curr, curr.handleOut)
		nc := expandHandle(next, next.handleIn)
		b.WriteString("C" + num(cc.x) + "," + num(cc.y) + "," + num(nc.x) + "," + num(nc.y) + "," + num(next.x) + "," + num(next.y))
	}
	return b.String()
}

// rand is the library's seeded generator: xfnv1a hashing the seed's UTF-16
// code units into four sfc32 state words.
func rand(seed string) func() float64 {
	h := uint32(2166136261)
	for _, c := range utf16.Encode([]rune(seed)) {
		h = (h ^ uint32(c)) * 16777619
	}
	next := func() uint32 {
		h += h << 13
		h ^= h >> 7
		h += h << 3
		h ^= h >> 17
		h += h << 5
		return h
	}
	a, b, c, d := next(), next(), next(), next()
	return func() float64 {
		t := a + b
		a = b ^ (b >> 9)
		b = c + (c << 3)
		c = (c << 21) | (c >> 11)
		d++
		t += d
		c += t
		return float64(t) / 4294967296
	}
}

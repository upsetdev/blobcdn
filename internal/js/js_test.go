package js

import (
	"math"
	"strconv"
	"testing"

	"github.com/upsetdev/blobcdn/internal/golden"
)

type units struct {
	Formatted []struct{ Bits, Str string }
	ParseInts []struct {
		In   string
		Bits string
	}
	Decodes []struct {
		In  string
		OK  bool
		Out string
	}
	Encodes []struct{ In, Out string }
	Queries []struct {
		In     string
		Values map[string]struct{ Type, Str string }
	}
}

func load(t *testing.T) units {
	var u units
	golden.Load(t, "units.json", &u)
	return u
}

func fromBits(t *testing.T, s string) float64 {
	v, err := strconv.ParseUint(s, 16, 64)
	if err != nil {
		t.Fatal(err)
	}
	return math.Float64frombits(v)
}

func TestFormatNumber(t *testing.T) {
	for _, c := range load(t).Formatted {
		f := fromBits(t, c.Bits)
		if got := FormatNumber(f); got != c.Str {
			t.Errorf("FormatNumber(%v) = %q, want %q", f, got, c.Str)
		}
	}
}

func TestParseInt(t *testing.T) {
	for _, c := range load(t).ParseInts {
		want := fromBits(t, c.Bits)
		got := ParseInt(c.In)
		if math.Float64bits(got) != math.Float64bits(want) && !(math.IsNaN(got) && math.IsNaN(want)) {
			t.Errorf("ParseInt(%q) = %v, want %v", c.In, got, want)
		}
	}
}

func TestDecodeURIComponent(t *testing.T) {
	for _, c := range load(t).Decodes {
		got, ok := DecodeURIComponent(c.In)
		if ok != c.OK || (ok && got != c.Out) {
			t.Errorf("DecodeURIComponent(%q) = %q, %v; want %q, %v", c.In, got, ok, c.Out, c.OK)
		}
	}
}

func TestEncodeURL(t *testing.T) {
	for _, c := range load(t).Encodes {
		if got := EncodeURL(c.In); got != c.Out {
			t.Errorf("EncodeURL(%q) = %q, want %q", c.In, got, c.Out)
		}
	}
}

func TestParseQuery(t *testing.T) {
	for _, c := range load(t).Queries {
		q := ParseQuery(c.In)
		for key, want := range c.Values {
			v, ok := q.Get(key)
			typ := "undefined"
			if ok {
				switch v.(type) {
				case string:
					typ = "string"
				case *Array:
					typ = "array"
				default:
					typ = "object"
				}
			}
			short := c.In
			if len(short) > 60 {
				short = short[:60] + "…"
			}
			if typ != want.Type {
				t.Errorf("ParseQuery(%q)[%q] is %s, want %s", short, key, typ, want.Type)
				continue
			}
			if ok && ToString(v) != want.Str {
				t.Errorf("String(ParseQuery(%q)[%q]) = %q, want %q", short, key, ToString(v), want.Str)
			}
		}
	}
}

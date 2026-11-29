package blobs

import (
	"strconv"
	"testing"

	"github.com/upsetdev/blobcdn/internal/golden"
)

func TestSVGMatchesBlobs2(t *testing.T) {
	var u struct {
		Blobs []struct {
			Seed        string
			ExtraPoints float64
			Randomness  string
			Size        string
			Fill        string
			Stroke      string
			StrokeWidth float64
			SVG         string
		}
	}
	golden.Load(t, "units.json", &u)

	for _, c := range u.Blobs {
		size, _ := strconv.ParseFloat(c.Size, 64)
		randomness, _ := strconv.ParseFloat(c.Randomness, 64)
		got, err := SVG(
			Options{Seed: c.Seed, ExtraPoints: c.ExtraPoints, Randomness: randomness, Size: size},
			SVGOptions{Fill: c.Fill, Stroke: c.Stroke, StrokeWidth: c.StrokeWidth},
		)
		if err != nil {
			t.Errorf("seed %q: %v", c.Seed, err)
			continue
		}
		if got != c.SVG {
			t.Errorf("seed %q extraPoints %v randomness %v size %v:\n got: %s\nwant: %s", c.Seed, c.ExtraPoints, randomness, size, got, c.SVG)
		}
	}
}

func TestSVGRejectsInvalidOptions(t *testing.T) {
	cases := []Options{
		{Seed: "a", ExtraPoints: -1, Randomness: 6, Size: 256},
		{Seed: "a", ExtraPoints: 4, Randomness: -1, Size: 256},
		{Seed: "a", ExtraPoints: 4, Randomness: 6, Size: -1},
	}
	for _, o := range cases {
		if _, err := SVG(o, SVGOptions{Fill: "#fff", Stroke: "none"}); err == nil {
			t.Errorf("SVG(%+v) succeeded, want error", o)
		}
	}
}

// Package randomcolor is a port of randomColor() (randomcolor npm package
// v0.6.2) called without options: an attractive random hex color.
package randomcolor

import (
	"fmt"
	"math"
)

type colorInfo struct {
	hueMin, hueMax  float64
	lowerBounds     [][2]float64
	saturationRange [2]float64
}

func define(hueMin, hueMax float64, lowerBounds [][2]float64) colorInfo {
	return colorInfo{
		hueMin:          hueMin,
		hueMax:          hueMax,
		lowerBounds:     lowerBounds,
		saturationRange: [2]float64{lowerBounds[0][0], lowerBounds[len(lowerBounds)-1][0]},
	}
}

// The color dictionary in definition order ("monochrome" has no hue range and
// is never matched by hue, so it is left out).
var dictionary = []colorInfo{
	define(-26, 18, [][2]float64{{20, 100}, {30, 92}, {40, 89}, {50, 85}, {60, 78}, {70, 70}, {80, 60}, {90, 55}, {100, 50}}),  // red
	define(18, 46, [][2]float64{{20, 100}, {30, 93}, {40, 88}, {50, 86}, {60, 85}, {70, 70}, {100, 70}}),                       // orange
	define(46, 62, [][2]float64{{25, 100}, {40, 94}, {50, 89}, {60, 86}, {70, 84}, {80, 82}, {90, 80}, {100, 75}}),             // yellow
	define(62, 178, [][2]float64{{30, 100}, {40, 90}, {50, 85}, {60, 81}, {70, 74}, {80, 64}, {90, 50}, {100, 40}}),            // green
	define(178, 257, [][2]float64{{20, 100}, {30, 86}, {40, 80}, {50, 74}, {60, 60}, {70, 52}, {80, 44}, {90, 39}, {100, 35}}), // blue
	define(257, 282, [][2]float64{{20, 100}, {30, 87}, {40, 79}, {50, 70}, {60, 65}, {70, 59}, {80, 52}, {90, 45}, {100, 42}}), // purple
	define(282, 334, [][2]float64{{20, 100}, {30, 90}, {40, 86}, {60, 84}, {80, 80}, {90, 75}, {100, 73}}),                     // pink
}

const goldenRatio = 0.618033988749895

// Generate returns a color like randomColor(), drawing exactly three values
// from random (a stand-in for Math.random).
func Generate(random func() float64) string {
	within := func(min, max float64) float64 {
		r := random()
		r += goldenRatio
		r = math.Mod(r, 1)
		return math.Floor(min + float64(r*(max+1-min)))
	}

	h := within(0, 360)
	sat := getColorInfo(h).saturationRange
	s := within(sat[0], sat[1])
	b := within(minimumBrightness(h, s), 100)
	return hsvToHex(h, s, b)
}

func getColorInfo(hue float64) colorInfo {
	// Maps red colors to make picking hue easier
	if hue >= 334 && hue <= 360 {
		hue -= 360
	}
	for _, c := range dictionary {
		if hue >= c.hueMin && hue <= c.hueMax {
			return c
		}
	}
	panic(fmt.Sprintf("randomcolor: no color for hue %v", hue))
}

func minimumBrightness(h, s float64) float64 {
	lowerBounds := getColorInfo(h).lowerBounds
	for i := 0; i < len(lowerBounds)-1; i++ {
		s1, v1 := lowerBounds[i][0], lowerBounds[i][1]
		s2, v2 := lowerBounds[i+1][0], lowerBounds[i+1][1]
		if s >= s1 && s <= s2 {
			m := (v2 - v1) / (s2 - s1)
			b := v1 - float64(m*s1)
			return float64(m*s) + b
		}
	}
	return 0
}

func hsvToHex(hue, sat, val float64) string {
	// this doesn't work for the values of 0 and 360
	// here's the hacky fix
	h := hue
	if h == 0 {
		h = 1
	}
	if h == 360 {
		h = 359
	}

	// Rebase the h,s,v values
	h = h / 360
	s := sat / 100
	v := val / 100

	hi := math.Floor(h * 6)
	f := float64(h*6) - hi
	p := v * (1 - s)
	q := v * (1 - float64(f*s))
	t := v * (1 - float64((1-f)*s))
	r, g, b := 256.0, 256.0, 256.0

	switch hi {
	case 0:
		r, g, b = v, t, p
	case 1:
		r, g, b = q, v, p
	case 2:
		r, g, b = p, v, t
	case 3:
		r, g, b = p, q, v
	case 4:
		r, g, b = t, p, v
	case 5:
		r, g, b = v, p, q
	}

	return fmt.Sprintf("#%02x%02x%02x", int(math.Floor(r*255)), int(math.Floor(g*255)), int(math.Floor(b*255)))
}

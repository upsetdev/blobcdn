package randomcolor

import (
	"testing"

	"github.com/upsetdev/blobcdn/internal/golden"
)

func TestGenerateMatchesRandomColor(t *testing.T) {
	var u struct {
		Randoms []float64
		Colors  []string
	}
	golden.Load(t, "units.json", &u)

	i := 0
	random := func() float64 {
		r := u.Randoms[i]
		i++
		return r
	}
	for n, want := range u.Colors {
		if got := Generate(random); got != want {
			t.Errorf("color %d = %s, want %s", n, got, want)
		}
	}
	if i != len(u.Randoms) {
		t.Errorf("consumed %d random numbers, want %d", i, len(u.Randoms))
	}
}

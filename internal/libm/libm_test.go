package libm

import (
	"bufio"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/upsetdev/blobcdn/internal/golden"
)

func bits(t *testing.T, s string) float64 {
	v, err := strconv.ParseUint(s, 16, 64)
	if err != nil {
		t.Fatal(err)
	}
	return math.Float64frombits(v)
}

func same(a, b float64) bool {
	return math.Float64bits(a) == math.Float64bits(b) || (math.IsNaN(a) && math.IsNaN(b))
}

// TestMatchesMusl compares against Math.sin/cos/tan/atan2 from Bun on musl.
func TestMatchesMusl(t *testing.T) {
	f, err := os.Open(filepath.Join(golden.Dir(), "libm.txt"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	n := 0
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		x, y := bits(t, fields[0]), bits(t, fields[1])
		checks := []struct {
			name      string
			got, want float64
		}{
			{"Sin", Sin(x), bits(t, fields[2])},
			{"Cos", Cos(x), bits(t, fields[3])},
			{"Tan", Tan(x), bits(t, fields[4])},
			{"Atan2", Atan2(y, x), bits(t, fields[5])},
		}
		for _, c := range checks {
			if !same(c.got, c.want) {
				t.Errorf("%s(x=%v, y=%v) = %v, want %v", c.name, x, y, c.got, c.want)
			}
		}
		n++
	}
	if n < 1000 {
		t.Fatalf("only %d vectors read", n)
	}
}

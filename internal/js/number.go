// Package js reproduces the bits of JavaScript semantics the original
// Express/Bun service relied on, so the Go port produces identical output.
package js

import (
	"math"
	"strconv"
	"strings"
	"unicode"
)

// FormatNumber converts f to a string exactly like JavaScript's
// Number.prototype.toString() (ECMAScript Number::toString with radix 10).
func FormatNumber(f float64) string {
	switch {
	case math.IsNaN(f):
		return "NaN"
	case f == 0:
		return "0" // also covers -0
	case math.IsInf(f, 1):
		return "Infinity"
	case math.IsInf(f, -1):
		return "-Infinity"
	case f < 0:
		return "-" + FormatNumber(-f)
	}

	// Shortest round-tripping digits, as "d.ddde±x".
	e := strconv.FormatFloat(f, 'e', -1, 64)
	mant, exp, _ := strings.Cut(e, "e")
	digits := strings.Replace(mant, ".", "", 1)
	x, _ := strconv.Atoi(exp)
	k := len(digits)
	n := x + 1 // f = 0.digits * 10^n

	switch {
	case k <= n && n <= 21:
		return digits + strings.Repeat("0", n-k)
	case 0 < n && n <= 21:
		return digits[:n] + "." + digits[n:]
	case -6 < n && n <= 0:
		return "0." + strings.Repeat("0", -n) + digits
	}

	sign := "+"
	if n-1 < 0 {
		sign = "-"
	}
	exponent := "e" + sign + strconv.Itoa(abs(n-1))
	if k == 1 {
		return digits + exponent
	}
	return digits[:1] + "." + digits[1:] + exponent
}

func abs(i int) int {
	if i < 0 {
		return -i
	}
	return i
}

// ParseInt behaves like JavaScript's parseInt(s, 10). It returns NaN when s
// has no leading decimal digits.
func ParseInt(s string) float64 {
	s = strings.TrimLeftFunc(s, isJSWhiteSpace)
	negative := false
	if s != "" && (s[0] == '-' || s[0] == '+') {
		negative = s[0] == '-'
		s = s[1:]
	}
	end := 0
	for end < len(s) && s[end] >= '0' && s[end] <= '9' {
		end++
	}
	if end == 0 {
		return math.NaN()
	}
	// ParseFloat rounds correctly, as JavaScriptCore does for long inputs, and
	// yields +Inf once the digits overflow.
	v, _ := strconv.ParseFloat(s[:end], 64)
	if negative {
		return -v
	}
	return v
}

// isJSWhiteSpace reports whether r is in ECMAScript's StrWhiteSpaceChar set.
func isJSWhiteSpace(r rune) bool {
	switch r {
	case '\t', '\n', '\v', '\f', '\r', ' ', '\u00a0', '\u2028', '\u2029', '\ufeff':
		return true
	}
	return unicode.Is(unicode.Zs, r)
}

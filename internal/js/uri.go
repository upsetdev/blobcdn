package js

import (
	"strings"
	"unicode/utf8"
)

// DecodeURIComponent behaves like JavaScript's decodeURIComponent. The bool
// is false where JavaScript would throw a URIError.
func DecodeURIComponent(s string) (string, bool) {
	if !strings.Contains(s, "%") {
		return s, true
	}
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); {
		if s[i] != '%' {
			b.WriteByte(s[i])
			i++
			continue
		}
		lead, ok := hexByte(s, i)
		if !ok {
			return "", false
		}
		i += 3
		if lead < 0x80 {
			b.WriteByte(lead)
			continue
		}

		var n int
		switch {
		case lead&0xe0 == 0xc0:
			n = 2
		case lead&0xf0 == 0xe0:
			n = 3
		case lead&0xf8 == 0xf0:
			n = 4
		default:
			return "", false
		}
		seq := []byte{lead}
		for j := 1; j < n; j++ {
			if i >= len(s) || s[i] != '%' {
				return "", false
			}
			c, ok := hexByte(s, i)
			if !ok || c&0xc0 != 0x80 {
				return "", false
			}
			seq = append(seq, c)
			i += 3
		}
		// utf8.Valid rejects overlong forms, surrogates and values above
		// U+10FFFF, the same sequences ECMAScript's Decode rejects.
		if !utf8.Valid(seq) {
			return "", false
		}
		b.Write(seq)
	}
	return b.String(), true
}

func hexByte(s string, i int) (byte, bool) {
	if i+2 >= len(s) {
		return 0, false
	}
	hi, ok1 := unhex(s[i+1])
	lo, ok2 := unhex(s[i+2])
	return hi<<4 | lo, ok1 && ok2
}

func unhex(c byte) (byte, bool) {
	switch {
	case '0' <= c && c <= '9':
		return c - '0', true
	case 'a' <= c && c <= 'f':
		return c - 'a' + 10, true
	case 'A' <= c && c <= 'F':
		return c - 'A' + 10, true
	}
	return 0, false
}

// encodeURLSafe reports whether encodeurl leaves c untouched.
func encodeURLSafe(c byte) bool {
	return c == 0x21 || (c >= 0x23 && c <= 0x3b) || c == 0x3d ||
		(c >= 0x3f && c <= 0x5f) || (c >= 0x61 && c <= 0x7a) || c == 0x7c || c == 0x7e
}

// encodeURIKeeps reports whether JavaScript's encodeURI leaves c untouched.
func encodeURIKeeps(c byte) bool {
	return ('a' <= c && c <= 'z') || ('A' <= c && c <= 'Z') || ('0' <= c && c <= '9') ||
		strings.IndexByte(";,/?:@&=+$-_.!~*'()#", c) >= 0
}

func isHex(c byte) bool {
	_, ok := unhex(c)
	return ok
}

// EncodeURL behaves like the encodeurl npm package used by Express: it
// percent-encodes everything that is not a valid URL character, leaving
// existing well-formed %XX escapes alone.
func EncodeURL(s string) string {
	const hex = "0123456789ABCDEF"
	var b strings.Builder
	encode := func(c byte) {
		if encodeURIKeeps(c) {
			b.WriteByte(c)
			return
		}
		b.WriteByte('%')
		b.WriteByte(hex[c>>4])
		b.WriteByte(hex[c&0xf])
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '%':
			// A malformed escape is matched as "%" plus the offending
			// character(s) and the whole match goes through encodeURI.
			switch {
			case i+1 >= len(s):
				b.WriteString("%25")
			case !isHex(s[i+1]):
				b.WriteString("%25")
				encode(s[i+1])
				i++
			case i+2 >= len(s):
				b.WriteByte(c) // "%X" at the very end is not matched
			case !isHex(s[i+2]):
				b.WriteString("%25")
				encode(s[i+1])
				encode(s[i+2])
				i += 2
			default:
				b.WriteByte(c)
			}
		case encodeURLSafe(c):
			b.WriteByte(c)
		default:
			encode(c)
		}
	}
	return b.String()
}

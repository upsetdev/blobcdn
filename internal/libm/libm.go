// Package libm is a port of musl libc's sin, cos, tan and atan2.
//
// The original service runs on Bun inside an Alpine image, where Math.sin and
// friends call straight into musl. Go's math package uses different
// algorithms whose results differ in the last bit for roughly a quarter of all
// inputs, which would change the generated SVG paths and their ETags. These
// ports reproduce musl bit for bit.
//
// Every product that feeds an addition or subtraction is wrapped in an
// explicit float64 conversion. The Go spec allows fusing x*y+z into a single
// FMA instruction (and does so by default on arm64), while musl on x86-64 is
// built without FMA, so the conversions force separate rounding.
package libm

import "math"

func highWord(x float64) uint32 { return uint32(math.Float64bits(x) >> 32) }
func lowWord(x float64) uint32  { return uint32(math.Float64bits(x)) }

// horner evaluates c[0] + x*(c[1] + x*(c[2] + ...)) innermost first, rounding
// every step exactly like the nested C expression.
func horner(x float64, c ...float64) float64 {
	acc := c[len(c)-1]
	for i := len(c) - 2; i >= 0; i-- {
		acc = c[i] + float64(x*acc)
	}
	return acc
}

func clearLowWord(x float64) float64 {
	return math.Float64frombits(math.Float64bits(x) &^ 0xffffffff)
}

// Sin returns the sine of x, as computed by musl.
func Sin(x float64) float64 {
	ix := highWord(x) & 0x7fffffff

	// |x| ~< pi/4
	if ix <= 0x3fe921fb {
		if ix < 0x3e500000 { // |x| < 2**-26
			return x
		}
		return kernelSin(x, 0, false)
	}

	// sin(Inf or NaN) is NaN
	if ix >= 0x7ff00000 {
		return x - x
	}

	n, y0, y1 := remPio2(x)
	switch n & 3 {
	case 0:
		return kernelSin(y0, y1, true)
	case 1:
		return kernelCos(y0, y1)
	case 2:
		return -kernelSin(y0, y1, true)
	default:
		return -kernelCos(y0, y1)
	}
}

// Cos returns the cosine of x, as computed by musl.
func Cos(x float64) float64 {
	ix := highWord(x) & 0x7fffffff

	// |x| ~< pi/4
	if ix <= 0x3fe921fb {
		if ix < 0x3e46a09e { // |x| < 2**-27 * sqrt(2)
			return 1.0
		}
		return kernelCos(x, 0)
	}

	// cos(Inf or NaN) is NaN
	if ix >= 0x7ff00000 {
		return x - x
	}

	n, y0, y1 := remPio2(x)
	switch n & 3 {
	case 0:
		return kernelCos(y0, y1)
	case 1:
		return -kernelSin(y0, y1, true)
	case 2:
		return -kernelCos(y0, y1)
	default:
		return kernelSin(y0, y1, true)
	}
}

// Tan returns the tangent of x, as computed by musl.
func Tan(x float64) float64 {
	ix := highWord(x) & 0x7fffffff

	// |x| ~< pi/4
	if ix <= 0x3fe921fb {
		if ix < 0x3e400000 { // |x| < 2**-27
			return x
		}
		return kernelTan(x, 0, 0)
	}

	// tan(Inf or NaN) is NaN
	if ix >= 0x7ff00000 {
		return x - x
	}

	n, y0, y1 := remPio2(x)
	return kernelTan(y0, y1, n&1)
}

var (
	s1 = -1.66666666666666324348e-01 // 0xBFC55555, 0x55555549
	s2 = 8.33333333332248946124e-03  // 0x3F811111, 0x1110F8A6
	s3 = -1.98412698298579493134e-04 // 0xBF2A01A0, 0x19C161D5
	s4 = 2.75573137070700676789e-06  // 0x3EC71DE3, 0x57B1FE7D
	s5 = -2.50507602534068634195e-08 // 0xBE5AE5E6, 0x8A2B9CEB
	s6 = 1.58969099521155010221e-10  // 0x3DE5D93A, 0x5ACFD57C
)

// kernelSin is musl's __sin: sine on ~[-pi/4, pi/4], y is the tail of x.
func kernelSin(x, y float64, hasTail bool) float64 {
	z := float64(x * x)
	w := float64(z * z)
	r := s2 + float64(z*(s3+float64(z*s4))) + float64(float64(z*w)*(s5+float64(z*s6)))
	v := float64(z * x)
	if !hasTail {
		return x + float64(v*(s1+float64(z*r)))
	}
	return x - ((float64(z*(float64(0.5*y)-float64(v*r))) - y) - float64(v*s1))
}

var (
	c1 = 4.16666666666666019037e-02  // 0x3FA55555, 0x5555554C
	c2 = -1.38888888888741095749e-03 // 0xBF56C16C, 0x16C15177
	c3 = 2.48015872894767294178e-05  // 0x3EFA01A0, 0x19CB1590
	c4 = -2.75573143513906633035e-07 // 0xBE927E4F, 0x809C52AD
	c5 = 2.08757232129817482790e-09  // 0x3E21EE9E, 0xBDB4B1C4
	c6 = -1.13596475577881948265e-11 // 0xBDA8FAE9, 0xBE8838D4
)

// kernelCos is musl's __cos: cosine on [-pi/4, pi/4], y is the tail of x.
func kernelCos(x, y float64) float64 {
	z := float64(x * x)
	w := float64(z * z)
	r := float64(z*(c1+float64(z*(c2+float64(z*c3))))) + float64(float64(w*w)*(c4+float64(z*(c5+float64(z*c6)))))
	hz := float64(0.5 * z)
	w = 1.0 - hz
	return w + (((1.0 - w) - hz) + (float64(z*r) - float64(x*y)))
}

var (
	t = [...]float64{
		3.33333333333334091986e-01,  // 3FD55555, 55555563
		1.33333333333201242699e-01,  // 3FC11111, 1110FE7A
		5.39682539762260521377e-02,  // 3FABA1BA, 1BB341FE
		2.18694882948595424599e-02,  // 3F9664F4, 8406D637
		8.86323982359930005737e-03,  // 3F8226E3, E96E8493
		3.59207910759131235356e-03,  // 3F6D6D22, C9560328
		1.45620945432529025516e-03,  // 3F57DBC8, FEE08315
		5.88041240820264096874e-04,  // 3F4344D8, F2F26501
		2.46463134818469906812e-04,  // 3F3026F7, 1A8D1068
		7.81794442939557092300e-05,  // 3F147E88, A03792A6
		7.14072491382608190305e-05,  // 3F12B80F, 32F0A7E9
		-1.85586374855275456654e-05, // BEF375CB, DB605373
		2.59073051863633712884e-05,  // 3EFB2A70, 74BF7AD4
	}
	pio4   = 7.85398163397448278999e-01 // 3FE921FB, 54442D18
	pio4lo = 3.06161699786838301793e-17 // 3C81A626, 33145C07
)

// kernelTan is musl's __tan: tan(x+y) on ~[-pi/4, pi/4] when odd is 0,
// -1/tan(x+y) when odd is 1.
func kernelTan(x, y float64, odd int) float64 {
	hx := highWord(x)
	big := hx&0x7fffffff >= 0x3FE59428 // |x| >= 0.6744
	negative := hx>>31 != 0
	if big {
		if negative {
			x = -x
			y = -y
		}
		x = (pio4 - x) + (pio4lo - y)
		y = 0.0
	}
	z := float64(x * x)
	w := float64(z * z)
	r := horner(w, t[1], t[3], t[5], t[7], t[9], t[11])
	v := float64(z * horner(w, t[2], t[4], t[6], t[8], t[10], t[12]))
	s := float64(z * x)
	r = y + float64(z*(float64(s*(r+v))+y)) + float64(s*t[0])
	w = x + r
	if big {
		s = float64(1 - 2*odd)
		v = s - float64(2.0*(x+(r-float64(w*w)/(w+s))))
		if negative {
			return -v
		}
		return v
	}
	if odd == 0 {
		return w
	}
	// -1.0/(x+r) has up to 2ulp error, so compute it accurately
	w0 := clearLowWord(w)
	v = r - (w0 - x) // w0+v = r+x
	a := -1.0 / w
	a0 := clearLowWord(a)
	return a0 + float64(a*(1.0+float64(a0*w0)+float64(a0*v)))
}

var (
	toint   = 1.5 / 0x1p-52
	invpio2 = 6.36619772367581382433e-01 // 0x3FE45F30, 0x6DC9C883
	pio2_1  = 1.57079632673412561417e+00 // 0x3FF921FB, 0x54400000
	pio2_1t = 6.07710050650619224932e-11 // 0x3DD0B461, 0x1A626331
	pio2_2  = 6.07710050630396597660e-11 // 0x3DD0B461, 0x1A600000
	pio2_2t = 2.02226624879595063154e-21 // 0x3BA3198A, 0x2E037073
	pio2_3  = 2.02226624871116645580e-21 // 0x3BA3198A, 0x2E000000
	pio2_3t = 8.47842766036889956997e-32 // 0x397B839A, 0x252049C1
)

// remPio2 is musl's __rem_pio2: it returns n and y0+y1 = x - n*pi/2.
// The caller handles |x| ~<= pi/4.
func remPio2(x float64) (n int, y0, y1 float64) {
	bits := math.Float64bits(x)
	negative := bits>>63 != 0
	ix := uint32(bits>>32) & 0x7fffffff

	if ix <= 0x400f6a7a { // |x| ~<= 5pi/4
		if ix&0xfffff == 0x921fb { // |x| ~= pi/2 or 2pi/2
			return remPio2Medium(x, ix)
		}
		if ix <= 0x4002d97c { // |x| ~<= 3pi/4
			return remPio2Small(x, 1, negative)
		}
		return remPio2Small(x, 2, negative)
	}
	if ix <= 0x401c463b { // |x| ~<= 9pi/4
		if ix <= 0x4015fdbc { // |x| ~<= 7pi/4
			if ix == 0x4012d97c { // |x| ~= 3pi/2
				return remPio2Medium(x, ix)
			}
			return remPio2Small(x, 3, negative)
		}
		if ix == 0x401921fb { // |x| ~= 4pi/2
			return remPio2Medium(x, ix)
		}
		return remPio2Small(x, 4, negative)
	}
	if ix < 0x413921fb { // |x| ~< 2^20*(pi/2), medium size
		return remPio2Medium(x, ix)
	}
	if ix >= 0x7ff00000 { // x is inf or NaN
		return 0, x - x, x - x
	}
	return remPio2Huge(x)
}

// remPio2Small handles |x| ~<= 9pi/4 with a single multiple k of pi/2.
func remPio2Small(x float64, k int, negative bool) (int, float64, float64) {
	f := float64(k)
	hi := float64(f * pio2_1)
	lo := float64(f * pio2_1t)
	if !negative {
		z := x - hi // one round good to 85 bits
		y0 := z - lo
		return k, y0, (z - y0) - lo
	}
	z := x + hi
	y0 := z + lo
	return -k, y0, (z - y0) + lo
}

func remPio2Medium(x float64, ix uint32) (int, float64, float64) {
	// rint(x/(pi/2))
	fn := (float64(x*invpio2) + toint) - toint
	n := int(int32(fn))
	r := x - float64(fn*pio2_1)
	w := float64(fn * pio2_1t) // 1st round, good to 85 bits
	// Matters with directed rounding.
	if r-w < -pio4 {
		n--
		fn--
		r = x - float64(fn*pio2_1)
		w = float64(fn * pio2_1t)
	} else if r-w > pio4 {
		n++
		fn++
		r = x - float64(fn*pio2_1)
		w = float64(fn * pio2_1t)
	}
	y0 := r - w
	ey := int(math.Float64bits(y0) >> 52 & 0x7ff)
	ex := int(ix >> 20)
	if ex-ey > 16 { // 2nd round, good to 118 bits
		t := r
		w = float64(fn * pio2_2)
		r = t - w
		w = float64(fn*pio2_2t) - ((t - r) - w)
		y0 = r - w
		ey = int(math.Float64bits(y0) >> 52 & 0x7ff)
		if ex-ey > 49 { // 3rd round, good to 151 bits, covers all cases
			t = r
			w = float64(fn * pio2_3)
			r = t - w
			w = float64(fn*pio2_3t) - ((t - r) - w)
			y0 = r - w
		}
	}
	return n, y0, (r - y0) - w
}

var (
	atanhi = [...]float64{
		4.63647609000806093515e-01, // atan(0.5)hi 0x3FDDAC67, 0x0561BB4F
		7.85398163397448278999e-01, // atan(1.0)hi 0x3FE921FB, 0x54442D18
		9.82793723247329054082e-01, // atan(1.5)hi 0x3FEF730B, 0xD281F69B
		1.57079632679489655800e+00, // atan(inf)hi 0x3FF921FB, 0x54442D18
	}
	atanlo = [...]float64{
		2.26987774529616870924e-17, // atan(0.5)lo 0x3C7A2B7F, 0x222F65E2
		3.06161699786838301793e-17, // atan(1.0)lo 0x3C81A626, 0x33145C07
		1.39033110312309984516e-17, // atan(1.5)lo 0x3C700788, 0x7AF0CBBD
		6.12323399573676603587e-17, // atan(inf)lo 0x3C91A626, 0x33145C07
	}
	aT = [...]float64{
		3.33333333333329318027e-01,  // 0x3FD55555, 0x5555550D
		-1.99999999998764832476e-01, // 0xBFC99999, 0x9998EBC4
		1.42857142725034663711e-01,  // 0x3FC24924, 0x920083FF
		-1.11111104054623557880e-01, // 0xBFBC71C6, 0xFE231671
		9.09088713343650656196e-02,  // 0x3FB745CD, 0xC54C206E
		-7.69187620504482999495e-02, // 0xBFB3B0F2, 0xAF749A6D
		6.66107313738753120669e-02,  // 0x3FB10D66, 0xA0D03D51
		-5.83357013379057348645e-02, // 0xBFADDE2D, 0x52DEFD9A
		4.97687799461593236017e-02,  // 0x3FA97B4B, 0x24760DEB
		-3.65315727442169155270e-02, // 0xBFA2B444, 0x2C6A6C2F
		1.62858201153657823623e-02,  // 0x3F90AD3A, 0xE322DA11
	}
)

// Atan returns the arctangent of x, as computed by musl.
func Atan(x float64) float64 {
	ix := highWord(x)
	negative := ix>>31 != 0
	ix &= 0x7fffffff
	if ix >= 0x44100000 { // if |x| >= 2^66
		if math.IsNaN(x) {
			return x
		}
		z := atanhi[3] + 0x1p-120
		if negative {
			return -z
		}
		return z
	}
	id := -1
	if ix < 0x3fdc0000 { // |x| < 0.4375
		if ix < 0x3e400000 { // |x| < 2^-27
			return x
		}
	} else {
		x = math.Abs(x)
		if ix < 0x3ff30000 { // |x| < 1.1875
			if ix < 0x3fe60000 { // 7/16 <= |x| < 11/16
				id = 0
				x = (float64(2.0*x) - 1.0) / (2.0 + x)
			} else { // 11/16 <= |x| < 19/16
				id = 1
				x = (x - 1.0) / (x + 1.0)
			}
		} else {
			if ix < 0x40038000 { // |x| < 2.4375
				id = 2
				x = (x - 1.5) / (1.0 + float64(1.5*x))
			} else { // 2.4375 <= |x| < 2^66
				id = 3
				x = -1.0 / x
			}
		}
	}
	// end of argument reduction
	z := float64(x * x)
	w := float64(z * z)
	// break sum from i=0 to 10 aT[i]z**(i+1) into odd and even poly
	sum1 := float64(z * horner(w, aT[0], aT[2], aT[4], aT[6], aT[8], aT[10]))
	sum2 := float64(w * horner(w, aT[1], aT[3], aT[5], aT[7], aT[9]))
	if id < 0 {
		return x - float64(x*(sum1+sum2))
	}
	z = atanhi[id] - ((float64(x*(sum1+sum2)) - atanlo[id]) - x)
	if negative {
		return -z
	}
	return z
}

var (
	pi   = 3.1415926535897931160e+00 // 0x400921FB, 0x54442D18
	piLo = 1.2246467991473531772e-16 // 0x3CA1A626, 0x33145C07
)

// Atan2 returns the arctangent of y/x, as computed by musl.
func Atan2(y, x float64) float64 {
	if math.IsNaN(x) || math.IsNaN(y) {
		return x + y
	}
	ix, lx := highWord(x), lowWord(x)
	iy, ly := highWord(y), lowWord(y)
	if (ix-0x3ff00000)|lx == 0 { // x = 1.0
		return Atan(y)
	}
	m := (iy>>31)&1 | (ix>>30)&2 // 2*sign(x)+sign(y)
	ix &= 0x7fffffff
	iy &= 0x7fffffff

	// when y = 0
	if iy|ly == 0 {
		switch m {
		case 0, 1:
			return y // atan(+-0,+anything)=+-0
		case 2:
			return pi // atan(+0,-anything) = pi
		default:
			return -pi // atan(-0,-anything) =-pi
		}
	}
	// when x = 0
	if ix|lx == 0 {
		if m&1 != 0 {
			return -pi / 2
		}
		return pi / 2
	}
	// when x is INF
	if ix == 0x7ff00000 {
		if iy == 0x7ff00000 {
			switch m {
			case 0:
				return pi / 4 // atan(+INF,+INF)
			case 1:
				return -pi / 4 // atan(-INF,+INF)
			case 2:
				return float64(3*pi) / 4 // atan(+INF,-INF)
			default:
				return float64(-3*pi) / 4 // atan(-INF,-INF)
			}
		}
		switch m {
		case 0:
			return 0.0 // atan(+...,+INF)
		case 1:
			return math.Copysign(0, -1) // atan(-...,+INF)
		case 2:
			return pi // atan(+...,-INF)
		default:
			return -pi // atan(-...,-INF)
		}
	}
	// |y/x| > 0x1p64
	if ix+(64<<20) < iy || iy == 0x7ff00000 {
		if m&1 != 0 {
			return -pi / 2
		}
		return pi / 2
	}

	// z = atan(|y/x|) without spurious underflow
	var z float64
	if m&2 != 0 && iy+(64<<20) < ix { // |y/x| < 0x1p-64, x<0
		z = 0
	} else {
		z = Atan(math.Abs(y / x))
	}
	switch m {
	case 0:
		return z // atan(+,+)
	case 1:
		return -z // atan(-,+)
	case 2:
		return pi - (z - piLo) // atan(+,-)
	default:
		return (z - piLo) - pi // atan(-,-)
	}
}

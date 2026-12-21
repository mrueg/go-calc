package calc

// cmappr: complex multiple approximation
//
// Approximate a number to nearest multiple of a given real number. Whether
// rounding is down, up, etc. is determined by rnd.
//
// This function is useful to round a result to the nearest epsilon:
//
//	COMPLEX *c;             (* complex number to round to nearest epsilon *)
//	NUMBER *eps;            (* epsilon rounding precision *)
//	COMPLEX *res;           (* c rounded to nearest epsilon *)
//	long rnd = 24L;         (* a common rounding mode *)
//	bool ok_to_free;        (* true ==> free c, false ==> do not free c *)
//
//	...
//
//	res = cmappr(c, eps, ok_to_free);
//
// given:
//
//	c       pointer to COMPLEX value to round
//	e       pointer to NUMBER multiple
//	rnd     rounding mode
//	cfree   true ==> free c, false ==> do not free c
//
// returns:
//
//	allocated pointer to COMPLEX multiple of e approximation of c
func cmappr(c *Complex, e *Number, rnd int, cfree bool) *Complex {
	r := comalloc()
	r.real = qmappr(c.real, e, rnd)
	r.imag = qmappr(c.imag, e, rnd)
	return r
}

// cAdd: Add two complex numbers.
func cAdd(c1 *Complex, c2 *Complex) *Complex {
	if ciszero(c1) {
		return c2
	}
	if ciszero(c2) {
		return c1
	}
	r := comalloc()
	if !qiszero(c1.real) || !qiszero(c2.real) {
		r.real = qqadd(c1.real, c2.real)
	}
	if !qiszero(c1.imag) || !qiszero(c2.imag) {
		r.imag = qqadd(c1.imag, c2.imag)
	}
	return r
}

// cSub: Subtract two complex numbers.
func cSub(c1 *Complex, c2 *Complex) *Complex {
	if c1.real == c2.real && c1.imag == c2.imag {
		return czero
	}
	if ciszero(c2) {
		return c1
	}
	r := comalloc()
	if !qiszero(c1.real) || !qiszero(c2.real) {
		r.real = qsub(c1.real, c2.real)
	}
	if !qiszero(c1.imag) || !qiszero(c2.imag) {
		r.imag = qsub(c1.imag, c2.imag)
	}
	return r
}

// cMul: Multiply two complex numbers.
// This saves one multiplication over the obvious algorithm by
// trading it for several extra additions, as follows.  Let
//
//	q1 = (a + b) * (c + d)
//	q2 = a * c
//	q3 = b * d
//
// Then (a+bi) * (c+di) = (q2 - q3) + (q1 - q2 - q3)i.
func cMul(c1 *Complex, c2 *Complex) *Complex {
	if ciszero(c1) || ciszero(c2) {
		return czero
	}
	if cisone(c1) {
		return c2
	}
	if cisone(c2) {
		return c1
	}
	if cisreal(c2) {
		return cMulq(c1, c2.real)
	}
	if cisreal(c1) {
		return cMulq(c2, c1.real)
	}
	r := comalloc()
	q2 := qqadd(c1.real, c1.imag)
	q3 := qqadd(c2.real, c2.imag)
	q1 := qmul(q2, q3)
	q2 = qmul(c1.real, c2.real)
	q3 = qmul(c1.imag, c2.imag)
	q4 := qqadd(q2, q3)
	r.real = qsub(q2, q3)
	r.imag = qsub(q1, q4)
	return r
}

// cSquare: Square a complex number.
func cSquare(c *Complex) *Complex {
	var q1 *Number
	if ciszero(c) {
		return czero
	}
	if cisrunit(c) {
		return cone
	}
	if cisiunit(c) {
		return cnegone
	}
	r := comalloc()
	if cisreal(c) {
		r.real = qsquare(c.real)
		return r
	}
	if cisimag(c) {
		q1 = qsquare(c.imag)
		r.real = qneg(q1)
		return r
	}
	q1 = qsquare(c.real)
	q2 := qsquare(c.imag)
	r.real = qsub(q1, q2)
	q1 = qmul(c.real, c.imag)
	r.imag = qscale(q1, 1)
	return r
}

// cDiv: Divide two complex numbers.
func cDiv(c1 *Complex, c2 *Complex) *Complex {
	var q1 *Number
	if ciszero(c2) {
		mathError("Division by zero")
	}
	if c1.real == c2.real && c1.imag == c2.imag {
		return cone
	}
	r := comalloc()
	if cisreal(c1) && cisreal(c2) {
		r.real = qqdiv(c1.real, c2.real)
		return r
	}
	if cisimag(c1) && cisimag(c2) {
		r.real = qqdiv(c1.imag, c2.imag)
		return r
	}
	if cisimag(c1) && cisreal(c2) {
		r.imag = qqdiv(c1.imag, c2.real)
		return r
	}
	if cisreal(c1) && cisimag(c2) {
		q1 = qqdiv(c1.real, c2.imag)
		r.imag = qneg(q1)
		return r
	}
	if cisreal(c2) {
		r.real = qqdiv(c1.real, c2.real)
		r.imag = qqdiv(c1.imag, c2.real)
		return r
	}
	q1 = qsquare(c2.real)
	q2 := qsquare(c2.imag)
	den := qqadd(q1, q2)
	q1 = qmul(c1.real, c2.real)
	q2 = qmul(c1.imag, c2.imag)
	q3 := qqadd(q1, q2)
	r.real = qqdiv(q3, den)
	q1 = qmul(c1.real, c2.imag)
	q2 = qmul(c1.imag, c2.real)
	q3 = qsub(q2, q1)
	r.imag = qqdiv(q3, den)
	return r
}

// cInv: Invert a complex number.
func cInv(c *Complex) *Complex {
	var q1 *Number
	if ciszero(c) {
		mathError("Inverting zero")
	}
	r := comalloc()
	if cisreal(c) {
		r.real = qinv(c.real)
		return r
	}
	if cisimag(c) {
		q1 = qinv(c.imag)
		r.imag = qneg(q1)
		return r
	}
	q1 = qsquare(c.real)
	q2 := qsquare(c.imag)
	den := qqadd(q1, q2)
	r.real = qqdiv(c.real, den)
	q1 = qqdiv(c.imag, den)
	r.imag = qneg(q1)
	return r
}

// cNeg: Negate a complex number.
func cNeg(c *Complex) *Complex {
	if ciszero(c) {
		return czero
	}
	r := comalloc()
	if !qiszero(c.real) {
		r.real = qneg(c.real)
	}
	if !qiszero(c.imag) {
		r.imag = qneg(c.imag)
	}
	return r
}

// cInt: Take the integer part of a complex number.
// This means take the integer part of both components.
func cInt(c *Complex) *Complex {
	if cisint(c) {
		return c
	}
	r := comalloc()
	r.real = qint(c.real)
	r.imag = qint(c.imag)
	return r
}

// cFrac: Take the fractional part of a complex number.
// This means take the fractional part of both components.
func cFrac(c *Complex) *Complex {
	if cisint(c) {
		return czero
	}
	r := comalloc()
	r.real = qfrac(c.real)
	r.imag = qfrac(c.imag)
	return r
}

// cConj: Take the conjugate of a complex number.
// This negates the complex part.
func cConj(c *Complex) *Complex {
	if cisreal(c) {
		return c
	}
	r := comalloc()
	if !qiszero(c.real) {
		r.real = c.real
	}
	r.imag = qneg(c.imag)
	return r
}

// cReal: Return the real part of a complex number.
func cReal(c *Complex) *Complex {
	if cisreal(c) {
		return c
	}
	r := comalloc()
	if !qiszero(c.real) {
		r.real = c.real
	}
	return r
}

// cToQ: convert a real part of a COMPLEX to a NUMBER
//
// given:
//
//	c       complex number for which the real part will be used
//	cfree   true ==> free c, false ==> do not free c
//
// returns:
//
//	allocated NUMBER that the equivalent of the real part of a complex number
//
// NOTE: Any imaginary part of the COMPLEX value is ignored.
//
// NOTE: To avoid a loss of value, test with cisreal(c) first:
//
//	COMPLEX *c;
//	NUMBER *q;
//	bool ok_to_free;
//
//	if (cisreal(c)) {
//	        q = c_to_q(c, ok_to_free);
//	}
func cToQ(c *Complex, cfree bool) *Number {
	r := qalloc()
	r = c.real
	return r
}

// qToC: convert a NUMBER into an allocated COMPLEX
//
// given:
//
//	q       NUMBER to be converted
//
// returns:
//
//	allocated COMPLEX number whose real part is NUMBER and imag part is 0
func qToC(q *Number) *Complex {
	res := comalloc()
	res.real = q
	return res
}

// cImag: Return the imaginary part of a complex number as a real.
func cImag(c *Complex) *Complex {
	if cisreal(c) {
		return czero
	}
	r := comalloc()
	r.real = c.imag
	return r
}

// cAddq: Add a real number to a complex number.
func cAddq(c *Complex, q *Number) *Complex {
	if qiszero(q) {
		return c
	}
	r := comalloc()
	r.real = qqadd(c.real, q)
	r.imag = c.imag
	return r
}

// cSubq: Subtract a real number from a complex number.
func cSubq(c *Complex, q *Number) *Complex {
	if qiszero(q) {
		return c
	}
	r := comalloc()
	r.real = qsub(c.real, q)
	r.imag = c.imag
	return r
}

// cShift: Shift the components of a complex number left by the specified
// number of bits.  Negative values shift to the right.
func cShift(c *Complex, n int) *Complex {
	if ciszero(c) || n == 0 {
		return c
	}
	r := comalloc()
	r.real = qshift(c.real, n)
	r.imag = qshift(c.imag, n)
	return r
}

// cScale: Scale a complex number by a power of two.
func cScale(c *Complex, n int) *Complex {
	if ciszero(c) || n == 0 {
		return c
	}
	r := comalloc()
	r.real = qscale(c.real, n)
	r.imag = qscale(c.imag, n)
	return r
}

// cMulq: Multiply a complex number by a real number.
func cMulq(c *Complex, q *Number) *Complex {
	if qiszero(q) {
		return czero
	}
	if qisone(q) {
		return c
	}
	if qisnegone(q) {
		return cNeg(c)
	}
	r := comalloc()
	r.real = qmul(c.real, q)
	r.imag = qmul(c.imag, q)
	return r
}

// cDivq: Divide a complex number by a real number.
func cDivq(c *Complex, q *Number) *Complex {
	if qiszero(q) {
		mathError("Division by zero")
	}
	if qisone(q) {
		return c
	}
	if qisnegone(q) {
		return cNeg(c)
	}
	r := comalloc()
	r.real = qqdiv(c.real, q)
	r.imag = qqdiv(c.imag, q)
	return r
}

// qqtoc: Construct a complex number given the real and imaginary components.
func qqtoc(q1 *Number, q2 *Number) *Complex {
	if qiszero(q1) && qiszero(q2) {
		return czero
	}
	r := comalloc()
	r.real = q1
	r.imag = q2
	return r
}

// cCmp: Compare two complex numbers for equality, returning false if they are equal,
// and true if they differ.
func cCmp(c1 *Complex, c2 *Complex) bool {
	i := qcmp(c1.real, c2.real)
	if !i {
		i = qcmp(c1.imag, c2.imag)
	}
	return i
}

// cRel: Compare two complex numbers and return a complex number with real and
// imaginary parts -1, 0 or 1 indicating relative values of the real and
// imaginary parts of the two numbers.
func cRel(c1 *Complex, c2 *Complex) *Complex {
	c := comalloc()
	c.real = itoq(qrel(c1.real, c2.real))
	c.imag = itoq(qrel(c1.imag, c2.imag))
	return c
}

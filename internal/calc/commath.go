package calc

// cAdd adds two complex numbers.
func cAdd(c1, c2 *Complex) *Complex {
	if ciszero(c1) {
		return c2
	}
	if ciszero(c2) {
		return c1
	}
	return &Complex{qqadd(c1.real, c2.real), qqadd(c1.imag, c2.imag)}
}

// cSub subtracts two complex numbers.
func cSub(c1, c2 *Complex) *Complex {
	if c1.real == c2.real && c1.imag == c2.imag {
		return czero
	}
	if ciszero(c2) {
		return c1
	}
	return &Complex{qsub(c1.real, c2.real), qsub(c1.imag, c2.imag)}
}

// cMul multiplies two complex numbers.
// This saves one multiplication over the obvious algorithm by
// trading it for several extra additions, as follows.  Let
//
//	q1 = (a + b) * (c + d)
//	q2 = a * c
//	q3 = b * d
//
// Then (a+bi) * (c+di) = (q2 - q3) + (q1 - q2 - q3)i.
func cMul(c1, c2 *Complex) *Complex {
	switch {
	case ciszero(c1) || ciszero(c2):
		return czero
	case cisone(c1):
		return c2
	case cisone(c2):
		return c1
	case cisreal(c2):
		return cMulq(c1, c2.real)
	case cisreal(c1):
		return cMulq(c2, c1.real)
	}
	q1 := qmul(qqadd(c1.real, c1.imag), qqadd(c2.real, c2.imag))
	q2 := qmul(c1.real, c2.real)
	q3 := qmul(c1.imag, c2.imag)
	return &Complex{qsub(q2, q3), qsub(q1, qqadd(q2, q3))}
}

// cSquare squares a complex number.
func cSquare(c *Complex) *Complex {
	switch {
	case ciszero(c):
		return czero
	case cisrunit(c):
		return cone
	case cisiunit(c):
		return cnegone
	case cisreal(c):
		return qToC(qsquare(c.real))
	case cisimag(c):
		return qToC(qneg(qsquare(c.imag)))
	}
	return &Complex{
		qsub(qsquare(c.real), qsquare(c.imag)),
		qscale(qmul(c.real, c.imag), 1),
	}
}

// cDiv divides two complex numbers.
func cDiv(c1, c2 *Complex) *Complex {
	switch {
	case ciszero(c2):
		mathError("Division by zero")
	case c1.real == c2.real && c1.imag == c2.imag:
		return cone
	case cisreal(c2):
		return &Complex{qqdiv(c1.real, c2.real), qqdiv(c1.imag, c2.real)}
	case cisimag(c2):
		return &Complex{qqdiv(c1.imag, c2.imag), qneg(qqdiv(c1.real, c2.imag))}
	}
	den := qqadd(qsquare(c2.real), qsquare(c2.imag))
	re := qqadd(qmul(c1.real, c2.real), qmul(c1.imag, c2.imag))
	im := qsub(qmul(c1.imag, c2.real), qmul(c1.real, c2.imag))
	return &Complex{qqdiv(re, den), qqdiv(im, den)}
}

// cInv inverts a complex number.
func cInv(c *Complex) *Complex {
	switch {
	case ciszero(c):
		mathError("Inverting zero")
	case cisreal(c):
		return qToC(qinv(c.real))
	case cisimag(c):
		return &Complex{qzero, qneg(qinv(c.imag))}
	}
	den := qqadd(qsquare(c.real), qsquare(c.imag))
	return &Complex{qqdiv(c.real, den), qneg(qqdiv(c.imag, den))}
}

// cNeg negates a complex number.
func cNeg(c *Complex) *Complex {
	if ciszero(c) {
		return czero
	}
	return &Complex{qneg(c.real), qneg(c.imag)}
}

// cInt takes the integer part of both components of a complex number.
func cInt(c *Complex) *Complex {
	if cisint(c) {
		return c
	}
	return &Complex{qint(c.real), qint(c.imag)}
}

// cFrac takes the fractional part of both components of a complex number.
func cFrac(c *Complex) *Complex {
	if cisint(c) {
		return czero
	}
	return &Complex{qfrac(c.real), qfrac(c.imag)}
}

// qToC converts a real number to a complex number.
func qToC(q *Number) *Complex { return &Complex{q, qzero} }

// cAddq adds a real number to a complex number.
func cAddq(c *Complex, q *Number) *Complex {
	if qiszero(q) {
		return c
	}
	return &Complex{qqadd(c.real, q), c.imag}
}

// cSubq subtracts a real number from a complex number.
func cSubq(c *Complex, q *Number) *Complex {
	if qiszero(q) {
		return c
	}
	return &Complex{qsub(c.real, q), c.imag}
}

// cShift shifts the components of a complex number left by the specified
// number of bits, or right if n is negative.
func cShift(c *Complex, n int) *Complex {
	if ciszero(c) || n == 0 {
		return c
	}
	return &Complex{qshift(c.real, n), qshift(c.imag, n)}
}

// cScale scales a complex number by a power of two.
func cScale(c *Complex, n int) *Complex {
	if ciszero(c) || n == 0 {
		return c
	}
	return &Complex{qscale(c.real, n), qscale(c.imag, n)}
}

// cMulq multiplies a complex number by a real number.
func cMulq(c *Complex, q *Number) *Complex {
	switch {
	case qiszero(q):
		return czero
	case qisone(q):
		return c
	case qisnegone(q):
		return cNeg(c)
	}
	return &Complex{qmul(c.real, q), qmul(c.imag, q)}
}

// cDivq divides a complex number by a real number.
func cDivq(c *Complex, q *Number) *Complex {
	switch {
	case qiszero(q):
		mathError("Division by zero")
	case qisone(q):
		return c
	case qisnegone(q):
		return cNeg(c)
	}
	return &Complex{qqdiv(c.real, q), qqdiv(c.imag, q)}
}

// qqtoc constructs a complex number from its real and imaginary components.
func qqtoc(q1, q2 *Number) *Complex {
	if qiszero(q1) && qiszero(q2) {
		return czero
	}
	return &Complex{q1, q2}
}

// cCmp compares two complex numbers for equality; it returns true if they
// differ.
func cCmp(c1, c2 *Complex) bool {
	return qcmp(c1.real, c2.real) || qcmp(c1.imag, c2.imag)
}

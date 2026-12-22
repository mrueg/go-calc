package calc

import (
	"cmp"
	"math/bits"
)

// cPowi raises a complex number to an integral power.
func cPowi(c *Complex, q *Number) *Complex {
	if qisfrac(q) {
		mathError("Raising number to non-integral power")
	}
	if zge31b(q.num) {
		mathError("Raising number to very large power")
	}
	power := ztolong(q.num)
	if ciszero(c) && power == 0 {
		mathError("Raising zero to zeroth power")
	}
	if power == 0 {
		return cone
	}
	res := c
	for bit := bits.Len(uint(power)) - 2; bit >= 0; bit-- {
		res = cSquare(res)
		if power>>bit&1 != 0 {
			res = cMul(res, c)
		}
	}
	if qisneg(q) {
		return cInv(res)
	}
	return res
}

// cSqrt calculates the square root of a complex number to the specified
// accuracy.  The type of rounding of each component is specified by rnd as
// for qsqrt.
func cSqrt(c *Complex, epsilon *Number, rnd int) *Complex {
	if ciszero(c) {
		return c
	}
	if cisreal(c) {
		if qisneg(c.real) {
			return &Complex{qzero, qsqrt(qneg(c.real), epsilon, rnd)}
		}
		return qToC(qsqrt(c.real, epsilon, rnd))
	}
	neg, imneg, eneg := rnd&64 != 0, qisneg(c.imag), qisneg(epsilon)

	// With c = (a + b*i) * 2 * epsilon^2 / d, the components of the result
	// are the square roots of (sqrt(a^2 + b^2) +- a) / d times epsilon.
	es := qsquare(epsilon)
	aes := qqdiv(c.real, es)
	bes := qqdiv(c.imag, es)
	g := zgcd(aes.den, bes.den)
	f := zequo(bes.den, g)
	a := zmul(aes.num, f)
	b := zmul(bes.num, zequo(aes.den, g))
	d := zshift(zmul(aes.den, f), 1)
	norm := zadd(zsquare(a), zsquare(b))
	nearest := rnd & 16
	if nearest != 0 {
		// Calculate twice the components; see qsqrt.
		norm = zshift(norm, 4)
		a = zshift(a, 2)
	}
	var abs zvalue
	s1 := zsqrt(norm, &abs, nearest)

	if s1 == 0 && rnd&32 != 0 {
		var root zvalue
		if zsqrt(zmul(zadd(abs, a), d), &root, nearest) == 0 {
			if nearest != 0 {
				d = zshift(d, 1)
			}
			num, den := zreduce(root, d)
			re := qmul(&Number{zsetsign(num, neg), den}, epsilon)
			re2 := qscale(re, 1)
			im := qqdiv(c.imag, &Number{zsetsign(re2.num, neg != imneg), re2.den})
			return &Complex{re, im}
		}
	}

	// component returns the root of z / d as a multiple of epsilon.
	component := func(z zvalue, neg bool) *Number {
		var quo, mul zvalue
		up := -1 // as in qsqrt
		if nearest != 0 {
			var twice zvalue
			s2 := zquo(z, d, &quo, halfRound(s1))
			s3 := zsqrt(quo, &twice, halfRound(cmp.Or(s1, s2)))
			mul = zshift(twice, -1)
			if zisodd(twice) {
				up = s1 + s2 + s3
			}
		} else {
			s2 := zquo(z, d, &quo, 0)
			s3 := zsqrt(quo, &mul, 0)
			if s1+s2+s3 != 0 {
				up = 0
			}
		}
		if up == 0 {
			odd := rnd&1 != 0
			if rnd&8 != 0 {
				odd = odd != zisodd(mul)
			} else {
				odd = odd != (eneg != neg)
			}
			if rnd&2 != 0 {
				odd = odd != (eneg != neg)
			}
			if rnd&4 != 0 {
				odd = odd != eneg
			}
			up = b2i(odd)
		}
		if up > 0 {
			mul = zadd(mul, one)
		}
		if ziszero(mul) {
			return qzero
		}
		num, den := zreduce(mul, epsilon.den)
		return &Number{zmul(zsetsign(num, neg != eneg), epsilon.num), den}
	}
	return qqtoc(component(zadd(abs, a), neg), component(zsub(abs, a), neg != imneg))
}

// cRoot takes the q-th root of a complex number, where q is a positive
// integer.  Each component of the result is within the specified error.  It
// returns nil if the result is too large.
func cRoot(c *Complex, q, epsilon *Number) *Complex {
	if !qispos(q) || qisfrac(q) {
		mathError("Taking bad root of complex number")
	}
	if cisone(c) || qisone(q) {
		return c
	}
	if qistwo(q) {
		return cSqrt(c, epsilon, conf.triground)
	}
	if cisreal(c) && !qisneg(c.real) {
		root := qroot(c.real, q, epsilon)
		if root == nil {
			return nil
		}
		return qToC(root)
	}
	n := qilog2(epsilon)
	a2b2 := qqadd(qsquare(c.real), qsquare(c.imag))
	root := qroot(a2b2, qscale(q, 1), qbitvalue(n-4))
	if root == nil {
		return nil
	}
	m := qilog2(root)
	if m < n {
		return czero
	}
	angle := qatan2(c.imag, c.real, qbitvalue(n-m-4))
	return cPolar(root, qqdiv(angle, q), epsilon)
}

// cExp calculates the complex exponential function to the desired accuracy.
// We use the formula:
//
//	exp(a + bi) = exp(a) * (cos(b) + i * sin(b)).
//
// The result is nil if that of qexp for the real part is, because the real
// part is too large.  This applies to all functions below that use cExp.
func cExp(c *Complex, epsilon *Number) *Complex {
	if !checkEpsilon(epsilon) {
		mathError("Invalid epsilon value for complex exp")
	}
	if cisreal(c) {
		exp := qexp(c.real, epsilon)
		if exp == nil {
			return nil
		}
		return qToC(exp)
	}
	n := qilog2(epsilon)
	exp := qexp(c.real, qbitvalue(n-2))
	if exp == nil {
		return nil
	}
	if qiszero(exp) {
		return czero
	}
	return cPolar(exp, c.imag, epsilon)
}

// cLn calculates the natural logarithm of a complex number within the
// specified error.  We use the formula:
//
//	ln(a + bi) = ln(a^2 + b^2) / 2 + i * atan2(b, a).
func cLn(c *Complex, epsilon *Number) *Complex {
	if !checkEpsilon(epsilon) {
		mathError("Invalid epsilon value for complex ln")
	}
	if cisone(c) {
		return czero
	}
	if cisreal(c) && !qisneg(c.real) {
		return qToC(qln(c.real, epsilon))
	}
	a2b2 := qqadd(qsquare(c.real), qsquare(c.imag))
	return &Complex{
		qscale(qln(a2b2, qscale(epsilon, 1)), -1),
		qatan2(c.imag, c.real, epsilon),
	}
}

// cLog calculates the base 10 logarithm by:
//
//	log(c) = ln(c) / ln(10)
func cLog(c *Complex, epsilon *Number) *Complex {
	lnC := cLn(c, epsilon)
	if ciszero(lnC) {
		return lnC
	}
	return cDivq(lnC, cln10.ln(qten, epsilon))
}

// cLog2 calculates the base 2 logarithm by:
//
//	log(c) = ln(c) / ln(2)
func cLog2(c *Complex, epsilon *Number) *Complex {
	lnC := cLn(c, epsilon)
	if ciszero(lnC) {
		return lnC
	}
	return cDivq(lnC, cln2.ln(qtwo, epsilon))
}

// expi returns exp(-i * c) with some extra accuracy, or exp(i * c) if the
// imaginary part of c is negative, so that the magnitude is at least 1.
func expi(c *Complex, epsilon *Number) *Complex {
	arg := &Complex{c.imag, qneg(c.real)}
	if qisneg(c.imag) {
		arg = &Complex{qneg(c.imag), c.real}
	}
	return cExp(arg, qbitvalue(qilog2(epsilon)-2))
}

// cCos calculates the complex cosine within the specified accuracy.
// This uses the formula:
//
//	cos(x) = (exp(1i * x) + exp(-1i * x))/2;
func cCos(c *Complex, epsilon *Number) *Complex {
	if !checkEpsilon(epsilon) {
		mathError("Invalid epsilon value for complex cos")
	}
	exp := expi(c, epsilon)
	if exp == nil {
		return nil
	}
	if ciszero(exp) {
		return czero
	}
	cos := cScale(cAdd(exp, cInv(exp)), -1)
	return &Complex{
		qmappr(cos.real, epsilon, conf.triground),
		qmappr(cos.imag, epsilon, conf.triground),
	}
}

// cSin calculates the complex sine within the specified accuracy.
// This uses the formula:
//
//	sin(x) = (exp(1i * x) - exp(-i1*x))/(2i).
func cSin(c *Complex, epsilon *Number) *Complex {
	if !checkEpsilon(epsilon) {
		mathError("Invalid epsilon value for complex sin")
	}
	if ciszero(c) {
		return czero
	}
	exp := expi(c, epsilon)
	if exp == nil {
		return nil
	}
	if ciszero(exp) {
		return czero
	}
	diff := cScale(cSub(exp, cInv(exp)), -1)
	re, im := qneg(diff.imag), diff.real
	if qisneg(c.imag) {
		re, im = diff.imag, qneg(diff.real)
	}
	return &Complex{
		qmappr(re, epsilon, conf.triground),
		qmappr(im, epsilon, conf.triground),
	}
}

// cCosh calculates the complex hyperbolic cosine, or nil if it is too large.
func cCosh(c *Complex, epsilon *Number) *Complex {
	exp1 := cExp(c, epsilon)
	if exp1 == nil {
		return nil
	}
	exp2 := cExp(cNeg(c), epsilon)
	if exp2 == nil {
		return nil
	}
	return cScale(cAdd(exp1, exp2), -1)
}

// cSinh calculates the complex hyperbolic sine, or nil if it is too large.
func cSinh(c *Complex, epsilon *Number) *Complex {
	exp1 := cExp(c, epsilon)
	if exp1 == nil {
		return nil
	}
	exp2 := cExp(cNeg(c), epsilon)
	if exp2 == nil {
		return nil
	}
	return cScale(cSub(exp1, exp2), -1)
}

// cAsin calculates the complex arcsine: asinh(i * c) / i.
func cAsin(c *Complex, epsilon *Number) *Complex {
	return cDiv(cAsinh(cMul(conei, c), epsilon), conei)
}

// cAcos calculates the complex arccosine: ln(c + i * sqrt(1 - c^2)) / i.
func cAcos(c *Complex, epsilon *Number) *Complex {
	root := cSqrt(cSub(cone, cSquare(c)), epsilon, conf.triground)
	return cDiv(cLn(cAdd(c, cMul(conei, root)), epsilon), conei)
}

// cAsinh calculates the complex hyperbolic arcsine: ln(c + sqrt(1 + c^2)).
func cAsinh(c *Complex, epsilon *Number) *Complex {
	if qisneg(c.real) {
		return cNeg(cAsinh(cNeg(c), epsilon))
	}
	root := cSqrt(cAdd(cone, cSquare(c)), epsilon, conf.triground)
	return cLn(cAdd(root, c), epsilon)
}

// cAcosh calculates the complex hyperbolic arccosine: ln(c + sqrt(c^2 - 1)).
func cAcosh(c *Complex, epsilon *Number) *Complex {
	root := cSqrt(cSub(cSquare(c), cone), epsilon, conf.triground)
	return cLn(cAdd(c, root), epsilon)
}

// cTan calculates the complex tangent sin(c) / cos(c), or nil if the argument
// is invalid.  Like that of the functions below, the result may be real.
func cTan(c *Complex, epsilon *Number) *Complex {
	if !checkEpsilon(epsilon) {
		return nil
	}
	return cQuotient(cSin, cCos, c, epsilon)
}

// cQuotient returns numer(c) / denom(c), or nil if it cannot be calculated.
func cQuotient(numer, denom func(*Complex, *Number) *Complex, c *Complex, epsilon *Number) *Complex {
	d := denom(c, epsilon)
	if d == nil || ciszero(d) {
		return nil
	}
	n := numer(c, epsilon)
	if n == nil {
		return nil
	}
	if ciszero(n) {
		return czero
	}
	return cDiv(n, d)
}

// cAtan calculates the complex arctangent, or nil for i and -i.
func cAtan(c *Complex, epsilon *Number) *Complex {
	if cisiunit(c) {
		return nil
	}
	ln := cLn(cDiv(cSub(conei, c), cAdd(conei, c)), epsilon)
	return cDiv(cScale(ln, -1), conei)
}

// cCot calculates the complex cotangent cos(c) / sin(c), or nil if the
// argument is invalid.
func cCot(c *Complex, epsilon *Number) *Complex {
	if !checkEpsilon(epsilon) {
		return nil
	}
	return cQuotient(cCos, cSin, c, epsilon)
}

// cAcot calculates the complex inverse cotangent, or nil for i and -i.
func cAcot(c *Complex, epsilon *Number) *Complex {
	if cisiunit(c) {
		return nil
	}
	ln := cLn(cDiv(cAdd(c, conei), cSub(c, conei)), epsilon)
	return cDiv(cScale(ln, -1), conei)
}

// cSec calculates the complex secant 1 / cos(c), or nil if the argument is
// invalid.
func cSec(c *Complex, epsilon *Number) *Complex {
	if !checkEpsilon(epsilon) {
		return nil
	}
	cos := cCos(c, epsilon)
	if cos == nil || ciszero(cos) {
		return nil
	}
	return cDiv(cone, cos)
}

// cAsec calculates the complex inverse secant.
func cAsec(c *Complex, epsilon *Number) *Complex { return cAcos(cInv(c), epsilon) }

// cCsc calculates the complex cosecant 1 / sin(c), or nil if the argument is
// invalid.
func cCsc(c *Complex, epsilon *Number) *Complex {
	if !checkEpsilon(epsilon) {
		return nil
	}
	sin := cSin(c, epsilon)
	if sin == nil || ciszero(sin) {
		return nil
	}
	return cDiv(cone, sin)
}

// cAcsc calculates the complex inverse cosecant.
func cAcsc(c *Complex, epsilon *Number) *Complex { return cAsin(cInv(c), epsilon) }

// cAtanh calculates the complex hyperbolic arctangent, or nil for 1 and -1.
func cAtanh(c *Complex, epsilon *Number) *Complex {
	if cisrunit(c) {
		return nil
	}
	return cScale(cLn(cDiv(cAdd(cone, c), cSub(cone, c)), epsilon), -1)
}

// cAcoth calculates the complex inverse hyperbolic cotangent, or nil for 1
// and -1.
func cAcoth(c *Complex, epsilon *Number) *Complex {
	if cisrunit(c) {
		return nil
	}
	return cScale(cLn(cDiv(cAdd(c, cone), cSub(c, cone)), epsilon), -1)
}

// cAsech calculates the complex inverse hyperbolic secant.
func cAsech(c *Complex, epsilon *Number) *Complex { return cAcosh(cInv(c), epsilon) }

// cAcsch calculates the complex inverse hyperbolic cosecant.
func cAcsch(c *Complex, epsilon *Number) *Complex { return cAsinh(cInv(c), epsilon) }

// cGd calculates the complex Gudermannian function, or nil if it is infinite
// or the argument is too large.
func cGd(c *Complex, epsilon *Number) *Complex {
	if cisreal(c) {
		eps := qscale(epsilon, -1)
		return qToC(qscale(qatan(qtanh(qscale(c.real, -1), eps), eps), 1))
	}
	if qiszero(c.real) {
		n := -qilog2(epsilon)
		sin, cos := qsincos(c.imag, n+8)
		if qiszero(cos) {
			return nil
		}
		n1 := -qilog2(cos)
		if n1 > n {
			return nil
		}
		neg := qisneg(sin)
		if n1 > 8 {
			sin, cos = qsincos(c.imag, n+n1)
		}
		if neg {
			sin = qneg(sin)
		}
		re, im := qzero, qln(qqdiv(qqadd(qone, sin), cos), epsilon)
		if neg {
			im = qneg(im)
		}
		if qisneg(cos) {
			re = qpi(epsilon)
			if qisneg(c.imag) {
				re = qneg(re)
			}
		}
		return &Complex{re, im}
	}
	if qisneg(c.real) {
		if gd := cGd(cNeg(c), epsilon); gd != nil {
			return cNeg(gd)
		}
		return nil
	}
	exp := cExp(c, epsilon)
	if exp == nil {
		return nil
	}
	numer := cAdd(cMul(conei, exp), cone)
	denom := cAdd(conei, exp)
	if ciszero(numer) || ciszero(denom) {
		return nil
	}
	return cDiv(cLn(cDiv(numer, denom), epsilon), conei)
}

// cAgd calculates the complex inverse Gudermannian function gd(i * c) / i.
func cAgd(c *Complex, epsilon *Number) *Complex {
	gd := cGd(cMul(conei, c), epsilon)
	if gd == nil {
		return nil
	}
	return cDiv(gd, conei)
}

// cPolar converts a number from polar coordinates to normal complex number
// form within the specified accuracy.  This produces the value:
//
//	q1 * cos(q2) + q1 * sin(q2) * i.
func cPolar(q1, q2, epsilon *Number) *Complex {
	if !checkEpsilon(epsilon) {
		mathError("Invalid epsilon value for complex polar")
	}
	if qiszero(q1) {
		return czero
	}
	m := qilog2(q1) + 1
	n := qilog2(epsilon)
	if m < n {
		return czero
	}
	if qiszero(q2) {
		return qToC(q1)
	}
	sin, cos := qsincos(q2, m-n+2)
	return &Complex{
		qmappr(qmul(q1, cos), epsilon, conf.triground),
		qmappr(qmul(q1, sin), epsilon, conf.triground),
	}
}

// cPower raises one complex number to the power of another one to within the
// specified error.  It returns nil if epsilon is invalid, if the result is
// too large or if zero is raised to a negative real power.
func cPower(c1, c2 *Complex, epsilon *Number) *Complex {
	if !checkEpsilon(epsilon) {
		return nil
	}
	if ciszero(c1) {
		if cisreal(c2) && qisneg(c2.real) {
			return nil
		}
		return czero
	}
	// k is an upper bound for the base 2 log of the result, and m one for
	// that of the components of c2.
	m := -1000000
	k1, k2 := qzero, qzero
	if !qiszero(c2.real) {
		m1 := qilog2(c2.real)
		m = max(m, m1)
		a2b2 := qqadd(qsquare(c1.real), qsquare(c1.imag))
		ln := qln(a2b2, qbitvalue(-m1-1))
		k1 = qfloor(qmul(qmul(ln, c2.real), qlge))
	}
	if !qiszero(c2.imag) {
		m2 := qilog2(c2.imag)
		m = max(m, m2)
		angle := qatan2(c1.imag, c1.real, qbitvalue(-m2-1))
		k2 = qfloor(qmul(qscale(qmul(angle, c2.imag), -1), qlge))
	}
	k := qinc(qsub(k1, k2))
	n := itoq(qilog2(epsilon))
	if qrel(k, n) < 0 {
		return czero
	}
	if qreli(k, 1<<30) > 0 {
		return nil
	}
	epsilon1 := qqbitvalue(qsub(qsub(n, k), itoq(m+2)))
	if epsilon1 == nil {
		return nil
	}
	return cExp(cMul(cLn(c1, epsilon1), c2), epsilon)
}

// comprint prints a complex number in the current output mode.
func comprint(c *Complex) {
	if conf.outmode == MODE_FRAC {
		cprintfr(c)
		return
	}
	if !qiszero(c.real) || qiszero(c.imag) {
		qprintnum(c.real, MODE_DEFAULT, conf.outdigits)
	}
	if qiszero(c.imag) {
		return
	}
	if conf.complexSpace {
		mathChr(' ')
	}
	if qisneg(c.imag) {
		mathChr('-')
	} else if !qiszero(c.real) {
		mathChr('+')
	}
	if conf.complexSpace {
		mathChr(' ')
	}
	qprintnum(qqabs(c.imag), MODE_DEFAULT, conf.outdigits)
	mathChr('i')
}

// cprintfr prints a complex number in rational representation.
// Example:  2/3-4i/5
func cprintfr(c *Complex) {
	if !qiszero(c.real) || qiszero(c.imag) {
		qprintfr(c.real, 0, false)
	}
	if qiszero(c.imag) {
		return
	}
	if !qiszero(c.real) && !qisneg(c.imag) {
		mathChr('+')
	}
	zprintval(c.imag.num, 0, 0)
	mathChr('i')
	if qisfrac(c.imag) {
		printSlash()
		zprintval(c.imag.den, 0, 0)
	}
}

// cIlog returns the greater of the integer logarithms of the components of a
// complex number, or nil for zero.
func cIlog(c *Complex, base zvalue) *Number {
	qr := qilog(c.real, base)
	qi := qilog(c.imag, base)
	if qr == nil || qi != nil && qrel(qr, qi) < 0 {
		return qi
	}
	return qr
}

// The functions below evaluate less common trigonometric functions within the
// error epsilon.  Some of the formulas for inverse functions differ from what
// the names of the functions suggest; they are those of C calc.

// cVersin computes the versed sine: 1 - cos(x).
func cVersin(c *Complex, epsilon *Number) *Complex {
	cos := cCos(c, epsilon)
	if cos == nil {
		mathError("Failed to compute complex cosine for complex versin")
	}
	return cSub(cone, cos)
}

// cAversin computes the inverse versed sine as acos(1 - x).
func cAversin(c *Complex, epsilon *Number) *Complex { return cAcos(cSub(cone, c), epsilon) }

// cCoversin computes the coversed sine: 1 - sin(x).
func cCoversin(c *Complex, epsilon *Number) *Complex {
	sin := cSin(c, epsilon)
	if sin == nil {
		mathError("Failed to compute complex sine for complex coversin")
	}
	return cSub(cone, sin)
}

// cAcoversin computes the inverse coversed sine as asin(1 - x).
func cAcoversin(c *Complex, epsilon *Number) *Complex { return cAsin(cSub(cone, c), epsilon) }

// cVercos computes the versed cosine: 1 + cos(x).
func cVercos(c *Complex, epsilon *Number) *Complex {
	cos := cCos(c, epsilon)
	if cos == nil {
		mathError("Failed to compute complex cosine for complex vercos")
	}
	return cAdd(cone, cos)
}

// cAvercos computes the inverse versed cosine as acos(x - 1).
func cAvercos(c *Complex, epsilon *Number) *Complex { return cAcos(cSub(c, cone), epsilon) }

// cCovercos computes the coversed cosine: 1 + sin(x).
func cCovercos(c *Complex, epsilon *Number) *Complex {
	sin := cSin(c, epsilon)
	if sin == nil {
		mathError("Failed to compute complex sine for complex covercos")
	}
	return cAdd(cone, sin)
}

// cAcovercos computes the inverse coversed cosine as asin(x - 1).
func cAcovercos(c *Complex, epsilon *Number) *Complex { return cAsin(cSub(c, cone), epsilon) }

// cHaversin computes the half versed sine: versin(x) / 2.
func cHaversin(c *Complex, epsilon *Number) *Complex { return cDivq(cVersin(c, epsilon), qtwo) }

// cAhaversin computes the inverse half versed sine as acos(1 - 2*x).
func cAhaversin(c *Complex, epsilon *Number) *Complex {
	return cAcos(cSub(cone, cMulq(c, qtwo)), epsilon)
}

// cHacoversin computes the half coversed sine: coversin(x) / 2.
func cHacoversin(c *Complex, epsilon *Number) *Complex { return cDivq(cCoversin(c, epsilon), qtwo) }

// cAhacoversin computes the inverse half coversed sine as asin(1 - 2*x).
func cAhacoversin(c *Complex, epsilon *Number) *Complex {
	return cAsin(cSub(cone, cMulq(c, qtwo)), epsilon)
}

// cHavercos computes the half versed cosine: vercos(x) / 2.
func cHavercos(c *Complex, epsilon *Number) *Complex { return cDivq(cVercos(c, epsilon), qtwo) }

// cAhavercos computes the inverse half versed cosine as acos(1 - 2*x).
func cAhavercos(c *Complex, epsilon *Number) *Complex {
	return cAcos(cSub(cone, cMulq(c, qtwo)), epsilon)
}

// cHacovercos computes the half coversed cosine: covercos(x) / 2.
func cHacovercos(c *Complex, epsilon *Number) *Complex { return cDivq(cCovercos(c, epsilon), qtwo) }

// cAhacovercos computes the inverse half coversed cosine as asin(1 - 2*x).
func cAhacovercos(c *Complex, epsilon *Number) *Complex {
	return cAsin(cSub(cone, cMulq(c, qtwo)), epsilon)
}

// cExsec computes the exterior secant: sec(x) - 1.
func cExsec(c *Complex, epsilon *Number) *Complex {
	sec := cSec(c, epsilon)
	if sec == nil {
		mathError("Failed to compute complex cosine for complex exsec")
	}
	return cSub(sec, cone)
}

// cAexsec computes the inverse exterior secant: asec(x + 1).
func cAexsec(c *Complex, epsilon *Number) *Complex { return cAsec(cAddq(c, qone), epsilon) }

// cExcsc computes the exterior cosecant: csc(x) - 1.
func cExcsc(c *Complex, epsilon *Number) *Complex {
	csc := cCsc(c, epsilon)
	if csc == nil {
		mathError("Failed to compute complex sine for complex excsc")
	}
	return cSub(csc, cone)
}

// cAexcsc computes the inverse exterior cosecant: acsc(x + 1).
func cAexcsc(c *Complex, epsilon *Number) *Complex { return cAcsc(cAddq(c, qone), epsilon) }

// cCrd computes the chord of a unit circle: 2 * sin(x / 2).
func cCrd(c *Complex, epsilon *Number) *Complex {
	sin := cSin(cDivq(c, qtwo), epsilon)
	if sin == nil {
		mathError("Failed to compute complex sine for complex crd")
	}
	return cMulq(sin, qtwo)
}

// cAcrd computes the inverse chord of a unit circle: 2 * asin(x / 2).
func cAcrd(c *Complex, epsilon *Number) *Complex {
	return cMulq(cAsin(cDivq(c, qtwo), epsilon), qtwo)
}

// cCas computes cos(x) + sin(x).
func cCas(c *Complex, epsilon *Number) *Complex {
	sin := cSin(c, epsilon)
	if sin == nil {
		mathError("Failed to compute complex sine for complex cas")
	}
	cos := cCos(c, epsilon)
	if cos == nil {
		mathError("Failed to compute complex cosine for complex cas")
	}
	return cAdd(sin, cos)
}

// cCis computes Euler's formula: cos(x) + 1i*sin(x) = exp(1i * x).
func cCis(c *Complex, epsilon *Number) *Complex {
	exp := cExp(cMul(c, conei), epsilon)
	if exp == nil {
		mathError("Failed to compute complex exp for complex cis")
	}
	return exp
}

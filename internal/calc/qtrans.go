package calc

import "math/bits"

// halvings returns the number of times an argument is halved before its
// Taylor series is summed.  k is the number of bits wanted in the result
// relative to the argument, of which h is the base 2 log.
func halvings(k, h int) int {
	s := k
	if k != 0 {
		for t := s + 1; t > s; {
			t, s = s, (s+k/s)/2
		}
	}
	return max(s+1, -h)
}

// dyadic returns z * 2^-m in lowest terms.
func dyadic(z zvalue, m int) *Number {
	if k := zlowbit(z); m > k {
		return &Number{zshift(z, -k), zbitvalue(m - k)}
	}
	return qzint(zshift(z, -m))
}

// qsincos evaluates the sine and cosine of a number to an accuracy
// corresponding to a specified number of binary digits.
func qsincos(q *Number, bitnum int) (sin, cos *Number) {
	h := qilog2(q)
	k := bitnum + h + 1
	if k < 0 {
		return qzero, qone
	}
	s := halvings(k, h)
	n := h + s
	m := bitnum + n + bits.Len(uint(s)) // with guard bits
	x := qscale(q, m-n)
	var term zvalue
	zquo(x.num, x.den, &term, conf.triground)
	if ziszero(term) {
		return qzero, qone
	}
	mul := term
	cossum, sinsum := zbitvalue(m), term
	for d := 2; ; d += 2 {
		zdivi(zshift(zmul(zneg(term), mul), -m), d, &term)
		if ziszero(term) {
			break
		}
		cossum = zadd(cossum, term)
		zdivi(zshift(zmul(term, mul), -m), d+1, &term)
		if ziszero(term) {
			break
		}
		sinsum = zadd(sinsum, term)
	}
	for ; n > 0; n-- {
		cossum, sinsum = zshift(zsub(zsquare(cossum), zsquare(sinsum)), -m),
			zshift(zmul(cossum, sinsum), 1-m)
	}
	return dyadic(sinsum, m), dyadic(cossum, m)
}

// qcos calculates the cosine of a number to a near multiple of epsilon.
func qcos(q, epsilon *Number) *Number {
	if qiszero(epsilon) {
		mathError("Zero epsilon value for cosine")
	}
	if qiszero(q) {
		return qone
	}
	n := -qilog2(epsilon)
	if n < 0 {
		return qzero
	}
	_, cos := qsincos(q, n+2)
	return qmappr(cos, epsilon, conf.triground)
}

// qsin calculates the sine of a number to a near multiple of epsilon.
func qsin(q, epsilon *Number) *Number {
	if qiszero(epsilon) {
		mathError("Zero epsilon value for sine")
	}
	n := -qilog2(epsilon)
	if qiszero(q) || n < 0 {
		return qzero
	}
	sin, _ := qsincos(q, n+2)
	return qmappr(sin, epsilon, conf.triground)
}

// sincosDivisor evaluates the sine and cosine of a number with enough digits
// to divide by the sine, if bySin is set, or else by the cosine, with an error
// of about epsilon.  k is the first guess for the number of leading zero bits
// of the divisor.
func sincosDivisor(q, epsilon *Number, k int, bySin bool) (sin, cos *Number) {
	n := qilog2(epsilon)
	if k < 0 {
		k = max(n/2, 0)
	}
	k += 4
	for {
		sin, cos = qsincos(q, 2*k-n)
		div := cos
		if bySin {
			div = sin
		}
		if qiszero(div) {
			k = 2*k - n + 4
			continue
		}
		m := -qilog2(div)
		if m < k {
			return sin, cos
		}
		k = m + 1
	}
}

// qtan calculates the tangent function.
func qtan(q, epsilon *Number) *Number {
	if qiszero(epsilon) {
		mathError("Zero epsilon value for tangent")
	}
	if qiszero(q) {
		return q
	}
	sin, cos := sincosDivisor(q, epsilon, -1, false)
	return qmappr(qqdiv(sin, cos), epsilon, conf.triground)
}

// qcot calculates the cotangent function.
func qcot(q, epsilon *Number) *Number {
	if qiszero(epsilon) {
		mathError("Zero epsilon value for cotangent")
	}
	if qiszero(q) {
		mathError("Zero argument for cotangent")
	}
	sin, cos := sincosDivisor(q, epsilon, -qilog2(q), true)
	return qmappr(qqdiv(cos, sin), epsilon, conf.triground)
}

// qsec calculates the secant function.
func qsec(q, epsilon *Number) *Number {
	if qiszero(epsilon) {
		mathError("Zero epsilon value for secant")
	}
	if qiszero(q) {
		return qone
	}
	_, cos := sincosDivisor(q, epsilon, -1, false)
	return qmappr(qinv(cos), epsilon, conf.triground)
}

// qcsc calculates the cosecant function.
func qcsc(q, epsilon *Number) *Number {
	if qiszero(epsilon) {
		mathError("Zero epsilon value for cosecant")
	}
	if qiszero(q) {
		mathError("Zero argument for cosecant")
	}
	sin, _ := sincosDivisor(q, epsilon, -qilog2(q), true)
	return qmappr(qinv(sin), epsilon, conf.triground)
}

// qasin calculates the arcsine function, or nil if abs(q) > 1.
// The result is in the range -pi/2 to pi/2.
func qasin(q, epsilon *Number) *Number {
	if qiszero(epsilon) {
		mathError("Zero epsilon value for asin")
	}
	if qiszero(q) {
		return qzero
	}
	r := zabsrel(q.num, q.den)
	if r > 0 {
		return nil
	}
	var res *Number
	if r == 0 {
		res = qscale(qpi(qscale(epsilon, 1)), -1)
	} else {
		num := zsquare(q.num)
		tan2 := &Number{num, zsub(zsquare(q.den), num)}
		res = qatan(qsqrt(tan2, qscale(epsilon, -2), conf.triground), epsilon)
	}
	if qisneg(q) {
		return qneg(res)
	}
	return res
}

// qacos calculates the arccosine function, or nil if abs(q) > 1.
// The result is in the range 0 to pi.
func qacos(q, epsilon *Number) *Number {
	if qiszero(epsilon) {
		mathError("Zero epsilon value for acos")
	}
	if qisone(q) {
		return qzero
	}
	if qisnegone(q) {
		return qpi(epsilon)
	}
	if zabsrel(q.num, q.den) > 0 {
		return nil
	}
	tan2 := &Number{zsub(q.den, q.num), zadd(q.den, q.num)}
	tan := qsqrt(tan2, qscale(epsilon, -3), conf.triground)
	return qscale(qatan(tan, qscale(epsilon, -1)), 1)
}

// qatan calculates the arctangent function to the nearest or next to nearest
// multiple of epsilon.  The algorithm uses
//
//	atan(x) = 2 * atan(x/(1 + sqrt(1+x^2)))
//
// to reduce x to a small value and then
//
//	atan(x) = x - x^3/3 + ...
func qatan(q, epsilon *Number) *Number {
	if qiszero(epsilon) {
		mathError("Zero epsilon value for arctangent")
	}
	if qiszero(q) {
		return qzero
	}
	const reductions = 4
	m := max(12-qilog2(epsilon), 8)
	x := qscale(q, m)
	var pow zvalue
	zquo(x.num, x.den, &pow, conf.triground)
	unit := zbitvalue(m)
	unit2 := zsquare(unit)
	for i := 0; i < reductions && !ziszero(pow); i++ {
		var root zvalue
		zsqrt(zadd(zsquare(pow), unit2), &root, conf.triground)
		zquo(zshift(pow, m), zadd(root, unit), &pow, conf.triground)
	}
	if ziszero(pow) {
		return qzero
	}
	sum := pow
	mul := zshift(zsquare(pow), -m)
	neg := !zisneg(pow)
	for d := 3; ; d += 2 {
		if d > BASE {
			mathError("Too many terms required for atan")
		}
		var term zvalue
		pow = zshift(zmul(pow, mul), -m)
		zdivi(pow, d, &term)
		if ziszero(term) {
			break
		}
		sum = zadd(sum, zsetsign(term, neg))
		neg = !neg
	}
	return qmappr(dyadic(sum, m-reductions), epsilon, conf.triground)
}

// qasec calculates the inverse secant function, or nil if abs(q) < 1.
func qasec(q, epsilon *Number) *Number { return qacos(qinv(q), epsilon) }

// qacsc calculates the inverse cosecant function, or nil if abs(q) < 1.
func qacsc(q, epsilon *Number) *Number { return qasin(qinv(q), epsilon) }

// qacot calculates the inverse cotangent function.
func qacot(q, epsilon *Number) *Number {
	if qiszero(epsilon) {
		mathError("Zero epsilon for acot")
	}
	if qiszero(q) {
		return qscale(qpi(qscale(epsilon, 1)), -1)
	}
	if !qisneg(q) {
		return qatan(qinv(q), epsilon)
	}
	epsilon1 := qscale(epsilon, -2)
	atan := qatan(qinv(q), epsilon1)
	return qmappr(qqadd(qpi(epsilon1), atan), epsilon, conf.triground)
}

// qatan2 calculates the angle which is determined by the point (x,y).
// This is the same as atan(y/x) for positive x, but is continuous
// except for y = 0, x <= 0.  By convention, y is the first argument.
// For all x, y, -pi < atan2 <= pi.  For example, qatan2(1, -1) = 3/4 * pi.
func qatan2(qy, qx, epsilon *Number) *Number {
	if qiszero(epsilon) {
		mathError("Zero epsilon value for atan2")
	}
	if qiszero(qy) {
		if qisneg(qx) {
			return qpi(epsilon)
		}
		return qzero
	}
	if qispos(qx) {
		return qatan(qqdiv(qy, qx), epsilon)
	}
	rnd := 24
	if qisneg(qy) {
		rnd |= 64
	}
	cot := qqdiv(qx, qy)
	csc := qsqrt(qqadd(qsquare(cot), qone), qscale(epsilon, -4), rnd)
	return qscale(qatan(qsub(csc, cot), qscale(epsilon, -1)), 1)
}

// qpi calculates the value of pi to within the required epsilon.
// This uses the following formula which only needs integer calculations
// except for the final operation:
//
//	pi = 1 / SUMOF(comb(2 * N, N) ^ 3 * (42 * N + 5) / 2 ^ (12 * N + 4)),
//
// where the summation runs from N=0.  This formula gives about 6 bits of
// accuracy per term.  Since the denominator for each term is a power of two,
// we can simply use shifts to sum the terms.  The combinatorial numbers
// in the formula are calculated recursively using the formula:
//
//	comb(2*(N+1), N+1) = 2 * comb(2 * N, N) * (2 * N + 1) / N.
func qpi(epsilon *Number) *Number {
	if qiszero(epsilon) {
		mathError("zero epsilon value for pi")
	}
	if epsilon == pivalue[LAST_PI_EPSILON] {
		return pivalue[LAST_PI_VALUE]
	}
	precision := max(-qilog2(epsilon)+4, 4)
	comb := one
	sum := itoz(5)
	shift := 4
	for n := 1; ; n++ {
		t := 1 + n&1
		zdivi(comb, n/(3-t), &comb)
		comb = zmuli(comb, t*(2*n-1))
		term := zmuli(zmul(comb, zsquare(comb)), 42*n+5)
		sum = zadd(term, zshift(sum, 12))
		shift += 12
		if shift-zhighbit(term) >= precision {
			break
		}
	}
	r := qmappr(qscale(&Number{one, sum}, shift), epsilon, conf.triground)
	pivalue[LAST_PI_EPSILON] = epsilon
	pivalue[LAST_PI_VALUE] = r
	return r
}

// qpidiv180 calculates pi / 180, as used to convert between radians and
// degrees.
func qpidiv180(epsilon *Number) *Number {
	if qiszero(epsilon) {
		mathError("zero epsilon value for qpidiv180")
	}
	if epsilon != pivalue[LAST_PI_DIV_180_EPSILON] {
		pivalue[LAST_PI_DIV_180_VALUE] = qdivi(qpi(epsilon), 180)
		pivalue[LAST_PI_DIV_180_EPSILON] = epsilon
	}
	return pivalue[LAST_PI_DIV_180_VALUE]
}

// qpidiv200 calculates pi / 200, as used to convert between radians and
// gradians.
func qpidiv200(epsilon *Number) *Number {
	if qiszero(epsilon) {
		mathError("zero epsilon value for qpidiv200")
	}
	if epsilon != pivalue[LAST_PI_DIV_200_EPSILON] {
		pivalue[LAST_PI_DIV_200_VALUE] = qdivi(qpi(epsilon), 200)
		pivalue[LAST_PI_DIV_200_EPSILON] = epsilon
	}
	return pivalue[LAST_PI_DIV_200_VALUE]
}

// qexp calculates the exponential function to the nearest or next to nearest
// multiple of the positive number epsilon.  It returns nil if the result is
// too large.
func qexp(q, epsilon *Number) *Number {
	if qiszero(epsilon) {
		mathError("Zero epsilon value for exp")
	}
	if qiszero(q) {
		return qone
	}
	m := qtoi(qmul(q, qlge))
	if m > 1<<30 {
		return nil
	}
	n := qilog2(epsilon)
	if m < n {
		return qzero
	}
	exp := qexprel(qqabs(q), m-n+1)
	if exp == nil {
		return nil
	}
	if qisneg(q) {
		exp = qinv(exp)
	}
	return qmappr(exp, epsilon, conf.triground)
}

// qexprel calculates the exponential function with relative error
// corresponding to a specified number of significant bits.
// It requires q >= 0 and bitnum >= 0.
// It returns nil if more than 2^30 working bits would be required.
func qexprel(q *Number, bitnum int) *Number {
	h := qilog2(q)
	k := bitnum + h + 1
	if k < 0 {
		return qone
	}
	s := halvings(k, h)
	n := h + s
	m := bitnum + n
	if m > 1<<30 {
		return nil
	}
	m += bits.Len(uint(s)) // guard bits
	scaled := qscale(q, m-n)
	var x zvalue
	zquo(scaled.num, scaled.den, &x, conf.triground)
	if ziszero(x) {
		return qone
	}
	sum := zbitvalue(m)
	term := x
	for d := 2; !ziszero(term); d++ {
		sum = zadd(sum, term)
		zdivi(zshift(zmul(term, x), -m), d, &term)
	}
	// Square n times.  The result is sum * 2^(exp-m) with sum < 2^(m+1).
	exp := 0
	bound := zbitvalue(2*m + 1)
	for ; n > 0; n-- {
		exp *= 2
		sum = zsquare(sum)
		if zrel(sum, bound) >= 0 {
			sum = zshift(sum, -m-1)
			exp++
		} else {
			sum = zshift(sum, -m)
		}
	}
	return dyadic(sum, m-exp)
}

// qln calculates the natural logarithm of the absolute value of a number
// accurate to the specified positive epsilon.
func qln(q, epsilon *Number) *Number {
	if qiszero(q) {
		mathError("ln of 0")
	}
	if qiszero(epsilon) {
		mathError("Zero epsilon value for ln")
	}
	if qisunit(q) {
		return qzero
	}
	q = qqabs(q)
	neg := zrel(q.num, q.den) < 0
	if neg {
		q = qinv(q)
	}
	k := qilog2(q)
	m := max(-qilog2(epsilon), 0) + bits.Len(uint(k)) + 18

	// Take square roots until the argument is close to 1.
	scaled := qscale(q, m-k)
	var x zvalue
	zquo(scaled.num, scaled.den, &x, conf.triground)
	unit := zbitvalue(m)
	bound := zadd(unit, zbitvalue(m-8))
	n := 1
	for ; k > 0 || zrel(x, bound) > 0; k /= 2 {
		n++
		zsqrt(zshift(x, m+k&1), &x, conf.triground)
	}

	// ln(x) = 2 * (y + y^3/3 + y^5/5 + ...) with y = (x - 1)/(x + 1).
	var pow zvalue
	zquo(zshift(zsub(x, unit), m), zadd(x, unit), &pow, conf.triground)
	sum := pow
	mul := zshift(zsquare(pow), -m)
	for d := 3; ; d += 2 {
		var term zvalue
		pow = zshift(zmul(pow, mul), -m)
		zdivi(pow, d, &term)
		if ziszero(term) {
			break
		}
		sum = zadd(sum, term)
	}
	return qmappr(dyadic(zsetsign(sum, neg), m-n), epsilon, conf.triground)
}

// lnCache holds the logarithm of a constant and the epsilon it was last
// calculated for.
type lnCache struct{ epsilon, value *Number }

// Caches for the logarithms of 10 and 2.  Those used by the complex functions
// are separate as in C calc: the values depend on config("triground") at the
// time of the calculation.
var ln10, ln2, cln10, cln2 lnCache

// ln returns the natural logarithm of q, which has to be the same number in
// all calls.
func (c *lnCache) ln(q, epsilon *Number) *Number {
	if c.epsilon == nil || qcmp(c.epsilon, epsilon) {
		*c = lnCache{epsilon, qln(q, epsilon)}
	}
	return c.value
}

// qlog calculates the base 10 logarithm
//
//	log(q) = ln(q) / ln(10)
func qlog(q, epsilon *Number) *Number {
	if qiszero(q) {
		mathError("log of 0")
	}
	if qiszero(epsilon) {
		mathError("Zero epsilon value for log")
	}
	if qisint(q) && qispos(q) && !zge8192b(q.num) && ziseven(q.num) {
		var is10Power bool
		if log := zlog10(q.num, &is10Power); is10Power {
			return itoq(log)
		}
	}
	lnQ := qln(q, epsilon)
	if qiszero(lnQ) {
		return lnQ
	}
	return qqdiv(lnQ, ln10.ln(qten, epsilon))
}

// qlog2 calculates the base 2 logarithm
//
//	log(q) = ln(q) / ln(2)
func qlog2(q, epsilon *Number) *Number {
	if qiszero(q) {
		mathError("log2 of 0")
	}
	if qiszero(epsilon) {
		mathError("Zero epsilon value for log2")
	}
	if log, ok := qispowerof2(q); ok {
		return log
	}
	lnQ := qln(q, epsilon)
	if qiszero(lnQ) {
		return lnQ
	}
	return qqdiv(lnQ, ln2.ln(qtwo, epsilon))
}

// qpower calculates the result of raising one number to the power of another.
// The result is calculated to the nearest or next to nearest multiple of
// epsilon.  It returns nil if the result is too large.
func qpower(q1, q2, epsilon *Number) *Number {
	if qiszero(epsilon) {
		mathError("Zero epsilon for power")
	}
	if qiszero(q1) && qisneg(q2) {
		mathError("Negative power of zero")
	}
	if qiszero(q2) || qisone(q1) {
		return qone
	}
	if qiszero(q1) {
		return qzero
	}
	if qisneg(q1) {
		mathError("Negative base for qpower")
	}
	if qisone(q2) {
		return qmappr(q1, epsilon, conf.triground)
	}
	if zrel(q1.num, q1.den) < 0 {
		q1 = qinv(q1)
		q2 = qneg(q2)
		if qisone(q2) {
			return qmappr(q1, epsilon, conf.triground)
		}
	}

	// Get an upper bound for the base 2 log of the result.
	m := qilog2(q1)
	n := qilog2(epsilon)
	switch {
	case m > 0 && qisneg(q2):
		m = qtoi(qmul(itoq(m), q2))
	case m > 0:
		m = qtoi(qmul(itoq(m+1), q2))
	case qisneg(q2):
		m = qtoi(qmul(qmul(qqdiv(qdec(q1), q1), q2), qlge))
	default:
		m = qtoi(qmul(qmul(qdec(q1), q2), qlge))
	}
	if m > 1<<30 {
		return nil
	}
	m++
	if m < n {
		return qzero
	}

	epsilon2 := qqabs(qscale(qqdiv(epsilon, q2), -m-4))
	log := qmul(qln(q1, epsilon2), q2)
	res := qexprel(qqabs(log), m-n+3)
	if res == nil {
		return nil
	}
	if qisneg(log) {
		res = qinv(res)
	}
	return qmappr(res, epsilon, conf.triground)
}

// qroot calculates the q2-th root of a number to within the specified
// accuracy.
func qroot(q1, q2, epsilon *Number) *Number {
	if qiszero(epsilon) {
		mathError("Zero epsilon for root")
	}
	if !qispos(q2) || qisfrac(q2) {
		mathError("Taking bad root of number")
	}
	if qiszero(q1) || qisone(q1) || qisone(q2) {
		return q1
	}
	if qistwo(q2) {
		return qsqrt(q1, epsilon, conf.triground)
	}
	if qisneg(q1) && ziseven(q2.num) {
		mathError("Taking even root of negative number")
	}
	root := qpower(qqabs(q1), qinv(q2), epsilon)
	if root != nil && qisneg(q1) {
		return qneg(root)
	}
	return root
}

// qcosh calculates the hyperbolic cosine function to the nearest or next to
// nearest multiple of epsilon.  It returns nil if the result is too large.
// This is calculated using cosh(x) = (exp(x) + 1/exp(x))/2;
func qcosh(q, epsilon *Number) *Number {
	exp := qexp(qqabs(q), qscale(epsilon, -2))
	if exp == nil {
		return nil
	}
	return qmappr(qscale(qqadd(qinv(exp), exp), -1), epsilon, conf.triground)
}

// qsinh calculates the hyperbolic sine to the nearest or next to nearest
// multiple of epsilon.  It returns nil if the result is too large.
// This is calculated using sinh(x) = (exp(x) - 1/exp(x))/2.
func qsinh(q, epsilon *Number) *Number {
	if qiszero(q) {
		return qzero
	}
	exp := qexp(qqabs(q), qscale(epsilon, -3))
	if exp == nil {
		return nil
	}
	diff := qsub(exp, qinv(exp))
	if qisneg(q) {
		diff = qneg(diff)
	}
	return qmappr(qscale(diff, -1), epsilon, conf.triground)
}

// qtanh calculates the hyperbolic tangent to the nearest or next to nearest
// multiple of epsilon.
// This is calculated using the formulae:
//
//	tanh(x) = 1 or -1 for very large abs(x)
//	tanh(x) = (+ or -)(1 - 2 * exp(2 * x))  for large abs(x)
//	tanh(x) = (exp(2*x) - 1)/(exp(2*x) + 1) otherwise
func qtanh(q, epsilon *Number) *Number {
	n := -qilog2(epsilon)
	if n < 0 || qiszero(q) {
		return qzero
	}
	x := qqabs(q)
	m := qtoi(qmul(x, qlge))
	if m > 1+n/2 {
		return qsign(q)
	}
	exp := qexprel(qscale(x, 1), 2+n)
	var tanh *Number
	if m > 1+n/4 {
		tanh = qsub(qone, qqdiv(qtwo, exp))
	} else {
		tanh = qqdiv(qdec(exp), qinc(exp))
	}
	tanh = qmappr(tanh, epsilon, conf.triground)
	if qisneg(q) {
		return qneg(tanh)
	}
	return tanh
}

// qcoth calculates the hyperbolic cotangent
// using coth(x) = 1 + 2/(exp(2*x) - 1).
func qcoth(q, epsilon *Number) *Number {
	if qiszero(epsilon) {
		mathError("Zero epsilon value for coth")
	}
	if qiszero(q) {
		mathError("Zero argument for coth")
	}
	x2 := qqabs(qscale(q, 1))
	k := qilog2(x2)
	if k > 0 {
		k = qtoi(qmul(qlge, x2))
	} else {
		k *= 2
	}
	diff := qdec(qexprel(x2, max(4-k-qilog2(epsilon), 4)))
	if qiszero(diff) {
		mathError("This should not happen ????")
	}
	coth := qinc(qscale(qinv(diff), 1))
	if qisneg(q) {
		coth = qneg(coth)
	}
	return qmappr(coth, epsilon, conf.triground)
}

// qsech calculates the hyperbolic secant.
func qsech(q, epsilon *Number) *Number {
	if qiszero(epsilon) {
		mathError("Zero epsilon value for sech")
	}
	if qiszero(q) {
		return qone
	}
	x := qqabs(q)
	k := 0
	if zrel(x.num, x.den) >= 0 {
		k = qtoi(qmul(qlge, x))
	}
	n := qilog2(epsilon)
	if k+n > 1 {
		return qzero
	}
	exp := qexprel(x, 4-k-n)
	sech := qscale(qinv(qqadd(qinv(exp), exp)), 1)
	return qmappr(sech, epsilon, conf.triground)
}

// qcsch calculates the hyperbolic cosecant.
func qcsch(q, epsilon *Number) *Number {
	if qiszero(epsilon) {
		mathError("Zero epsilon value for csch")
	}
	if qiszero(q) {
		mathError("Zero argument for csch")
	}
	x := qqabs(q)
	var k int
	if zrel(x.num, x.den) >= 0 {
		k = qtoi(qmul(qlge, x))
	} else {
		k = 2 * qilog2(x)
	}
	n := qilog2(epsilon)
	if k+n >= 1 {
		return qzero
	}
	exp := qexprel(x, 4-k-n)
	csch := qscale(qinv(qsub(exp, qinv(exp))), 1)
	if qisneg(q) {
		csch = qneg(csch)
	}
	return qmappr(csch, epsilon, conf.triground)
}

// qacosh computes the hyperbolic arccosine within the specified accuracy, or
// nil if q < 1.  This is calculated using the formula:
//
//	acosh(x) = ln(x + sqrt(x^2 - 1)).
func qacosh(q, epsilon *Number) *Number {
	if qiszero(epsilon) {
		mathError("Zero epsilon value for acosh")
	}
	if qisone(q) {
		return qzero
	}
	if zrel(q.num, q.den) < 0 {
		return nil
	}
	epsilon1 := qbitvalue(qilog2(epsilon) - 3)
	root := qsqrt(qdec(qsquare(q)), epsilon1, conf.triground)
	return qmappr(qln(qqadd(root, q), epsilon1), epsilon, conf.triground)
}

// qasinh computes the hyperbolic arcsine within the specified accuracy.
// This is calculated using the formula:
//
//	asinh(x) = ln(x + sqrt(x^2 + 1)).
func qasinh(q, epsilon *Number) *Number {
	if qiszero(epsilon) {
		mathError("Zero epsilon value for asinh")
	}
	if qiszero(q) {
		return qzero
	}
	epsilon1 := qbitvalue(qilog2(epsilon) - 3)
	root := qsqrt(qinc(qsquare(q)), epsilon1, conf.triground)
	res := qmappr(qln(qqadd(root, qqabs(q)), epsilon1), epsilon, conf.triground)
	if qisneg(q) {
		return qneg(res)
	}
	return res
}

// qatanh computes the hyperbolic arctangent within the specified accuracy, or
// nil if abs(q) >= 1.  This is calculated using the formula:
//
//	atanh(x) = ln((1 + x) / (1 - x)) / 2.
func qatanh(q, epsilon *Number) *Number {
	if qiszero(epsilon) {
		mathError("Zero epsilon value for atanh")
	}
	if qiszero(q) {
		return qzero
	}
	if zabsrel(q.num, q.den) >= 0 {
		return nil
	}
	return qscale(qln(qqdiv(qinc(q), qsub(qone, q)), qscale(epsilon, 1)), -1)
}

// qasech computes the inverse hyperbolic secant, or nil if it is not real.
func qasech(q, epsilon *Number) *Number { return qacosh(qinv(q), epsilon) }

// qacsch computes the inverse hyperbolic cosecant.
func qacsch(q, epsilon *Number) *Number { return qasinh(qinv(q), epsilon) }

// qacoth computes the inverse hyperbolic cotangent, or nil if it is not real.
func qacoth(q, epsilon *Number) *Number { return qatanh(qinv(q), epsilon) }

// The functions below evaluate less common trigonometric functions within the
// error epsilon.  The inverse functions with a name that ends in OrNULL
// return nil if the value is not real; use the function for complex numbers
// from comfunc.go then.  Some of the formulas for inverse functions differ
// from what the names of the functions suggest; they are those of C calc.

// qversin computes the versed sine: 1 - cos(x).
func qversin(q, epsilon *Number) *Number { return qsub(qone, qcos(q, epsilon)) }

// qaversinOrNULL computes the inverse versed sine as acos(1 - x).
func qaversinOrNULL(q, epsilon *Number) *Number { return qacos(qsub(qone, q), epsilon) }

// qcoversin computes the coversed sine: 1 - sin(x).
func qcoversin(q, epsilon *Number) *Number { return qsub(qone, qsin(q, epsilon)) }

// qacoversinOrNULL computes the inverse coversed sine as asin(1 - x).
func qacoversinOrNULL(q, epsilon *Number) *Number { return qasin(qsub(qone, q), epsilon) }

// qvercos computes the versed cosine: 1 + cos(x).
func qvercos(q, epsilon *Number) *Number { return qqadd(qone, qcos(q, epsilon)) }

// qavercosOrNULL computes the inverse versed cosine as acos(x - 1).
func qavercosOrNULL(q, epsilon *Number) *Number { return qacos(qsub(q, qone), epsilon) }

// qcovercos computes the coversed cosine: 1 + sin(x).
func qcovercos(q, epsilon *Number) *Number { return qqadd(qone, qsin(q, epsilon)) }

// qacovercosOrNULL computes the inverse coversed cosine as asin(1 - x).
func qacovercosOrNULL(q, epsilon *Number) *Number { return qasin(qsub(qone, q), epsilon) }

// qhaversin computes the half versed sine: versin(x) / 2.
func qhaversin(q, epsilon *Number) *Number { return qdivi(qversin(q, epsilon), 2) }

// qahaversinOrNULL computes the inverse half versed sine as acos(1 - 2*x).
func qahaversinOrNULL(q, epsilon *Number) *Number {
	return qacos(qsub(qone, qmuli(q, 2)), epsilon)
}

// qhacoversin computes the half coversed sine: coversin(x) / 2.
func qhacoversin(q, epsilon *Number) *Number { return qdivi(qcoversin(q, epsilon), 2) }

// qahacoversinOrNULL computes the inverse half coversed sine as asin(1 - x).
func qahacoversinOrNULL(q, epsilon *Number) *Number { return qasin(qsub(qone, q), epsilon) }

// qhavercos computes the half versed cosine: vercos(x) / 2.
func qhavercos(q, epsilon *Number) *Number { return qdivi(qvercos(q, epsilon), 2) }

// qahavercosOrNULL computes the inverse half versed cosine as acos(1 - 2*x).
func qahavercosOrNULL(q, epsilon *Number) *Number {
	return qacos(qsub(qone, qmuli(q, 2)), epsilon)
}

// qhacovercos computes the half coversed cosine: covercos(x) / 2.
func qhacovercos(q, epsilon *Number) *Number { return qdivi(qcovercos(q, epsilon), 2) }

// qahacovercosOrNULL computes the inverse half coversed cosine as
// acos(1 - x).
func qahacovercosOrNULL(q, epsilon *Number) *Number { return qacos(qsub(qone, q), epsilon) }

// qexsec computes the exterior secant: sec(x) - 1.
func qexsec(q, epsilon *Number) *Number { return qsub(qsec(q, epsilon), qone) }

// qaexsecOrNULL computes the inverse exterior secant as asec(x + 1).
func qaexsecOrNULL(q, epsilon *Number) *Number { return qasec(qinc(q), epsilon) }

// qexcsc computes the exterior cosecant: csc(x) - 1.
func qexcsc(q, epsilon *Number) *Number { return qsub(qcsc(q, epsilon), qone) }

// qaexcscOrNULL computes the inverse exterior cosecant as acsc(x + 1).
func qaexcscOrNULL(q, epsilon *Number) *Number { return qacsc(qinc(q), epsilon) }

// qcrd computes the chord of a unit circle: 2 * sin(x / 2).
func qcrd(q, epsilon *Number) *Number { return qmuli(qsin(qdivi(q, 2), epsilon), 2) }

// qacrdOrNULL computes the inverse chord of a unit circle as 2 * asin(x / 2).
func qacrdOrNULL(q, epsilon *Number) *Number {
	asin := qasin(qdivi(q, 2), epsilon)
	if asin == nil {
		return nil
	}
	return qmuli(asin, 2)
}

// qcas computes cos(x) + sin(x).
func qcas(q, epsilon *Number) *Number {
	if qiszero(epsilon) {
		mathError("Zero epsilon value for cosine")
	}
	if qiszero(q) {
		return qone
	}
	n := -qilog2(epsilon)
	if n < 0 {
		return qzero
	}
	sin, cos := qsincos(q, n+2)
	return qqadd(qmappr(cos, epsilon, conf.triground), qmappr(sin, epsilon, conf.triground))
}

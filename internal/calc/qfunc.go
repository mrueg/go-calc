package calc

// checkEpsilon reports whether q is a valid epsilon: 0 < q < 1.
func checkEpsilon(q *Number) bool {
	return q != nil && qispos(q) && qreli(q, 1) < 0
}

// setepsilon sets the default epsilon for approximate calculations.
func setepsilon(q *Number) {
	if !checkEpsilon(q) {
		mathError("Invalid value for epsilon: must be: 0 < epsilon < 1")
	}
	conf.epsilonprec = qprecision(q)
	conf.epsilon = q
}

// modresidue returns the number congruent to z modulo m which is selected by
// config("mod"): z itself or the negative number z - |m|.  z is between 0 and
// |m|.
func modresidue(z, m zvalue) *Number {
	rnd := conf.mod
	neg := rnd&4 == 0 && zisneg(m)
	if rnd&1 != 0 {
		neg = !neg
	}
	z2 := zsub(z, zabs(m))
	if rnd&16 != 0 {
		// Take the one closer to zero.
		if t := zabsrel(z, z2); t != 0 {
			neg = t > 0
		}
	}
	if neg {
		return qzint(z2)
	}
	return qzint(z)
}

// qminv returns the inverse of one number modulo another.
// That is, it finds x such that:
//
//	q1 * x = 1 (mod q2)
//
// It returns zero if the numbers are not relatively prime.
func qminv(q1, q2 *Number) *Number {
	if qisfrac(q1) || qisfrac(q2) {
		mathError("Non-integers for minv")
	}
	if qiszero(q2) {
		if qisunit(q1) {
			return q1
		}
		return qzero
	}
	if qisunit(q2) {
		return qzero
	}
	var inv zvalue
	if zmodinv(q1.num, zabs(q2.num), &inv) {
		return qzero
	}
	return modresidue(inv, q2.num)
}

// qpowermod returns the residue modulo an integer (q3) of an integer (q1)
// raised to a positive integer (q2) power.
func qpowermod(q1, q2, q3 *Number) *Number {
	if qisfrac(q1) || qisfrac(q2) || qisfrac(q3) {
		mathError("Non-integers for pmod")
	}
	if qisneg(q2) {
		mathError("Negative power for pmod")
	}
	if qiszero(q3) {
		return qpowi(q1, q2)
	}
	if qisunit(q3) {
		return qzero
	}
	z := zpowermod(q1.num, q2.num, zabs(q3.num))
	if ziszero(z) {
		return qzero
	}
	return modresidue(z, q3.num)
}

// qpowi raises a number to an integral power.
func qpowi(q1, q2 *Number) *Number {
	if qisfrac(q2) {
		mathError("Raising number to fractional power")
	}
	num, den := zabs(q1.num), q1.den
	power := zabs(q2.num)
	neg := qisneg(q1) && zisodd(power)
	invert := qisneg(q2)
	switch {
	case ziszero(num) && !ziszero(power):
		if invert {
			mathError("Zero raised to negative power")
		}
		return qzero
	case zisunit(num) && zisunit(den):
		if neg {
			return q1
		}
		return qone
	case ziszero(power):
		return qone
	case zisunit(power):
		if invert {
			return qinv(q1)
		}
		return q1
	}
	if !zisunit(num) {
		num = zpowi(num, power)
	}
	if !zisunit(den) {
		den = zpowi(den, power)
	}
	if invert {
		num, den = den, num
	}
	return &Number{zsetsign(num, neg), den}
}

// qhypot computes the hypotenuse sqrt(q1^2 + q2^2) of a right triangle within
// the specified error.
func qhypot(q1, q2, epsilon *Number) *Number {
	if qiszero(epsilon) {
		mathError("Zero epsilon value for hypot")
	}
	if qiszero(q1) {
		return qqabs(q2)
	}
	if qiszero(q2) {
		return qqabs(q1)
	}
	return qsqrt(qqadd(qsquare(q1), qsquare(q2)), epsilon, conf.triground)
}

// qlegtoleg calculates the second leg of a right triangle with unit
// hypotenuse from the first within the specified error.  This is
// sqrt(1 - q^2), or the negative square root if wantneg is set.
func qlegtoleg(q, epsilon *Number, wantneg bool) *Number {
	if qiszero(epsilon) {
		mathError("Zero epsilon value for ltol")
	}
	if qisunit(q) {
		return qzero
	}
	if qiszero(q) {
		if wantneg {
			return qnegone
		}
		return qone
	}
	if zabsrel(q.num, q.den) >= 0 {
		mathError("Leg too large for ltol")
	}
	res := qsqrt(qsub(qone, qsquare(q)), epsilon, conf.triground)
	if wantneg {
		return qneg(res)
	}
	return res
}

// halfRound returns the rounding for a calculation whose argument has been
// rounded to the nearest integer.  s is the sign of the error of the
// argument.  Rounding the result away from the error keeps it on the right
// side of the exact value.
func halfRound(s int) int {
	switch {
	case s < 0:
		return 1
	case s > 0:
		return 0
	default:
		return 16
	}
}

// qsqrt computes the square root of a real number.
// The type of rounding, if any, depends on rnd.
// If rnd & 32 is nonzero, the result is exact for square numbers;
// if rnd & 64 is nonzero, the negative square root is returned;
// if rnd < 32, the result is rounded to a multiple of epsilon
// up, down, etc. depending on bits 0, 2, 4 of rnd.
func qsqrt(q, epsilon *Number, rnd int) *Number {
	if qisneg(q) {
		mathError("Square root of negative number for qsqrt")
	}
	if qiszero(q) {
		return qzero
	}
	if qiszero(epsilon) {
		mathError("Zero epsilon for qsqrt")
	}
	neg := rnd&64 != 0
	sign, esign := b2i(neg), b2i(qisneg(epsilon))
	rs := rnd & 25
	if rs&8 == 0 {
		rs ^= esign
	}
	if rnd&2 != 0 {
		rs ^= sign ^ esign
	}
	if rnd&4 != 0 {
		rs ^= esign
	}
	toInt := zisunit(q.den) && qisunit(epsilon)
	if rnd&32 != 0 || toInt {
		var num, den zvalue
		s := zsqrt(q.num, &num, rs)
		if toInt {
			if ziszero(num) {
				return qzero
			}
			return qzint(zsetsign(num, neg))
		}
		if s == 0 && zsqrt(q.den, &den, 0) == 0 {
			return &Number{zsetsign(num, neg), den}
		}
	}

	// Find the multiple mul of epsilon.  up says what remains to be done:
	// add one if it is positive, nothing if it is negative, and one of
	// these as selected by rnd if it is zero.
	num := zmul(zsquare(epsilon.den), q.num)
	den := zmul(zsquare(epsilon.num), q.den)
	var quo, mul zvalue
	up := -1
	if rnd&16 != 0 {
		// The lowest bit of twice the square root shows which multiple
		// is the nearest.
		var twice zvalue
		s1 := zquo(zshift(num, 2), den, &quo, 16)
		s2 := zsqrt(quo, &twice, halfRound(s1))
		mul = zshift(twice, -1)
		if zisodd(twice) {
			up = s1 + s2
		}
	} else {
		s1 := zquo(num, den, &quo, 0)
		s2 := zsqrt(quo, &mul, 0)
		if s1+s2 != 0 {
			up = 0
		}
	}
	if up == 0 {
		if rnd&8 != 0 {
			up = (rs ^ int(mul.Bit(0))) & 1
		} else {
			up = rs ^ sign
		}
	}
	if up > 0 {
		mul = zadd(mul, one)
	}
	if ziszero(mul) {
		return qzero
	}
	num, den = zreduce(mul, epsilon.den)
	return &Number{zmul(zsetsign(num, neg), zabs(epsilon.num)), den}
}

// qisqrt calculates the integral part of the square root of a number.
// Example:  qisqrt(13) = 3.
func qisqrt(q *Number) *Number {
	if qisneg(q) {
		mathError("Square root of negative number for isqrt")
	}
	if qiszero(q) {
		return qzero
	}
	z := q.num
	if qisfrac(q) {
		zquo(q.num, q.den, &z, 0)
	}
	r := qalloc()
	zsqrt(z, &r.num, 0)
	return r
}

// qissquare reports whether a number is an exact square.
func qissquare(q *Number) bool {
	return zissquare(q.num) && (qisint(q) || zissquare(q.den))
}

// qiroot computes the greatest integer of the q2-th root of q1.
// Example:  qiroot(85, 3) = 4.
func qiroot(q1, q2 *Number) *Number {
	if !qispos(q2) || qisfrac(q2) {
		mathError("Taking number to bad root value")
	}
	if qiszero(q1) {
		return qzero
	}
	if qisone(q1) || qisone(q2) {
		return q1
	}
	if qistwo(q2) {
		return qisqrt(q1)
	}
	z := q1.num
	if qisfrac(q1) {
		zquo(q1.num, q1.den, &z, 0)
	}
	return qzint(zroot(z, q2.num))
}

// qilog2 returns the greatest integer of the base 2 log of a number.
// This is the number such that  1 <= x / 2^qilog2(x) < 2.
// Examples:  qilog2(8) = 3, qilog2(1.3) = 0, qilog2(1/7) = -3.
func qilog2(q *Number) int {
	if qiszero(q) {
		mathError("Zero argument for ilog2")
	}
	n := zhighbit(q.num)
	if qisint(q) {
		return n
	}
	n -= zhighbit(q.den)
	num, den := q.num, q.den
	if n > 0 {
		den = zshift(den, n)
	} else {
		num = zshift(num, -n)
	}
	if zabsrel(num, den) < 0 {
		n--
	}
	return n
}

// ilogfrac returns the greatest integer of the log of a fraction, given a
// function which does that for positive integers.
func ilogfrac(q *Number, zilog func(zvalue) int) int {
	num := zabs(q.num)
	var z zvalue
	if zrel(num, q.den) > 0 {
		zquo(num, q.den, &z, 0)
		return zilog(z)
	}
	if zisunit(num) {
		z = zsub(q.den, one)
	} else {
		zquo(q.den, num, &z, 0)
	}
	return -zilog(z) - 1
}

// qilog10 returns the greatest integer of the base 10 log of a number.
// This is the number such that  1 <= x / 10^qilog10(x) < 10.
// Examples:  qilog10(100) = 2, qilog10(12.3) = 1, qilog10(.023) = -2.
func qilog10(q *Number) int {
	if qiszero(q) {
		mathError("Zero argument for ilog10")
	}
	if qisint(q) {
		return zlog10(zabs(q.num), nil)
	}
	return ilogfrac(q, func(z zvalue) int { return zlog10(z, nil) })
}

// qilog returns the integer floor of the logarithm of a number relative to
// a specified integral base, or nil for zero.
func qilog(q *Number, base zvalue) *Number {
	if qiszero(q) {
		return nil
	}
	if qisunit(q) {
		return qzero
	}
	if qisint(q) {
		return itoq(zlog(q.num, base))
	}
	return itoq(ilogfrac(q, func(z zvalue) int { return zlog(z, base) }))
}

// qdigits returns the number of digits in the representation to a specified
// base of the integral part of a number.
//
// Examples: qdigits(3456,10) = 4, qdigits(-23.45, 10) = 2.
//
// One should remember these special cases:
//
//	digits(12.3456) == 2    computes with the integer part only
//	digits(-1234) == 4      computes with the absolute value only
//	digits(0) == 1          special case
//	digits(-0.123) == 1     combination of all of the above
func qdigits(q *Number, base zvalue) int {
	if zabsrel(q.num, q.den) < 0 {
		return 1
	}
	z := q.num
	if qisfrac(q) {
		zquo(q.num, q.den, &z, 2)
	}
	return 1 + zlog(z, base)
}

// qdigit returns the digit at the specified place in the expansion to
// specified base of a rational number.  The places specified by dpos are
// numbered from the "units" place just before the "decimal" point, so that
// negative dpos indicates the (-dpos)th place to the right of the point.
// Examples: qdigit(1234.5678, 1, 10) = 3, qdigit(1234.5678, -3, 10) = 7.
// The signs of the number and the base are ignored.  The result is nil if the
// base is invalid.
func qdigit(q *Number, dpos, base zvalue) *Number {
	if zisabsleone(base) {
		return nil
	}
	base = zabs(base)
	if qiszero(q) || (qisint(q) && zisneg(dpos)) || (zge31b(dpos) && !zisneg(dpos)) {
		return qzero
	}

	// Write q as num / den * base^k with den relatively prime to base.
	var num zvalue
	den := q.den
	k := zfacrem(q.num, base, &num)
	if k == 0 {
		num = q.num
		var rem zvalue
		if n := zgcdrem(q.den, base, &rem); n > 0 {
			num = zmul(zequo(zpowi(base, itoz(n)), zequo(q.den, rem)), q.num)
			den = rem
			k = -n
		}
	}

	var res zvalue
	if places := zsub(dpos, itoz(k)); !zisneg(places) {
		zquo(num, zmul(den, zpowi(base, places)), &res, 0)
	} else {
		if zisunit(den) {
			return qzero
		}
		var inv zvalue
		pow := zpowermod(base, zneg(places), den)
		zmod(num, den, &res, 0)
		zmod(zmul(pow, res), den, &res, 0)
		zmodinv(den, base, &inv)
		res = zmul(zsub(base, inv), res)
	}
	zmod(res, base, &res, 0)
	if ziszero(res) {
		return qzero
	}
	if zisone(res) {
		return qone
	}
	return qzint(res)
}

// qisset reports whether a bit is set at the specified bit position in a
// number.  The lowest bit of the integral part of a number is the zeroth
// bit position.  Negative bit positions indicate bits to the right of the
// binary decimal point.  Examples: qisset(17.1, 0) = 1, qisset(17.1, -1) = 0.
func qisset(q *Number, n int) bool {
	if qiszero(q) || (qisint(q) && n < 0) {
		return false
	}
	if n < 0 {
		return zisodd(qint(qscale(q, -n)).num)
	}
	return zisset(qint(q).num, n)
}

// qfact computes the factorial of an integer.
func qfact(q *Number) *Number {
	if qisfrac(q) {
		mathError("Non-integral factorial")
	}
	if qiszero(q) || zisone(q.num) {
		return qone
	}
	return qzint(zfact(q.num))
}

// qpfact computes the product of the primes less than or equal to a number.
func qpfact(q *Number) *Number {
	if qisfrac(q) {
		mathError("Non-integral factorial")
	}
	return qzint(zpfact(q.num))
}

// qlcmfact computes the lcm of all the numbers less than or equal to a number.
func qlcmfact(q *Number) *Number {
	if qisfrac(q) {
		mathError("Non-integral lcmfact")
	}
	return qzint(zlcmfact(q.num))
}

// qperm computes the permutation function  q1 * (q1-1) * ... * (q1-q2+1).
func qperm(q1, q2 *Number) *Number {
	if qisfrac(q2) {
		mathError("Non-integral second arg for permutation")
	}
	if qiszero(q2) {
		return qone
	}
	if qisone(q2) {
		return q1
	}
	if qisint(q1) && !qisneg(q1) {
		if qrel(q2, q1) > 0 {
			return qzero
		}
		if qispos(q2) {
			return qzint(zperm(q1.num, q2.num))
		}
	}
	if zge31b(q2.num) {
		mathError("Too large arg2 for permutation")
	}
	n := qtoi(q2)
	if n > 0 {
		r := q1
		for range n - 1 {
			q1 = qdec(q1)
			r = qmul(r, q1)
		}
		return r
	}
	q1 = qinc(q1)
	r := qinv(q1)
	for range -n - 1 {
		q1 = qinc(q1)
		r = qqdiv(r, q1)
	}
	return r
}

// qcomb computes the combinatorial function  q(q - 1) ...(q - n + 1)/n!
// for a nonnegative integer n.  It returns nil if n is too large.
func qcomb(q, n *Number) *Number {
	if !qisint(n) || qisneg(n) {
		mathError("Bad second arg in call to qcomb!")
	}
	if qisint(q) {
		var z zvalue
		switch zcomb(q.num, n.num, &z) {
		case 0:
			return qzero
		case 1:
			return qone
		case -1:
			return qnegone
		case 2:
			return q
		case -2:
			return nil
		}
		return qzint(z)
	}
	if zge31b(n.num) {
		return nil
	}
	r := q
	for j := 2; j <= ztoi(n.num); j++ {
		q = qdec(q)
		r = qdivi(qmul(r, q), j)
	}
	return r
}

// qcatalan computes the Catalan number comb(2*q, q)/(q+1) of an integer.  It
// returns nil if q is too large.
func qcatalan(q *Number) *Number {
	if qisneg(q) {
		return qzero
	}
	comb := qcomb(qscale(q, 1), q)
	if comb == nil {
		return nil
	}
	return qqdiv(comb, qinc(q))
}

// qjacobi computes the Jacobi function (a / b).
// -1 => a is not quadratic residue mod b
// 1 => b is composite, or a is quad residue of b
// 0 => b is even or b < 0
func qjacobi(q1, q2 *Number) *Number {
	if qisfrac(q1) || qisfrac(q2) {
		mathError("Non-integral arguments for jacobi")
	}
	return itoq(zjacobi(q1.num, q2.num))
}

// qfib computes the Fibonacci number F(q).
func qfib(q *Number) *Number {
	if qisfrac(q) {
		mathError("Non-integral Fibonacci number")
	}
	return qzint(zfib(q.num))
}

// qtrunc truncates a number to the specified number of decimal places.
func qtrunc(q1, q2 *Number) *Number {
	if qisfrac(q2) || !zistiny(q2.num) {
		mathError("Bad number of places for qtrunc")
	}
	return qmappr(q1, qtenpow(-qtoi(q2)), 2)
}

// qbtrunc truncates a number to the specified number of binary places.
// Specifying zero places makes the result identical to qint.
func qbtrunc(q1, q2 *Number) *Number {
	if qisfrac(q2) || !zistiny(q2.num) {
		mathError("Bad number of places for qtrunc")
	}
	return qmappr(q1, qbitvalue(-qtoi(q2)), 2)
}

// qbround rounds a number to a specified number of binary places, or of
// significant bits if rnd & 32 is nonzero.
func qbround(q *Number, places int, rnd int) *Number {
	if qiszero(q) {
		return qzero
	}
	if rnd&32 != 0 {
		places -= qilog2(q) + 1
	}
	return qmappr(q, qbitvalue(-places), rnd&31)
}

// qround rounds a number to a specified number of decimal places, or of
// significant digits if rnd & 32 is nonzero.
func qround(q *Number, places int, rnd int) *Number {
	if qiszero(q) {
		return qzero
	}
	if rnd&32 != 0 {
		places -= qilog10(q) + 1
	}
	return qmappr(q, qtenpow(-places), rnd&31)
}

// qmappr approximates a number by a multiple of e.  Whether rounding is down,
// up, etc. is determined by rnd.
func qmappr(q, e *Number, rnd int) *Number {
	if qiszero(e) {
		return q
	}
	if qiszero(q) {
		return qzero
	}
	var mul zvalue
	zquo(zmul(q.num, e.den), zmul(q.den, e.num), &mul, rnd)
	if ziszero(mul) {
		return qzero
	}
	num, den := zreduce(mul, e.den)
	return &Number{zmul(num, e.num), den}
}

// qcfappr determines the smallest-denominator rational number in the interval
// of length abs(epsilon) (< 1) with center or one end at q, or, if
// abs(epsilon) >= 1, the number nearest above or nearest below q with
// denominator not exceeding abs(epsilon).
// Whether the approximation is nearest above or nearest below is
// determined by rnd and the signs of epsilon and q.
func qcfappr(q, epsilon *Number, rnd int) *Number {
	if qiszero(epsilon) || qisint(q) {
		return q
	}
	esign := qisneg(epsilon)
	bnddencase := zabsrel(epsilon.num, epsilon.den) >= 0
	var denbnd, f, g zvalue
	if bnddencase {
		zquo(zabs(epsilon.num), epsilon.den, &denbnd, 0)
		if zrel(q.den, denbnd) <= 0 {
			return q
		}
	} else {
		if rnd&16 != 0 {
			epsilon = qscale(epsilon, -1)
		}
		f, g = zreduce(q.den, epsilon.den)
		f = zabs(zmul(epsilon.num, f))
	}

	// s is the side of q on which the current convergent has to be: above
	// if it is positive, below if negative, any if zero.
	s := 0
	if rnd&16 == 0 || zistwo(q.den) {
		s = 1
		if esign {
			s = -s
		}
		if rnd&1 != 0 {
			s = -s
		}
		if rnd&2 != 0 && qisneg(q) != esign {
			s = -s
		}
		if rnd&4 != 0 && esign {
			s = -s
		}
	}

	// Compute the convergents num/den of the continued fraction of q.
	oldnum, oldden, oldrem := one, zero, q.den
	den := one
	var num, rem, err, bound zvalue
	zdiv(q.num, q.den, &num, &rem, 0)
	for {
		if !bnddencase {
			bound = zmul(f, den)
			err = zmul(g, rem)
			if ziszero(rem) || (s >= 0 && zrel(bound, err) >= 0) {
				break
			}
		}
		var quot, newrem zvalue
		zdiv(oldrem, rem, &quot, &newrem, 0)
		oldrem, rem = rem, newrem
		oldden, den = den, zadd(zmul(quot, den), oldden)
		oldnum, num = num, zadd(zmul(quot, num), oldnum)
		if bnddencase && zrel(den, denbnd) >= 0 {
			break
		}
		s = -s
	}

	// Go back by k times the previous convergent.
	var k zvalue
	if bnddencase {
		if s > 0 {
			return &Number{oldnum, oldden}
		}
		zquo(zsub(den, denbnd), oldden, &k, 1)
	} else {
		if s < 0 {
			return q
		}
		zquo(zsub(bound, err), zadd(zmul(f, oldden), zmul(g, oldrem)), &k, 0)
	}
	if !ziszero(k) {
		num = zsub(num, zmul(k, oldnum))
		den = zsub(den, zmul(k, oldden))
	}
	if bnddencase && s == 0 {
		rem = zadd(rem, zmul(k, oldrem))
		if zrel(zmul(rem, oldden), zmul(den, oldrem)) >= 0 {
			return &Number{oldnum, oldden}
		}
	}
	return &Number{num, den}
}

// qcfsim calculates the nearest-above, or nearest-below, or nearest, number
// with denominator less than that of the given number, the choice between
// possibilities being determined by the parameter rnd.
func qcfsim(q *Number, rnd int) *Number {
	if qiszero(q) && rnd&26 != 0 {
		return qzero
	}
	var above bool
	if rnd&24 != 0 {
		above = qisneg(q)
	} else {
		above = (rnd&1 != 0) != (rnd&2 != 0 && qisneg(q))
	}
	if qisint(q) {
		if rnd&8 != 0 && rnd&16 == 0 {
			return qzero
		}
		if above {
			return qinc(q)
		}
		return qdec(q)
	}
	if zistwo(q.den) {
		if rnd&16 != 0 {
			above = !above
		}
		if above {
			return qzint(zshift(zadd(q.num, one), -1))
		}
		return qzint(zshift(zsub(q.num, one), -1))
	}
	var den zvalue
	zmodinv(q.num, q.den, &den)
	den2 := zsub(q.den, den)
	if rnd&24 != 0 {
		above = (zrel(den, den2) < 0) != (rnd&16 == 0)
	}
	if above {
		return &Number{zequo(zadd(zmul(den2, q.num), one), q.den), den2}
	}
	return &Number{zequo(zsub(zmul(den, q.num), one), q.den), den}
}

// qnear compares the distance of two numbers with abs(epsilon).  The result
// is negative if it is less than epsilon, zero if it is equal to epsilon, and
// positive if it is greater than epsilon.
func qnear(q1, q2, epsilon *Number) int {
	if qiszero(epsilon) {
		return b2i(qcmp(q1, q2))
	}
	return qrel(qqabs(qsub(q1, q2)), qqabs(epsilon))
}

// qgcd computes the greatest common divisor of two numbers.
func qgcd(q1, q2 *Number) *Number {
	switch {
	case q1 == q2:
		return qqabs(q1)
	case qisfrac(q1) || qisfrac(q2):
		return &Number{zgcd(q1.num, q2.num), zlcm(q1.den, q2.den)}
	case qiszero(q1):
		return qqabs(q2)
	case qiszero(q2):
		return qqabs(q1)
	}
	z := zgcd(q1.num, q2.num)
	if zisunit(z) {
		return qone
	}
	return qzint(z)
}

// qlcm computes the least common multiple of two numbers.
func qlcm(q1, q2 *Number) *Number {
	switch {
	case qiszero(q1) || qiszero(q2):
		return qzero
	case q1 == q2 || qisunit(q2):
		return qqabs(q1)
	case qisunit(q1):
		return qqabs(q2)
	}
	q := qzint(zlcm(q1.num, q2.num))
	if qisfrac(q1) || qisfrac(q2) {
		q.den = zgcd(q1.den, q2.den)
	}
	return q
}

// qfacrem removes all occurrences of the specified factor from a number.
// The returned number is always positive or zero.
func qfacrem(q1, q2 *Number) *Number {
	if qisfrac(q1) || qisfrac(q2) {
		mathError("Non-integers for factor removal")
	}
	if qiszero(q2) {
		return qqabs(q1)
	}
	if qiszero(q1) {
		return qzero
	}
	var rem zvalue
	count := zfacrem(q1.num, q2.num, &rem)
	if zisunit(rem) {
		return qone
	}
	if count == 0 && !qisneg(q1) {
		return q1
	}
	return qzint(rem)
}

// qgcdrem divides one number by the gcd of it with another number repeatedly
// until the number is relatively prime.
func qgcdrem(q1, q2 *Number) *Number {
	if qisfrac(q1) || qisfrac(q2) {
		mathError("Non-integers for gcdrem")
	}
	if qiszero(q2) {
		return qone
	}
	if qiszero(q1) {
		return qzero
	}
	var rem zvalue
	if zgcdrem(q1.num, q2.num, &rem) == 0 {
		return qqabs(q1)
	}
	if zisunit(rem) {
		return qone
	}
	if !zcmp(q1.num, rem) {
		return q1
	}
	return qzint(rem)
}

// qlowfactor returns the lowest prime factor of a number.
// The search is conducted for the specified number of primes.
// It returns one if no factor was found.
func qlowfactor(q1, q2 *Number) *Number {
	if qisfrac(q1) || qisfrac(q2) {
		mathError("Non-integers for lowfactor")
	}
	count := ztoi(q2.num)
	if count < 0 || count > PIX_32B {
		mathError("lowfactor count is too large")
	}
	return utoq(zlowfactor(q1.num, count))
}

// qdecplaces returns the number of places after the decimal point needed to
// exactly represent the specified number as a real number.  Integers return
// zero, and non-terminating decimals return minus one.  Examples:
// qdecplaces(1.23) = 2, qdecplaces(3) = 0, qdecplaces(1/7) = -1.
func qdecplaces(q *Number) int {
	if qisint(q) {
		return 0
	}
	var rem zvalue
	fivepow := zfacrem(q.den, itoz(5), &rem)
	if !zisonebit(rem) {
		return -1
	}
	return max(zlowbit(rem), fivepow)
}

// qplaces returns, if possible, the minimum number of places after the
// decimal point needed to exactly represent q with the specified base.
// Integers return 0 and numbers with non-terminating expansions -1.
// It returns -2 if the base is inadmissible.
func qplaces(q *Number, base zvalue) int {
	switch {
	case !zcmp(base, ten):
		return qdecplaces(q)
	case zisabsleone(base):
		return -2
	case qisint(q):
		return 0
	case zisonebit(base):
		if !zisonebit(q.den) {
			return -1
		}
		return 1 + (zlowbit(q.den)-1)/zlowbit(base)
	}
	var rem zvalue
	count := zgcdrem(q.den, base, &rem)
	if count == 0 || !zisunit(rem) {
		return -1
	}
	return count
}

// qprimetest performs a probabilistic primality test (algorithm P in Knuth).
// It returns false if q1 is definitely not prime, or true if it is probably
// prime.
//
// The absolute value of the 2nd arg determines how many times
// to check for primality.  If 2nd arg < 0, then the trivial
// check is omitted.  The 3rd arg determines how tests to
// initially skip.
func qprimetest(q1, q2, q3 *Number) bool {
	if qisfrac(q1) || qisfrac(q2) || qisfrac(q3) {
		mathError("Bad arguments for ptest")
	}
	if zge24b(q2.num) {
		mathError("ptest count >= 2^24")
	}
	return zprimetest(q1.num, ztoi(q2.num), q3.num)
}

// qispowerof2 returns the base 2 logarithm of q if q is an integer power of
// 2, and reports whether it is.
func qispowerof2(q *Number) (*Number, bool) {
	var log2 uint64
	switch {
	case !qispos(q):
		return nil, false
	case qisint(q) && zispowerof2(q.num, &log2):
		return utoq(log2), true
	case qisreciprocal(q) && zispowerof2(q.den, &log2):
		return qneg(utoq(log2)), true
	}
	return nil, false
}

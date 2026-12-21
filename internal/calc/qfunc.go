package calc

// checkEpsilon: verify that 0 < epsilon < 1
//
// given:
//
//	q       epsilon or eps argument
//
// returns:
//
//	false   q is NULL or q <= 0 or q >= 1
//	true    0 < q < 1
func checkEpsilon(q *Number) bool {
	if q == nil || qisneg(q) || qiszero(q) || qisone(q) || qreli(q, 1) > 0 {
		return false
	}
	return true
}

// setepsilon: Set the default epsilon for approximate calculations.
// This must be greater than zero.
//
// given:
//
//	q               number to be set as the new epsilon
func setepsilon(q *Number) {
	if !checkEpsilon(q) {
		mathError("Invalid value for epsilon: must be: 0 < epsilon < 1")
	}
	conf.epsilonprec = qprecision(q)
	conf.epsilon = q
}

// qminv: Return the inverse of one number modulo another.
// That is, find x such that:
//
//	Ax = 1 (mod B)
//
// Returns zero if the numbers are not relatively prime (temporary hack).
func qminv(q1 *Number, q2 *Number) *Number {
	var z1 zvalue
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
	rnd := conf.mod
	var s int
	if rnd&4 != 0 {
		s = 0
	} else {
		s = b2i(zisneg(q2.num))
	}
	if rnd&1 != 0 {
		s ^= 1
	}
	tmp := q2.num
	tmp = zabs(tmp)
	if zmodinv(q1.num, tmp, &z1) {
		return qzero
	}
	z2 := zsub(tmp, z1)
	if rnd&16 != 0 {
		t := zrel(z1, z2)
		if t < 0 {
			s = 0
		} else if t > 0 {
			s = 1
		}
	}
	r := qalloc()
	if s != 0 {
		z2 = zsetsign(z2, true)
		r.num = z2
		return r
	}
	r.num = z1
	return r
}

// qpowermod: Return the residue modulo an integer (q3) of an integer (q1)
// raised to a positive integer (q2) power.
func qpowermod(q1 *Number, q2 *Number, q3 *Number) *Number {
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
	rnd := conf.mod
	var s int
	if rnd&4 != 0 {
		s = 0
	} else {
		s = b2i(zisneg(q3.num))
	}
	if rnd&1 != 0 {
		s ^= 1
	}
	tmp := q3.num
	tmp = zabs(tmp)
	z1 := zpowermod(q1.num, q2.num, tmp)
	if ziszero(z1) {
		return qzero
	}
	z2 := zsub(tmp, z1)
	if rnd&16 != 0 {
		t := zrel(z1, z2)
		if t < 0 {
			s = 0
		} else if t > 0 {
			s = 1
		}
	}
	r := qalloc()
	if s != 0 {
		z2 = zsetsign(z2, true)
		r.num = z2
		return r
	}
	r.num = z1
	return r
}

// qpowi: Return the power function of one number with another.
// The power must be integral.
//
//	q3 = qpowi(q1, q2);
func qpowi(q1 *Number, q2 *Number) *Number {
	var r *Number
	var sign bool
	var num zvalue
	if qisfrac(q2) {
		mathError("Raising number to fractional power")
	}
	num = q1.num
	zden := q1.den
	z2 := q2.num
	sign = zisneg(num) && zisodd(z2)
	invert := zisneg(z2)
	num = zabs(num)
	z2 = zabs(z2)
	if ziszero(num) && !ziszero(z2) {
		if invert {
			mathError("Zero raised to negative power")
		}
		return qzero
	}
	if zisunit(num) && zisunit(zden) {
		if sign {
			r = q1
		} else {
			r = qone
		}
		return r
	}
	if ziszero(z2) {
		return qone
	}
	if zisunit(z2) {
		if invert {
			return qinv(q1)
		}
		return q1
	}
	r = qalloc()
	if !zisunit(num) {
		r.num = zpowi(num, z2)
	}
	if !zisunit(zden) {
		r.den = zpowi(zden, z2)
	}
	if invert {
		z2 = r.num
		r.num = r.den
		r.den = z2
	}
	r.num = zsetsign(r.num, sign)
	return r
}

// qhypot: Given the legs of a right triangle, compute its hypotenuse within
// the specified error.  This is sqrt(a^2 + b^2).
func qhypot(q1 *Number, q2 *Number, epsilon *Number) *Number {
	if qiszero(epsilon) {
		mathError("Zero epsilon value for hypot")
	}
	if qiszero(q1) {
		return qqabs(q2)
	}
	if qiszero(q2) {
		return qqabs(q1)
	}
	tmp1 := qsquare(q1)
	tmp2 := qsquare(q2)
	tmp3 := qqadd(tmp1, tmp2)
	tmp1 = qsqrt(tmp3, epsilon, conf.triground)
	return tmp1
}

// qlegtoleg: Given one leg of a right triangle with unit hypotenuse, calculate
// the other leg within the specified error.  This is sqrt(1 - a^2).
// If the wantneg flag is nonzero, then negative square root is returned.
func qlegtoleg(q *Number, epsilon *Number, wantneg bool) *Number {
	var num zvalue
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
	num = q.num
	num = zabs(num)
	if zrel(num, q.den) >= 0 {
		mathError("Leg too large for ltol")
	}
	qtmp1 := qsquare(q)
	qtmp2 := qsub(qone, qtmp1)
	res := qsqrt(qtmp2, epsilon, conf.triground)
	if wantneg {
		qtmp1 = qneg(res)
		res = qtmp1
	}
	return res
}

// qsqrt: Compute the square root of a real number.
// Type of rounding if any depends on rnd.
// If rnd & 32 is nonzero, result is exact for square numbers;
// If rnd & 64 is nonzero, the negative square root is returned;
// If rnd < 32, result is rounded to a multiple of epsilon
//
//	up, down, etc. depending on bits 0, 2, 4 of v.
func qsqrt(q1 *Number, epsilon *Number, rnd int) *Number {
	var r *Number
	var tmp1 zvalue
	var tmp2 zvalue
	var quo zvalue
	var mul zvalue
	var s1 int
	var s2 int
	if qisneg(q1) {
		mathError("Square root of negative number for qsqrt")
	}
	if qiszero(q1) {
		return qzero
	}
	sign := b2i((rnd & 64) != 0)
	if qiszero(epsilon) {
		mathError("Zero epsilon for qsqrt")
	}
	etemp := *epsilon
	etemp.num = zabs(etemp.num)
	RS := rnd & 25
	if RS&8 == 0 {
		RS ^= b2i(zisneg(epsilon.num))
	}
	if rnd&2 != 0 {
		RS ^= sign ^ b2i(zisneg(epsilon.num))
	}
	if rnd&4 != 0 {
		RS ^= b2i(zisneg(epsilon.num))
	}
	RR := b2i(zisunit(q1.den) && qisunit(epsilon))
	if rnd&32 != 0 || RR != 0 {
		s1 = zsqrt(q1.num, &tmp1, RS)
		if RR != 0 {
			if ziszero(tmp1) {
				return qzero
			}
			r = qalloc()
			tmp1 = zsetsign(tmp1, sign != 0)
			r.num = tmp1
			return r
		}
		if s1 == 0 {
			s2 = zsqrt(q1.den, &tmp2, 0)
			if s2 == 0 {
				r = qalloc()
				tmp1 = zsetsign(tmp1, sign != 0)
				r.num = tmp1
				r.den = tmp2
				return r
			}
		}
	}
	up := 0
	tmp1 = zsquare(epsilon.den)
	tmp2 = zmul(tmp1, q1.num)
	tmp1 = zsquare(epsilon.num)
	divisor := zmul(tmp1, q1.den)
	if rnd&16 != 0 {
		tmp1 = zshift(tmp2, 2)
		s1 = zquo(tmp1, divisor, &quo, 16)
		s2 = zsqrt(quo, &tmp1, b2i(tern(s1 != 0, s1 < 0, 16 != 0)))
		mul = zshift(tmp1, -1)
		if zword(tmp1, 0)&1 != 0 {
			up = s1 + s2
		} else {
			up = -1
		}
	} else {
		s1 = zquo(tmp2, divisor, &quo, 0)
		s2 = zsqrt(quo, &mul, 0)
		if s1+s2 != 0 {
			up = 0
		} else {
			up = -1
		}
	}
	if up == 0 {
		if rnd&8 != 0 {
			up = (RS ^ int(zword(mul, 0))) & 1
		} else {
			up = RS ^ sign
		}
	}
	if up > 0 {
		tmp2 = zadd(mul, one)
		mul = tmp2
	}
	if ziszero(mul) {
		return qzero
	}
	r = qalloc()
	tmp1, r.den = zreduce(mul, etemp.den)
	tmp1 = zsetsign(tmp1, sign != 0)
	r.num = zmul(tmp1, etemp.num)
	return r
}

// qisqrt: Calculate the integral part of the square root of a number.
// Example:  qisqrt(13) = 3.
func qisqrt(q *Number) *Number {
	var tmp zvalue
	if qisneg(q) {
		mathError("Square root of negative number for isqrt")
	}
	if qiszero(q) {
		return qzero
	}
	r := qalloc()
	if qisint(q) {
		zsqrt(q.num, &r.num, 0)
		return r
	}
	zquo(q.num, q.den, &tmp, 0)
	zsqrt(tmp, &r.num, 0)
	return r
}

// qissquare: Return whether or not a number is an exact square.
func qissquare(q *Number) bool {
	flag := zissquare(q.num)
	if qisint(q) || !flag {
		return flag
	}
	return zissquare(q.den)
}

// qiroot: Compute the greatest integer of the K-th root of a number.
// Example:  qiroot(85, 3) = 4.
func qiroot(q1 *Number, q2 *Number) *Number {
	var tmp zvalue
	if qisneg(q2) || qiszero(q2) || qisfrac(q2) {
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
	r := qalloc()
	if qisint(q1) {
		r.num = zroot(q1.num, q2.num)
		return r
	}
	zquo(q1.num, q1.den, &tmp, 0)
	r.num = zroot(tmp, q2.num)
	return r
}

// qilog2: Return the greatest integer of the base 2 log of a number.
// This is the number such that  1 <= x / log2(x) < 2.
// Examples:  qilog2(8) = 3, qilog2(1.3) = 1, qilog2(1/7) = -3.
//
// given:
//
//	q               number to take log of
func qilog2(q *Number) int {
	var c int
	var tmp2 zvalue
	if qiszero(q) {
		mathError("Zero argument for ilog2")
	}
	if qisint(q) {
		return zhighbit(q.num)
	}
	tmp1 := q.num
	tmp1 = zabs(tmp1)
	n := zhighbit(tmp1) - zhighbit(q.den)
	if n == 0 {
		c = zrel(tmp1, q.den)
	} else if n > 0 {
		tmp2 = zshift(q.den, n)
		c = zrel(tmp1, tmp2)
	} else {
		tmp2 = zshift(tmp1, -n)
		c = zrel(tmp2, q.den)
	}
	if c < 0 {
		n--
	}
	return n
}

// qilog10: Return the greatest integer of the base 10 log of a number.
// This is the number such that  1 <= x / log10(x) < 10.
// Examples:  qilog10(100) = 2, qilog10(12.3) = 1, qilog10(.023) = -2.
//
// given:
//
//	q               number to take log of
func qilog10(q *Number) int {
	var n int
	var tmp2 zvalue
	if qiszero(q) {
		mathError("Zero argument for ilog10")
	}
	tmp1 := q.num
	tmp1 = zabs(tmp1)
	if qisint(q) {
		return zlog10(tmp1, nil)
	}
	if zrel(tmp1, q.den) > 0 {
		zquo(tmp1, q.den, &tmp2, 0)
		n = zlog10(tmp2, nil)
		return n
	}
	if zisunit(tmp1) {
		tmp2 = zsub(q.den, one)
	} else {
		zquo(q.den, tmp1, &tmp2, 0)
	}
	n = -zlog10(tmp2, nil) - 1
	return n
}

// qilog: Return the integer floor of the logarithm of a number relative to
// a specified integral base.
func qilog(q *Number, base zvalue) *Number {
	var n int
	var tmp2 zvalue
	if qiszero(q) {
		return nil
	}
	if qisunit(q) {
		return qzero
	}
	if qisint(q) {
		return itoq(zlog(q.num, base))
	}
	tmp1 := q.num
	tmp1 = zabs(tmp1)
	if zrel(tmp1, q.den) > 0 {
		zquo(tmp1, q.den, &tmp2, 0)
		n = zlog(tmp2, base)
		return itoq(n)
	}
	if zisunit(tmp1) {
		tmp2 = zsub(q.den, one)
	} else {
		zquo(q.den, tmp1, &tmp2, 0)
	}
	n = -zlog(tmp2, base) - 1
	return itoq(n)
}

// qdigits: Return the number of digits in the representation to a specified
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
//
// given:
//
//	q               number to count digits of
func qdigits(q *Number, base zvalue) int {
	var temp zvalue
	if zabsrel(q.num, q.den) < 0 {
		return 1
	}
	if qisint(q) {
		return 1 + zlog(q.num, base)
	}
	zquo(q.num, q.den, &temp, 2)
	n := 1 + zlog(temp, base)
	return n
}

// qdigit: Return the digit at the specified place in the expansion to specified
// base of a rational number.  The places specified by dpos are numbered from
// the "units" place just before the "decimal" point, so that negative
// dpos indicates the (-dpos)th place to the right of the point.
// Examples: qdigit(1234.5678, 1, 10) = 3, qdigit(1234.5678, -3, 10) = 7.
// The signs of the number and the base are ignored.
func qdigit(q *Number, dpos zvalue, base zvalue) *Number {
	var N zvalue
	var D zvalue
	var K zvalue
	var A zvalue
	var B zvalue
	var C zvalue
	base = zabs(base)
	if ziszero(base) || zisunit(base) {
		return nil
	}
	if qiszero(q) || (qisint(q) && zisneg(dpos)) || (zge31b(dpos) && !zisneg(dpos)) {
		return qzero
	}
	k := zfacrem(q.num, base, &N)
	if k == 0 {
		k = zgcdrem(q.den, base, &D)
		if k > 0 {
			A = zequo(q.den, D)
			K = itoz(k)
			B = zpowi(base, K)
			C = zequo(B, A)
			N = zmul(C, q.num)
			k = -k
		} else {
			N = q.num
		}
	}
	if k >= 0 {
		D = q.den
	}
	K = itoz(k)
	if zrel(dpos, K) >= 0 {
		A = zsub(dpos, K)
		B = zpowi(base, A)
		A = zmul(D, B)
		zquo(N, A, &B, 0)
	} else {
		if zisunit(D) {
			return qzero
		}
		A = zsub(K, dpos)
		C = zpowermod(base, A, D)
		zmod(N, D, &A, 0)
		B = zmul(C, A)
		zmod(B, D, &A, 0)
		zmodinv(D, base, &B)
		C = zsub(base, B)
		B = zmul(C, A)
	}
	zmod(B, base, &A, 0)
	if ziszero(A) {
		return qzero
	}
	if zisone(A) {
		return qone
	}
	res := qalloc()
	res.num = A
	return res
}

// qisset: Return whether or not a bit is set at the specified bit position in a
// number.  The lowest bit of the integral part of a number is the zeroth
// bit position.  Negative bit positions indicate bits to the right of the
// binary decimal point.  Examples: qdigit(17.1, 0) = 1, qdigit(17.1, -1) = 0.
func qisset(q *Number, n int) bool {
	var ztmp zvalue
	var res bool
	if qiszero(q) || (qisint(q) && n < 0) {
		return false
	}
	if n >= 0 {
		if qisint(q) {
			return zisset(q.num, n)
		}
		zquo(q.num, q.den, &ztmp, 2)
		res = zisset(ztmp, n)
		return res
	}
	qtmp1 := qscale(q, -n)
	qtmp2 := qint(qtmp1)
	res = (zword(qtmp2.num, 0) & 0x01) != 0
	return res
}

// qfact: Compute the factorial of an integer.
//
//	q2 = qfact(q1);
func qfact(q *Number) *Number {
	if qisfrac(q) {
		mathError("Non-integral factorial")
	}
	if qiszero(q) || zisone(q.num) {
		return qone
	}
	r := qalloc()
	r.num = zfact(q.num)
	return r
}

// qpfact: Compute the product of the primes less than or equal to a number.
//
//	q2 = qpfact(q1);
func qpfact(q *Number) *Number {
	if qisfrac(q) {
		mathError("Non-integral factorial")
	}
	r := qalloc()
	r.num = zpfact(q.num)
	return r
}

// qlcmfact: Compute the lcm of all the numbers less than or equal to a number.
//
//	q2 = qlcmfact(q1);
func qlcmfact(q *Number) *Number {
	if qisfrac(q) {
		mathError("Non-integral lcmfact")
	}
	r := qalloc()
	r.num = zlcmfact(q.num)
	return r
}

// qperm: Compute the permutation function  q1 * (q1-1) * ... * (q1-q2+1).
func qperm(q1 *Number, q2 *Number) *Number {
	var r *Number
	var qtmp1 *Number
	var qtmp2 *Number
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
			r = qalloc()
			r.num = zperm(q1.num, q2.num)
			return r
		}
	}
	if zge31b(q2.num) {
		mathError("Too large arg2 for permutation")
	}
	i := qtoi(q2)
	if i > 0 {
		r = q1
		for preDec(&i) > 0 {
			qtmp1 = qdec(q1)
			qtmp2 = qmul(r, qtmp1)
			q1 = qtmp1
			r = qtmp2
		}
		return r
	}
	i = -i
	qtmp1 = qinc(q1)
	r = qinv(qtmp1)
	for preDec(&i) > 0 {
		qtmp2 = qinc(qtmp1)
		qtmp1 = qqdiv(r, qtmp2)
		r = qtmp1
		qtmp1 = qtmp2
	}
	return r
}

// qcomb: Compute the combinatorial function  q(q - 1) ...(q - n + 1)/n!
// n is to be a nonnegative integer
func qcomb(q *Number, n *Number) *Number {
	var r *Number
	var z zvalue
	if !qisint(n) || qisneg(n) {
		mathError("Bad second arg in call to qcomb!")
	}
	if qisint(q) {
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
		default:
			r = qalloc()
			r.num = z
			return r
		}
	}
	if zge31b(n.num) {
		return nil
	}
	i := ztoi(n.num)
	r = q
	j := 1
	for preDec(&i) > 0 {
		q1 := qdec(q)
		q = q1
		q2 := qmul(r, q)
		r = qdivi(q2, preInc(&j))
	}
	return r
}

// qcatalan: Catalan numbers: catalan(n) = comb(2*n, n)/(n+1)
// To be called only with integer q
func qcatalan(q *Number) *Number {
	if qisneg(q) {
		return qzero
	}
	A := qscale(q, 1)
	B := qcomb(A, q)
	if B == nil {
		return nil
	}
	A = qinc(q)
	res := qqdiv(B, A)
	return res
}

// qjacobi: Compute the Jacobi function (a / b).
// -1 => a is not quadratic residue mod b
// 1 => b is composite, or a is quad residue of b
// 0 => b is even or b < 0
func qjacobi(q1 *Number, q2 *Number) *Number {
	if qisfrac(q1) || qisfrac(q2) {
		mathError("Non-integral arguments for jacobi")
	}
	return itoq(zjacobi(q1.num, q2.num))
}

// qfib: Compute the Fibonacci number F(n).
func qfib(q *Number) *Number {
	if qisfrac(q) {
		mathError("Non-integral Fibonacci number")
	}
	r := qalloc()
	r.num = zfib(q.num)
	return r
}

// qtrunc: Truncate a number to the specified number of decimal places.
func qtrunc(q1 *Number, q2 *Number) *Number {
	if qisfrac(q2) || !zistiny(q2.num) {
		mathError("Bad number of places for qtrunc")
	}
	places := qtoi(q2)
	e := qtenpow(-places)
	r := qmappr(q1, e, 2)
	return r
}

// qbtrunc: Truncate a number to the specified number of binary places.
// Specifying zero places makes the result identical to qint.
func qbtrunc(q1 *Number, q2 *Number) *Number {
	if qisfrac(q2) || !zistiny(q2.num) {
		mathError("Bad number of places for qtrunc")
	}
	places := qtoi(q2)
	e := qbitvalue(-places)
	r := qmappr(q1, e, 2)
	return r
}

// qbround: Round a number to a specified number of binary places.
func qbround(q *Number, places int, rnd int) *Number {
	if qiszero(q) {
		return qzero
	}
	if rnd&32 != 0 {
		places -= qilog2(q) + 1
	}
	e := qbitvalue(-places)
	r := qmappr(q, e, rnd&31)
	return r
}

// qround: Round a number to a specified number of decimal digits.
func qround(q *Number, places int, rnd int) *Number {
	if qiszero(q) {
		return qzero
	}
	if rnd&32 != 0 {
		places -= qilog10(q) + 1
	}
	e := qtenpow(-places)
	r := qmappr(q, e, rnd&31)
	return r
}

// qmappr: Approximate a number to nearest multiple of a given number.  Whether
// rounding is down, up, etc. is determined by rnd.
func qmappr(q *Number, e *Number, rnd int) *Number {
	var mul zvalue
	if qiszero(e) {
		return q
	}
	if qiszero(q) {
		return qzero
	}
	tmp1 := zmul(q.num, e.den)
	tmp2 := zmul(q.den, e.num)
	zquo(tmp1, tmp2, &mul, rnd)
	if ziszero(mul) {
		return qzero
	}
	r := qalloc()
	tmp1, r.den = zreduce(mul, e.den)
	r.num = zmul(tmp1, e.num)
	return r
}

// qcfappr: Determine the smallest-denominator rational number in the interval of
// length abs(epsilon) (< 1) with center or one end at q, or to determine
// the number nearest above or nearest below q with denominator
// not exceeding abs(epsilon).
// Whether the approximation is nearest above or nearest below is
// determined by rnd and the signs of epsilon and q.
func qcfappr(q *Number, epsilon *Number, rnd int) *Number {
	var epsilon1 *Number
	var num zvalue
	var rem zvalue
	var quot zvalue
	var tmp1 zvalue
	var tmp2 zvalue
	var denbnd zvalue
	var f zvalue
	var g zvalue
	var k zvalue
	var s int
	useold := false
	if qiszero(epsilon) || qisint(q) {
		return q
	}
	esign := zisneg(epsilon.num)
	etemp := *epsilon
	etemp.num = zabs(etemp.num)
	bnddencase := zrel(etemp.num, etemp.den) >= 0
	if bnddencase {
		zquo(etemp.num, etemp.den, &denbnd, 0)
		if zrel(q.den, denbnd) <= 0 {
			return q
		}
	} else {
		if rnd&16 != 0 {
			epsilon1 = qscale(epsilon, -1)
		} else {
			epsilon1 = epsilon
		}
		tmp1, g = zreduce(q.den, epsilon1.den)
		f = zmul(epsilon1.num, tmp1)
		f = zabs(f)
	}
	if rnd&16 != 0 && !zistwo(q.den) {
		s = 0
	} else {
		if esign {
			s = -1
		} else {
			s = 1
		}
		if rnd&1 != 0 {
			s = -s
		}
		if rnd&2 != 0 && b2i(zisneg(q.num))^b2i(esign) != 0 {
			s = -s
		}
		if rnd&4 != 0 && esign {
			s = -s
		}
	}
	var oldnum zvalue
	oldnum = one
	var oldden zvalue
	oldden = zero
	oldrem := zcopy(q.den)
	zdiv(q.num, q.den, &num, &rem, 0)
	var zden zvalue
	zden = one
	for {
		if !bnddencase {
			tmp1 = zmul(f, zden)
			tmp2 = zmul(g, rem)
			if ziszero(rem) || (s >= 0 && zrel(tmp1, tmp2) >= 0) {
				break
			}
		}
		zdiv(oldrem, rem, &quot, &tmp1, 0)
		oldrem = rem
		rem = tmp1
		tmp1 = zmul(quot, zden)
		tmp2 = zadd(tmp1, oldden)
		oldden = zden
		zden = tmp2
		tmp1 = zmul(quot, num)
		tmp2 = zadd(tmp1, oldnum)
		oldnum = num
		num = tmp2
		if bnddencase {
			if zrel(zden, denbnd) >= 0 {
				break
			}
		}
		s = -s
	}
	if bnddencase {
		if s > 0 {
			useold = true
		} else {
			tmp1 = zsub(zden, denbnd)
			zquo(tmp1, oldden, &k, 1)
		}
	} else {
		if s < 0 {
			return q
		}
		tmp3 := zsub(tmp1, tmp2)
		tmp1 = zmul(f, oldden)
		tmp2 = zmul(g, oldrem)
		tmp4 := zadd(tmp1, tmp2)
		zquo(tmp3, tmp4, &k, 0)
	}
	if !useold && !ziszero(k) {
		tmp1 = zmul(k, oldnum)
		tmp2 = zsub(num, tmp1)
		num = tmp2
		tmp1 = zmul(k, oldden)
		tmp2 = zsub(zden, tmp1)
		zden = tmp2
	}
	if bnddencase && s == 0 {
		tmp1 = zmul(k, oldrem)
		tmp2 = zadd(rem, tmp1)
		rem = tmp2
		tmp1 = zmul(rem, oldden)
		tmp2 = zmul(zden, oldrem)
		useold = zrel(tmp1, tmp2) >= 0
	}
	res := qalloc()
	if useold {
		res.num = oldnum
		res.den = oldden
		return res
	}
	res.num = num
	res.den = zden
	return res
}

// qcfsim: Calculate the nearest-above, or nearest-below, or nearest, number
// with denominator less than the given number, the choice between
// possibilities being determined by the parameter rnd.
func qcfsim(q *Number, rnd int) *Number {
	var res *Number
	var tmp1 zvalue
	var tmp2 zvalue
	var den1 zvalue
	var s int
	if qiszero(q) && rnd&26 != 0 {
		return qzero
	}
	if rnd&24 != 0 {
		s = b2i(zisneg(q.num))
	} else {
		s = rnd & 1
		if rnd&2 != 0 {
			s ^= b2i(zisneg(q.num))
		}
	}
	if qisint(q) {
		if rnd&8 != 0 && rnd&16 == 0 {
			return qzero
		}
		if s != 0 {
			return qinc(q)
		}
		return qdec(q)
	}
	if zistwo(q.den) {
		if rnd&16 != 0 {
			s ^= 1
		}
		if s != 0 {
			tmp1 = zadd(q.num, one)
		} else {
			tmp1 = zsub(q.num, one)
		}
		res = qalloc()
		res.num = zshift(tmp1, -1)
		return res
	}
	if s != 0 {
		s = 1
	} else {
		s = -1
	}
	if rnd&24 != 0 {
		s = 0
	}
	res = qalloc()
	zmodinv(q.num, q.den, &den1)
	if s >= 0 {
		den2 := zsub(q.den, den1)
		if s > 0 || (b2i(zrel(den1, den2) < 0))^b2i(rnd&16 == 0) != 0 {
			res.den = den2
			tmp1 = zmul(den2, q.num)
			tmp2 = zadd(tmp1, one)
			res.num = zequo(tmp2, q.den)
			return res
		}
	}
	res.den = den1
	tmp1 = zmul(den1, q.num)
	tmp2 = zsub(tmp1, one)
	res.num = zequo(tmp2, q.den)
	return res
}

// qnear: Return an indication on whether or not two fractions are approximately
// equal within the specified epsilon. Returns negative if the absolute value
// of the difference between the two numbers is less than epsilon, zero if
// the difference is equal to epsilon, and positive if the difference is
// greater than epsilon.
func qnear(q1 *Number, q2 *Number, epsilon *Number) int {
	var qtemp Number
	etemp := *epsilon
	etemp.num = zabs(etemp.num)
	if q1 == q2 {
		if qiszero(epsilon) {
			return 0
		}
		return -1
	}
	if qiszero(epsilon) {
		return b2i(qcmp(q1, q2))
	}
	if qiszero(q2) {
		qtemp = *q1
		qtemp.num = zabs(qtemp.num)
		return qrel(&qtemp, &etemp)
	}
	if qiszero(q1) {
		qtemp = *q2
		qtemp.num = zabs(qtemp.num)
		return qrel(&qtemp, &etemp)
	}
	qq := qsub(q1, q2)
	qtemp = *qq
	qtemp.num = zabs(qtemp.num)
	res := qrel(&qtemp, &etemp)
	return res
}

// qgcd: Compute the gcd (greatest common divisor) of two numbers.
//
//	q3 = qgcd(q1, q2);
func qgcd(q1 *Number, q2 *Number) *Number {
	var q *Number
	if q1 == q2 {
		return qqabs(q1)
	}
	if qisfrac(q1) || qisfrac(q2) {
		q = qalloc()
		q.num = zgcd(q1.num, q2.num)
		q.den = zlcm(q1.den, q2.den)
		return q
	}
	if qiszero(q1) {
		return qqabs(q2)
	}
	if qiszero(q2) {
		return qqabs(q1)
	}
	if qisunit(q1) || qisunit(q2) {
		return qone
	}
	z := zgcd(q1.num, q2.num)
	if zisunit(z) {
		return qone
	}
	q = qalloc()
	q.num = z
	return q
}

// qlcm: Compute the lcm (least common multiple) of two numbers.
//
//	q3 = qlcm(q1, q2);
func qlcm(q1 *Number, q2 *Number) *Number {
	if qiszero(q1) || qiszero(q2) {
		return qzero
	}
	if q1 == q2 {
		return qqabs(q1)
	}
	if qisunit(q1) {
		return qqabs(q2)
	}
	if qisunit(q2) {
		return qqabs(q1)
	}
	q := qalloc()
	q.num = zlcm(q1.num, q2.num)
	if qisfrac(q1) || qisfrac(q2) {
		q.den = zgcd(q1.den, q2.den)
	}
	return q
}

// qfacrem: Remove all occurrences of the specified factor from a number.
// Returned number is always positive or zero.
func qfacrem(q1 *Number, q2 *Number) *Number {
	var tmp zvalue
	if qisfrac(q1) || qisfrac(q2) {
		mathError("Non-integers for factor removal")
	}
	if qiszero(q2) {
		return qqabs(q1)
	}
	if qiszero(q1) {
		return qzero
	}
	count := zfacrem(q1.num, q2.num, &tmp)
	if zisunit(tmp) {
		return qone
	}
	if count == 0 && !qisneg(q1) {
		return q1
	}
	r := qalloc()
	r.num = tmp
	return r
}

// qgcdrem: Divide one number by the gcd of it with another number repeatedly until
// the number is relatively prime.
func qgcdrem(q1 *Number, q2 *Number) *Number {
	var tmp zvalue
	if qisfrac(q1) || qisfrac(q2) {
		mathError("Non-integers for gcdrem")
	}
	if qiszero(q2) {
		return qone
	}
	if qiszero(q1) {
		return qzero
	}
	if zgcdrem(q1.num, q2.num, &tmp) == 0 {
		return qqabs(q1)
	}
	if zisunit(tmp) {
		return qone
	}
	if b2i(zcmp(q1.num, tmp)) == 0 {
		return q1
	}
	r := qalloc()
	r.num = tmp
	return r
}

// qlowfactor: Return the lowest prime factor of a number.
// Search is conducted for the specified number of primes.
// Returns one if no factor was found.
func qlowfactor(q1 *Number, q2 *Number) *Number {
	if qisfrac(q1) || qisfrac(q2) {
		mathError("Non-integers for lowfactor")
	}
	count := uint64(ztoi(q2.num))
	if count > PIX_32B {
		mathError("lowfactor count is too large")
	}
	return utoq(zlowfactor(q1.num, int(count)))
}

// qdecplaces: Return the number of places after the decimal point needed to exactly
// represent the specified number as a real number.  Integers return zero,
// and non-terminating decimals return minus one.  Examples:
// qdecplaces(1.23) = 2, qdecplaces(3) = 0, qdecplaces(1/7) = -1.
func qdecplaces(q *Number) int {
	var tmp zvalue
	if qisint(q) {
		return 0
	}
	five := itoz(5)
	fivepow := zfacrem(q.den, five, &tmp)
	if !zisonebit(tmp) {
		return -1
	}
	twopow := zlowbit(tmp)
	if twopow < fivepow {
		twopow = fivepow
	}
	return twopow
}

// qplaces: Return, if possible, the minimum number of places after the decimal
// point needed to exactly represent q with the specified base.
// Integers return 0 and numbers with non-terminating expansions -1.
// Returns -2 if base inadmissible
func qplaces(q *Number, base zvalue) int {
	var tmp zvalue
	if zrel(base, itoz(10)) == 0 {
		return qdecplaces(q)
	}
	if ziszero(base) || zisunit(base) {
		return -2
	}
	if qisint(q) {
		return 0
	}
	if zisonebit(base) {
		if !zisonebit(q.den) {
			return -1
		}
		return 1 + (zlowbit(q.den)-1)/zlowbit(base)
	}
	count := zgcdrem(q.den, base, &tmp)
	if count == 0 {
		return -1
	}
	if !zisunit(tmp) {
		count = -1
	}
	return count
}

// qprimetest: Perform a probabilistic primality test (algorithm P in Knuth).
// Returns false if definitely not prime, or true if probably prime.
//
// The absolute value of the 2nd arg determines how many times
// to check for primality.  If 2nd arg < 0, then the trivial
// check is omitted.  The 3rd arg determines how tests to
// initially skip.
func qprimetest(q1 *Number, q2 *Number, q3 *Number) bool {
	if qisfrac(q1) || qisfrac(q2) || qisfrac(q3) {
		mathError("Bad arguments for ptest")
	}
	if zge24b(q2.num) {
		mathError("ptest count >= 2^24")
	}
	return zprimetest(q1.num, ztoi(q2.num), q3.num)
}

// qispowerof2: test if a number is an integer power of 2
//
// given:
//
//	q       value to check if it is a power of 2
//	qlog2   when q is an integer power of 2 (return true), set to log base 2 of q
//	        when q is NOT an integer power of 2 (return false), *qlog2 is not set
//
// returns:
//
//	true    q is a power of 2
//	false   q is not a power of 2
func qispowerof2(q *Number, qlog2 **Number) bool {
	var log2 uint64
	if qiszero(q) || qisneg(q) {
		return false
	}
	if qisint(q) {
		if zispowerof2(q.num, &log2) {
			*qlog2 = utoq(log2)
			return true
		}
	} else if qisreciprocal(q) {
		if zispowerof2(q.den, &log2) {
			*qlog2 = qneg(utoq(log2))
			return true
		}
	}
	return false
}

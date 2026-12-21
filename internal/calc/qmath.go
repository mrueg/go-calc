package calc

// qtoi: Convert a number to a normal integer.
//
//	i = qtoi(q);
func qtoi(q *Number) int {
	var res zvalue
	if qisint(q) {
		return ztoi(q.num)
	}
	zquo(q.num, q.den, &res, 0)
	i := ztoi(res)
	return i
}

// qtou: Convert a number to a normal unsigned integer.
//
//	u = qtou(q);
func qtou(q *Number) uint64 {
	var res zvalue
	if qisint(q) {
		return ztou(q.num)
	}
	zquo(q.num, q.den, &res, 0)
	i := ztou(res)
	return i
}

// qtos: Convert a number to a normal signed integer.
//
//	s = qtos(q);
func qtos(q *Number) int {
	var res zvalue
	if qisint(q) {
		return ztos(q.num)
	}
	zquo(q.num, q.den, &res, 0)
	i := ztos(res)
	return i
}

// uutoq: Create a number from the given FULL numerator and denominator.
//
//	q = uutoq(inum, iden);
func uutoq(inum uint64, iden uint64) *Number {
	if iden == 0 {
		mathError("Division by zero")
	}
	if inum == 0 {
		return qzero
	}
	var sign bool
	sign = false
	d := uugcd(inum, iden)
	inum /= d
	iden /= d
	if iden == 1 {
		return utoq(inum)
	}
	q := qalloc()
	if inum != 1 {
		q.num = utoz(inum)
	}
	q.den = utoz(iden)
	q.num = zsetsign(q.num, sign)
	return q
}

// iitoq: Create a number from the given integral numerator and denominator.
//
//	q = iitoq(inum, iden);
func iitoq(inum int, iden int) *Number {
	if iden == 0 {
		mathError("Division by zero")
	}
	if inum == 0 {
		return qzero
	}
	var sign bool
	sign = false
	if inum < 0 {
		sign = true
		inum = -inum
	}
	if iden < 0 {
		sign = 1-b2i(sign) != 0
		iden = -iden
	}
	d := iigcd(inum, iden)
	inum /= d
	iden /= d
	if iden == 1 {
		return itoq(tern(sign, -inum, inum))
	}
	q := qalloc()
	if inum != 1 {
		q.num = itoz(inum)
	}
	q.den = itoz(iden)
	q.num = zsetsign(q.num, sign)
	return q
}

// qqadd: Add two numbers to each other.
//
//	q3 = qqadd(q1, q2);
func qqadd(q1 *Number, q2 *Number) *Number {
	var t1 zvalue
	var t2 zvalue
	var temp zvalue
	var vpd1 zvalue
	var upd1 zvalue
	if qiszero(q1) {
		return q2
	}
	if qiszero(q2) {
		return q1
	}
	r := qalloc()
	if qisint(q1) && qisint(q2) {
		r.num = zadd(q1.num, q2.num)
		return r
	}
	if qisint(q2) {
		temp = zmul(q1.den, q2.num)
		r.num = zadd(q1.num, temp)
		r.den = zcopy(q1.den)
		return r
	}
	if qisint(q1) {
		temp = zmul(q2.den, q1.num)
		r.num = zadd(q2.num, temp)
		r.den = zcopy(q2.den)
		return r
	}
	d1 := zgcd(q1.den, q2.den)
	if zisunit(d1) {
		t1 = zmul(q1.num, q2.den)
		t2 = zmul(q1.den, q2.num)
		r.num = zadd(t1, t2)
		r.den = zmul(q1.den, q2.den)
		return r
	}
	zquo(q2.den, d1, &vpd1, 0)
	zquo(q1.den, d1, &upd1, 0)
	t1 = zmul(q1.num, vpd1)
	t2 = zmul(q2.num, upd1)
	temp = zadd(t1, t2)
	d2 := zgcd(temp, d1)
	if zisunit(d2) {
		r.num = temp
		r.den = zmul(upd1, q2.den)
		return r
	}
	zquo(temp, d2, &r.num, 0)
	zquo(q2.den, d2, &temp, 0)
	r.den = zmul(temp, upd1)
	return r
}

// qsub: Subtract one number from another.
//
//	q3 = qsub(q1, q2);
func qsub(q1 *Number, q2 *Number) *Number {
	var r *Number
	if q1 == q2 {
		return qzero
	}
	if qiszero(q2) {
		return q1
	}
	if qisint(q1) && qisint(q2) {
		r = qalloc()
		r.num = zsub(q1.num, q2.num)
		return r
	}
	q2 = qneg(q2)
	if qiszero(q1) {
		return q2
	}
	r = qqadd(q1, q2)
	return r
}

// qinc: Increment a number by one.
func qinc(q *Number) *Number {
	r := qalloc()
	if qisint(q) {
		r.num = zadd(q.num, one)
		return r
	}
	r.num = zadd(q.num, q.den)
	r.den = zcopy(q.den)
	return r
}

// qdec: Decrement a number by one.
func qdec(q *Number) *Number {
	r := qalloc()
	if qisint(q) {
		r.num = zsub(q.num, one)
		return r
	}
	r.num = zsub(q.num, q.den)
	r.den = zcopy(q.den)
	return r
}

// qmul: Multiply two numbers.
//
//	q3 = qmul(q1, q2);
func qmul(q1 *Number, q2 *Number) *Number {
	var r *Number
	var tmp zvalue
	if qiszero(q1) || qiszero(q2) {
		return qzero
	}
	if qisone(q1) {
		return q2
	}
	if qisone(q2) {
		return q1
	}
	if qisint(q1) && qisint(q2) {
		r = qalloc()
		r.num = zmul(q1.num, q2.num)
		return r
	}
	n1 := q1.num
	n2 := q2.num
	d1 := q1.den
	d2 := q2.den
	if ziszero(d1) || ziszero(d2) {
		mathError("Division by zero")
	}
	if ziszero(n1) || ziszero(n2) {
		return qzero
	}
	if !zisunit(n1) && !zisunit(d2) {
		tmp = zgcd(n1, d2)
		if !zisunit(tmp) {
			n1 = zequo(q1.num, tmp)
			d2 = zequo(q2.den, tmp)
		}
	}
	if !zisunit(n2) && !zisunit(d1) {
		tmp = zgcd(n2, d1)
		if !zisunit(tmp) {
			n2 = zequo(q2.num, tmp)
			d1 = zequo(q1.den, tmp)
		}
	}
	r = qalloc()
	r.num = zmul(n1, n2)
	r.den = zmul(d1, d2)
	return r
}

// qmuli: Multiply a number by a small integer.
//
//	q2 = qmuli(q1, n);
func qmuli(q *Number, n int) *Number {
	if n == 0 || qiszero(q) {
		return qzero
	}
	if n == 1 {
		return q
	}
	r := qalloc()
	if qisint(q) {
		r.num = zmuli(q.num, n)
		return r
	}
	sign := 1
	if n < 0 {
		n = -n
		sign = -1
	}
	d := zmodi(q.den, n)
	d = iigcd(d, n)
	r.num = zmuli(q.num, (n*sign)/d)
	zdivi(q.den, d, &r.den)
	return r
}

// qqdiv: Divide two numbers (as fractions).
//
//	q3 = qqdiv(q1, q2);
func qqdiv(q1 *Number, q2 *Number) *Number {
	var temp Number
	if qiszero(q2) {
		mathError("Division by zero")
	}
	if q1 == q2 || !qcmp(q1, q2) {
		return qone
	}
	if qisone(q1) {
		return qinv(q2)
	}
	temp.num = q2.den
	temp.den = q2.num
	temp.num = zsetsign(temp.num, zisneg(temp.den))
	temp.den = zabs(temp.den)
	return qmul(q1, &temp)
}

// qdivi: Divide a number by a small integer.
//
//	q2 = qdivi(q1, n);
func qdivi(q *Number, n int) *Number {
	if n == 0 {
		mathError("Division by zero")
	}
	if n == 1 || qiszero(q) {
		return q
	}
	sign := 1
	if n < 0 {
		n = -n
		sign = -1
	}
	r := qalloc()
	d := zmodi(q.num, n)
	d = iigcd(d, n)
	zdivi(q.num, d*sign, &r.num)
	r.den = zmuli(q.den, n/d)
	return r
}

// qquo: Return the integer quotient of a pair of numbers
// If q1/q2 is an integer qquo(q1, q2) returns this integer
// If q2 is zero, zero is returned
// In other cases whether rounding is down, up, towards zero, etc.
// is determined by rnd.
func qquo(q1 *Number, q2 *Number, rnd int) *Number {
	var tmp zvalue
	if qiszero(q1) || qiszero(q2) {
		return qzero
	}
	if qisint(q1) && qisint(q2) {
		zquo(q1.num, q2.num, &tmp, rnd)
	} else {
		tmp1 := zmul(q1.num, q2.den)
		tmp2 := zmul(q2.num, q1.den)
		zquo(tmp1, tmp2, &tmp, rnd)
	}
	if ziszero(tmp) {
		return qzero
	}
	q := qalloc()
	q.num = tmp
	return q
}

// qqabs: Return the absolute value of a number.
//
//	q2 = qqabs(q1);
func qqabs(q *Number) *Number {
	if b2i(zisneg(q.num)) == 0 {
		return q
	}
	r := qalloc()
	if !zisunit(q.num) {
		r.num = zcopy(q.num)
	}
	if !zisunit(q.den) {
		r.den = zcopy(q.den)
	}
	r.num = zabs(r.num)
	return r
}

// qneg: Negate a number.
//
//	q2 = qneg(q1);
func qneg(q *Number) *Number {
	if qiszero(q) {
		return qzero
	}
	r := qalloc()
	if !zisunit(q.num) {
		r.num = zcopy(q.num)
	}
	if !zisunit(q.den) {
		r.den = zcopy(q.den)
	}
	r.num = zsetsign(r.num, !zisneg(q.num))
	return r
}

// qsign: Return the sign of a number (-1, 0 or 1)
func qsign(q *Number) *Number {
	if qiszero(q) {
		return qzero
	}
	if qisneg(q) {
		return qnegone
	}
	return qone
}

// qinv: Invert a number.
//
//	q2 = qinv(q1);
func qinv(q *Number) *Number {
	var r *Number
	if qisunit(q) {
		if qisneg(q) {
			r = qnegone
		} else {
			r = qone
		}
		return r
	}
	if qiszero(q) {
		mathError("Division by zero")
	}
	r = qalloc()
	if !zisunit(q.num) {
		r.den = zcopy(q.num)
	}
	if !zisunit(q.den) {
		r.num = zcopy(q.den)
	}
	r.num = zsetsign(r.num, zisneg(q.num))
	r.den = zabs(r.den)
	return r
}

// qnum: Return just the numerator of a number.
//
//	q2 = qnum(q1);
func qnum(q *Number) *Number {
	var r *Number
	if qisint(q) {
		return q
	}
	if zisunit(q.num) {
		if qisneg(q) {
			r = qnegone
		} else {
			r = qone
		}
		return r
	}
	r = qalloc()
	r.num = zcopy(q.num)
	return r
}

// qden: Return just the denominator of a number.
//
//	q2 = qden(q1);
func qden(q *Number) *Number {
	if qisint(q) {
		return qone
	}
	r := qalloc()
	r.num = zcopy(q.den)
	return r
}

// qfrac: Return the fractional part of a number.
//
//	q2 = qfrac(q1);
func qfrac(q *Number) *Number {
	if qisint(q) {
		return qzero
	}
	if zabsrel(q.num, q.den) < 0 {
		return q
	}
	r := qalloc()
	zmod(q.num, q.den, &r.num, 2)
	r.den = zcopy(q.den)
	return r
}

// qint: Return the integral part of a number.
//
//	q2 = qint(q1);
func qint(q *Number) *Number {
	if qisint(q) {
		return q
	}
	if zabsrel(q.num, q.den) < 0 {
		return qzero
	}
	r := qalloc()
	zquo(q.num, q.den, &r.num, 2)
	return r
}

// qsquare: Compute the square of a number.
func qsquare(q *Number) *Number {
	var num zvalue
	if qiszero(q) {
		return qzero
	}
	if qisunit(q) {
		return qone
	}
	num = q.num
	zden := q.den
	q = qalloc()
	if !zisunit(num) {
		q.num = zsquare(num)
	}
	if !zisunit(zden) {
		q.den = zsquare(zden)
	}
	return q
}

// qshift: Shift an integer by a given number of bits. This multiplies the number
// by the appropriate power of two.  Positive numbers shift left, negative
// ones shift right.  Low bits are truncated when shifting right.
func qshift(q *Number, n int) *Number {
	if qisfrac(q) {
		mathError("Shift of non-integer")
	}
	if qiszero(q) || n == 0 {
		return q
	}
	if n <= -(zhalves(q.num) * baseb) {
		return qzero
	}
	r := qalloc()
	r.num = zshift(q.num, n)
	return r
}

// qscale: Scale a number by a power of two, as in:
//
//	ans = q * 2^n.
//
// This is similar to shifting, except that fractions work.
func qscale(q *Number, pow int) *Number {
	var tmp int
	if qiszero(q) || pow == 0 {
		return q
	}
	var numshift int
	if zisodd(q.num) {
		numshift = 0
	} else {
		numshift = zlowbit(q.num)
	}
	var denshift int
	if zisodd(q.den) {
		denshift = 0
	} else {
		denshift = zlowbit(q.den)
	}
	if pow > 0 {
		tmp = pow
		if tmp > denshift {
			tmp = denshift
		}
		denshift = -tmp
		numshift = pow - tmp
	} else {
		pow = -pow
		tmp = pow
		if tmp > numshift {
			tmp = numshift
		}
		numshift = -tmp
		denshift = pow - tmp
	}
	r := qalloc()
	if numshift != 0 {
		r.num = zshift(q.num, numshift)
	} else {
		r.num = zcopy(q.num)
	}
	if denshift != 0 {
		r.den = zshift(q.den, denshift)
	} else {
		r.den = zcopy(q.den)
	}
	return r
}

// qmin: Return the minimum of two numbers.
func qmin(q1 *Number, q2 *Number) *Number {
	if q1 == q2 {
		return q1
	}
	if qrel(q1, q2) > 0 {
		q1 = q2
	}
	return q1
}

// qmax: Return the maximum of two numbers.
func qmax(q1 *Number, q2 *Number) *Number {
	if q1 == q2 {
		return q1
	}
	if qrel(q1, q2) < 0 {
		q1 = q2
	}
	return q1
}

// qor: Perform the bitwise OR of two integers.
func qor(q1 *Number, q2 *Number) *Number {
	var r *Number
	var q2tmp *Number
	var q *Number
	if qisfrac(q1) || qisfrac(q2) {
		mathError("Non-integers for bitwise or")
	}
	if b2i(qcmp(q1, q2)) == 0 || qiszero(q2) {
		return q1
	}
	if qiszero(q1) {
		return q2
	}
	if qisneg(q1) {
		q1tmp := qcomp(q1)
		if qisneg(q2) {
			q2tmp = qcomp(q2)
			q = qand(q1tmp, q2tmp)
			r = qcomp(q)
			return r
		}
		q = qandnot(q1tmp, q2)
		r = qcomp(q)
		return r
	}
	if qisneg(q2) {
		q2tmp = qcomp(q2)
		q = qandnot(q2tmp, q1)
		r = qcomp(q)
		return r
	}
	r = qalloc()
	r.num = zor(q1.num, q2.num)
	return r
}

// qand: Perform the bitwise AND of two integers.
func qand(q1 *Number, q2 *Number) *Number {
	var r *Number
	var q2tmp *Number
	if qisfrac(q1) || qisfrac(q2) {
		mathError("Non-integers for bitwise and")
	}
	if b2i(qcmp(q1, q2)) == 0 {
		return q1
	}
	if qiszero(q1) || qiszero(q2) {
		return qzero
	}
	if qisneg(q1) {
		q1tmp := qcomp(q1)
		if qisneg(q2) {
			q2tmp = qcomp(q2)
			q := qor(q1tmp, q2tmp)
			r = qcomp(q)
			return r
		}
		r = qandnot(q2, q1tmp)
		return r
	}
	if qisneg(q2) {
		q2tmp = qcomp(q2)
		r = qandnot(q1, q2tmp)
		return r
	}
	res := zand(q1.num, q2.num)
	if ziszero(res) {
		return qzero
	}
	r = qalloc()
	r.num = res
	return r
}

// qxor: Perform the bitwise XOR of two integers.
func qxor(q1 *Number, q2 *Number) *Number {
	var r *Number
	var q2tmp *Number
	var q *Number
	if qisfrac(q1) || qisfrac(q2) {
		mathError("Non-integers for bitwise xor")
	}
	if b2i(qcmp(q1, q2)) == 0 {
		return qzero
	}
	if qiszero(q1) {
		return q2
	}
	if qiszero(q2) {
		return q1
	}
	if qisneg(q1) {
		q1tmp := qcomp(q1)
		if qisneg(q2) {
			q2tmp = qcomp(q2)
			r = qxor(q1tmp, q2tmp)
			return r
		}
		q = qxor(q1tmp, q2)
		r = qcomp(q)
		return r
	}
	if qisneg(q2) {
		q2tmp = qcomp(q2)
		q = qxor(q1, q2tmp)
		r = qcomp(q)
		return r
	}
	res := zxor(q1.num, q2.num)
	if ziszero(res) {
		return qzero
	}
	r = qalloc()
	r.num = res
	return r
}

// qandnot: Perform the bitwise AND-NOT of two integers.
func qandnot(q1 *Number, q2 *Number) *Number {
	var r *Number
	var q2tmp *Number
	if qisfrac(q1) || qisfrac(q2) {
		mathError("Non-integers for bitwise xor")
	}
	if b2i(qcmp(q1, q2)) == 0 || qiszero(q1) {
		return qzero
	}
	if qiszero(q2) {
		return q1
	}
	if qisneg(q1) {
		q1tmp := qcomp(q1)
		if qisneg(q2) {
			q2tmp = qcomp(q2)
			r = qandnot(q2tmp, q1tmp)
			return r
		}
		q := qor(q1tmp, q2)
		r = qcomp(q)
		return r
	}
	if qisneg(q2) {
		q2tmp = qcomp(q2)
		r = qand(q1, q2tmp)
		return r
	}
	r = qalloc()
	r.num = zandnot(q1.num, q2.num)
	return r
}

// qcomp: Return the bitwise "complement" of a number.  This is - q -1 if q is an
// integer, - q otherwise.
func qcomp(q *Number) *Number {
	if qiszero(q) {
		return qnegone
	}
	if qisnegone(q) {
		return qzero
	}
	qtmp := qneg(q)
	if qisfrac(q) {
		return qtmp
	}
	res := qdec(qtmp)
	return res
}

// qbitvalue: Return the number whose binary representation only has the specified
// bit set (counting from zero).  This thus produces a given power of two.
func qbitvalue(n int) *Number {
	if n == 0 {
		return qone
	}
	r := qalloc()
	if n > 0 {
		r.num = zbitvalue(n)
	} else {
		r.den = zbitvalue(-n)
	}
	return r
}

// qqbitvalue: Like qbitvalue(long n) but with a NUMBER arg
//
// NOTE: will return NULL if the shifted bit is too large to hold in memory.
//
// Return the number whose binary representation only has the specified
// bit set (counting from zero).  This thus produces a given power of two.
//
// NOTE: Only the integer part of pos is used to set a bit.
//
// Returns:
//
//	NULL ==> shifted bit is too large to hold in memory
//	!= NULL ==> returned given power of two
func qqbitvalue(pos Number) *Number {
	var formed bool
	n := qint(&pos)
	if qiszero(n) {
		return qone
	}
	r := qalloc()
	if qispos(n) {
		formed = zzbitvalue(n.num, &r.num)
	} else {
		n.num = zabs(n.num)
		formed = zzbitvalue(n.num, &r.den)
	}
	if !formed {
		return nil
	}
	return r
}

// qtenpow: Return 10^n
func qtenpow(n int) *Number {
	if n == 0 {
		return qone
	}
	r := qalloc()
	if n > 0 {
		r.num = ztenpow(n)
	} else {
		r.den = ztenpow(-n)
	}
	return r
}

// qprecision: Return the precision of a number (usually for examining an epsilon value).
// The precision of a number e less than 1 is the positive
// integer p for which e = 2^-p * f, where 1 <= f < 2.
// Numbers greater than or equal to one have a precision of zero.
// For example, the precision of e is 6 if 1/64 <= e < 1/32.
func qprecision(q *Number) int {
	if qiszero(q) || qisneg(q) {
		mathError("Non-positive number for precision")
	}
	r := -qilog2(q)
	if r < 0 {
		return 0
	}
	return r
}

// qdivides: Determine whether or not one number exactly divides another one.
// Returns true if the first number is an integer multiple of the second one.
func qdivides(q1 *Number, q2 *Number) bool {
	if qiszero(q1) {
		return true
	}
	if qisint(q1) && qisint(q2) {
		if qisunit(q2) {
			return true
		}
		return zdivides(q1.num, q2.num)
	}
	return zdivides(q1.num, q2.num) && zdivides(q2.den, q1.den)
}

// qrel: Compare two numbers and return an integer indicating their relative size.
//
//	i = qrel(q1, q2);
func qrel(q1 *Number, q2 *Number) int {
	var z1 zvalue
	var z2 zvalue
	var sign int
	if q1 == q2 {
		return 0
	}
	sign = b2i(zisneg(q2.num)) - b2i(zisneg(q1.num))
	if sign != 0 {
		return sign
	}
	if qiszero(q2) {
		return b2i(!qiszero(q1))
	}
	if qiszero(q1) {
		return -1
	}
	sign = 1
	if qisneg(q1) {
		sign = -1
	}
	wc1 := zhalves(q1.num) + zhalves(q2.den)
	wc2 := zhalves(q2.num) + zhalves(q1.den)
	if wc1 < (wc2 - 1) {
		return -sign
	}
	if wc2 < (wc1 - 1) {
		return sign
	}
	if zisunit(q2.den) {
		z1 = q1.num
	} else if zisone(q1.num) {
		z1 = q2.den
	} else {
		z1 = zmul(q1.num, q2.den)
	}
	if zisunit(q1.den) {
		z2 = q2.num
	} else if zisone(q2.num) {
		z2 = q1.den
	} else {
		z2 = zmul(q2.num, q1.den)
	}
	sign = zrel(z1, z2)
	return sign
}

// qcmp: Compare two numbers to see if they are equal.
// This differs from qrel in that the numbers are not ordered.
// Returns true if they differ.
func qcmp(q1 *Number, q2 *Number) bool {
	if q1 == q2 {
		return false
	}
	if zisneg(q1.num) != zisneg(q2.num) {
		return true
	}
	if zhalves(q1.num) != zhalves(q2.num) {
		return true
	}
	if zword(q1.num, 0) != zword(q2.num, 0) {
		return true
	}
	if zword(q1.den, 0) != zword(q2.den, 0) {
		return true
	}
	if zcmp(q1.num, q2.num) {
		return true
	}
	if qisint(q1) {
		return false
	}
	if zcmp(q1.den, q2.den) {
		return true
	}
	return false
}

// shownumbers would list the numbers in use.  The Go port does not keep
// its own number allocator, so there is nothing to list.
func shownumbers() {
	printf("Index  Links  Digits           Value\n")
	printf("-----  -----  ------           -----\n")
	printf("\nNumber: 0\n")
}

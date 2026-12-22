package calc

import "cmp"

// qtoi converts the integer part of a number to a normal integer.
func qtoi(q *Number) int {
	if qisint(q) {
		return ztoi(q.num)
	}
	var res zvalue
	zquo(q.num, q.den, &res, 0)
	return ztoi(res)
}

// iitoq creates a number from an integral numerator and denominator.
func iitoq(inum, iden int) *Number {
	if iden == 0 {
		mathError("Division by zero")
	}
	if inum == 0 {
		return qzero
	}
	if iden < 0 {
		inum, iden = -inum, -iden
	}
	d := iigcd(inum, iden)
	inum /= d
	iden /= d
	if iden == 1 {
		return itoq(inum)
	}
	return &Number{itoz(inum), itoz(iden)}
}

// qqadd adds two numbers.
func qqadd(q1, q2 *Number) *Number {
	if qiszero(q1) {
		return q2
	}
	if qiszero(q2) {
		return q1
	}
	switch int1, int2 := qisint(q1), qisint(q2); {
	case int1 && int2:
		return qzint(zadd(q1.num, q2.num))
	case int2:
		return &Number{zadd(q1.num, zmul(q1.den, q2.num)), q1.den}
	case int1:
		return &Number{zadd(q2.num, zmul(q2.den, q1.num)), q2.den}
	}
	d1 := zgcd(q1.den, q2.den)
	if zisunit(d1) {
		return &Number{
			zadd(zmul(q1.num, q2.den), zmul(q1.den, q2.num)),
			zmul(q1.den, q2.den),
		}
	}
	vpd1 := zequo(q2.den, d1)
	upd1 := zequo(q1.den, d1)
	num := zadd(zmul(q1.num, vpd1), zmul(q2.num, upd1))
	d2 := zgcd(num, d1)
	if zisunit(d2) {
		return &Number{num, zmul(upd1, q2.den)}
	}
	return &Number{zequo(num, d2), zmul(zequo(q2.den, d2), upd1)}
}

// qsub subtracts one number from another.
func qsub(q1, q2 *Number) *Number {
	if q1 == q2 {
		return qzero
	}
	if qiszero(q2) {
		return q1
	}
	if qisint(q1) && qisint(q2) {
		return qzint(zsub(q1.num, q2.num))
	}
	return qqadd(q1, qneg(q2))
}

// qinc increments a number by one.
func qinc(q *Number) *Number {
	if qisint(q) {
		return qzint(zadd(q.num, one))
	}
	return &Number{zadd(q.num, q.den), q.den}
}

// qdec decrements a number by one.
func qdec(q *Number) *Number {
	if qisint(q) {
		return qzint(zsub(q.num, one))
	}
	return &Number{zsub(q.num, q.den), q.den}
}

// qmul multiplies two numbers.
func qmul(q1, q2 *Number) *Number {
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
		return qzint(zmul(q1.num, q2.num))
	}
	if ziszero(q1.den) || ziszero(q2.den) {
		mathError("Division by zero")
	}
	n1, d2 := zreduce(q1.num, q2.den)
	n2, d1 := zreduce(q2.num, q1.den)
	return &Number{zmul(n1, n2), zmul(d1, d2)}
}

// qmuli multiplies a number by a small integer.
func qmuli(q *Number, n int) *Number {
	if n == 0 || qiszero(q) {
		return qzero
	}
	if n == 1 {
		return q
	}
	if qisint(q) {
		return qzint(zmuli(q.num, n))
	}
	d := iigcd(zmodi(q.den, max(n, -n)), n)
	r := &Number{num: zmuli(q.num, n/d)}
	zdivi(q.den, d, &r.den)
	return r
}

// qqdiv divides two numbers.
func qqdiv(q1, q2 *Number) *Number {
	if qiszero(q2) {
		mathError("Division by zero")
	}
	if !qcmp(q1, q2) {
		return qone
	}
	if qisone(q1) {
		return qinv(q2)
	}
	return qmul(q1, &Number{zsetsign(q2.den, qisneg(q2)), zabs(q2.num)})
}

// qdivi divides a number by a small integer.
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
	d := iigcd(zmodi(q.num, n), n)
	r := &Number{den: zmuli(q.den, n/d)}
	zdivi(q.num, d*sign, &r.num)
	return r
}

// qquo returns the integer quotient of a pair of numbers, or zero if q2 is
// zero.  If q1/q2 is not an integer, rnd determines whether it is rounded
// down, up, towards zero, etc.
func qquo(q1, q2 *Number, rnd int) *Number {
	if qiszero(q1) || qiszero(q2) {
		return qzero
	}
	var quo zvalue
	if qisint(q1) && qisint(q2) {
		zquo(q1.num, q2.num, &quo, rnd)
	} else {
		zquo(zmul(q1.num, q2.den), zmul(q2.num, q1.den), &quo, rnd)
	}
	if ziszero(quo) {
		return qzero
	}
	return qzint(quo)
}

// qqabs returns the absolute value of a number.
func qqabs(q *Number) *Number {
	if !qisneg(q) {
		return q
	}
	return &Number{zneg(q.num), q.den}
}

// qneg negates a number.
func qneg(q *Number) *Number {
	if qiszero(q) {
		return qzero
	}
	return &Number{zneg(q.num), q.den}
}

// qsign returns the sign of a number: -1, 0 or 1.
func qsign(q *Number) *Number {
	if qiszero(q) {
		return qzero
	}
	if qisneg(q) {
		return qnegone
	}
	return qone
}

// qinv inverts a number.
func qinv(q *Number) *Number {
	if qisunit(q) {
		return qsign(q)
	}
	if qiszero(q) {
		mathError("Division by zero")
	}
	return &Number{zsetsign(q.den, qisneg(q)), zabs(q.num)}
}

// qnum returns the numerator of a number.
func qnum(q *Number) *Number {
	if qisint(q) {
		return q
	}
	if zisunit(q.num) {
		return qsign(q)
	}
	return qzint(q.num)
}

// qden returns the denominator of a number.
func qden(q *Number) *Number {
	if qisint(q) {
		return qone
	}
	return qzint(q.den)
}

// qfrac returns the fractional part of a number.
func qfrac(q *Number) *Number {
	if qisint(q) {
		return qzero
	}
	if zabsrel(q.num, q.den) < 0 {
		return q
	}
	r := &Number{den: q.den}
	zmod(q.num, q.den, &r.num, 2)
	return r
}

// qint returns the integral part of a number.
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

// qfloor returns the greatest integer that is not above q.
func qfloor(q *Number) *Number {
	n := qint(q)
	if qisneg(q) && qisfrac(q) {
		return qdec(n)
	}
	return n
}

// qsquare computes the square of a number.
func qsquare(q *Number) *Number {
	if qiszero(q) {
		return qzero
	}
	if qisunit(q) {
		return qone
	}
	if qisint(q) {
		return qzint(zsquare(q.num))
	}
	return &Number{zsquare(q.num), zsquare(q.den)}
}

// qshift shifts an integer left by a given number of bits, or right if n is
// negative.  Low bits are truncated when shifting right.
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
	return qzint(zshift(q.num, n))
}

// qscale computes q * 2^pow.  This is similar to shifting, except that
// fractions work.
func qscale(q *Number, pow int) *Number {
	if qiszero(q) || pow == 0 {
		return q
	}
	if pow > 0 {
		n := min(pow, zlowbit(q.den))
		return &Number{zshift(q.num, pow-n), zshift(q.den, -n)}
	}
	pow = -pow
	n := min(pow, zlowbit(q.num))
	return &Number{zshift(q.num, -n), zshift(q.den, pow-n)}
}

// The bitwise operations act on integers in two's complement; those on
// negative numbers are reduced to operations on their complements.

// qor performs the bitwise OR of two integers.
func qor(q1, q2 *Number) *Number {
	if qisfrac(q1) || qisfrac(q2) {
		mathError("Non-integers for bitwise or")
	}
	switch neg1, neg2 := qisneg(q1), qisneg(q2); {
	case !qcmp(q1, q2) || qiszero(q2):
		return q1
	case qiszero(q1):
		return q2
	case neg1 && neg2:
		return qcomp(qand(qcomp(q1), qcomp(q2)))
	case neg1:
		return qcomp(qandnot(qcomp(q1), q2))
	case neg2:
		return qcomp(qandnot(qcomp(q2), q1))
	}
	return qzint(zor(q1.num, q2.num))
}

// qand performs the bitwise AND of two integers.
func qand(q1, q2 *Number) *Number {
	if qisfrac(q1) || qisfrac(q2) {
		mathError("Non-integers for bitwise and")
	}
	switch neg1, neg2 := qisneg(q1), qisneg(q2); {
	case !qcmp(q1, q2):
		return q1
	case qiszero(q1) || qiszero(q2):
		return qzero
	case neg1 && neg2:
		return qcomp(qor(qcomp(q1), qcomp(q2)))
	case neg1:
		return qandnot(q2, qcomp(q1))
	case neg2:
		return qandnot(q1, qcomp(q2))
	}
	res := zand(q1.num, q2.num)
	if ziszero(res) {
		return qzero
	}
	return qzint(res)
}

// qxor performs the bitwise XOR of two integers.
func qxor(q1, q2 *Number) *Number {
	if qisfrac(q1) || qisfrac(q2) {
		mathError("Non-integers for bitwise xor")
	}
	switch neg1, neg2 := qisneg(q1), qisneg(q2); {
	case !qcmp(q1, q2):
		return qzero
	case qiszero(q1):
		return q2
	case qiszero(q2):
		return q1
	case neg1 && neg2:
		return qxor(qcomp(q1), qcomp(q2))
	case neg1:
		return qcomp(qxor(qcomp(q1), q2))
	case neg2:
		return qcomp(qxor(q1, qcomp(q2)))
	}
	return qzint(zxor(q1.num, q2.num))
}

// qandnot performs the bitwise AND-NOT of two integers.
func qandnot(q1, q2 *Number) *Number {
	if qisfrac(q1) || qisfrac(q2) {
		mathError("Non-integers for bitwise xor")
	}
	switch neg1, neg2 := qisneg(q1), qisneg(q2); {
	case !qcmp(q1, q2) || qiszero(q1):
		return qzero
	case qiszero(q2):
		return q1
	case neg1 && neg2:
		return qandnot(qcomp(q2), qcomp(q1))
	case neg1:
		return qcomp(qor(qcomp(q1), q2))
	case neg2:
		return qand(q1, qcomp(q2))
	}
	return qzint(zandnot(q1.num, q2.num))
}

// qcomp returns the bitwise "complement" of a number: -q - 1 if q is an
// integer, -q otherwise.
func qcomp(q *Number) *Number {
	if qiszero(q) {
		return qnegone
	}
	if qisnegone(q) {
		return qzero
	}
	if qisfrac(q) {
		return qneg(q)
	}
	return qdec(qneg(q))
}

// qbitvalue returns 2^n.
func qbitvalue(n int) *Number {
	if n == 0 {
		return qone
	}
	if n < 0 {
		return &Number{one, zbitvalue(-n)}
	}
	return qzint(zbitvalue(n))
}

// qqbitvalue returns 2^n for the integer part n of pos, or nil if that is
// too large to hold in memory.
func qqbitvalue(pos *Number) *Number {
	n := qint(pos)
	if qiszero(n) {
		return qone
	}
	var pow zvalue
	if !zzbitvalue(zabs(n.num), &pow) {
		return nil
	}
	if qisneg(n) {
		return &Number{one, pow}
	}
	return qzint(pow)
}

// qtenpow returns 10^n.
func qtenpow(n int) *Number {
	if n == 0 {
		return qone
	}
	if n < 0 {
		return &Number{one, ztenpow(-n)}
	}
	return qzint(ztenpow(n))
}

// qprecision returns the precision of a number, usually an epsilon value.
// The precision of a number e less than 1 is the positive
// integer p for which e = 2^-p * f, where 1 <= f < 2.
// Numbers greater than or equal to one have a precision of zero.
// For example, the precision of e is 6 if 1/64 <= e < 1/32.
func qprecision(q *Number) int {
	if qiszero(q) || qisneg(q) {
		mathError("Non-positive number for precision")
	}
	return max(-qilog2(q), 0)
}

// qdivides reports whether q1 is an integer multiple of q2.
func qdivides(q1, q2 *Number) bool {
	if qiszero(q1) {
		return true
	}
	return zdivides(q1.num, q2.num) && zdivides(q2.den, q1.den)
}

// qrel compares two numbers.  The result is negative, zero or positive if q1
// is less than, equal to or greater than q2.
func qrel(q1, q2 *Number) int {
	if q1 == q2 {
		return 0
	}
	s1, s2 := q1.num.Sign(), q2.num.Sign()
	if s1 != s2 {
		return cmp.Compare(s1, s2)
	}
	// Numbers of clearly different size need not be multiplied.
	wc1 := zhalves(q1.num) + zhalves(q2.den)
	wc2 := zhalves(q2.num) + zhalves(q1.den)
	if wc1 < wc2-1 {
		return -s1
	}
	if wc2 < wc1-1 {
		return s1
	}
	return zrel(zcross(q1.num, q2.den), zcross(q2.num, q1.den))
}

// zcross returns z1 * z2, without a multiplication if one of them is 1.
func zcross(z1, z2 zvalue) zvalue {
	if zisone(z2) {
		return z1
	}
	if zisone(z1) {
		return z2
	}
	return zmul(z1, z2)
}

// qcmp reports whether two numbers differ.  This deviates from C calc on
// purpose: if q1 is an integer, C compares only the low word of the
// denominators and so takes 1 and 1/(2^64+1) for equal.
func qcmp(q1, q2 *Number) bool {
	return q1 != q2 && (zcmp(q1.num, q2.num) || zcmp(q1.den, q2.den))
}

// shownumbers would list the numbers in use.  The Go port does not keep
// its own number allocator, so there is nothing to list.
func shownumbers() {
	printf("Index  Links  Digits           Value\n")
	printf("-----  -----  ------           -----\n")
	printf("\nNumber: 0\n")
}

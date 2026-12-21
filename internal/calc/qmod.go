package calc

// qmod: (q1, q2, rnd) returns zero if q1 is a multiple of q2; it
// q1 if q2 is zero.  For other q1 and q2, it returns one of
// the two remainders with absolute value less than abs(q2)
// when q1 is divided by q2;  which remainder is returned is
// determined by rnd and the signs and relative sizes of q1 and q2.
func qmod(q1 *Number, q2 *Number, rnd int) *Number {
	var tmp zvalue
	var q *Number
	if qiszero(q2) {
		return q1
	}
	if qiszero(q1) {
		return qzero
	}
	if qisint(q1) && qisint(q2) {
		zmod(q1.num, q2.num, &tmp, rnd)
		if ziszero(tmp) {
			return qzero
		}
		if zisone(tmp) {
			return qone
		}
		q = qalloc()
		q.num = tmp
		return q
	}
	tmp1 := zmul(q1.num, q2.den)
	tmp2 := zmul(q2.num, q1.den)
	zmod(tmp1, tmp2, &tmp, rnd)
	if ziszero(tmp) {
		return qzero
	}
	tmp1 = zmul(q1.den, q2.den)
	q = qalloc()
	q.num, q.den = zreduce(tmp, tmp1)
	return q
}

// qquomod: Given two numbers q1, q2, qquomod(q1, q2, quo, mod, rnd) assigns
// quo(q1, q2, rnd) to quo and mod(q1, q2, rnd) to mod. The quotient
// quo is always an integer, q1 = q2 * quo + mod, and if q2 is non-zero,
// abs(mod) < abs(q2). If q2 is zero, quo is assigned the value zero and
// mod = q1.
// Which of the two possible quotient-remainder pairs is assigned
// to quo and mod is determined by the fifth argument rnd.
// If rnd is zero, the remainder has the sign of q2
// and the quotient is rounded towards zero.
//
// The function returns true or false according as the remainder is
// nonzero or zero
//
// Given:
//
//	q1              number to be divided
//	q2              divisor
//	quo             quotient
//	mod             remainder
//	rnd             rounding-type specifier
func qquomod(q1 *Number, q2 *Number, quo **Number, mod **Number, rnd int) bool {
	var qq *Number
	var qm *Number
	var tmp1 zvalue
	var tmp2 zvalue
	var tmp3 zvalue
	var tmp4 zvalue
	if qiszero(q2) {
		qq = qzero
		qm = q1
	} else if qisint(q1) && qisint(q2) {
		zdiv(q1.num, q2.num, &tmp1, &tmp2, rnd)
		if ziszero(tmp1) {
			qq = qzero
			qm = q1
		} else {
			qq = qalloc()
			qq.num = tmp1
			if ziszero(tmp2) {
				qm = qzero
			} else {
				qm = qalloc()
				qm.num = tmp2
			}
		}
	} else {
		tmp1 = zmul(q1.num, q2.den)
		tmp2 = zmul(q2.num, q1.den)
		zdiv(tmp1, tmp2, &tmp3, &tmp4, rnd)
		if ziszero(tmp3) {
			qq = qzero
			qm = q1
		} else {
			qq = qalloc()
			qq.num = tmp3
			if ziszero(tmp4) {
				qm = qzero
			} else {
				qm = qalloc()
				tmp1 = zmul(q1.den, q2.den)
				qm.num, qm.den = zreduce(tmp4, tmp1)
			}
		}
	}
	(*quo) = qq
	(*mod) = qm
	return !qiszero(qm)
}

// qcmpmod: Return whether or not two integers are congruent modulo a third integer.
// Returns true if the numbers are not congruent, and false if they are.
func qcmpmod(q1 *Number, q2 *Number, q3 *Number) bool {
	if qisneg(q3) || qiszero(q3) {
		mathError("Non-positive modulus")
	}
	if qisfrac(q1) || qisfrac(q2) || qisfrac(q3) {
		mathError("Non-integers for qcmpmod")
	}
	if q1 == q2 {
		return false
	}
	return zcmpmod(q1.num, q2.num, q3.num)
}

// qredcin: Convert an integer into REDC format for use in faster modular arithmetic.
// The number can be negative or out of modulus range.
//
// given:
//
//	q1              number to convert into REDC format
//	q2              modulus
func qredcin(q1 *Number, q2 *Number) *Number {
	if qisfrac(q1) {
		mathError("Non-integer for qredcin")
	}
	rp := qfindredc(q2)
	r := qalloc()
	r.num = zredcencode(rp, q1.num)
	if qiszero(r) {
		return qzero
	}
	return r
}

// qredcout: Convert a REDC format number back into a normal integer.
// The resulting number is in the range 0 to the modulus - 1.
//
// given:
//
//	q1              number to convert into REDC format
//	q2              modulus
func qredcout(q1 *Number, q2 *Number) *Number {
	if qisfrac(q1) {
		mathError("Non-integer argument for rcout")
	}
	rp := qfindredc(q2)
	if qiszero(q1) || qisunit(q2) {
		return qzero
	}
	r := qalloc()
	r.num = zredcdecode(rp, q1.num)
	if zisunit(r.num) {
		r = qone
	}
	return r
}

// qredcmul: Multiply two REDC format numbers together producing a REDC format result.
// This multiplication is done modulo the specified modulus.
//
// given:
//
//	q1              REDC numbers to be multiplied
//	q2              REDC numbers to be multiplied
//	q3              modulus
func qredcmul(q1 *Number, q2 *Number, q3 *Number) *Number {
	if qisfrac(q1) || qisfrac(q2) {
		mathError("Non-integer argument for rcmul")
	}
	rp := qfindredc(q3)
	if qiszero(q1) || qiszero(q2) || qisunit(q3) {
		return qzero
	}
	r := qalloc()
	r.num = zredcmul(rp, q1.num, q2.num)
	return r
}

// qredcsquare: Square a REDC format number to produce a REDC format result.
// This squaring is done modulo the specified modulus.
//
// given:
//
//	q1              REDC numbers to be squared
//	q2              modulus
func qredcsquare(q1 *Number, q2 *Number) *Number {
	if qisfrac(q1) {
		mathError("Non-integer argument for rcsq")
	}
	rp := qfindredc(q2)
	if qiszero(q1) || qisunit(q2) {
		return qzero
	}
	r := qalloc()
	r.num = zredcsquare(rp, q1.num)
	return r
}

// qredcpower: Raise a REDC format number to the indicated power producing a REDC
// format result.  This is done modulo the specified modulus.  The
// power to be raised to is a normal number.
//
// given:
//
//	q1              REDC number to be raised
//	q2              power to be raised to
//	q3              modulus
func qredcpower(q1 *Number, q2 *Number, q3 *Number) *Number {
	if qisfrac(q1) || qisfrac(q2) || qisfrac(q2) {
		mathError("Non-integer argument for rcpow")
	}
	if qisneg(q2) {
		mathError("Negative exponent argument for rcpow")
	}
	rp := qfindredc(q3)
	r := qalloc()
	r.num = zredcpower(rp, q1.num, q2.num)
	return r
}

// redcCacheEntry is a cached REDC modulus.
type redcCacheEntry struct {
	rnum *Number // modulus
	redc *Redc   // REDC information for it
	age  int     // time of last use, 0 if unused
}

var (
	redcCache [MAXREDC]redcCacheEntry
	redcAge   int
)

// qfindredc returns the REDC information for a modulus, computing and
// caching it if needed.
func qfindredc(q *Number) *Redc {
	for i := range redcCache {
		rcp := &redcCache[i]
		if q == rcp.rnum {
			redcAge++
			rcp.age = redcAge
			return rcp.redc
		}
	}
	for i := range redcCache {
		rcp := &redcCache[i]
		if rcp.age != 0 && !qcmp(q, rcp.rnum) {
			redcAge++
			rcp.age = redcAge
			return rcp.redc
		}
	}
	if qisfrac(q) || qisneg(q) {
		mathError("REDC modulus must be positive odd integer")
	}
	best := &redcCache[0]
	for i := range redcCache {
		if redcCache[i].age < best.age {
			best = &redcCache[i]
		}
	}
	best.redc = zredcalloc(q.num)
	best.rnum = q
	redcAge++
	best.age = redcAge
	return best.redc
}

func showredcdata() {
	for i, rcp := range redcCache {
		if rcp.age > 0 {
			printf("%-8d%-8d", i, rcp.age)
			qprintnum(rcp.rnum, 0, conf.outdigits)
			printf("\n")
		}
	}
}

func freeredcdata() { redcCache = [MAXREDC]redcCacheEntry{} }

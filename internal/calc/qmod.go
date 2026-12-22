package calc

import "slices"

// qmod returns the remainder of the division of q1 by q2, or q1 if q2 is
// zero.  For a nonzero remainder, rnd selects one of the two possible values
// that are smaller than q2 in magnitude.
func qmod(q1, q2 *Number, rnd int) *Number {
	if qiszero(q2) {
		return q1
	}
	if qiszero(q1) {
		return qzero
	}
	var rem zvalue
	if qisint(q1) && qisint(q2) {
		zmod(q1.num, q2.num, &rem, rnd)
		if ziszero(rem) {
			return qzero
		}
		if zisone(rem) {
			return qone
		}
		return qzint(rem)
	}
	zmod(zmul(q1.num, q2.den), zmul(q2.num, q1.den), &rem, rnd)
	if ziszero(rem) {
		return qzero
	}
	num, den := zreduce(rem, zmul(q1.den, q2.den))
	return &Number{num, den}
}

// qquomod divides q1 by q2, storing an integer quotient and a remainder with
// q1 = q2 * quo + mod.  If q2 is zero, quo is zero and mod is q1; otherwise
// abs(mod) < abs(q2), and rnd selects one of the two possible pairs.  It
// reports whether the remainder is nonzero.
func qquomod(q1, q2 *Number, quo, mod **Number, rnd int) bool {
	*quo, *mod = qzero, q1
	if qiszero(q2) {
		return !qiszero(q1)
	}
	isint := qisint(q1) && qisint(q2)
	n1, n2 := q1.num, q2.num
	if !isint {
		n1, n2 = zmul(q1.num, q2.den), zmul(q2.num, q1.den)
	}
	var zq, zr zvalue
	zdiv(n1, n2, &zq, &zr, rnd)
	if ziszero(zq) {
		return !qiszero(q1)
	}
	*quo = qzint(zq)
	switch {
	case ziszero(zr):
		*mod = qzero
		return false
	case isint:
		*mod = qzint(zr)
	default:
		num, den := zreduce(zr, zmul(q1.den, q2.den))
		*mod = &Number{num, den}
	}
	return true
}

// qredcin converts an integer into REDC format for the modulus q2, for use
// in faster modular arithmetic.  The integer can be negative or larger than
// the modulus.
func qredcin(q1, q2 *Number) *Number {
	if qisfrac(q1) {
		mathError("Non-integer for qredcin")
	}
	z := zredcencode(qfindredc(q2), q1.num)
	if ziszero(z) {
		return qzero
	}
	return qzint(z)
}

// qredcout converts a REDC format number for the modulus q2 back into a
// normal integer, in the range from 0 to the modulus - 1.
func qredcout(q1, q2 *Number) *Number {
	if qisfrac(q1) {
		mathError("Non-integer argument for rcout")
	}
	rp := qfindredc(q2)
	if qiszero(q1) || qisunit(q2) {
		return qzero
	}
	z := zredcdecode(rp, q1.num)
	if zisunit(z) {
		return qone
	}
	return qzint(z)
}

// qredcmul multiplies two REDC format numbers modulo q3, giving a REDC
// format result.
func qredcmul(q1, q2, q3 *Number) *Number {
	if qisfrac(q1) || qisfrac(q2) {
		mathError("Non-integer argument for rcmul")
	}
	rp := qfindredc(q3)
	if qiszero(q1) || qiszero(q2) || qisunit(q3) {
		return qzero
	}
	return qzint(zredcmul(rp, q1.num, q2.num))
}

// qredcsquare squares a REDC format number modulo q2, giving a REDC format
// result.
func qredcsquare(q1, q2 *Number) *Number {
	if qisfrac(q1) {
		mathError("Non-integer argument for rcsq")
	}
	rp := qfindredc(q2)
	if qiszero(q1) || qisunit(q2) {
		return qzero
	}
	return qzint(zredcsquare(rp, q1.num))
}

// qredcpower raises a REDC format number to the power q2, a normal number,
// modulo q3, giving a REDC format result.
func qredcpower(q1, q2, q3 *Number) *Number {
	if qisfrac(q1) || qisfrac(q2) {
		mathError("Non-integer argument for rcpow")
	}
	if qisneg(q2) {
		mathError("Negative exponent argument for rcpow")
	}
	return qzint(zredcpower(qfindredc(q3), q1.num, q2.num))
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
	i := slices.IndexFunc(redcCache[:], func(e redcCacheEntry) bool { return e.rnum == q })
	if i < 0 {
		i = slices.IndexFunc(redcCache[:], func(e redcCacheEntry) bool { return e.age != 0 && !qcmp(q, e.rnum) })
	}
	if i < 0 {
		if qisfrac(q) || qisneg(q) {
			mathError("REDC modulus must be positive odd integer")
		}
		// Replace the entry that has not been used for the longest time.
		i = 0
		for j := range redcCache {
			if redcCache[j].age < redcCache[i].age {
				i = j
			}
		}
		redcCache[i] = redcCacheEntry{rnum: q, redc: zredcalloc(q.num)}
	}
	redcAge++
	redcCache[i].age = redcAge
	return redcCache[i].redc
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

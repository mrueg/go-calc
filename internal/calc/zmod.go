package calc

import "math/big"

// zsquaremod computes z1^2 mod z2.
func zsquaremod(z1, z2 zvalue) zvalue {
	if !zispos(z2) {
		mathError("Mod of non-positive integer")
	}
	return new(big.Int).Mod(zsquare(z1), z2)
}

// zminmod returns the value congruent to z1 modulo z2 with the smallest
// magnitude; the sign of a tie follows the C implementation.
func zminmod(z1, z2 zvalue) zvalue {
	if !zispos(z2) {
		mathError("Mod of non-positive integer")
	}
	if ziszero(z1) || zisunit(z2) {
		return zero
	}
	if zistwo(z2) {
		return itoz(int(z1.Bit(0)))
	}
	neg := zisneg(z1)
	tmp1 := zabs(z1)
	switch cv := zrel(tmp1, z2); {
	case cv == 0:
		return zero
	case cv > 0:
		tmp1 = new(big.Int).Mod(z1, z2)
		neg = false
	}
	tmp2 := zsub(z2, tmp1)
	cv := zrel(tmp1, tmp2)
	if cv < 0 {
		return zsetsign(tmp1, neg)
	}
	return zsetsign(tmp2, cv > 0 && !neg)
}

// zcmpmod reports whether z1 and z2 differ modulo z3.
func zcmpmod(z1, z2, z3 zvalue) bool {
	if !zispos(z3) {
		mathError("Non-positive modulus in zcmpmod")
	}
	return !zdivides(zsub(z1, z2), z3)
}

// zpowermod computes z1^z2 mod z3.
func zpowermod(z1, z2, z3 zvalue) zvalue {
	if !zispos(z3) {
		mathError("Non-positive modulus in zpowermod")
	}
	if zisneg(z2) {
		mathError("Negative power in zpowermod")
	}
	if zisunit(z3) {
		return zero
	}
	checkAbort()
	return new(big.Int).Exp(z1, z2, z3)
}

// zhnrmod computes v mod h*2^n+r for r one of -1, 0, 1.
func zhnrmod(v, zh, zn, zr zvalue) zvalue {
	if !zispos(zh) {
		mathError("h must be > 0")
	}
	if !zispos(zn) {
		mathError("n must be > 0")
	}
	if zge31b(zn) {
		mathError("n must be < 2^31")
	}
	if !zisabsleone(zr) {
		mathError("r must be -1, 0 or 1")
	}
	var res zvalue
	zmod(v, zadd(zshift(zh, ztoi(zn)), zr), &res, 0)
	return res
}

// Redc holds the precomputed data for REDC (Montgomery) arithmetic.  The
// REDC form of x is x * 2^(32*len) mod mod.
type Redc struct {
	ln   int
	mod  zvalue
	one  zvalue // REDC form of 1
	rinv zvalue // inverse of 2^(32*len)
}

func zredcalloc(z1 zvalue) *Redc {
	if ziseven(z1) || zisneg(z1) {
		mathError("REDC requires positive odd modulus")
	}
	rp := &Redc{ln: zhalves(z1), mod: z1}
	r := zbitvalue(rp.ln * baseb)
	rp.one = new(big.Int).Mod(r, z1)
	rp.rinv = zero
	if !zisunit(z1) {
		rp.rinv = new(big.Int).ModInverse(r, z1)
	}
	return rp
}

func zredcencode(rp *Redc, z1 zvalue) zvalue {
	return new(big.Int).Mod(zmul(z1, rp.one), rp.mod)
}

func zredcdecode(rp *Redc, z1 zvalue) zvalue {
	return new(big.Int).Mod(zmul(z1, rp.rinv), rp.mod)
}

func zredcmul(rp *Redc, z1, z2 zvalue) zvalue {
	return zredcdecode(rp, new(big.Int).Mod(zmul(z1, z2), rp.mod))
}

func zredcsquare(rp *Redc, z1 zvalue) zvalue { return zredcmul(rp, z1, z1) }

func zredcpower(rp *Redc, z1, z2 zvalue) zvalue {
	if zisneg(z2) {
		mathError("Negative power in zredcpower")
	}
	if zisunit(rp.mod) {
		return zero
	}
	if ziszero(z1) {
		return itoz(b2i(ziszero(z2)))
	}
	return zredcencode(rp, zpowermod(zredcdecode(rp, z1), z2, rp.mod))
}

package calc

import (
	"math"
	"math/big"
	"math/bits"
	"sync/atomic"
)

// zvalue is an arbitrary precision integer.
//
// By convention a zvalue is immutable once it has been handed out: every
// operation returns a new value (or one of its operands), so values can be
// shared freely without copying.  This is what replaces the ZVALUE structure
// and its explicit memory management in the C implementation.
type zvalue = *big.Int

// Number is an arbitrary precision rational in lowest terms with den > 0.
// Like zvalue it is treated as immutable once published.
type Number struct {
	num, den zvalue
}

const (
	baseb = 32 // number of bits in one HALF of the original implementation

	MAXHALF   = 0x7fffffff
	MAXLONG   = math.MaxInt64
	MAXFULL   = math.MaxInt64
	MAXUFULL  = math.MaxUint64
	MINSFULL  = math.MinInt64
	MAXULONG  = math.MaxUint64
	TOPHALF   = 1 << 31
	BASE1     = 0xffffffff
	MAXLEN    = 1<<23 - 1 // maximum number of 32 bit words in an integer
	TEN_MAX   = 49        // largest i for which 10^2^i may be needed
	BASEDIG   = 10        // decimal digits guaranteed to fit in 32 bits
	maxZbits  = MAXLEN * baseb
	halfBytes = baseb / 8
)

var (
	zero  = big.NewInt(0)
	one   = big.NewInt(1)
	two   = big.NewInt(2)
	ten   = big.NewInt(10)
	sixb  = big.NewInt(1 << 32)
	negOn = big.NewInt(-1)
)

var mathAbort atomic.Bool

// checkAbort abandons the current calculation if the interrupt handler asked
// for that by setting mathAbort.
func checkAbort() {
	if mathAbort.Load() {
		mathError("Calculation aborted")
	}
}

func itoz(i int) zvalue {
	switch i {
	case 0:
		return zero
	case 1:
		return one
	case 2:
		return two
	case 10:
		return ten
	}
	return big.NewInt(int64(i))
}

func utoz(i uint64) zvalue { return new(big.Int).SetUint64(i) }
func stoz(i int) zvalue    { return itoz(i) }

// ztoi converts to an int, saturating at +/-MAXLONG.
func ztoi(z zvalue) int {
	if z.IsInt64() && z.Int64() != math.MinInt64 {
		return int(z.Int64())
	}
	if z.Sign() < 0 {
		return -MAXLONG
	}
	return MAXLONG
}

// ztou converts the magnitude to a uint64, saturating at MAXUFULL.
func ztou(z zvalue) uint64 {
	if z.BitLen() > 64 {
		return MAXUFULL
	}
	return ztofull(z)
}

// ztos converts to an int64, saturating at both ends.
func ztos(z zvalue) int {
	if z.IsInt64() {
		return int(z.Int64())
	}
	if z.Sign() < 0 {
		return math.MinInt64
	}
	return MAXFULL
}

// ztofull returns the low 64 bits of the magnitude.
func ztofull(z zvalue) uint64 {
	w := z.Bits()
	if len(w) == 0 {
		return 0
	}
	return uint64(w[0])
}

func ztoulong(z zvalue) uint64 { return ztofull(z) }
func ztolong(z zvalue) int     { return int(ztofull(z) & MAXLONG) }
func z1tol(z zvalue) int       { return int(ztofull(z) & BASE1) }

// zword returns the i'th 32 bit word of the magnitude.
func zword(z zvalue, i int) uint32 {
	w := z.Bits()
	if i>>1 >= len(w) {
		return 0
	}
	return uint32(uint64(w[i>>1]) >> (32 * uint(i&1)))
}

// zhalves returns the number of 32 bit words in z; zero occupies one word.
func zhalves(z zvalue) int {
	n := (z.BitLen() + baseb - 1) / baseb
	if n == 0 {
		n = 1
	}
	return n
}

func ziszero(z zvalue) bool     { return z.Sign() == 0 }
func zisneg(z zvalue) bool      { return z.Sign() < 0 }
func zispos(z zvalue) bool      { return z.Sign() > 0 }
func ziseven(z zvalue) bool     { return z.Bit(0) == 0 }
func zisodd(z zvalue) bool      { return z.Bit(0) != 0 }
func zisunit(z zvalue) bool     { return z == one || (z.BitLen() == 1) }
func zisone(z zvalue) bool      { return z == one || (z.BitLen() == 1 && z.Sign() > 0) }
func zisnegone(z zvalue) bool   { return z.BitLen() == 1 && z.Sign() < 0 }
func zltnegone(z zvalue) bool   { return z.Sign() < 0 && z.BitLen() > 1 }
func zisabstwo(z zvalue) bool   { return z.BitLen() == 2 && z.Bit(0) == 0 }
func zistwo(z zvalue) bool      { return z.Sign() > 0 && zisabstwo(z) }
func zisabsleone(z zvalue) bool { return z.BitLen() <= 1 }
func zislezero(z zvalue) bool   { return z.Sign() <= 0 }
func zisleone(z zvalue) bool    { return z.Sign() < 0 || z.BitLen() <= 1 }
func zistiny(z zvalue) bool     { return z.BitLen() <= 32 }

func zgtmaxfull(z zvalue) bool  { return z.BitLen() > 63 }
func zgtmaxufull(z zvalue) bool { return z.BitLen() > 64 }
func zgtmaxulong(z zvalue) bool { return z.BitLen() > 64 }
func zgtmaxlong(z zvalue) bool  { return z.BitLen() > 63 }
func zge16b(z zvalue) bool      { return z.BitLen() > 16 }
func zge24b(z zvalue) bool      { return z.BitLen() > 24 }
func zge31b(z zvalue) bool      { return z.BitLen() > 31 }
func zge32b(z zvalue) bool      { return z.BitLen() > 32 }
func zge64b(z zvalue) bool      { return z.BitLen() > 64 }
func zge128b(z zvalue) bool     { return z.BitLen() > 128 }
func zge256b(z zvalue) bool     { return z.BitLen() > 256 }
func zge512b(z zvalue) bool     { return z.BitLen() > 512 }
func zge1024b(z zvalue) bool    { return z.BitLen() > 1024 }
func zge2048b(z zvalue) bool    { return z.BitLen() > 2048 }
func zge4096b(z zvalue) bool    { return z.BitLen() > 4096 }
func zge8192b(z zvalue) bool    { return z.BitLen() > 8192 }

func zabs(z zvalue) zvalue {
	if z.Sign() >= 0 {
		return z
	}
	return new(big.Int).Abs(z)
}

func zneg(z zvalue) zvalue { return new(big.Int).Neg(z) }

// zsetsign returns |z| or -|z|.
func zsetsign(z zvalue, neg bool) zvalue {
	if (z.Sign() < 0) == neg || z.Sign() == 0 {
		return z
	}
	return zneg(z)
}

func zadd(z1, z2 zvalue) zvalue { return new(big.Int).Add(z1, z2) }
func zsub(z1, z2 zvalue) zvalue { return new(big.Int).Sub(z1, z2) }

func zmul(z1, z2 zvalue) zvalue {
	checkAbort()
	return new(big.Int).Mul(z1, z2)
}

func zsquare(z zvalue) zvalue {
	checkAbort()
	return new(big.Int).Mul(z, z)
}

func zmuli(z zvalue, n int) zvalue { return new(big.Int).Mul(z, big.NewInt(int64(n))) }

// zdiv divides z1 by z2 giving an integer quotient and a remainder with
// z1 = z2*quo + rem and |rem| < |z2|.  The low five bits of rnd select the
// rounding of the quotient.  It returns the sign of the remainder.
func zdiv(z1, z2 zvalue, quo, rem *zvalue, rnd int) int {
	checkAbort()
	if z2.Sign() == 0 {
		mathError("Division by zero in zdiv")
	}
	q, r := new(big.Int).QuoRem(z1, z2, new(big.Int))
	if r.Sign() == 0 {
		*quo, *rem = q, zero
		return 0
	}
	s1, s2 := z1.Sign() < 0, z2.Sign() < 0
	var adjust bool
	if rnd&8 != 0 {
		adjust = (uint(rnd)^q.Bit(0))&1 != 0
	} else {
		adjust = (rnd&1 != 0) != s1 != s2
	}
	if rnd&2 != 0 {
		adjust = adjust != s1 != s2
	}
	if rnd&4 != 0 {
		adjust = adjust != s2
	}
	if rnd&16 != 0 {
		twice := new(big.Int).Lsh(r, 1)
		if t := twice.CmpAbs(z2); t != 0 {
			adjust = t > 0
		}
	}
	if adjust {
		if s1 != s2 {
			q.Sub(q, one)
			r.Add(r, z2)
		} else {
			q.Add(q, one)
			r.Sub(r, z2)
		}
	}
	*quo, *rem = q, r
	return r.Sign()
}

// zquo computes the rounded integer quotient.  The result is the sign of
// z1/z2 - quo.
func zquo(z1, z2 zvalue, res *zvalue, rnd int) int {
	var rem zvalue
	val := zdiv(z1, z2, res, &rem, rnd)
	if z2.Sign() < 0 {
		val = -val
	}
	return val
}

// zmod computes the remainder matching zquo with the same rounding.
func zmod(z1, z2 zvalue, res *zvalue, rnd int) int {
	var quo zvalue
	return zdiv(z1, z2, &quo, res, rnd)
}

// zequo computes the quotient when the division is known to be exact.
func zequo(z1, z2 zvalue) zvalue {
	if z2.Sign() == 0 {
		mathError("Division by zero")
	}
	if z2.Cmp(one) == 0 {
		return z1
	}
	return new(big.Int).Quo(z1, z2)
}

// zdivi divides z by a small integer, truncating, and returns the remainder.
func zdivi(z zvalue, n int, res *zvalue) int {
	if n == 0 {
		mathError("Division by zero")
	}
	q, r := new(big.Int).QuoRem(z, big.NewInt(int64(n)), new(big.Int))
	*res = q
	return int(r.Int64())
}

// zmodi computes z mod n for positive n, giving a value in [0, n).
func zmodi(z zvalue, n int) int {
	if n == 0 {
		mathError("Division by zero")
	}
	if n < 0 {
		mathError("Non-positive modulus")
	}
	if z.IsInt64() {
		r := int(z.Int64()) % n
		if r < 0 {
			r += n
		}
		return r
	}
	return int(new(big.Int).Mod(z, big.NewInt(int64(n))).Int64())
}

// zdivides reports whether z1 is a multiple of z2.
func zdivides(z1, z2 zvalue) bool {
	if z1.Sign() == 0 || zisunit(z2) {
		return true
	}
	if z2.Sign() == 0 {
		return false
	}
	return new(big.Int).Rem(z1, z2).Sign() == 0
}

// zreduce divides both integers by their greatest common divisor.
func zreduce(z1, z2 zvalue) (zvalue, zvalue) {
	if zisabsleone(z1) || zisabsleone(z2) {
		return z1, z2
	}
	g := zgcd(z1, z2)
	if zisunit(g) {
		return z1, z2
	}
	return zequo(z1, g), zequo(z2, g)
}

// The bitwise operations act on magnitudes and give non-negative results.
func zor(z1, z2 zvalue) zvalue     { return new(big.Int).Or(zabs(z1), zabs(z2)) }
func zand(z1, z2 zvalue) zvalue    { return new(big.Int).And(zabs(z1), zabs(z2)) }
func zxor(z1, z2 zvalue) zvalue    { return new(big.Int).Xor(zabs(z1), zabs(z2)) }
func zandnot(z1, z2 zvalue) zvalue { return new(big.Int).AndNot(zabs(z1), zabs(z2)) }

// zshift shifts the magnitude left by n bits, or right if n is negative.
func zshift(z zvalue, n int) zvalue {
	if z.Sign() == 0 {
		return zero
	}
	if n == 0 {
		return z
	}
	if n < 0 {
		if n == math.MinInt64 || -n >= z.BitLen() {
			return zero
		}
		if z.Sign() > 0 {
			return new(big.Int).Rsh(z, uint(-n))
		}
		r := new(big.Int).Abs(z)
		r.Rsh(r, uint(-n))
		return r.Neg(r)
	}
	if n/baseb+1 > MAXLEN {
		mathError("zbitvalue: ZVALUE would be too large")
	}
	return new(big.Int).Lsh(z, uint(n))
}

// zlowbit returns the index of the lowest set bit, or 0 for zero.
func zlowbit(z zvalue) int { return int(z.TrailingZeroBits()) }

// zhighbit returns the index of the highest set bit, or 0 for zero.
func zhighbit(z zvalue) int {
	if n := z.BitLen(); n > 0 {
		return n - 1
	}
	return 0
}

// zisset reports whether bit n of the magnitude is set.
func zisset(z zvalue, n int) bool {
	if n < 0 || n >= z.BitLen() {
		return false
	}
	w := z.Bits()
	return uint(w[n/bits.UintSize])>>(uint(n)%bits.UintSize)&1 != 0
}

func zisonebit(z zvalue) bool {
	return z.Sign() > 0 && int(z.TrailingZeroBits()) == z.BitLen()-1
}

func zisallbits(z zvalue) bool {
	return z.Sign() > 0 && zisonebit(zadd(z, one))
}

// zbitvalue returns 2^n, treating negative n as 0.
func zbitvalue(n int) zvalue {
	if n < 0 {
		n = 0
	}
	if n/baseb+1 > MAXLEN {
		mathError("zbitvalue: ZVALUE would be too large")
	}
	return new(big.Int).Lsh(one, uint(n))
}

// zzbitvalue is zbitvalue for an arbitrary integer; it reports whether the
// result could be formed.
func zzbitvalue(pos zvalue, res *zvalue) bool {
	if zisneg(pos) {
		*res = one
		return true
	}
	if zge31b(pos) || ztoi(pos)/baseb+1 > MAXLEN {
		return false
	}
	*res = zbitvalue(ztoi(pos))
	return true
}

func ztest(z zvalue) int        { return z.Sign() }
func zrel(z1, z2 zvalue) int    { return z1.Cmp(z2) }
func zabsrel(z1, z2 zvalue) int { return z1.CmpAbs(z2) }
func zcmp(z1, z2 zvalue) bool   { return z1.Cmp(z2) != 0 }

func uugcd(f1, f2 uint64) uint64 {
	for f1 != 0 {
		f1, f2 = f2%f1, f1
	}
	return f2
}

func iigcd(i1, i2 int) int {
	if i1 < 0 {
		i1 = -i1
	}
	if i2 < 0 {
		i2 = -i2
	}
	return int(uugcd(uint64(i1), uint64(i2)))
}

// zpopcnt counts the bits of the magnitude that are equal to bitval.
func zpopcnt(z zvalue, bitval int) int {
	n := 0
	for _, w := range z.Bits() {
		n += bits.OnesCount(uint(w))
	}
	if bitval != 0 {
		return n
	}
	if z.Sign() == 0 {
		return 0
	}
	return z.BitLen() - n
}

const (
	BASE    = 1 << 32
	TOPFULL = 1 << 63
)

// zcopy returns z.  Values are never modified in place, so there is no need
// to copy them.
func zcopy(z zvalue) zvalue { return z }

// BASEB is the number of bits in a HALF of C calc.
const BASEB = 32

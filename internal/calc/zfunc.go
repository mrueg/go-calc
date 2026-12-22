package calc

import (
	"math/big"
	"math/bits"
	"slices"
)

// zfact computes the factorial of a number.
func zfact(z zvalue) zvalue {
	if zisneg(z) {
		mathError("Negative argument for factorial")
	}
	if zge31b(z) {
		mathError("Very large factorial")
	}
	n := ztolong(z)
	if n < 2 {
		return one
	}
	return zprodrange(2, n)
}

// zprodrange multiplies all integers in [lo, hi] by binary splitting.
func zprodrange(lo, hi int) zvalue {
	if hi-lo < 16 {
		r := big.NewInt(int64(lo))
		t := new(big.Int)
		for i := lo + 1; i <= hi; i++ {
			r.Mul(r, t.SetInt64(int64(i)))
		}
		return r
	}
	mid := (lo + hi) / 2
	return zmul(zprodrange(lo, mid), zprodrange(mid+1, hi))
}

// zperm computes the permutation function z1! / (z1 - z2)!.
func zperm(z1, z2 zvalue) zvalue {
	if zisneg(z1) || zisneg(z2) {
		mathError("Negative argument for permutation")
	}
	if zrel(z1, z2) < 0 {
		mathError("Second arg larger than first in permutation")
	}
	if zge31b(z2) {
		mathError("Very large permutation")
	}
	ans, cur := z1, z1
	for count := ztolong(z2); count > 1; count-- {
		cur = zsub(cur, one)
		ans = zmul(ans, cur)
	}
	return ans
}

// docomb does the work of zcomb for non-negative arguments; see zcomb.
func docomb(z1, z2 zvalue, res *zvalue) int {
	if zrel(z2, z1) > 0 {
		return 0
	}
	temp := zsub(z1, z2)
	if zge31b(z2) && zge31b(temp) {
		return -2
	}
	count := ztofull(z2)
	if zrel(temp, z2) < 0 {
		count = ztofull(temp)
	}
	switch count {
	case 0:
		return 1
	case 1:
		return 2
	}
	mul, ans := z1, z1
	div := new(big.Int)
	for i := uint64(2); i <= count; i++ {
		mul = zsub(mul, one)
		t := zmul(ans, mul)
		ans = t.Quo(t, div.SetUint64(i))
	}
	*res = ans
	return 3
}

// zcomb computes the binomial coefficient z1 over z2.  Unless it returns 3,
// the result is not stored but coded in the returned value:
// 0, 1 and -1 stand for themselves, 2 means the result is z1, and -2 means
// that the calculation is too large.
func zcomb(z1, z2 zvalue, res *zvalue) int {
	if zisneg(z2) || (!zisneg(z1) && zrel(z2, z1) > 0) {
		return 0
	}
	if zisone(z2) {
		return 2
	}
	if !zisneg(z1) {
		return docomb(z1, z2, res)
	}
	z4 := zadd(zsub(zabs(z1), one), z2)
	r := docomb(z4, z2, res)
	if r == 2 {
		*res = z4
		r = 3
	}
	if zisodd(z2) {
		if r == 1 {
			r = -1
		}
		if r == 3 {
			*res = zneg(*res)
		}
	}
	return r
}

// zjacobi computes the Jacobi symbol (z1 / z2).
func zjacobi(z1, z2 zvalue) int {
	if !zispos(z1) || ziseven(z2) || zisneg(z2) {
		return 0
	}
	if zisone(z2) {
		return b2i(zisone(z1)) // as in C calc, although (z1 / 1) is 1
	}
	return big.Jacobi(z1, z2)
}

// zfib returns the Fibonacci number F(z).
func zfib(z zvalue) zvalue {
	if zge31b(z) {
		mathError("Very large Fibonacci number")
	}
	n := ztolong(z)
	if n == 0 {
		return zero
	}
	a, b := zero, one // F(k), F(k+1)
	for i := bits.Len(uint(n)) - 1; i >= 0; i-- {
		// F(2k) = F(k)(2F(k+1) - F(k)), F(2k+1) = F(k)^2 + F(k+1)^2
		c := zmul(a, zsub(zshift(b, 1), a))
		d := zadd(zsquare(a), zsquare(b))
		if n>>uint(i)&1 == 0 {
			a, b = c, d
		} else {
			a, b = d, zadd(c, d)
		}
	}
	if zisneg(z) && n&1 == 0 {
		return zneg(a)
	}
	return a
}

// zpowi raises z1 to the power |z2|.
func zpowi(z1, z2 zvalue) zvalue {
	if ziszero(z2) && !ziszero(z1) {
		return one
	}
	if zisabsleone(z1) {
		if zisneg(z1) && ziseven(z2) {
			return one
		}
		return z1
	}
	if zge31b(z2) {
		mathError("Raising to very large power")
	}
	power := ztolong(z2)
	if z1.BitLen()/baseb*power > MAXLEN {
		mathError("Not enough memory")
	}
	twos := zlowbit(z1)
	base := zshift(z1, -twos)
	ans := base
	for i := zhighbit(z2) - 1; i >= 0; i-- {
		ans = zsquare(ans)
		if power>>uint(i)&1 != 0 {
			ans = zmul(ans, base)
		}
	}
	return zshift(ans, twos*power)
}

// tenpowers[i] caches 10^2^i.
var tenpowers = []zvalue{ten}

func tenpower(i int) zvalue {
	for len(tenpowers) <= i {
		if len(tenpowers) > TEN_MAX {
			mathError("cannot compute 10^2^(TEN_MAX+1)")
		}
		tenpowers = append(tenpowers, zsquare(tenpowers[len(tenpowers)-1]))
	}
	return tenpowers[i]
}

// ztenpow computes 10^power.
func ztenpow(power int) zvalue {
	ans := one
	for i := 0; power > 0; i++ {
		if power&1 != 0 {
			ans = zmul(ans, tenpower(i))
		}
		power >>= 1
	}
	return ans
}

// zmodinv finds the inverse of u modulo |v|.  It returns true if there is
// none.
func zmodinv(u, v zvalue, res *zvalue) bool {
	v = zabs(v)
	if zisone(v) {
		*res = zero
		return false
	}
	if ziszero(v) {
		if zisunit(u) {
			*res = u
			return false
		}
		return true
	}
	r := new(big.Int).ModInverse(u, v)
	if r == nil {
		return true
	}
	*res = r
	return false
}

// zgcd returns the non-negative greatest common divisor.
func zgcd(z1, z2 zvalue) zvalue {
	if zisunit(z1) || zisunit(z2) {
		return one
	}
	checkAbort()
	// GCD takes negative arguments and returns a non-negative result.
	return new(big.Int).GCD(nil, nil, z1, z2)
}

// zlcm returns a least common multiple.
func zlcm(z1, z2 zvalue) zvalue {
	return zmul(zequo(z1, zgcd(z1, z2)), z2)
}

func zrelprime(z1, z2 zvalue) bool { return zisunit(zgcd(z1, z2)) }

// zlog returns the largest n with base^n <= |z|.
func zlog(z, base zvalue) int {
	z = zabs(z)
	base = zabs(base)
	if ziszero(z) || ziszero(base) || zisone(base) {
		mathError("Zero or too small argument argument for zlog!!!")
	}
	if power := zrel(z, base); power <= 0 {
		return power + 1
	}
	if zisonebit(base) {
		return zhighbit(z) / zlowbit(base)
	}
	if base.IsInt64() && base.Int64() == 10 {
		return zlog10(z, nil)
	}
	squares := []zvalue{base}
	for {
		top := squares[len(squares)-1]
		if 2*zhalves(top)-1 > zhalves(z) || zrel(z, top) <= 0 {
			break
		}
		squares = append(squares, zsquare(top))
	}
	power := 0
	for _, square := range slices.Backward(squares) {
		power <<= 1
		if zrel(z, square) >= 0 {
			zquo(z, square, &z, 0)
			power++
		}
	}
	return power
}

// zlog10 returns the largest n with 10^n <= |z|, optionally reporting whether
// |z| is exactly a power of ten.
func zlog10(z zvalue, was10Power *bool) int {
	if ziszero(z) {
		mathError("Zero argument argument for zlog10")
	}
	z = zabs(z)
	n := zdecdigits(z) - 1
	if was10Power != nil {
		*was10Power = zrel(z, ztenpow(n)) == 0
	}
	return n
}

// zdecdigits returns the number of decimal digits of a positive integer.
func zdecdigits(z zvalue) int {
	if z.IsUint64() {
		n := 1
		for v := z.Uint64(); v >= 10; v /= 10 {
			n++
		}
		return n
	}
	// 2^(b-1) <= z < 2^b bounds log10(z) to within one or two candidates.
	const log2 = 0.30102999566398119521
	b := z.BitLen()
	lo := int(float64(b-1)*log2) - 1
	p := ztenpow(lo + 1)
	n := lo + 1
	for zrel(z, p) >= 0 {
		n++
		p = zmul(p, ten)
	}
	return n
}

func zdivcount(z1, z2 zvalue) int {
	if ziszero(z1) || ziszero(z2) || zisunit(z2) {
		return 0
	}
	var tmp zvalue
	return zfacrem(z1, z2, &tmp)
}

// zfacrem removes all factors |z2| from |z1| and returns how many there were.
func zfacrem(z1, z2 zvalue, rem *zvalue) int {
	z1 = zabs(z1)
	z2 = zabs(z2)
	if ziszero(z2) || zisone(z2) || ziszero(z1) || zrel(z1, z2) < 0 || (zisodd(z1) && ziseven(z2)) {
		*rem = z1
		return 0
	}
	if zisonebit(z2) {
		low := zlowbit(z2)
		count := zlowbit(z1) / low
		*rem = zshift(z1, -count*low)
		return count
	}
	// z1 and z2 are positive here, so a plain quotient and remainder
	// do what zdiv does, and the remainder can be reused.
	r := new(big.Int)
	quo := func(z, d zvalue) (zvalue, bool) {
		checkAbort()
		q, _ := new(big.Int).QuoRem(z, d, r)
		return q, r.Sign() == 0
	}
	count := 0
	squares := []zvalue{z2}
	for i := 0; ; i++ {
		q, exact := quo(z1, squares[i])
		if !exact {
			break
		}
		z1 = q
		count += 1 << uint(i)
		if 2*zhalves(squares[i])-1 > zhalves(z1) {
			break
		}
		squares = append(squares, zsquare(squares[i]))
	}
	for i, square := range slices.Backward(squares) {
		for zrel(z1, square) >= 0 {
			q, exact := quo(z1, square)
			if !exact {
				break
			}
			z1 = q
			count += 1 << uint(i)
		}
	}
	*rem = z1
	return count
}

// zgcdrem removes from |z1| all factors it has in common with z2.
func zgcdrem(z1, z2 zvalue, res *zvalue) int {
	if ziszero(z1) || ziszero(z2) {
		mathError("Zero argument in call to zgcdrem!!!")
	}
	z1 = zabs(z1)
	z2 = zabs(z2)
	if zisone(z2) {
		return 0
	}
	if zisonebit(z2) {
		sh := zlowbit(z1)
		if sh == 0 {
			return 0
		}
		*res = zshift(z1, -sh)
		return 1 + (sh-1)/zlowbit(z2)
	}
	if zisonebit(z1) {
		if zisodd(z2) {
			return 0
		}
		*res = one
		return zlowbit(z1)
	}
	g := zgcd(z1, z2)
	if zisunit(g) || ziszero(g) {
		return 0
	}
	z1 = zequo(z1, g)
	z2 = g
	count := 1
	for !zisunit(z2) {
		var t zvalue
		if n := zfacrem(z1, z2, &t); n != 0 {
			count += n
			z1 = t
		}
		z2 = zgcd(z1, z2)
	}
	*res = z1
	return count
}

func zdigits(z1 zvalue) int { return zdecdigits(zabs(z1)) }

// zsqrt computes an integer square root rounded as asked for by rnd.  The
// result is the sign of z - dest^2.
func zsqrt(z zvalue, dest *zvalue, rnd int) int {
	if zisneg(z) {
		mathError("Square root of negative number")
	}
	if ziszero(z) {
		*dest = zero
		return 0
	}
	checkAbort()
	s := new(big.Int).Sqrt(z)
	r := new(big.Int).Mul(s, s)
	r.Sub(z, r)
	if r.Sign() == 0 {
		*dest = s
		return 0
	}
	var up bool
	switch {
	case rnd&16 != 0:
		up = r.Cmp(s) > 0
	case rnd&8 != 0:
		up = (uint(rnd)^s.Bit(0))&1 != 0
	default:
		up = rnd&1 != 0
	}
	if up {
		*dest = s.Add(s, one)
		return -1
	}
	*dest = s
	return 1
}

// zroot takes the integer z2'th root of z1, truncating towards zero.
func zroot(z1, z2 zvalue) zvalue {
	neg := zisneg(z1)
	if neg && ziseven(z2) {
		mathError("Even root of negative number")
	}
	if !zispos(z2) {
		mathError("Non-positive root")
	}
	if ziszero(z1) {
		return zero
	}
	if zisunit(z2) {
		return z1
	}
	if zge31b(z2) || zhighbit(z1) < ztolong(z2) {
		return zsetsign(one, neg)
	}
	k := ztolong(z2)
	k1 := big.NewInt(int64(k - 1))
	z1 = zabs(z1)
	// Newton iteration from above converges monotonically.
	try := zbitvalue(zhighbit(z1)/k + 1)
	for {
		var quo, next zvalue
		zquo(z1, zpowi(try, k1), &quo, 0)
		zquo(zadd(zmul(try, k1), quo), z2, &next, 0)
		if zrel(next, try) >= 0 {
			return zsetsign(try, neg)
		}
		try = next
	}
}

func zissquare(z zvalue) bool {
	if zisneg(z) {
		return false
	}
	if zisabsleone(z) {
		return true
	}
	if low := zlowbit(z); low&1 != 0 {
		return false
	} else if low < 60 && ztofull(z)>>uint(low)&7 != 1 && z.BitLen()-low > 3 {
		return false
	}
	var t zvalue
	return zsqrt(z, &t, 0) == 0
}

func zispowerof2(z zvalue, log2 *uint64) bool {
	if !zisonebit(z) {
		return false
	}
	*log2 = uint64(zhighbit(z))
	return true
}

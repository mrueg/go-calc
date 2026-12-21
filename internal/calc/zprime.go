package calc

import (
	"math"
	"math/big"
)

const (
	MAX_MAP_PRIME = 65521      // largest 16 bit prime
	MAX_MAP_VAL   = 65535      // largest 16 bit value
	NXT_MAP_PRIME = 65537      // smallest 17 bit prime
	MAX_SM_PRIME  = 0xfffffffb // largest 32 bit prime
	MAX_SM_VAL    = 0xffffffff
	PIX_32B       = 203280221 // number of 32 bit primes
	ptestPrecheck = 101       // trial division limit of the primality test
)

var (
	isComposite [MAX_MAP_VAL + 1]bool // sieve of the 16 bit values
	oddPrimes   []uint64              // all odd 16 bit primes
)

func init() {
	isComposite[0], isComposite[1] = true, true
	for i := 2; i <= MAX_MAP_VAL; i++ {
		if isComposite[i] {
			continue
		}
		if i > 2 {
			oddPrimes = append(oddPrimes, uint64(i))
		}
		for j := i * i; j <= MAX_MAP_VAL; j += i {
			isComposite[j] = true
		}
	}
}

// fsqrt returns the integer square root of x.
func fsqrt(x uint64) uint64 {
	r := uint64(math.Sqrt(float64(x)))
	for r > math.MaxUint32 || r*r > x {
		r--
	}
	for r < math.MaxUint32 && (r+1)*(r+1) <= x {
		r++
	}
	return r
}

// isPrime32 tests a value below 2^33 by trial division.
func isPrime32(n uint64) bool {
	if n <= MAX_MAP_VAL {
		return !isComposite[n]
	}
	if n&1 == 0 {
		return false
	}
	for _, p := range oddPrimes {
		if p*p > n {
			return true
		}
		if n%p == 0 {
			return false
		}
	}
	// only reached for n > 65521^2
	return n%NXT_MAP_PRIME != 0
}

// zisprime returns 1 for primes, 0 for composites and -1 for odd values
// that are too large to tell.
func zisprime(z zvalue) int {
	z = zabs(z)
	if zisleone(z) {
		return 0
	}
	if ziseven(z) {
		return b2i(zisabstwo(z))
	}
	if zge32b(z) {
		return -1
	}
	return b2i(isPrime32(ztofull(z)))
}

// znprime returns the next prime, 1 if z >= 2^32 or 0 if the next prime is.
func znprime(z zvalue) uint64 {
	z = zabs(z)
	if zge32b(z) {
		return 1
	}
	if zisabsleone(z) {
		return 2
	}
	n := ztofull(z)
	if n >= MAX_SM_PRIME {
		return 0
	}
	return nextPrime(n)
}

func nextPrime(n uint64) uint64 {
	n = (n + 1) | 1
	for !isPrime32(n) {
		n += 2
	}
	return n
}

// zpprime returns the previous prime, 1 if z >= 2^32 or 0 if there is none.
func zpprime(z zvalue) uint64 {
	z = zabs(z)
	if zge32b(z) {
		return 1
	}
	n := ztofull(z)
	switch n {
	case 0, 1, 2:
		return 0
	case 3:
		return 2
	}
	if n&1 != 0 {
		n -= 2
	} else {
		n--
	}
	for !isPrime32(n) {
		n -= 2
	}
	return n
}

// zpix returns the number of primes <= z or -1 if z >= 2^32.
func zpix(z zvalue) int {
	if zisneg(z) {
		return 0
	}
	if zge32b(z) {
		return -1
	}
	x := ztofull(z)
	count := 0
	i := uint64(0)
	for ; i < x>>18; i++ {
		count += int(pi18b[i])
	}
	return count + countPrimes(i<<18, x)
}

// countPrimes counts the primes in [lo, hi], where lo is even and the
// interval is short, using a segmented sieve.
func countPrimes(lo, hi uint64) int {
	odd := make([]bool, (hi-lo)/2+1) // odd[i] marks lo+2i+1 as composite
	count := 0
	if lo == 0 {
		if hi < 2 {
			return 0
		}
		odd[0] = true
		count = 1
	}
	for _, p := range oddPrimes {
		if p*p > hi {
			break
		}
		m := (lo + p) / p * p
		if m < p*p {
			m = p * p
		}
		if m&1 == 0 {
			m += p
		}
		for ; m <= hi; m += 2 * p {
			odd[(m-lo)/2] = true
		}
	}
	for i, c := range odd {
		if !c && lo+2*uint64(i)+1 <= hi {
			count++
		}
	}
	return count
}

// zfactor looks for the smallest prime factor <= zlimit.  It returns 1 if one
// was found, 0 if not and -1 if the limit is too large.
func zfactor(n, zlimit zvalue, res *zvalue) int {
	if zge32b(zlimit) {
		return -1
	}
	if f := smallFactor(zabs(n), ztofull(zlimit)); f > 0 {
		*res = utoz(f)
		return 1
	}
	return 0
}

// smallFactor returns the smallest prime factor <= limit that is not z
// itself, or 0.
func smallFactor(z zvalue, limit uint64) uint64 {
	if limit < 2 {
		return 0
	}
	if ziseven(z) {
		if zistwo(z) {
			return 0
		}
		return 2
	}
	if !zgtmaxufull(z) {
		if isqr := fsqrt(ztofull(z)); limit > isqr {
			limit = isqr
		}
	}
	return firstFactor(z, limit, math.MaxInt)
}

// firstFactor does trial division by at most count odd primes <= limit.
func firstFactor(z zvalue, limit uint64, count int) uint64 {
	small := z.IsUint64()
	var v uint64
	var t, d big.Int
	if small {
		v = z.Uint64()
	}
	divides := func(p uint64) bool {
		if small {
			return v%p == 0
		}
		return t.Rem(z, d.SetUint64(p)).Sign() == 0
	}
	for _, p := range oddPrimes {
		if p > limit || count <= 0 {
			return 0
		}
		if divides(p) {
			return p
		}
		count--
	}
	for p := uint64(NXT_MAP_PRIME); p <= limit && count > 0; p = nextPrime(p) {
		checkAbort()
		if divides(p) {
			return p
		}
		if p >= MAX_SM_PRIME {
			break
		}
		count--
	}
	return 0
}

// zpfact computes the product of the primes <= z.
func zpfact(z zvalue) zvalue {
	if zisneg(z) {
		mathError("Negative argument for factorial")
	}
	if zge24b(z) {
		mathError("Very large factorial")
	}
	n := ztofull(z)
	var f []zvalue
	for p := uint64(2); p <= n; p = nextPrime(p) {
		f = append(f, utoz(p))
	}
	return zproduct(f)
}

func zproduct(f []zvalue) zvalue {
	switch len(f) {
	case 0:
		return one
	case 1:
		return f[0]
	}
	m := len(f) / 2
	return zmul(zproduct(f[:m]), zproduct(f[m:]))
}

// zprimetest runs a probabilistic primality test with count bases, selected
// by skip: 0 for random bases, 1 for successive primes starting with 2, and
// anything else for consecutive integers starting with skip.
func zprimetest(z zvalue, count int, skip zvalue) bool {
	z = zabs(z)
	if zisleone(z) {
		return false
	}
	if ziseven(z) {
		return zistwo(z)
	}
	if zhalves(z) == 1 && ztofull(z) == 3 {
		return true
	}
	if count >= 0 {
		if !zge32b(z) {
			return zisprime(z) != 0
		}
		if smallFactor(z, ptestPrecheck) != 0 {
			return false
		}
		if count == 0 {
			return true
		}
	} else {
		count = -count
	}
	kind := 2
	base := zero
	limit := uint64(0)
	zm1 := zsub(z, one)
	var rp *Redc
	switch {
	case ziszero(skip):
		kind = 0
		if zhalves(z) < conf.redc2 {
			// keeps the consumption of random bits identical to upstream,
			// which draws bases in REDC form for moduli of this size
			rp = zredcalloc(z)
		}
	case zisone(skip):
		kind = 1
		base = two
		limit = 1 << 16
		if !zge16b(z) {
			limit = ztofull(z)
		}
	default:
		zmod(skip, z, &base, 0)
	}
	ik := zlowbit(zm1)
	z1 := zshift(zm1, -ik)
	for i := 0; i < count; i++ {
		switch {
		case kind == 0 && rp != nil:
			minus := zsub(z, rp.one)
			for {
				base = zrandrange(one, z)
				if zcmp(base, rp.one) && zcmp(base, minus) {
					break
				}
			}
			base = zredcdecode(rp, base)
		case kind == 0:
			base = zrandrange(two, zm1)
		case i == 0:
		case kind == 1:
			if i > len(oddPrimes) || oddPrimes[i-1] >= limit {
				return true
			}
			base = utoz(oddPrimes[i-1])
		default:
			base = zadd(base, one)
		}
		z3 := zpowermod(base, z1, z)
		for ij := 0; ; {
			if zisone(z3) {
				if ij != 0 {
					return false
				}
				break
			}
			if !zcmp(z3, zm1) {
				break
			}
			ij++
			if ij >= ik {
				return false
			}
			z3 = new(big.Int).Mod(zsquare(z3), z)
		}
	}
	return true
}

// znextcand finds the smallest candidate prime > |z| congruent to res modulo
// mod.  It reports whether there is one.
func znextcand(z zvalue, count int, skip, res, mod zvalue, cand *zvalue) bool {
	z = zabs(z)
	mod = zabs(mod)
	if ziszero(mod) {
		if zrel(res, z) > 0 && zprimetest(res, count, skip) {
			*cand = res
			return true
		}
		return false
	}
	if ziszero(z) && zisone(mod) {
		*cand = two
		return true
	}
	var t zvalue
	if zmod(zsub(res, z), mod, &t, 0) != 0 {
		*cand = zadd(z, t)
	} else {
		*cand = zadd(z, mod)
	}
	if zprimetest(*cand, count, skip) {
		return true
	}
	if !zisone(zgcd(*cand, mod)) {
		return false
	}
	if ziseven(*cand) {
		*cand = zadd(*cand, mod)
		if zprimetest(*cand, count, skip) {
			return true
		}
	}
	step := mod
	if zisodd(mod) {
		step = zshift(mod, 1)
	}
	for {
		*cand = zadd(*cand, step)
		if zprimetest(*cand, count, skip) {
			return true
		}
	}
}

// zprevcand finds the largest candidate prime < |z| congruent to res modulo
// mod.  It reports whether there is one.
func zprevcand(z zvalue, count int, skip, res, mod zvalue, cand *zvalue) bool {
	z = zabs(z)
	mod = zabs(mod)
	if ziszero(mod) {
		if zispos(res) && zrel(res, z) < 0 && zprimetest(res, count, skip) {
			*cand = res
			return true
		}
		return false
	}
	var t zvalue
	if zmod(zsub(z, res), mod, &t, 0) != 0 {
		*cand = zsub(z, t)
	} else {
		*cand = zsub(z, mod)
	}
	if zisneg(*cand) {
		return false
	}
	if zprimetest(*cand, count, skip) {
		return true
	}
	if !zisone(zgcd(*cand, mod)) {
		zmod(*cand, mod, &t, 0)
		if zprimetest(t, count, skip) {
			*cand = t
			return true
		}
		if ziszero(t) && zprimetest(mod, count, skip) {
			*cand = mod
			return true
		}
		return false
	}
	if ziseven(*cand) {
		t = zsub(*cand, mod)
		if zisneg(t) {
			return false
		}
		*cand = t
		if zprimetest(*cand, count, skip) {
			return true
		}
	}
	step := mod
	if zisodd(mod) {
		step = zshift(mod, 1)
	}
	for {
		*cand = zsub(*cand, step)
		if zprimetest(*cand, count, skip) || zisneg(*cand) {
			break
		}
	}
	if zisneg(*cand) {
		*cand = zadd(*cand, mod)
		return zistwo(*cand)
	}
	return true
}

// zlowfactor returns the smallest prime factor of z among the first count
// primes, or 1 if there is none.
func zlowfactor(z zvalue, count int) uint64 {
	z = zabs(z)
	if count <= 0 || zisleone(z) || zistwo(z) {
		return 1
	}
	if ziseven(z) {
		return 2
	}
	limit := uint64(MAX_SM_PRIME)
	if !zge64b(z) {
		limit = min(limit, fsqrt(ztofull(z)))
	}
	if f := firstFactor(z, limit, count-1); f != 0 {
		return f
	}
	return 1
}

// zlcmfact computes the least common multiple of the integers 1 to z.
func zlcmfact(z zvalue) zvalue {
	if !zispos(z) {
		mathError("Non-positive argument for lcmfact")
	}
	if zge24b(z) {
		mathError("Very large lcmfact")
	}
	n := ztofull(z)
	f := []zvalue{zbitvalue(zhighbit(z))}
	for p := uint64(3); p <= n; p = nextPrime(p) {
		pp := p
		for pp*p <= n {
			pp *= p
		}
		f = append(f, utoz(pp))
	}
	return zproduct(f)
}

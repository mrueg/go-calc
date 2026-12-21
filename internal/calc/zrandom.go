package calc

import "math/big"

// The Blum-Blum-Shub pseudo-random generator used by random(),
// randombit() and srandom().  Each squaring modulo n yields the low loglogn
// bits of the residue.

const BLUM_PREGEN = 20 // number of pregenerated moduli

// Random is the state of a Blum-Blum-Shub generator.
type Random struct {
	seeded  int    // 1 if the state has been seeded
	bits    int    // number of unused bits in buffer
	loglogn int    // bits produced per squaring
	buffer  uint32 // unused bits, right justified
	mask    uint32 // mask of loglogn bits
	n       zvalue // Blum modulus
	r       zvalue // quadratic residue
}

func zfromhex(s string) zvalue {
	z, ok := new(big.Int).SetString(s, 16)
	if !ok {
		panic("bad hex constant " + s)
	}
	return z
}

var (
	initBlum  = Random{seeded: 1, loglogn: 8, mask: 0xff, n: zfromhex(hNdef), r: zfromhex(hRdef)}
	zRdefault = zfromhex(hRdef2)

	blum            Random
	blumInitialized bool
)

// initBlumState makes sure the generator has a state.
func initBlumState() {
	if !blumInitialized || blum.seeded == 0 {
		blum = initBlum
		blumInitialized = true
	}
}

// loglogFor returns the number of bits to produce per squaring for a
// modulus.
func loglogFor(n zvalue) int {
	nlen := zhighbit(n)
	loglogn := BASEB - 1
	if nlen > 0 && nlen <= TOPHALF {
		for loglogn = BASEB - 1; 1<<loglogn > nlen && loglogn > 1; loglogn-- {
		}
	}
	return loglogn
}

// zsrandom1 seeds the generator, returning the previous state if needRet.
// A zero seed restores the initial state.
func zsrandom1(seed zvalue, needRet bool) *Random {
	initBlumState()
	var ret *Random
	if needRet {
		ret = randomcopy(&blum)
	}
	if ziszero(seed) {
		blum = initBlum
	} else if !zisneg(seed) && zge32b(seed) {
		r := seed
		var lastR zvalue
		for {
			lastR = r
			r = zsquaremod(lastR, blum.n)
			if zrel(r, lastR) <= 0 {
				break
			}
		}
		blum.r = r
	} else {
		mathError("srandom seed must be 0 or >= 2^32")
	}
	blum.bits = 0
	blum.buffer = 0
	return ret
}

// zsrandom2 seeds the generator and sets the modulus, either to one of the
// pregenerated ones (newn in [1,20]) or to newn.
func zsrandom2(seed, newn zvalue) *Random {
	initBlumState()
	ret := randomcopy(&blum)
	if !zisneg(newn) && !zge32b(newn) {
		if ziszero(newn) {
			mathError("srandom newn == 0 reserved for future use")
		}
		set := z1tol(newn)
		if !zistiny(newn) || set > BLUM_PREGEN {
			mathError("srandom small newn must be [1,20]")
		}
		p := &blumPregen[set-1]
		blum.n = zfromhex(p.n)
		blum.loglogn = p.loglogn
		blum.mask = p.mask
		if ziszero(seed) {
			blum.r = zfromhex(p.r)
		} else {
			zsrandom1(seed, false)
		}
	} else if !zisneg(newn) {
		if zword(newn, 0)%4 != 1 {
			mathError("srandom large newn must be 1 mod 4")
		}
		blum.n = newn
		blum.loglogn = loglogFor(newn)
		blum.mask = 1<<uint(blum.loglogn) - 1
		if ziszero(seed) {
			zsrandom1(zRdefault, false)
		} else {
			zsrandom1(seed, false)
		}
	} else {
		mathError("srandom newn must be [1,20] or >= 2^32")
	}
	blum.bits = 0
	blum.buffer = 0
	return ret
}

// zsrandom4 seeds the generator with a modulus made of the next Blum primes
// after ip and iq.
func zsrandom4(seed, ip, iq zvalue, trials int) *Random {
	initBlumState()
	ret := randomcopy(&blum)
	three, four := itoz(3), itoz(4)
	var p, q zvalue
	if !znextcand(ip, trials, zero, three, four, &p) {
		mathError("failed to find 1st Blum prime")
	}
	if !znextcand(iq, trials, zero, three, four, &q) {
		mathError("failed to find 2nd Blum prime")
	}
	blum.n = zmul(p, q)
	blum.loglogn = loglogFor(blum.n)
	blum.mask = 1<<uint(blum.loglogn) - 1
	if ziszero(seed) {
		zsrandom1(zRdefault, false)
	} else {
		zsrandom1(seed, false)
	}
	blum.bits = 0
	blum.buffer = 0
	return ret
}

// zsetrandom sets the state, if state is not nil, and returns the previous
// one.
func zsetrandom(state *Random) *Random {
	initBlumState()
	ret := randomcopy(&blum)
	if state != nil {
		blum = *state
	}
	return ret
}

// square advances the generator and returns the low word of the residue.
func (b *Random) square() uint32 {
	b.r = zsquaremod(b.r, b.n)
	return zword(b.r, 0)
}

func lowhalf(n int) uint32 { return uint32(1)<<uint(n) - 1 }

// zrandomskip skips cnt random bits.
func zrandomskip(cnt int) {
	initBlumState()
	loglogn := blum.loglogn
	if blum.bits > 0 {
		if blum.bits <= cnt {
			cnt -= blum.bits
			blum.bits = 0
			blum.buffer = 0
		} else {
			blum.buffer >>= uint(cnt)
			blum.bits -= cnt
			return
		}
	}
	for cnt >= loglogn {
		blum.square()
		cnt -= loglogn
	}
	if cnt > 0 {
		w := blum.square()
		blum.bits = loglogn - cnt
		blum.buffer = w & lowhalf(blum.bits)
	}
}

// zrandom returns cnt random bits.
func zrandom(cnt int) zvalue {
	if cnt <= 0 {
		if cnt == 0 {
			return zero
		}
		mathError("negative zrandom bit count")
	} else if cnt > 1<<31 {
		mathError("huge random count in internal zrandom function")
	}
	initBlumState()
	loglogn := blum.loglogn
	mask := blum.mask
	w := &bitWriter{out: make([]byte, 0, (cnt+7)/8+1)}
	left := cnt
	if blum.bits > 0 {
		if left <= blum.bits {
			v := blum.buffer >> uint(blum.bits-left)
			blum.buffer &= 1<<uint(blum.bits-left) - 1
			blum.bits -= left
			return big.NewInt(int64(v))
		}
		w.put(uint64(blum.buffer), blum.bits)
		left -= blum.bits
	}
	for left > loglogn {
		blum.buffer = blum.square() & mask
		w.put(uint64(blum.buffer), loglogn)
		left -= loglogn
	}
	blum.buffer = blum.square() & mask
	blum.bits = loglogn
	w.put(uint64(blum.buffer>>uint(loglogn-left)), left)
	blum.buffer &= lowhalf(loglogn - left)
	blum.bits -= left
	return w.value(cnt)
}

// zrandomrange returns a random number in [low, beyond).
func zrandomrange(low, beyond zvalue) zvalue {
	if zrel(low, beyond) >= 0 {
		mathError("srand low range >= beyond range")
	}
	rng := zsub(beyond, low)
	if zisone(rng) {
		return low
	}
	bitlen := 1 + zhighbit(zsub(rng, one))
	var rval zvalue
	for {
		rval = zrandom(bitlen)
		if zrel(rval, rng) < 0 {
			break
		}
	}
	return zadd(rval, low)
}

// irandom returns a random integer in [0, s).
func irandom(s int) int {
	if s <= 0 {
		mathError("Non-positive argument for irandom()")
	}
	if s == 1 {
		return 0
	}
	return ztoi(zrandomrange(zero, itoz(s)))
}

func randomcopy(state *Random) *Random {
	if state == nil {
		mathError("randomcopy: state NULL")
	}
	r := *state
	return &r
}

func randomfree(state *Random) {}

// randomcmp reports whether two states differ.  Like C calc, it reports a
// difference in the residue and modulus only if both differ.
func randomcmp(s1, s2 *Random) bool {
	if s1 == nil || s2 == nil {
		mathError("randomcmp: state NULL")
	}
	if s1.seeded == 0 {
		if s2.seeded == 0 {
			return false
		}
		return randomcmp(s2, &initBlum)
	} else if s2.seeded == 0 {
		return randomcmp(s1, &initBlum)
	}
	if s1.loglogn != s2.loglogn || s1.mask != s2.mask {
		return true
	}
	if s1.bits != s2.bits || s1.buffer != s2.buffer {
		return true
	}
	return zcmp(s1.r, s2.r) && zcmp(s1.n, s2.n)
}

func randomprint(state *Random, flags int) { mathStr("RANDOM state") }

func randomLibcalcCleanup() {
	if blumInitialized && blum.seeded != 0 {
		blum = Random{}
	}
}

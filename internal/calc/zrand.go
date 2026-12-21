package calc

import (
	"crypto/rand"
	"math/big"
)

// The subtractive 100 shuffle pseudo-random generator used by rand(),
// randbit() and srand().  It produces 64 bit values; the sequence is the
// same as that of C calc.

const (
	SBITS           = 64                     // bits per generated value
	SHUFPOW         = 8                      // power of 2 size of the shuffle table
	SHUFCNT         = 1 << SHUFPOW           // size of the shuffle table
	SLEN            = 1                      // words per generated value
	SHUFLEN         = SLEN * SHUFCNT         // words in the shuffle table
	S100            = 100                    // size of the subtractive table
	SCNT            = SLEN * S100            // words in the subtractive table
	INIT_J          = 36                     // initial first walking index
	INIT_K          = 99                     // initial second walking index
	RAND_CONSEQ_USE = 100                    // values used before skipping
	RAND_SKIP       = 1009 - RAND_CONSEQ_USE // values skipped each time
)

// Rand is the state of the subtractive 100 shuffle generator.
type Rand struct {
	seeded     int             // 1 if the state has been seeded
	bits       int             // number of unused bits in buffer
	buffer     [SLEN]uint64    // unused bits, left justified
	j          int             // first walking index
	k          int             // second walking index
	needToSkip int             // values to use before skipping RAND_SKIP
	slot       [SCNT]uint64    // subtractive table
	shuf       [SHUFLEN]uint64 // shuffle table
}

// initS100 is the state before any seeding.
var initS100 = Rand{
	seeded:     1,
	j:          INIT_J,
	k:          INIT_K,
	needToSkip: RAND_CONSEQ_USE,
	slot:       initS100Slot,
	shuf:       initS100Shuf,
}

// Multiplier and increment for reseeding with 64 bit chunks of a seed.
var (
	randA  = new(big.Int).SetUint64(0x57aa0ff473c0ccbd)
	randC  = new(big.Int).SetUint64(0x12ea805718e09865)
	mask64 = new(big.Int).SetUint64(^uint64(0))
)

// s100 is the current state.
var s100 Rand

// randreseed64 scrambles a seed: each 64 bit chunk x of it, from the low
// end, is replaced by (x*a + c) mod 2^64, or by c if that is zero.  Zero
// chunks stay zero.
func randreseed64(seed zvalue) zvalue {
	if ziszero(seed) {
		return zero
	}
	seed = zabs(seed)
	res := new(big.Int)
	for chunknum := 0; seed.Sign() > 0; chunknum++ {
		seed64 := new(big.Int).And(seed, mask64)
		seed = new(big.Int).Rsh(seed, SBITS)
		if seed64.Sign() == 0 {
			continue
		}
		chunk := new(big.Int).Mul(seed64, randA)
		chunk.Add(chunk, randC)
		chunk.And(chunk, mask64)
		if chunk.Sign() == 0 {
			chunk.Set(randC)
		}
		res.Or(res, chunk.Lsh(chunk, uint(chunknum*SBITS)))
	}
	return res
}

// skipStates advances the state by RAND_SKIP values when it is time.
func (s *Rand) skipStates(shuffle bool) {
	if s.needToSkip <= 0 {
		for sk := 0; sk < RAND_SKIP; sk++ {
			s.advance()
			if shuffle {
				indx := s.index()
				s.shuf[indx] = s.slot[s.k]
			}
		}
		s.needToSkip = RAND_CONSEQ_USE
		if conf.calcDebug&CALCDBG_RAND != 0 {
			printf("rand: skipped %d states\n", RAND_SKIP)
		}
	} else {
		s.needToSkip--
	}
}

// advance moves the walking indices and updates the subtractive table.
func (s *Rand) advance() {
	if s.j++; s.j >= S100 {
		s.j = 0
	}
	if s.k++; s.k >= S100 {
		s.k = 0
	}
	s.slot[s.k] -= s.slot[s.j]
}

// index returns the shuffle table index selected by the current value.
func (s *Rand) index() int { return int(s.slot[s.k] >> (64 - SHUFPOW)) }

// next returns the next 64 bit value and updates the shuffle table.
func (s *Rand) next() uint64 {
	s.skipStates(true)
	s.advance()
	indx := s.index()
	v := s.shuf[indx]
	s.shuf[indx] = s.slot[s.k]
	return v
}

func initRandState() {
	if s100.seeded == 0 {
		s100 = initS100
	}
}

// zsrand seeds the generator with a seed or a matrix of 100 integers, or
// both, and returns the previous state.  With neither it only returns the
// state.  A zero seed restores the initial state.
func zsrand(pseed *zvalue, pmat100 *Matrix) *Rand {
	if pseed != nil && zisneg(*pseed) {
		mathError("neg seeds for srand reserved for future use")
	}
	initRandState()
	ret := randcopy(&s100)
	if pseed == nil && pmat100 == nil {
		return ret
	}
	if pmat100 == nil && ziszero(*pseed) {
		s100 = initS100
		return ret
	}
	s100.seeded = 0
	s100.j = INIT_J
	s100.k = INIT_K
	s100.bits = 0
	s100.buffer = [SLEN]uint64{}
	if pmat100 == nil {
		s100.slot = defSubtract
	} else {
		if pmat100.mSize < S100 {
			mathError("matrix for srand has < 100 elements")
		}
		for i := 0; i < S100; i++ {
			v := &pmat100.mTable[i]
			if v.vType != V_NUM || qisfrac(v.vNum()) {
				mathError("matrix for srand must contain ints")
			}
			s100.slot[i] = ztofull(v.vNum().num)
		}
	}
	if pseed != nil {
		zscram := randreseed64(*pseed)
		if !ziszero(zscram) {
			shufxor := ztofull(zscram)
			for i := 0; i < S100; i++ {
				s100.slot[i] ^= shufxor
			}
		}
		if zge64b(zscram) {
			zscram = zshift(zscram, -64)
			for i := S100 - 1; i > 0 && !zislezero(zscram); i-- {
				var q zvalue
				indx := zdivi(zscram, i+1, &q)
				zscram = q
				if indx == i {
					continue
				}
				s100.slot[i], s100.slot[indx] = s100.slot[indx], s100.slot[i]
			}
		}
	}
	for i := 0; i < SHUFCNT; i++ {
		s100.skipStates(false)
		s100.advance()
		s100.shuf[i] = s100.slot[s100.k]
	}
	s100.seeded = 1
	return ret
}

// zsetrand sets the state and returns the previous one.
func zsetrand(state *Rand) *Rand {
	if state == nil {
		mathError("zsetrand: state NULL")
	}
	initRandState()
	ret := randcopy(&s100)
	s100 = *state
	return ret
}

// bitWriter collects bits, most significant first.
type bitWriter struct {
	out []byte
	acc uint64
	n   uint // valid low bits of acc
}

// put appends the low n bits of v, n <= 64.
func (w *bitWriter) put(v uint64, n int) {
	if n > 32 {
		w.put(v>>32, n-32)
		v &= 0xffffffff
		n = 32
	}
	if n <= 0 {
		return
	}
	w.acc = w.acc<<uint(n) | v&(1<<uint(n)-1)
	w.n += uint(n)
	for w.n >= 8 {
		w.n -= 8
		w.out = append(w.out, byte(w.acc>>w.n))
	}
}

// value returns the bits as a number of total bits.
func (w *bitWriter) value(total int) zvalue {
	if w.n > 0 {
		w.out = append(w.out, byte(w.acc<<(8-w.n)))
	}
	z := new(big.Int).SetBytes(w.out)
	return z.Rsh(z, uint(8*len(w.out)-total))
}

// zrand returns cnt random bits.
func zrand(cnt int) zvalue {
	if cnt <= 0 {
		if cnt == 0 {
			return zero
		}
		mathError("negative zrand bit count")
	} else if cnt > 1<<31 {
		mathError("huge rand bit count in internal zrand function")
	}
	initRandState()
	w := &bitWriter{out: make([]byte, 0, (cnt+7)/8+1)}
	left := cnt
	if s100.bits > 0 {
		trans := min(left, s100.bits)
		w.put(s100.buffer[0]>>(64-uint(trans)), trans)
		if trans < s100.bits {
			s100.buffer[0] <<= uint(trans)
		}
		s100.bits -= trans
		left -= trans
	}
	for left >= SBITS {
		w.put(s100.next(), SBITS)
		left -= SBITS
	}
	if left > 0 {
		v := s100.next()
		w.put(v>>(64-uint(left)), left)
		s100.bits = SBITS - left
		s100.buffer[0] = v << uint(left)
	}
	return w.value(cnt)
}

// zrandskip skips cnt random bits.
func zrandskip(cnt int) {
	initRandState()
	if s100.bits > 0 && s100.bits <= cnt {
		cnt -= s100.bits
		s100.bits = 0
		s100.buffer = [SLEN]uint64{}
	} else if s100.bits > 0 && s100.bits > cnt {
		s100.buffer[0] <<= uint(cnt)
		s100.bits -= cnt
		return
	}
	for cnt >= SBITS {
		s100.next()
		cnt -= SBITS
	}
	if cnt > 0 {
		v := s100.next()
		s100.bits = SBITS - cnt
		s100.buffer[0] = v << uint(cnt)
	}
}

// zrandrange returns a random number in [low, beyond).
func zrandrange(low, beyond zvalue) zvalue {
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
		rval = zrand(bitlen)
		if zrel(rval, rng) < 0 {
			break
		}
	}
	return zadd(rval, low)
}

// irand returns a random integer in [0, s).
func irand(s int) int {
	if s <= 0 {
		mathError("Non-positive argument for irand()")
	}
	if s == 1 {
		return 0
	}
	return ztoi(zrandrange(zero, itoz(s)))
}

func randcopy(state *Rand) *Rand {
	if state == nil {
		mathError("randcopy: state NULL")
	}
	r := *state
	return &r
}

func randfree(state *Rand) {}

// randcmp reports whether two states differ.  An unseeded state equals the
// initial state.
func randcmp(s1, s2 *Rand) bool {
	if s1 == nil || s2 == nil {
		mathError("randcmp: state NULL")
	}
	if s1.seeded == 0 {
		if s2.seeded == 0 {
			return false
		}
		return randcmp(s2, &initS100)
	} else if s2.seeded == 0 {
		return randcmp(s1, &initS100)
	}
	return *s1 != *s2
}

func randprint(state *Rand, flags int) { mathStr("RAND state") }

// pseudoSeed returns a seed made from 64 bits of system randomness.
func pseudoSeed() *Number {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		mathError("cannot read random seed: %v", err)
	}
	return qzint(new(big.Int).SetBytes(b[:]))
}

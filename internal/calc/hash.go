package calc

import (
	"encoding/binary"
	"slices"
)

// Hash states, as used by the sha1 builtin.

const (
	MAX_CHUNKSIZE = SHA1_CHUNKSIZE
	DEBUG_SIZE    = 127

	SHA_BASE  = 0x12face00
	SHA1_BASE = 0x23cafe00
	MD5_BASE  = 0x34feed00

	SHA_HASH_TYPE  = 1
	SHA1_HASH_TYPE = 2
	MD5_HASH_TYPE  = 3
)

func HASH_NEG(base int) int     { return 1 + base }
func HASH_COMPLEX(base int) int { return 2 + base }
func HASH_DIV(base int) int     { return 4 + base }
func HASH_ZERO(base int) int    { return 8 + base }
func HASH_ZVALUE(base int) int  { return 16 + base }

// Hash is the state of a hash computation.
type Hash struct {
	hashtype  int
	bytes     bool // true if the data since the last checkpoint is bytes
	update    func(*Hash, []byte)
	chkpt     func(*Hash)
	note      func(int, *Hash)
	typ       func(int, *Hash)
	final     func(*Hash) zvalue
	cmp       func(*Hash, *Hash) int
	print     func(*Hash)
	base      int
	chunksize int
	unionsize int
	sha1      sha1Info
}

var htbl = []struct {
	typ       int
	initState func(*Hash)
}{
	{SHA1_HASH_TYPE, sha1InitState},
}

// hashStateBytes returns the hash-specific state as C calc lays it out.
func hashStateBytes(h *Hash) []byte {
	b := sha1StateBytes(&h.sha1)
	return b[:min(len(b), h.unionsize)]
}

// hashInit initializes a hash state, allocating it if state is nil.
func hashInit(typ int, state *Hash) *Hash {
	if state == nil {
		state = &Hash{}
	}
	*state = Hash{bytes: true}
	for _, h := range htbl {
		if typ == h.typ {
			h.initState(state)
			if state.chunksize > MAX_CHUNKSIZE {
				mathError("internal error: MAX_CHUNKSIZE is too small")
			}
			return state
		}
	}
	mathError("internal error: hash type not found in htbl[]")
	return nil
}

func hashFree(state *Hash) {}

func hashCopy(state *Hash) *Hash {
	n := *state
	return &n
}

// hashCmp reports (as 1 or 0) whether two hash states differ.
func hashCmp(a, b *Hash) int {
	if a == b {
		return 0
	}
	if a == nil || b == nil || a.cmp == nil || b.cmp == nil || a.hashtype != b.hashtype {
		return 1
	}
	return a.cmp(a, b)
}

func hashPrint(state *Hash) { state.print(state) }

func hashFinal(state *Hash) zvalue { return state.final(state) }

// hashLong adds an integer to the hash.
func hashLong(typ int, longval int, state *Hash) *Hash {
	if state == nil {
		state = hashInit(typ, nil)
	}
	state.chkpt(state)
	state.bytes = false
	if longval == 0 {
		state.note(HASH_ZERO(state.base), state)
		return state
	}
	state.note(state.base, state)
	var lval [8]byte
	binary.LittleEndian.PutUint64(lval[:], uint64(longval))
	state.update(state, lval[:])
	return state
}

func hashBool(typ int, val bool, state *Hash) *Hash { return hashLong(typ, b2i(val), state) }
func hashInt(typ int, val int, state *Hash) *Hash   { return hashLong(typ, val, state) }
func hashFlag(typ int, val int, state *Hash) *Hash  { return hashLong(typ, val, state) }
func hashLen(typ int, val int, state *Hash) *Hash   { return hashLong(typ, val, state) }

// zhalfBytes returns the absolute value of z as little-endian 32-bit
// words, the way C calc stores its digits.
func zhalfBytes(z zvalue) []byte {
	n := zhalves(z) * 4
	b := make([]byte, n)
	zabs(z).FillBytes(b)
	slices.Reverse(b)
	return b
}

// hashZvalue adds an integer to the hash.
func hashZvalue(typ int, zval zvalue, state *Hash) *Hash {
	if state == nil {
		state = hashInit(typ, nil)
	}
	state.chkpt(state)
	state.bytes = false
	if ziszero(zval) {
		state.note(HASH_ZERO(state.base), state)
		return state
	}
	state.note(HASH_ZVALUE(state.base), state)
	if zisneg(zval) {
		state.note(HASH_NEG(state.base), state)
	}
	state.update(state, zhalfBytes(zval))
	return state
}

// hashNumber adds a rational number to the hash.
func hashNumber(typ int, number *Number, state *Hash) *Hash {
	if state == nil {
		state = hashInit(typ, nil)
	}
	state.chkpt(state)
	state.bytes = false
	state = hashZvalue(typ, number.num, state)
	if qisfrac(number) {
		state.note(HASH_DIV(state.base), state)
		state = hashZvalue(typ, zabs(number.den), state)
	}
	return state
}

// hashComplex adds a complex number to the hash.
func hashComplex(typ int, c *Complex, state *Hash) *Hash {
	if state == nil {
		state = hashInit(typ, nil)
	}
	state.chkpt(state)
	state.bytes = false
	if ciszero(c) {
		state.note(HASH_ZERO(state.base), state)
		return state
	}
	if !qiszero(c.real) {
		state = hashNumber(typ, c.real, state)
	}
	if !cisreal(c) {
		state.note(HASH_COMPLEX(state.base), state)
		state = hashNumber(typ, c.imag, state)
	}
	return state
}

// hashUsb8 adds bytes to the hash.
func hashUsb8(typ int, b []byte, state *Hash) *Hash {
	if state == nil {
		state = hashInit(typ, nil)
	}
	if !state.bytes {
		state.chkpt(state)
		state.bytes = true
	}
	state.update(state, b)
	return state
}

// hashStr adds a C string to the hash.
func hashStr(typ int, str string, state *Hash) *Hash {
	return hashUsb8(typ, []byte(cutNul(str)), state)
}

// hashSTR adds a calc string to the hash.
func hashSTR(typ int, str *String, state *Hash) *Hash { return hashUsb8(typ, str.sStr, state) }

func fullBytes(w []uint64) []byte {
	b := make([]byte, 0, 8*len(w))
	for _, x := range w {
		b = binary.LittleEndian.AppendUint64(b, x)
	}
	return b
}

// hashValue adds a value of any type to the hash.
func hashValue(typ int, value *Value, state *Hash) *Hash {
	if state == nil {
		state = hashInit(typ, nil)
	}
	switch value.vType {
	case V_NULL:
		state.chkpt(state)
		state.bytes = true
	case V_INT:
		state.chkpt(state)
		state.typ(value.vType, state)
		state = hashInt(typ, value.vInt(), state)
	case V_NUM:
		state = hashNumber(typ, value.vNum(), state)
	case V_COM:
		state.chkpt(state)
		state.typ(value.vType, state)
		state = hashComplex(typ, value.vCom(), state)
	case V_ADDR:
		state = hashValue(typ, value.vAddr(), state)
	case V_STR:
		state = hashSTR(typ, value.vStr(), state)
	case V_MAT:
		state.chkpt(state)
		state.typ(value.vType, state)
		state.bytes = true
		m := value.vMat()
		for i := 0; i < m.mSize; i++ {
			state = hashValue(typ, &m.mTable[i], state)
			state.bytes = false
		}
	case V_LIST:
		state.chkpt(state)
		state.typ(value.vType, state)
		lp := value.vList()
		i := 0
		for ep := lp.lFirst; ep != nil && i < lp.lCount; ep = ep.eNext {
			state = hashValue(typ, &ep.eValue, state)
			state.bytes = false
			i++
		}
	case V_ASSOC:
		state.chkpt(state)
		state.typ(value.vType, state)
		state.bytes = true
		ap := value.vAssoc()
		for i := 0; i < ap.aSize; i++ {
			for aep := ap.aTable[i]; aep != nil; aep = aep.eNext {
				state = hashValue(typ, &aep.eValue, state)
				state.bytes = false
			}
		}
	case V_OBJ:
		state.chkpt(state)
		state.typ(value.vType, state)
		state.bytes = true
		op := value.vObj()
		state = hashStr(typ, objtypename(op.oActions.oaIndex), state)
		state.chkpt(state)
		for i := 0; i < op.oActions.oaCount; i++ {
			state = hashValue(typ, &op.oTable[i], state)
			state.bytes = false
		}
	case V_FILE:
		state.chkpt(state)
		state.typ(value.vType, state)
		var fileval zvalue
		for _, get := range []func(int, *zvalue) int{getsize, getloc, getDevice, getInode} {
			if get(value.vFile(), &fileval) == 0 {
				state = hashZvalue(typ, fileval, state)
			} else {
				state = hashLong(typ, -1, state)
			}
		}
	case V_RAND:
		state.chkpt(state)
		state.typ(value.vType, state)
		r := value.vRand()
		state = hashInt(typ, r.seeded, state)
		state = hashInt(typ, r.bits, state)
		state.update(state, fullBytes(r.buffer[:]))
		state = hashInt(typ, r.j, state)
		state = hashInt(typ, r.k, state)
		state = hashInt(typ, r.needToSkip, state)
		state.update(state, fullBytes(r.slot[:]))
		state.update(state, fullBytes(r.shuf[:]))
		state.bytes = false
	case V_RANDOM:
		state.chkpt(state)
		state.typ(value.vType, state)
		r := value.vRandom()
		state = hashInt(typ, r.seeded, state)
		state = hashInt(typ, r.bits, state)
		state.update(state, binary.LittleEndian.AppendUint32(nil, uint32(r.buffer)))
		state = hashZvalue(typ, r.r, state)
		state = hashZvalue(typ, r.n, state)
		state.bytes = false
	case V_CONFIG:
		state.chkpt(state)
		state.typ(value.vType, state)
		c := value.vConfig()
		state = hashInt(typ, c.outmode, state)
		state = hashInt(typ, c.outmode2, state)
		state = hashLong(typ, c.outdigits, state)
		state = hashNumber(typ, c.epsilon, state)
		state = hashLong(typ, c.epsilonprec, state)
		state = hashFlag(typ, c.traceflags, state)
		state = hashLong(typ, c.maxprint, state)
		state = hashLen(typ, c.mul2, state)
		state = hashLen(typ, c.sq2, state)
		state = hashLen(typ, c.pow2, state)
		state = hashLen(typ, c.redc2, state)
		state = hashBool(typ, c.tildeOk, state)
		state = hashBool(typ, c.tildeSpace, state)
		state = hashBool(typ, c.tabOk, state)
		state = hashLong(typ, c.quomod, state)
		state = hashLong(typ, c.quo, state)
		state = hashLong(typ, c.mod, state)
		state = hashLong(typ, c.sqrt, state)
		state = hashLong(typ, c.appr, state)
		state = hashLong(typ, c.cfappr, state)
		state = hashLong(typ, c.cfsim, state)
		state = hashLong(typ, c.outround, state)
		state = hashLong(typ, c.round, state)
		state = hashLong(typ, c.triground, state)
		state = hashBool(typ, c.leadzero, state)
		state = hashBool(typ, c.fullzero, state)
		state = hashLong(typ, c.maxscancount, state)
		state = hashStr(typ, c.prompt1, state)
		state.bytes = false
		state = hashStr(typ, c.prompt2, state)
		state.bytes = false
		state = hashInt(typ, c.blkmaxprint, state)
		state = hashBool(typ, c.blkverbose, state)
		state = hashInt(typ, c.blkbase, state)
		state = hashInt(typ, c.blkfmt, state)
		state = hashLong(typ, c.resourceDebug, state)
		state = hashLong(typ, c.calcDebug, state)
		state = hashLong(typ, c.userDebug, state)
		state = hashBool(typ, c.verboseQuit, state)
		state = hashInt(typ, c.ctrlD, state)
		state = hashStr(typ, c.program, state)
		state = hashStr(typ, c.baseName, state)
		state = hashBool(typ, c.windows, state)
		state = hashBool(typ, c.cygwin, state)
		state = hashBool(typ, c.compileCustom, state)
		state = hashBool(typ, c.allowCustom != nil && *c.allowCustom, state)
		state = hashStr(typ, c.version, state)
		state = hashInt(typ, c.baseb, state)
		state = hashBool(typ, c.redeclWarn, state)
		state = hashBool(typ, c.dupvarWarn, state)
		state = hashBool(typ, c.fractionSpace, state)
	case V_HASH:
		state.chkpt(state)
		state.typ(value.vType, state)
		h := value.vHash()
		// C calc hashes the address of the type function here; the
		// hash type is the closest stable equivalent.
		state = hashInt(typ, h.hashtype, state)
		state = hashBool(typ, h.bytes, state)
		state = hashInt(typ, h.base, state)
		state = hashInt(typ, h.chunksize, state)
		state = hashInt(typ, h.unionsize, state)
		b := sha1StateBytes(&h.sha1)
		state.update(state, b[:min(len(b), state.unionsize)])
		state.bytes = false
	case V_BLOCK:
		if blk := value.vBlock(); blk.datalen > 0 {
			state = hashUsb8(typ, blk.data[:blk.datalen], state)
		}
	case V_OCTET:
		state = hashUsb8(typ, []byte{value.vOctet().get()}, state)
	case V_NBLOCK:
		if blk := value.vNblock().blk; blk.datalen > 0 {
			state = hashUsb8(typ, blk.data[:blk.datalen], state)
		}
	default:
		mathError("hashing an unknown value")
	}
	return state
}

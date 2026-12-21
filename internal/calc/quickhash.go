package calc

// Quick hashes of values, used for associations.  The hash values decide
// the order in which elements of associations are listed, so they must be
// the same as those of C calc.

func quasiFnv(x uint32, val uint32) uint32 { return val*16777619 ^ x }

// schar converts a C char, which is signed, to a hash input.
func schar(c byte) uint32 { return uint32(int32(int8(c))) }

func fnvQhash(q *Number, val uint32) uint32 {
	if qisint(q) {
		return fnvZhash(q.num, val)
	}
	return fnvZhash(q.num, fnvZhash(q.den, val))
}

func fnvChash(c *Complex, val uint32) uint32 {
	if cisreal(c) {
		return fnvQhash(c.real, val)
	}
	return fnvQhash(c.real, fnvQhash(c.imag, val))
}

// hashvalue returns the next hash value after hashing a value.
func hashvalue(vp *Value, val uint32) uint32 {
	switch vp.vType {
	case V_INT:
		return quasiFnv(uint32(vp.vInt()), val+V_NUM)
	case V_NUM:
		return fnvQhash(vp.vNum(), val)
	case V_COM:
		return fnvChash(vp.vCom(), val)
	case V_STR:
		return fnvSTRhash(vp.vStr(), val)
	case V_NULL:
		return val
	case V_OBJ:
		return objhash(vp.vObj(), val)
	case V_LIST:
		return listhash(vp.vList(), val)
	case V_ASSOC:
		return quasiFnv(uint32(vp.vAssoc().aCount), val+V_ASSOC)
	case V_MAT:
		return mathash(vp.vMat(), val)
	case V_FILE:
		return quasiFnv(uint32(vp.vFile()), val+V_FILE)
	case V_RAND:
		return randhash(vp.vRand(), val)
	case V_RANDOM:
		return randomhash(vp.vRandom(), val)
	case V_CONFIG:
		return configHash(vp.vConfig(), val)
	case V_HASH:
		for _, c := range hashStateBytes(vp.vHash()) {
			val = quasiFnv(uint32(c), val)
		}
		return val
	case V_BLOCK:
		return blkHash(vp.vBlock(), val)
	case V_OCTET:
		return quasiFnv(uint32(vp.vOctet().get()), val+V_OCTET)
	case V_NBLOCK:
		return blkHash(vp.vNblock().blk, val)
	}
	mathError("Hashing unknown value")
	return 0
}

func listhash(lp *List, val uint32) uint32 {
	switch lp.lCount {
	case 0:
		return V_LIST + val
	case 1:
		return hashvalue(&lp.lFirst.eValue, V_LIST+val)
	}
	return hashvalue(&lp.lFirst.eValue, hashvalue(&lp.lLast.eValue, V_LIST+val))
}

// mathash hashes the bounds, the first 16 elements and some of the others.
func mathash(m *Matrix, val uint32) uint32 {
	val += V_MAT
	val = quasiFnv(uint32(m.mDim), val)
	val = quasiFnv(uint32(m.mSize), val)
	for i := m.mDim - 1; i >= 0; i-- {
		val = quasiFnv(uint32(m.mMin[i]), val)
		val = quasiFnv(uint32(m.mMax[i]), val)
	}
	for i := 0; i < m.mSize && i < 16; i++ {
		val = hashvalue(&m.mTable[i], val)
	}
	skip := m.mSize/11 + 1
	for i := 16; i < m.mSize; i += skip {
		val = hashvalue(&m.mTable[i], val)
	}
	return val
}

func objhash(op *Object, val uint32) uint32 {
	val = quasiFnv(uint32(op.oActions.oaIndex), val)
	for i := op.oActions.oaCount - 1; i >= 0; i-- {
		val = hashvalue(&op.oTable[i], val)
	}
	return val
}

// randhash hashes a subtractive 100 state.  C calc hashes the memory of
// the state from its buffer on, which includes j and need_to_skip.
func randhash(r *Rand, val uint32) uint32 {
	if !randSeeded(r) {
		return V_RAND + val
	}
	val += V_RAND
	val = quasiFnv(uint32(r.j), val)
	val = quasiFnv(uint32(r.k), val)
	val = quasiFnv(uint32(r.bits), val)
	val = quasiFnv(uint32(r.needToSkip), val)
	var words []uint64
	words = append(words, r.buffer[:]...)
	words = append(words, uint64(uint32(r.j))|uint64(uint32(r.k))<<32, uint64(uint32(r.needToSkip)))
	words = append(words, r.slot[:]...)
	words = append(words, r.shuf[:]...)
	for _, w := range words[:SLEN+SCNT+SHUFLEN] {
		val = quasiFnv(uint32(w), val)
	}
	return val
}

func randomhash(state *Random, val uint32) uint32 {
	if !randomSeeded(state) {
		return V_RANDOM + val
	}
	val += V_RANDOM
	val = quasiFnv(uint32(state.buffer)+uint32(state.bits), val)
	if state.r != nil {
		val = fnvZhash(state.r, val)
	}
	if state.n != nil {
		val = fnvZhash(state.n, val)
	}
	return val
}

func configHash(cfg *Config, val uint32) uint32 {
	value := uint32(cfg.outmode)
	mix := func(x int) { value = (value>>5 | value<<27) ^ uint32(x) }
	for _, x := range []int{cfg.outmode, cfg.outmode2, cfg.outdigits, cfg.epsilonprec,
		cfg.traceflags, cfg.maxprint, cfg.mul2, cfg.sq2, cfg.pow2, cfg.redc2,
		b2i(cfg.tildeOk), b2i(cfg.tildeSpace), b2i(cfg.tabOk), cfg.quomod, cfg.quo, cfg.mod,
		cfg.sqrt, cfg.appr, cfg.cfappr, cfg.cfsim, cfg.outround, cfg.round, cfg.triground,
		b2i(cfg.leadzero), b2i(cfg.fullzero), cfg.maxscancount, cfg.blkmaxprint,
		b2i(cfg.blkverbose), cfg.blkbase, cfg.blkfmt, cfg.calcDebug, cfg.resourceDebug,
		cfg.userDebug, b2i(cfg.verboseQuit), cfg.ctrlD, b2i(cfg.windows), b2i(cfg.cygwin),
		b2i(cfg.compileCustom), b2i(cfg.allowCustom != nil && *cfg.allowCustom)} {
		mix(x)
	}
	val = quasiFnv(value, val+V_CONFIG)
	for _, s := range []string{cfg.prompt1, cfg.prompt2, cfg.program, cfg.baseName, cfg.version} {
		val = fnvStrhash(s, val)
	}
	if cfg.epsilon != nil {
		val = fnvQhash(cfg.epsilon, val)
	}
	return val
}

func fnvStrhash(s string, val uint32) uint32 {
	for i := 0; i < len(s); i++ {
		val = quasiFnv(schar(s[i]), val)
	}
	return val
}

func fnvSTRhash(str *String, val uint32) uint32 {
	for _, c := range str.sStr {
		val = quasiFnv(schar(c), val)
	}
	return val
}

// fnvZhash hashes the sign and the 32-bit digits of an integer.
func fnvZhash(z zvalue, val uint32) uint32 {
	val += V_NUM
	val = quasiFnv(uint32(b2i(zisneg(z))), val)
	for i, n := 0, zhalves(z); i < n; i++ {
		val = quasiFnv(zword(z, i), val)
	}
	return val
}

func blkHash(blk *Block, val uint32) uint32 {
	if blk == nil {
		return val
	}
	for _, c := range blk.data[:blk.datalen] {
		val = quasiFnv(uint32(c), val)
	}
	return val
}

func randSeeded(r *Rand) bool     { return r.seeded != 0 }
func randomSeeded(r *Random) bool { return r.seeded != 0 }

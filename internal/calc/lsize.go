package calc

// elmCount: return information about the number of elements
//
// Return information about the number of elements or part of
// a value.  This is what the size() builtin returns with the
// exception of the V_FILE type.  To get V_FILE size length,
// the getsize(vp->v_file, &len) should be called directly.
//
// This is not the sizeof, see lsizeof() for that information.
//
// given:
//
//	vp      pointer to a value
//
// return:
//
//	number of elements
func elmCount(vp *Value) int {
	var result int
	switch vp.vType {
	case V_NULL, V_INT, V_ADDR, V_OCTET:
		result = 0
	case V_MAT:
		result = vp.vMat().mSize
	case V_LIST:
		result = vp.vList().lCount
	case V_ASSOC:
		result = vp.vAssoc().aCount
	case V_OBJ:
		result = vp.vObj().oActions.oaCount
	case V_STR:
		result = int(uint64(len(vp.vStr().sStr)))
	case V_BLOCK:
		result = vp.vBlock().datalen
	case V_NBLOCK:
		result = vp.vNblock().blk.datalen
	default:
		result = b2i(vp.vType > 0)
	}
	return result
}

// Sizes of the C data structures on a 64-bit system, which the sizeof and
// memsize builtins report.
const (
	sizeofValue         = 16
	sizeofNumber        = 48
	sizeofZvalue        = 16
	sizeofComplex       = 24
	sizeofString        = 32
	sizeofMatrix        = 96
	sizeofList          = 40
	sizeofListelem      = 32
	sizeofAssoc         = 24
	sizeofAssocelem     = 56
	sizeofObject        = 72
	sizeofObjectactions = 368
	sizeofRand          = 2880
	sizeofRandom        = 56
	sizeofConfig        = 232
	sizeofHash          = 176
	sizeofBlock         = 24
	sizeofNblock        = 24
	sizeofFileio        = 56
	sizeofHalf          = 4
	sizeofHUnion        = 96
)

// zsize returns the storage of an integer, ignoring 0, 1 and -1.
func zsize(z zvalue) uint64 {
	if zisunit(z) || ziszero(z) {
		return 0
	}
	return uint64(zhalves(z) * sizeofHalf)
}

// qsize returns the storage of a number, ignoring denominators of integers.
func qsize(q *Number) uint64 {
	if qisint(q) {
		return zsize(q.num)
	}
	return zsize(q.num) + zsize(q.den)
}

func csize(c *Complex) uint64 {
	if cisreal(c) {
		return qsize(c.real)
	}
	return qsize(c.real) + qsize(c.imag)
}

func memzsize(z zvalue) uint64 { return uint64(sizeofZvalue + zhalves(z)*sizeofHalf) }

func memqsize(q *Number) uint64 { return sizeofNumber + memzsize(q.num) + memzsize(q.den) }

// lsizeof returns the storage of the data of a value.
func lsizeof(vp *Value) uint64 {
	var s uint64
	if vp.vType <= 0 {
		return 0
	}
	switch vp.vType {
	case V_INT, V_ADDR, V_OCTET:
	case V_NUM:
		s = qsize(vp.vNum())
	case V_COM:
		s = csize(vp.vCom())
	case V_STR:
		s = uint64(len(vp.vStr().sStr)) + 1
	case V_MAT:
		m := vp.vMat()
		for i := range m.mSize {
			s += lsizeof(&m.mTable[i])
		}
	case V_LIST:
		for ep := vp.vList().lFirst; ep != nil; ep = ep.eNext {
			s += lsizeof(&ep.eValue)
		}
	case V_ASSOC:
		for _, aep := range vp.vAssoc().aTable {
			for ; aep != nil; aep = aep.eNext {
				s += lsizeof(&aep.eValue)
			}
		}
	case V_OBJ:
		o := vp.vObj()
		for i := range o.oActions.oaCount {
			s += lsizeof(&o.oTable[i])
		}
	case V_FILE:
		s = sizeofFileio
	case V_RAND:
		s = sizeofRand
	case V_RANDOM:
		s = sizeofRandom + zsize(vp.vRandom().n) + zsize(vp.vRandom().r)
	case V_CONFIG:
		s = sizeofConfig + uint64(len(vp.vConfig().prompt1)+len(vp.vConfig().prompt2)) + 2
	case V_HASH:
		s = uint64(sizeofHash + vp.vHash().unionsize - sizeofHUnion)
	case V_BLOCK:
		s = uint64(vp.vBlock().maxsize)
	case V_NBLOCK:
		s = uint64(vp.vNblock().blk.maxsize)
	default:
		mathError("sizeof not defined for value type")
	}
	return s
}

// memsize returns the storage of a value including overhead.
func memsize(vp *Value) uint64 {
	var s uint64 = sizeofValue
	if vp.vType <= 0 {
		return s
	}
	switch vp.vType {
	case V_INT, V_ADDR, V_OCTET:
	case V_NUM:
		s = memqsize(vp.vNum())
	case V_COM:
		s = sizeofComplex + memqsize(vp.vCom().real) + memqsize(vp.vCom().imag)
	case V_STR:
		s = sizeofString + uint64(len(vp.vStr().sStr)) + 1
	case V_MAT:
		s = sizeofMatrix
		m := vp.vMat()
		for i := range m.mSize {
			s += memsize(&m.mTable[i])
		}
	case V_LIST:
		s = sizeofList
		for ep := vp.vList().lFirst; ep != nil; ep = ep.eNext {
			s += sizeofListelem - sizeofValue + memsize(&ep.eValue)
		}
	case V_ASSOC:
		s = sizeofAssoc
		for _, aep := range vp.vAssoc().aTable {
			s += 8
			for ; aep != nil; aep = aep.eNext {
				s += sizeofAssocelem - sizeofValue + memsize(&aep.eValue)
				for j := range aep.eDim {
					s += memsize(&aep.eIndices[j])
				}
			}
		}
	case V_OBJ:
		s = sizeofObject
		o := vp.vObj()
		s += uint64((o.oActions.oaCount + 3) * 4)
		for i := range o.oActions.oaCount {
			s += memsize(&o.oTable[i])
		}
	case V_FILE:
		s = sizeofFileio
	case V_RAND:
		s = sizeofRand
	case V_RANDOM:
		s = sizeofRandom + memzsize(vp.vRandom().n) + memzsize(vp.vRandom().r)
	case V_CONFIG:
		s = sizeofConfig + 2 + uint64(len(vp.vConfig().prompt1)+len(vp.vConfig().prompt2))
	case V_HASH:
		s = sizeofHash
	case V_BLOCK:
		s = uint64(sizeofBlock + vp.vBlock().maxsize)
	case V_NBLOCK:
		s = uint64(sizeofNblock+sizeofBlock+vp.vNblock().blk.maxsize) + uint64(len(vp.vNblock().name)) + 1
	default:
		mathError("memsize not defined for value type")
	}
	return s
}

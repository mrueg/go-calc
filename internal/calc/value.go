package calc

import (
	"bytes"
	"cmp"
	"math/bits"
)

// freevalue makes a value null.
func freevalue(vp *Value) {
	vp.vType = V_NULL
	vp.vSubtype = V_NOSUBTYPE
}

// changeflags sets the bits of sts in flags, clears those of -sts if sts is
// negative, and clears all if it is zero.
func changeflags(flags, sts int) int {
	switch {
	case sts > 0:
		return flags | sts
	case sts < 0:
		return flags &^ -sts
	}
	return 0
}

// protecttodepth changes the protection status of a value and of its
// components down to a depth, see changeflags.
func protecttodepth(vp *Value, sts int, depth int) {
	if vp.vType == V_NBLOCK {
		vp.vNblock().subtype = changeflags(vp.vNblock().subtype, sts)
		return
	}
	vp.vSubtype = uint32(changeflags(int(vp.vSubtype), sts))
	if depth <= 0 {
		return
	}
	switch vp.vType {
	case V_MAT:
		tbl := vp.vMat().mTable
		for i := range tbl {
			protecttodepth(&tbl[i], sts, depth-1)
		}
	case V_LIST:
		for ep := vp.vList().lFirst; ep != nil; ep = ep.eNext {
			protecttodepth(&ep.eValue, sts, depth-1)
		}
	case V_OBJ:
		tbl := vp.vObj().oTable
		for i := range tbl {
			protecttodepth(&tbl[i], sts, depth-1)
		}
	case V_ASSOC:
		ap := vp.vAssoc()
		for i := range ap.aCount {
			protecttodepth(assocfindex(ap, i), sts, depth-1)
		}
	}
}

// copyvalue copies a value from oldvp to newvp, which is overwritten without
// checking it.  An octet is copied as a number.
func copyvalue(oldvp *Value, newvp *Value) {
	if oldvp == nil {
		return
	}
	switch oldvp.vType {
	case V_MAT:
		newvp.setMat(matcopy(oldvp.vMat()))
	case V_LIST:
		newvp.setList(listcopy(oldvp.vList()))
	case V_ASSOC:
		newvp.setAssoc(assoccopy(oldvp.vAssoc()))
	case V_OBJ:
		newvp.setObj(objcopy(oldvp.vObj()))
	case V_RAND:
		newvp.setRand(randcopy(oldvp.vRand()))
	case V_RANDOM:
		newvp.setRandom(randomcopy(oldvp.vRandom()))
	case V_CONFIG:
		newvp.setConfig(configCopy(oldvp.vConfig()))
	case V_HASH:
		newvp.setHash(hashCopy(oldvp.vHash()))
	case V_BLOCK:
		newvp.setBlock(blkCopy(oldvp.vBlock()))
	case V_OCTET:
		newvp.setNum(itoq(int(oldvp.vOctet().get())))
		newvp.vType = V_NUM
		newvp.vSubtype = oldvp.vSubtype
		return
	default:
		// Values of the other types share their data.
		*newvp = *oldvp
		return
	}
	newvp.vType = oldvp.vType
	newvp.vSubtype = oldvp.vSubtype
}

// lowoctet returns the low order 8 bits of the integer part of a number, in
// two's complement.
func lowoctet(q *Number) uint8 {
	if qisfrac(q) {
		q = qint(q)
	}
	h := zword(q.num, 0)
	if qisneg(q) {
		h = -h
	}
	return uint8(h)
}

// copy2octet stores the low order 8 bits of a value in op[0].  A null value
// stores nothing.
func copy2octet(vp *Value, op []byte) {
	vp = deref(vp)
	switch vp.vType {
	case V_NULL:
	case V_NUM:
		op[0] = lowoctet(vp.vNum())
	case V_COM:
		op[0] = lowoctet(vp.vCom().real)
	case V_STR:
		op[0] = vp.vStr().at(0)
	case V_OCTET:
		op[0] = vp.vOctet().get()
	case V_BLOCK, V_NBLOCK:
		if data := blockOf(vp).data; len(data) > 0 {
			op[0] = data[0]
		}
	default:
		mathError("invalid assignment into an OCTET")
	}
}

// strOrError returns a string value, or the error e if s is nil.
func strOrError(s *String, e int) Value {
	if s == nil {
		return errorValue(e)
	}
	return strValue(s)
}

// octetValue returns a string of one character.
func octetValue(c uint8) Value { return strValue(charstring(int(c))) }

// errorOf returns the result of an operation that is not defined for vp:
// the error e, or vp itself if that is null or an error.
func errorOf(vp *Value, e int) Value {
	if vp.vType <= 0 {
		return Value{vType: vp.vType}
	}
	return errorValue(e)
}

// errorOf2 is errorOf for an operation with two operands.
func errorOf2(v1, v2 *Value, e int) Value {
	if v1.vType <= 0 {
		return Value{vType: v1.vType}
	}
	return errorOf(v2, e)
}

// negvalue stores -vp in vres.
func negvalue(vp *Value, vres *Value) {
	switch vp.vType {
	case V_NUM:
		*vres = numValue(qneg(vp.vNum()))
	case V_COM:
		*vres = comValue(cNeg(vp.vCom()))
	case V_MAT:
		*vres = matValue(matneg(vp.vMat()))
	case V_STR:
		*vres = strOrError(stringneg(vp.vStr()), E_STRNEG)
	case V_OCTET:
		*vres = numValue(itoq(-int(vp.vOctet().get())))
	case V_OBJ:
		*vres = objcall(OBJ_NEG, vp, NULL_VALUE, NULL_VALUE)
	default:
		*vres = errorOf(vp, E_NEG)
	}
}

// octetoffset returns the integer n that is added to an octet pointer.
func octetoffset(q *Number) int {
	if qisfrac(q) {
		mathError("Adding non-integer to address")
	}
	return qtoi(q)
}

// addvalue stores v1 + v2 in vres.
func addvalue(v1 *Value, v2 *Value, vres *Value) {
	switch TWOVAL_AS_UINT(v1.vType, v2.vType) {
	case TWOVAL(V_NUM, V_NUM):
		*vres = numValue(qqadd(v1.vNum(), v2.vNum()))
		return
	case TWOVAL(V_COM, V_NUM):
		*vres = comValue(cAddq(v1.vCom(), v2.vNum()))
		return
	case TWOVAL(V_NUM, V_COM):
		*vres = comValue(cAddq(v2.vCom(), v1.vNum()))
		return
	case TWOVAL(V_COM, V_COM):
		*vres = complexValue(cAdd(v1.vCom(), v2.vCom()))
		return
	case TWOVAL(V_MAT, V_MAT):
		*vres = matValue(matadd(v1.vMat(), v2.vMat()))
		return
	case TWOVAL(V_STR, V_STR):
		*vres = strOrError(stringadd(v1.vStr(), v2.vStr()), E_STRADD)
		return
	case TWOVAL(V_VPTR, V_NUM), TWOVAL(V_VPTR, V_VPTR):
		*vres = errorValue(E_INVALID_ADDR_OP)
		return
	case TWOVAL(V_OPTR, V_NUM):
		*vres = Value{vType: V_OPTR, p: v1.vOctet().add(octetoffset(v2.vNum()))}
		return
	}
	switch {
	case v1.vType == V_LIST:
		// tmp is declared here: it escapes to the heap.
		var tmp Value
		addlistitems(v1.vList(), &tmp)
		addvalue(&tmp, v2, vres)
	case v2.vType == V_LIST:
		copyvalue(v1, vres)
		addlistitems(v2.vList(), vres)
	case v1.vType == V_NULL:
		copyvalue(v2, vres)
	case v2.vType == V_NULL:
		copyvalue(v1, vres)
	case v1.vType == V_OBJ || v2.vType == V_OBJ:
		*vres = objcall(OBJ_ADD, v1, v2, NULL_VALUE)
	default:
		*vres = errorOf2(v1, v2, E_ADD)
	}
}

// subvalue stores v1 - v2 in vres.
func subvalue(v1 *Value, v2 *Value, vres *Value) {
	switch TWOVAL_AS_UINT(v1.vType, v2.vType) {
	case TWOVAL(V_NUM, V_NUM):
		*vres = numValue(qsub(v1.vNum(), v2.vNum()))
	case TWOVAL(V_COM, V_NUM):
		*vres = comValue(cSubq(v1.vCom(), v2.vNum()))
	case TWOVAL(V_NUM, V_COM):
		*vres = comValue(cNeg(cSubq(v2.vCom(), v1.vNum())))
	case TWOVAL(V_COM, V_COM):
		*vres = complexValue(cSub(v1.vCom(), v2.vCom()))
	case TWOVAL(V_MAT, V_MAT):
		*vres = matValue(matsub(v1.vMat(), v2.vMat()))
	case TWOVAL(V_STR, V_STR):
		*vres = strOrError(stringsub(v1.vStr(), v2.vStr()), E_STRSUB)
	case TWOVAL(V_VPTR, V_NUM):
		*vres = errorValue(E_INVALID_ADDR_OP)
	case TWOVAL(V_OPTR, V_NUM):
		*vres = Value{vType: V_OPTR, p: v1.vOctet().add(-octetoffset(v2.vNum()))}
	case TWOVAL(V_VPTR, V_VPTR):
		*vres = numValue(itoq(vdiff(v1.vAddr(), v2.vAddr())))
	case TWOVAL(V_OPTR, V_OPTR):
		*vres = numValue(itoq(v1.vOctet().diff(v2.vOctet())))
	default:
		if v1.vType == V_OBJ || v2.vType == V_OBJ {
			*vres = objcall(OBJ_SUB, v1, v2, NULL_VALUE)
		} else {
			*vres = errorOf2(v1, v2, E_SUB)
		}
	}
}

// mulvalue stores v1 * v2 in vres.
func mulvalue(v1 *Value, v2 *Value, vres *Value) {
	switch TWOVAL_AS_UINT(v1.vType, v2.vType) {
	case TWOVAL(V_NUM, V_NUM):
		*vres = numValue(qmul(v1.vNum(), v2.vNum()))
	case TWOVAL(V_COM, V_NUM):
		*vres = complexValue(cMulq(v1.vCom(), v2.vNum()))
	case TWOVAL(V_NUM, V_COM):
		*vres = complexValue(cMulq(v2.vCom(), v1.vNum()))
	case TWOVAL(V_COM, V_COM):
		*vres = complexValue(cMul(v1.vCom(), v2.vCom()))
	case TWOVAL(V_MAT, V_MAT):
		*vres = matValue(matmul(v1.vMat(), v2.vMat()))
	case TWOVAL(V_MAT, V_NUM), TWOVAL(V_MAT, V_COM):
		*vres = matValue(matmulval(v1.vMat(), v2))
	case TWOVAL(V_NUM, V_MAT), TWOVAL(V_COM, V_MAT):
		*vres = matValue(matmulval(v2.vMat(), v1))
	case TWOVAL(V_NUM, V_STR):
		*vres = strOrError(stringmul(v1.vNum(), v2.vStr()), E_STRMUL)
	case TWOVAL(V_STR, V_NUM):
		*vres = strOrError(stringmul(v2.vNum(), v1.vStr()), E_STRMUL)
	default:
		if v1.vType == V_OBJ || v2.vType == V_OBJ {
			*vres = objcall(OBJ_MUL, v1, v2, NULL_VALUE)
		} else {
			*vres = errorOf2(v1, v2, E_MUL)
		}
	}
}

// squarevalue stores the square of vp in vres.
func squarevalue(vp *Value, vres *Value) {
	switch vp.vType {
	case V_NUM:
		*vres = numValue(qsquare(vp.vNum()))
	case V_COM:
		*vres = complexValue(cSquare(vp.vCom()))
	case V_MAT:
		*vres = matValue(matsquare(vp.vMat()))
	case V_OBJ:
		*vres = objcall(OBJ_SQUARE, vp, NULL_VALUE, NULL_VALUE)
	default:
		*vres = errorOf(vp, E_SQUARE)
	}
}

// invertvalue stores 1/vp in vres.  The inverse of the error of a division
// by zero is zero.
func invertvalue(vp *Value, vres *Value) {
	switch vp.vType {
	case V_NUM:
		if qiszero(vp.vNum()) {
			*vres = errorValue(E_DIVBYZERO)
		} else {
			*vres = numValue(qinv(vp.vNum()))
		}
	case V_COM:
		*vres = comValue(cInv(vp.vCom()))
	case V_MAT:
		*vres = matValue(matinv(vp.vMat()))
	case V_OCTET:
		if c := vp.vOctet().get(); c == 0 {
			*vres = errorValue(E_DIVBYZERO)
		} else {
			*vres = numValue(qinv(itoq(int(c))))
		}
	case V_OBJ:
		*vres = objcall(OBJ_INV, vp, NULL_VALUE, NULL_VALUE)
	case -E_DIVBYZERO:
		*vres = numValue(qzero)
	default:
		*vres = errorOf(vp, E_INV)
	}
}

// andvalue stores the bitwise and of two values in vres.
func andvalue(v1 *Value, v2 *Value, vres *Value) {
	switch TWOVAL_AS_UINT(v1.vType, v2.vType) {
	case TWOVAL(V_NUM, V_NUM):
		*vres = numValue(qand(v1.vNum(), v2.vNum()))
		return
	case TWOVAL(V_STR, V_STR):
		*vres = strOrError(stringand(v1.vStr(), v2.vStr()), E_STRAND)
		return
	case TWOVAL(V_OCTET, V_OCTET):
		*vres = octetValue(v1.vOctet().get() & v2.vOctet().get())
		return
	case TWOVAL(V_STR, V_OCTET):
		*vres = octetValue(v1.vStr().at(0) & v2.vOctet().get())
		return
	case TWOVAL(V_OCTET, V_STR):
		*vres = octetValue(v1.vOctet().get() & v2.vStr().at(0))
		return
	}
	switch {
	case v1.vType == V_NULL:
		copyvalue(v2, vres)
	case v2.vType == V_NULL:
		copyvalue(v1, vres)
	case v1.vType == V_OBJ || v2.vType == V_OBJ:
		*vres = objcall(OBJ_AND, v1, v2, NULL_VALUE)
	default:
		*vres = errorOf2(v1, v2, E_AND)
	}
}

// orvalue stores the bitwise or of two values in vres.
func orvalue(v1 *Value, v2 *Value, vres *Value) {
	switch TWOVAL_AS_UINT(v1.vType, v2.vType) {
	case TWOVAL(V_NUM, V_NUM):
		*vres = numValue(qor(v1.vNum(), v2.vNum()))
		return
	case TWOVAL(V_STR, V_STR):
		*vres = strOrError(stringor(v1.vStr(), v2.vStr()), E_STROR)
		return
	case TWOVAL(V_OCTET, V_OCTET):
		*vres = octetValue(v1.vOctet().get() | v2.vOctet().get())
		return
	case TWOVAL(V_STR, V_OCTET):
		*vres = octetValue(v1.vStr().at(0) | v2.vOctet().get())
		return
	case TWOVAL(V_OCTET, V_STR):
		*vres = octetValue(v1.vOctet().get() | v2.vStr().at(0))
		return
	}
	switch {
	case v1.vType == V_NULL:
		copyvalue(v2, vres)
	case v2.vType == V_NULL:
		copyvalue(v1, vres)
	case v1.vType == V_OBJ || v2.vType == V_OBJ:
		*vres = objcall(OBJ_OR, v1, v2, NULL_VALUE)
	default:
		*vres = errorOf2(v1, v2, E_OR)
	}
}

// stringxoroctet returns a copy of a string with its first character xored
// with c.
func stringxoroctet(s *String, c uint8) *String {
	if len(s.sStr) == 0 {
		return charstring(int(c))
	}
	s = stringcopy(s)
	s.sStr[0] ^= c
	return s
}

// xorvalue stores v1 ~ v2 in vres, the bitwise exclusive or for strings,
// octets and real numbers.
func xorvalue(v1 *Value, v2 *Value, vres *Value) {
	switch TWOVAL_AS_UINT(v1.vType, v2.vType) {
	case TWOVAL(V_NUM, V_NUM):
		*vres = numValue(qxor(v1.vNum(), v2.vNum()))
	case TWOVAL(V_STR, V_STR):
		*vres = strOrError(stringxor(v1.vStr(), v2.vStr()), E_STRDIFF)
	case TWOVAL(V_STR, V_OCTET):
		*vres = strValue(stringxoroctet(v1.vStr(), v2.vOctet().get()))
	case TWOVAL(V_OCTET, V_STR):
		// C forgets to set the type of its string result, which so becomes
		// an octet of unrelated memory.  Here that is the octet 0.
		*vres = Value{vType: V_OCTET, p: Octet{}}
	case TWOVAL(V_OCTET, V_OCTET):
		*vres = octetValue(v1.vOctet().get() ^ v2.vOctet().get())
	default:
		if v1.vType == V_OBJ || v2.vType == V_OBJ {
			*vres = objcall(OBJ_XOR, v1, v2, NULL_VALUE)
		} else {
			*vres = errorValue(E_XOR)
		}
	}
}

// hashopvalue stores v1 # v2 in vres, abs(v1 - v2) for numbers.
func hashopvalue(v1 *Value, v2 *Value, vres *Value) {
	switch {
	case v1.vType == V_NUM && v2.vType == V_NUM:
		*vres = numValue(qqabs(qsub(v1.vNum(), v2.vNum())))
	case v1.vType == V_OBJ || v2.vType == V_OBJ:
		*vres = objcall(OBJ_HASHOP, v1, v2, NULL_VALUE)
	default:
		*vres = errorValue(E_HASHOP)
	}
}

// compvalue stores ~vp in vres, the bitwise complement.
func compvalue(vp *Value, vres *Value) {
	switch vp.vType {
	case V_NUM:
		*vres = numValue(qcomp(vp.vNum()))
	case V_STR:
		*vres = strOrError(stringcomp(vp.vStr()), E_STRCOMP)
	case V_OCTET:
		*vres = octetValue(^vp.vOctet().get())
	case V_OBJ:
		*vres = objcall(OBJ_COMP, vp, NULL_VALUE, NULL_VALUE)
	default:
		*vres = errorValue(E_COMP)
	}
}

// backslashvalue stores \vp in vres, which is defined by users only.
func backslashvalue(vp *Value, vres *Value) {
	if vp.vType == V_OBJ {
		*vres = objcall(OBJ_BACKSLASH, vp, NULL_VALUE, NULL_VALUE)
	} else {
		*vres = errorValue(E_BACKSLASH)
	}
}

// setminusvalue stores v1 \ v2 in vres, the bitwise and-not.
func setminusvalue(v1 *Value, v2 *Value, vres *Value) {
	switch TWOVAL_AS_UINT(v1.vType, v2.vType) {
	case TWOVAL(V_NUM, V_NUM):
		*vres = numValue(qandnot(v1.vNum(), v2.vNum()))
	case TWOVAL(V_STR, V_STR):
		*vres = strValue(stringdiff(v1.vStr(), v2.vStr()))
	case TWOVAL(V_STR, V_OCTET):
		*vres = octetValue(v1.vStr().at(0) &^ v2.vOctet().get())
	case TWOVAL(V_OCTET, V_STR):
		*vres = octetValue(v1.vOctet().get() &^ v2.vStr().at(0))
	case TWOVAL(V_OCTET, V_OCTET):
		*vres = octetValue(v1.vOctet().get() &^ v2.vOctet().get())
	default:
		if v1.vType == V_OBJ || v2.vType == V_OBJ {
			*vres = objcall(OBJ_SETMINUS, v1, v2, NULL_VALUE)
		} else {
			*vres = errorValue(E_SETMINUS)
		}
	}
}

// contentvalue stores #vp in vres, the number of nonzero bits.
func contentvalue(vp *Value, vres *Value) {
	switch vp.vType {
	case V_STR:
		*vres = numValue(itoq(stringcontent(vp.vStr())))
	case V_OCTET:
		*vres = numValue(itoq(bits.OnesCount8(vp.vOctet().get())))
	case V_NUM:
		*vres = numValue(itoq(zpopcnt(vp.vNum().num, 1)))
	case V_OBJ:
		*vres = objcall(OBJ_CONTENT, vp, NULL_VALUE, NULL_VALUE)
	default:
		*vres = errorValue(E_CONTENT)
	}
}

// intarg returns an optional integer argument, def if it is null.  It
// reports whether the argument is valid.
func intarg(vp *Value, def int) (int, bool) {
	switch {
	case vp.vType == V_NULL:
		return def, true
	case vp.vType == V_NUM && qisint(vp.vNum()):
		return qtoi(vp.vNum()), true
	}
	return 0, false
}

// apprvalue approximates v1 by multiples of v2 using rounding criterion v3,
// and stores the result in vres.
func apprvalue(v1 *Value, v2 *Value, v3 *Value, vres *Value) {
	if v1.vType <= 0 {
		*vres = Value{vType: v1.vType}
		return
	}
	var e *Number
	switch v2.vType {
	case V_NUM:
		e = v2.vNum()
	case V_NULL:
		e = conf.epsilon
	default:
		*vres = errorValue(E_APPR_2)
		return
	}
	rnd, ok := intarg(v3, conf.appr)
	if !ok {
		*vres = errorValue(E_APPR_3)
		return
	}
	if qiszero(e) {
		copyvalue(v1, vres)
		return
	}
	switch v1.vType {
	case V_NUM:
		*vres = numValue(qmappr(v1.vNum(), e, rnd))
	case V_MAT:
		*vres = matValue(matappr(v1.vMat(), v2, v3))
	case V_LIST:
		*vres = listValue(listappr(v1.vList(), v2, v3))
	case V_COM:
		c := v1.vCom()
		*vres = complexValue(&Complex{qmappr(c.real, e, rnd), qmappr(c.imag, e, rnd)})
	default:
		*vres = errorValue(E_APPR_1)
	}
}

// roundvalue rounds v1 to v2 decimals with the type of rounding v3, and
// stores the result in vres.
func roundvalue(v1 *Value, v2 *Value, v3 *Value, vres *Value) {
	switch {
	case v1.vType == V_MAT:
		*vres = matValue(matround(v1.vMat(), v2, v3))
		return
	case v1.vType == V_LIST:
		*vres = listValue(listround(v1.vList(), v2, v3))
		return
	case v1.vType == V_OBJ || v2.vType == V_OBJ:
		*vres = objcall(OBJ_ROUND, v1, v2, v3)
		return
	}
	places, ok := intarg(v2, 0)
	if !ok {
		*vres = errorValue(E_ROUND_2)
		return
	}
	rnd, ok := intarg(v3, conf.round)
	if !ok {
		*vres = errorValue(E_ROUND_3)
		return
	}
	switch v1.vType {
	case V_NUM:
		*vres = numValue(qround(v1.vNum(), places, rnd))
	case V_COM:
		c := v1.vCom()
		*vres = complexValue(&Complex{qround(c.real, places, rnd), qround(c.imag, places, rnd)})
	default:
		*vres = errorOf(v1, E_ROUND_1)
	}
}

// broundvalue rounds v1 to v2 binary digits with the type of rounding v3, and
// stores the result in vres.
func broundvalue(v1 *Value, v2 *Value, v3 *Value, vres *Value) {
	switch {
	case v1.vType == V_MAT:
		*vres = matValue(matbround(v1.vMat(), v2, v3))
		return
	case v1.vType == V_LIST:
		*vres = listValue(listbround(v1.vList(), v2, v3))
		return
	case v1.vType == V_OBJ || v2.vType == V_OBJ:
		*vres = objcall(OBJ_BROUND, v1, v2, v3)
		return
	}
	places, ok := intarg(v2, 0)
	if !ok {
		*vres = errorValue(E_BROUND_2)
		return
	}
	rnd, ok := intarg(v3, conf.round)
	if !ok {
		*vres = errorValue(E_BROUND_3)
		return
	}
	switch v1.vType {
	case V_NUM:
		*vres = numValue(qbround(v1.vNum(), places, rnd))
	case V_COM:
		c := v1.vCom()
		*vres = complexValue(&Complex{qbround(c.real, places, rnd), qbround(c.imag, places, rnd)})
	default:
		*vres = errorOf(v1, E_BROUND_1)
	}
}

// intvalue stores the integer part of vp in vres.
func intvalue(vp *Value, vres *Value) {
	switch vp.vType {
	case V_NUM:
		q := vp.vNum()
		if qisfrac(q) {
			q = qint(q)
		}
		*vres = numValue(q)
	case V_COM:
		if c := vp.vCom(); cisint(c) {
			*vres = comValue(c)
		} else {
			*vres = complexValue(cInt(c))
		}
	case V_MAT:
		*vres = matValue(matint(vp.vMat()))
	case V_OBJ:
		*vres = objcall(OBJ_INT, vp, NULL_VALUE, NULL_VALUE)
	default:
		*vres = errorOf(vp, E_INT)
	}
}

// fracvalue stores the fractional part of vp in vres.
func fracvalue(vp *Value, vres *Value) {
	switch vp.vType {
	case V_NUM:
		q := qzero
		if qisfrac(vp.vNum()) {
			q = qfrac(vp.vNum())
		}
		*vres = numValue(q)
	case V_COM:
		if c := vp.vCom(); cisint(c) {
			*vres = numValue(qzero)
		} else {
			*vres = complexValue(cFrac(c))
		}
	case V_MAT:
		*vres = matValue(matfrac(vp.vMat()))
	case V_OBJ:
		*vres = objcall(OBJ_FRAC, vp, NULL_VALUE, NULL_VALUE)
	default:
		if vp.vType < 0 {
			*vres = Value{vType: vp.vType}
		} else {
			*vres = errorValue(E_FRAC)
		}
	}
}

// incvalue stores vp + 1 in vres, with the subtype of vp.
func incvalue(vp *Value, vres *Value) {
	switch vp.vType {
	case V_NUM:
		*vres = numValue(qinc(vp.vNum()))
	case V_COM:
		*vres = comValue(cAddq(vp.vCom(), qone))
	case V_OBJ:
		*vres = objcall(OBJ_INC, vp, NULL_VALUE, NULL_VALUE)
	case V_OCTET:
		// C writes to an uninitialized pointer here.
		*vres = Value{vType: V_OCTET, p: Octet{}}
	case V_OPTR:
		*vres = Value{vType: V_OPTR, p: vp.vOctet().add(1)}
	case V_VPTR:
		*vres = errorValue(E_INVALID_ADDR_OP)
	default:
		*vres = errorOf(vp, E_INCV)
	}
	vres.vSubtype = vp.vSubtype
}

// decvalue stores vp - 1 in vres, with the subtype of vp.
func decvalue(vp *Value, vres *Value) {
	switch vp.vType {
	case V_NUM:
		*vres = numValue(qdec(vp.vNum()))
	case V_COM:
		*vres = comValue(cAddq(vp.vCom(), qnegone))
	case V_OBJ:
		*vres = objcall(OBJ_DEC, vp, NULL_VALUE, NULL_VALUE)
	case V_OCTET:
		// C writes to an uninitialized pointer here.
		*vres = Value{vType: V_OCTET, p: Octet{}}
	case V_OPTR:
		*vres = Value{vType: V_OPTR, p: vp.vOctet().add(-1)}
	case V_VPTR:
		*vres = errorValue(E_INVALID_ADDR_OP)
	default:
		if vp.vType < 0 {
			*vres = Value{vType: vp.vType}
		} else {
			*vres = errorValue(E_DECV)
		}
	}
	vres.vSubtype = vp.vSubtype
}

// conjvalue stores the conjugate of vp in vres.
func conjvalue(vp *Value, vres *Value) {
	switch vp.vType {
	case V_NUM:
		*vres = numValue(vp.vNum())
	case V_COM:
		*vres = comValue(&Complex{vp.vCom().real, qneg(vp.vCom().imag)})
	case V_MAT:
		*vres = matValue(matconj(vp.vMat()))
	case V_OBJ:
		*vres = objcall(OBJ_CONJ, vp, NULL_VALUE, NULL_VALUE)
	default:
		*vres = errorOf(vp, E_CONJ)
	}
}

// sqrtvalue stores the square root of v1 in vres.  The result is a multiple
// of v2, rounded as v3 specifies.
func sqrtvalue(v1 *Value, v2 *Value, v3 *Value, vres *Value) {
	if v1.vType == V_OBJ || v2.vType == V_OBJ {
		*vres = objcall(OBJ_SQRT, v1, v2, v3)
		return
	}
	if v1.vType <= 0 {
		*vres = Value{vType: v1.vType}
		return
	}
	epsilon := conf.epsilon
	if v2.vType != V_NULL {
		if v2.vType != V_NUM || qiszero(v2.vNum()) {
			*vres = errorValue(E_SQRT_2)
			return
		}
		epsilon = v2.vNum()
	}
	rnd, ok := intarg(v3, conf.sqrt)
	if !ok {
		*vres = errorValue(E_SQRT_3)
		return
	}
	switch v1.vType {
	case V_NUM:
		if q := v1.vNum(); qisneg(q) {
			*vres = complexValue(&Complex{qzero, qsqrt(qneg(q), epsilon, rnd)})
		} else {
			*vres = numValue(qsqrt(q, epsilon, rnd))
		}
	case V_COM:
		*vres = complexValue(cSqrt(v1.vCom(), epsilon, rnd))
	default:
		*vres = errorValue(E_SQRT_1)
	}
}

// rootvalue stores the v2-th root of v1 in vres, within the error v3.
func rootvalue(v1 *Value, v2 *Value, v3 *Value, vres *Value) {
	if v1.vType <= 0 {
		*vres = Value{vType: v1.vType}
		return
	}
	if v2.vType != V_NUM || !qispos(v2.vNum()) || qisfrac(v2.vNum()) {
		*vres = errorValue(E_ROOT_2)
		return
	}
	if v3.vType != V_NUM || qiszero(v3.vNum()) {
		*vres = errorValue(E_ROOT_3)
		return
	}
	n, epsilon := v2.vNum(), v3.vNum()
	var c *Complex
	switch v1.vType {
	case V_NUM:
		if q := v1.vNum(); qisneg(q) {
			c = cRoot(&Complex{q, qzero}, n, epsilon)
		} else if q = qroot(q, n, epsilon); q != nil {
			*vres = numValue(q)
			return
		}
	case V_COM:
		c = cRoot(v1.vCom(), n, epsilon)
	case V_OBJ:
		*vres = objcall(OBJ_ROOT, v1, v2, v3)
		return
	default:
		*vres = errorValue(E_ROOT_1)
		return
	}
	if c == nil {
		*vres = errorValue(E_ROOT_4)
		return
	}
	*vres = complexValue(c)
}

// absvalue stores the absolute value of v1 in vres, within the error v2.
func absvalue(v1 *Value, v2 *Value, vres *Value) {
	if v1.vType == V_OBJ || v2.vType == V_OBJ {
		*vres = objcall(OBJ_ABS, v1, v2, NULL_VALUE)
		return
	}
	switch v1.vType {
	case V_NUM:
		*vres = numValue(qqabs(v1.vNum()))
	case V_COM:
		if v2.vType != V_NUM || qiszero(v2.vNum()) {
			*vres = errorValue(E_ABS_2)
			return
		}
		*vres = numValue(qhypot(v1.vCom().real, v1.vCom().imag, v2.vNum()))
	default:
		*vres = errorOf(v1, E_ABS_1)
	}
}

// normvalue stores the norm of vp in vres, the square of its absolute value.
func normvalue(vp *Value, vres *Value) {
	switch vp.vType {
	case V_NUM:
		*vres = numValue(qsquare(vp.vNum()))
	case V_COM:
		*vres = numValue(qqadd(qsquare(vp.vCom().real), qsquare(vp.vCom().imag)))
	case V_OBJ:
		*vres = objcall(OBJ_NORM, vp, NULL_VALUE, NULL_VALUE)
	default:
		*vres = errorOf(vp, E_NORM)
	}
}

// shiftvalue stores v1 shifted by v2 bits in vres, to the right if rightshift
// is set.  A negative v2 shifts in the opposite direction.  Right shifts lose
// bits off the low end of the number.
func shiftvalue(v1 *Value, v2 *Value, rightshift bool, vres *Value) {
	if v1.vType <= 0 {
		*vres = Value{vType: v1.vType}
		return
	}
	if v2.vType != V_NUM || qisfrac(v2.vNum()) {
		*vres = errorValue(E_SHIFT_2)
		return
	}
	if v1.vType == V_OBJ {
		if rightshift {
			tmp := numValue(qneg(v2.vNum()))
			v2 = &tmp
		}
		*vres = objcall(OBJ_SHIFT, v1, v2, NULL_VALUE)
		return
	}
	if zge31b(v2.vNum().num) {
		*vres = errorValue(E_SHIFT_2)
		return
	}
	n := qtoi(v2.vNum())
	if rightshift {
		n = -n
	}
	switch v1.vType {
	case V_NUM:
		if qisfrac(v1.vNum()) {
			*vres = errorValue(E_SHIFT_1)
			return
		}
		*vres = numValue(qshift(v1.vNum(), n))
	case V_COM:
		if !cisint(v1.vCom()) {
			*vres = errorValue(E_SHIFT_1)
			return
		}
		*vres = complexValue(cShift(v1.vCom(), n))
	case V_MAT:
		*vres = matValue(matshift(v1.vMat(), n))
	case V_STR:
		*vres = strOrError(stringshift(v1.vStr(), n), E_STRSHIFT)
	case V_OCTET:
		if c := v1.vOctet().get(); n >= 0 {
			*vres = octetValue(c << n)
		} else {
			*vres = octetValue(c >> -n)
		}
	default:
		*vres = errorValue(E_SHIFT_1)
	}
}

// scalevalue stores v1 scaled by the power v2 of two in vres.
func scalevalue(v1 *Value, v2 *Value, vres *Value) {
	if v1.vType <= 0 {
		*vres = Value{vType: v1.vType}
		return
	}
	if v2.vType != V_NUM || qisfrac(v2.vNum()) {
		*vres = errorValue(E_SCALE_2)
		return
	}
	if v1.vType == V_OBJ {
		*vres = objcall(OBJ_SCALE, v1, v2, NULL_VALUE)
		return
	}
	if zge31b(v2.vNum().num) {
		*vres = errorValue(E_SCALE_2)
		return
	}
	n := qtoi(v2.vNum())
	switch v1.vType {
	case V_NUM:
		*vres = numValue(qscale(v1.vNum(), n))
	case V_COM:
		*vres = comValue(cScale(v1.vCom(), n))
	case V_MAT:
		*vres = matValue(matscale(v1.vMat(), n))
	default:
		*vres = errorValue(E_SCALE_1)
	}
}

// powvalue stores v1 ^ v2 in vres, using the configured epsilon if v2 is not
// an integer.
func powvalue(v1 *Value, v2 *Value, vres *Value) {
	if v1.vType == V_OBJ || v2.vType == V_OBJ {
		*vres = objcall(OBJ_POW, v1, v2, NULL_VALUE)
		return
	}
	if v1.vType <= 0 && v1.vType != -E_DIVBYZERO {
		*vres = Value{vType: v1.vType}
		return
	}
	var power *Number // the exponent if it is real
	switch v2.vType {
	case V_NUM:
		power = v2.vNum()
	case V_COM:
		if cisreal(v2.vCom()) {
			power = v2.vCom().real
		}
	default:
		*vres = errorOf(v2, E_POWI_2)
		return
	}
	negative := power != nil && qisneg(power)
	switch v1.vType {
	case -E_DIVBYZERO:
		if negative {
			*vres = numValue(qzero)
		} else {
			*vres = Value{vType: -E_DIVBYZERO}
		}
		return
	case V_NUM:
		if qiszero(v1.vNum()) {
			switch {
			case negative:
				*vres = errorValue(E_DIVBYZERO)
				return
			case v2.vType == V_NUM:
				*vres = boolValue(qiszero(power))
				return
			}
		}
		if power != nil && qisint(power) {
			*vres = numValue(qpowi(v1.vNum(), power))
			return
		}
	case V_COM:
		if power != nil && qisint(power) {
			*vres = complexValue(cPowi(v1.vCom(), power))
			return
		}
	case V_MAT:
		if v2.vType == V_NUM {
			*vres = matValue(matpowi(v1.vMat(), power))
			return
		}
		*vres = errorValue(E_POWI_1)
		return
	default:
		*vres = errorValue(E_POWI_1)
		return
	}
	powervalue(v1, v2, nil, vres)
}

// tocomplex returns a number as a complex one.
func tocomplex(vp *Value) *Complex {
	if vp.vType == V_NUM {
		return &Complex{vp.vNum(), qzero}
	}
	return vp.vCom()
}

// powervalue stores v1 to the power v2 in vres, within the error v3, or the
// configured epsilon if v3 is nil.
func powervalue(v1 *Value, v2 *Value, v3 *Value, vres *Value) {
	if v1.vType <= 0 {
		*vres = Value{vType: v1.vType}
		return
	}
	if v1.vType != V_NUM && v1.vType != V_COM {
		*vres = errorValue(E_POWER_1)
		return
	}
	if v2.vType != V_NUM && v2.vType != V_COM {
		*vres = errorValue(E_POWER_2)
		return
	}
	epsilon := conf.epsilon
	if v3 != nil {
		if v3.vType != V_NUM {
			*vres = errorValue(E_POWER_3)
			return
		}
		epsilon = v3.vNum()
	}
	if qiszero(epsilon) {
		*vres = errorValue(E_POWER_3)
		return
	}
	if v1.vType == V_NUM && v2.vType == V_NUM && !qisneg(v1.vNum()) {
		if q := qpower(v1.vNum(), v2.vNum(), epsilon); q != nil {
			*vres = numValue(q)
		} else {
			*vres = errorValue(E_POWER_4)
		}
		return
	}
	if c := cPower(tocomplex(v1), tocomplex(v2), epsilon); c != nil {
		*vres = complexValue(c)
	} else {
		*vres = errorValue(E_POWER_4)
	}
}

// divvalue stores v1 / v2 in vres.
func divvalue(v1 *Value, v2 *Value, vres *Value) {
	if v1.vType <= 0 {
		*vres = Value{vType: v1.vType}
		return
	}
	if v2.vType <= 0 {
		if testvalue(v1) && v2.vType == -E_DIVBYZERO {
			*vres = numValue(qzero)
		} else {
			*vres = Value{vType: v2.vType}
		}
		return
	}
	if !testvalue(v2) {
		if testvalue(v1) {
			*vres = errorValue(E_DIVBYZERO)
		} else {
			*vres = errorValue(E_ZERODIVZERO)
		}
		return
	}
	switch TWOVAL_AS_UINT(v1.vType, v2.vType) {
	case TWOVAL(V_NUM, V_NUM):
		*vres = numValue(qqdiv(v1.vNum(), v2.vNum()))
	case TWOVAL(V_COM, V_NUM):
		*vres = comValue(cDivq(v1.vCom(), v2.vNum()))
	case TWOVAL(V_NUM, V_COM):
		if qiszero(v1.vNum()) {
			*vres = numValue(qzero)
			return
		}
		*vres = comValue(cDiv(tocomplex(v1), v2.vCom()))
	case TWOVAL(V_COM, V_COM):
		*vres = complexValue(cDiv(v1.vCom(), v2.vCom()))
	case TWOVAL(V_MAT, V_NUM), TWOVAL(V_MAT, V_COM):
		var tmp Value
		invertvalue(v2, &tmp)
		*vres = matValue(matmulval(v1.vMat(), &tmp))
	case TWOVAL(V_STR, V_NUM):
		*vres = strOrError(stringmul(qinv(v2.vNum()), v1.vStr()), E_DIV)
	default:
		if v1.vType == V_OBJ || v2.vType == V_OBJ {
			*vres = objcall(OBJ_DIV, v1, v2, NULL_VALUE)
		} else {
			*vres = errorValue(E_DIV)
		}
	}
}

// quovalue stores the integer quotient of v1 and v2 in vres, rounded as v3
// specifies.
func quovalue(v1 *Value, v2 *Value, v3 *Value, vres *Value) {
	switch {
	case v1.vType <= 0:
		*vres = Value{vType: v1.vType}
		return
	case v1.vType == V_MAT:
		*vres = matValue(matquoval(v1.vMat(), v2, v3))
		return
	case v1.vType == V_LIST:
		*vres = listValue(listquo(v1.vList(), v2, v3))
		return
	case v1.vType == V_OBJ || v2.vType == V_OBJ:
		*vres = objcall(OBJ_QUO, v1, v2, v3)
		return
	case v2.vType != V_NUM:
		*vres = errorOf(v2, E_QUO_2)
		return
	}
	rnd, ok := intarg(v3, conf.quo)
	if !ok {
		*vres = errorValue(E_QUO_3)
		return
	}
	switch v1.vType {
	case V_NUM:
		*vres = numValue(qquo(v1.vNum(), v2.vNum(), rnd))
	case V_COM:
		c := v1.vCom()
		*vres = complexValue(&Complex{qquo(c.real, v2.vNum(), rnd), qquo(c.imag, v2.vNum(), rnd)})
	default:
		*vres = errorValue(E_QUO_1)
	}
}

// modvalue stores the remainder of v1 divided by v2 in vres, rounded as v3
// specifies.
func modvalue(v1 *Value, v2 *Value, v3 *Value, vres *Value) {
	switch {
	case v1.vType <= 0:
		*vres = Value{vType: v1.vType}
		return
	case v1.vType == V_MAT:
		*vres = matValue(matmodval(v1.vMat(), v2, v3))
		return
	case v1.vType == V_LIST:
		*vres = listValue(listmod(v1.vList(), v2, v3))
		return
	case v1.vType == V_OBJ || v2.vType == V_OBJ:
		*vres = objcall(OBJ_MOD, v1, v2, v3)
		return
	case v2.vType != V_NUM:
		*vres = errorOf(v2, E_MOD_2)
		return
	}
	rnd, ok := intarg(v3, conf.mod)
	if !ok {
		*vres = errorValue(E_MOD_3)
		return
	}
	switch v1.vType {
	case V_NUM:
		*vres = numValue(qmod(v1.vNum(), v2.vNum(), rnd))
	case V_COM:
		c := v1.vCom()
		*vres = complexValue(&Complex{qmod(c.real, v2.vNum(), rnd), qmod(c.imag, v2.vNum(), rnd)})
	default:
		*vres = errorValue(E_MOD_1)
	}
}

// testvalue reports whether a value is not "zero".  What zero is depends on
// the type: for example the null string, or a matrix with zero values.
func testvalue(vp *Value) bool {
	switch vp.vType {
	case V_NULL:
		return false
	case V_NUM:
		return !qiszero(vp.vNum())
	case V_COM:
		return !ciszero(vp.vCom())
	case V_STR:
		return stringtest(vp.vStr())
	case V_MAT:
		return mattest(vp.vMat())
	case V_LIST:
		for ep := vp.vList().lFirst; ep != nil; ep = ep.eNext {
			if testvalue(&ep.eValue) {
				return true
			}
		}
		return false
	case V_ASSOC:
		return vp.vAssoc().aCount != 0
	case V_FILE:
		return validid(vp.vFile())
	case V_OBJ:
		val := objcall(OBJ_TEST, vp, NULL_VALUE, NULL_VALUE)
		return val.vInt() != 0
	case V_OCTET:
		return vp.vOctet().get() != 0
	case V_BLOCK, V_NBLOCK:
		blk := blockOf(vp)
		if blk.data == nil {
			return false
		}
		for _, c := range blk.data[:blk.datalen] {
			if c != 0 {
				return true
			}
		}
		return false
	}
	return true
}

// compareoctet reports whether an octet differs from a value: another octet,
// a string of one character, or a number.
func compareoctet(c uint8, vp *Value) bool {
	switch vp.vType {
	case V_OCTET:
		return c != vp.vOctet().get()
	case V_STR:
		s := vp.vStr().sStr
		return len(s) != 1 || s[0] != c
	case V_NUM:
		return qcmpi(vp.vNum(), int(c))
	}
	return true
}

// comparevalue reports whether two values differ.
func comparevalue(v1 *Value, v2 *Value) bool {
	if v1.vType == V_OBJ || v2.vType == V_OBJ {
		val := objcall(OBJ_CMP, v1, v2, NULL_VALUE)
		return val.vInt() != 0
	}
	if v1 == v2 {
		return false
	}
	if v1.vType == V_OCTET {
		return compareoctet(v1.vOctet().get(), v2)
	}
	if v2.vType == V_OCTET {
		return compareoctet(v2.vOctet().get(), v1)
	}
	if v1.vType != v2.vType {
		return true
	}
	if v1.vType <= 0 {
		return false
	}
	switch v1.vType {
	case V_NUM:
		return qcmp(v1.vNum(), v2.vNum())
	case V_COM:
		return cCmp(v1.vCom(), v2.vCom())
	case V_STR:
		return stringcmp(v1.vStr(), v2.vStr())
	case V_MAT:
		return matcmp(v1.vMat(), v2.vMat())
	case V_LIST:
		return listcmp(v1.vList(), v2.vList())
	case V_ASSOC:
		return assoccmp(v1.vAssoc(), v2.vAssoc())
	case V_FILE:
		return v1.vFile() != v2.vFile()
	case V_RAND:
		return randcmp(v1.vRand(), v2.vRand())
	case V_RANDOM:
		return randomcmp(v1.vRandom(), v2.vRandom())
	case V_CONFIG:
		return configCmp(v1.vConfig(), v2.vConfig())
	case V_HASH:
		return hashCmp(v1.vHash(), v2.vHash()) != 0
	case V_BLOCK:
		return blkCmp(v1.vBlock(), v2.vBlock()) != 0
	case V_NBLOCK:
		return v1.vNblock() != v2.vNblock()
	case V_VPTR:
		return v1.vAddr() != v2.vAddr()
	case V_OPTR:
		return v1.vOctet() != v2.vOctet()
	case V_SPTR:
		return v1.vStr() != v2.vStr()
	case V_NPTR:
		return v1.vNum() != v2.vNum()
	}
	mathError("Illegal values for comparevalue")
	return true
}

// pushaddr pushes the address of a value.
func pushaddr(vp *Value) { push(Value{vType: V_ADDR, p: vp}) }

// testfunc calls a user function with the addresses of two values and tests
// its result.
func testfunc(fp *Func, v1, v2 *Value) bool {
	pushaddr(v1)
	pushaddr(v2)
	calculate(fp, 2)
	ok := testvalue(stk(0))
	sp--
	return ok
}

// acceptvalue reports whether v1 is accepted as equal to v2, by the user
// function "accept" if it is defined.
func acceptvalue(v1 *Value, v2 *Value) bool {
	if fp := findfunc(adduserfunc("accept")); fp != nil {
		return testfunc(fp, v1, v2)
	}
	return !comparevalue(v1, v2)
}

// precvalue reports whether v1 precedes v2 when sorting, by the user function
// "precedes" if it is defined.
func precvalue(v1 *Value, v2 *Value) bool {
	if fp := findfunc(adduserfunc("precedes")); fp != nil {
		return testfunc(fp, v1, v2)
	}
	var val Value
	relvalue(v1, v2, &val)
	switch val.vType {
	case V_NUM:
		return qisneg(val.vNum())
	case V_COM:
		return qisneg(val.vCom().imag)
	case V_NULL:
		return v1.vType < v2.vType
	}
	return false
}

// signum returns the sign of r as a number.
func signum(r int) *Number { return itoq(cmp.Compare(r, 0)) }

// octetrel compares an octet with a string.
func octetrel(c uint8, s *String) int { return bytes.Compare([]byte{c}, s.sStr) }

// relvalue stores the order of two values in vres: a number with the sign of
// v1 - v2, a complex number with the signs of its parts, or null if the values
// cannot be compared.
func relvalue(v1 *Value, v2 *Value, vres *Value) {
	*vres = Value{}
	if v1.vType == V_OBJ || v2.vType == V_OBJ {
		*vres = objcall(OBJ_REL, v1, v2, NULL_VALUE)
		return
	}
	r, i := 0, 0
	switch v1.vType {
	case V_NUM:
		switch v2.vType {
		case V_NUM:
			r = qrel(v1.vNum(), v2.vNum())
		case V_OCTET:
			r = qreli(v1.vNum(), int(v2.vOctet().get()))
		case V_COM:
			r = qrel(v1.vNum(), v2.vCom().real)
			i = qrel(qzero, v2.vCom().imag)
		default:
			return
		}
	case V_COM:
		c := v1.vCom()
		switch v2.vType {
		case V_NUM:
			r = qrel(c.real, v2.vNum())
			i = qrel(c.imag, qzero)
		case V_COM:
			r = qrel(c.real, v2.vCom().real)
			i = qrel(c.imag, v2.vCom().imag)
		case V_OCTET:
			r = qreli(c.real, int(v2.vOctet().get()))
			i = qrel(c.imag, qzero)
		default:
			return
		}
	case V_STR:
		switch v2.vType {
		case V_STR:
			r = stringrel(v1.vStr(), v2.vStr())
		case V_OCTET:
			r = -octetrel(v2.vOctet().get(), v1.vStr())
		default:
			return
		}
	case V_OCTET:
		c := v1.vOctet().get()
		switch v2.vType {
		case V_NUM:
			r = -qreli(v2.vNum(), int(c))
		case V_COM:
			r = -qreli(v2.vCom().real, int(c))
			i = qrel(qzero, v2.vCom().imag)
		case V_OCTET:
			r = cmp.Compare(c, v2.vOctet().get())
		case V_STR:
			r = octetrel(c, v2.vStr())
		default:
			return
		}
	case V_VPTR:
		if v2.vType != V_VPTR {
			return
		}
		r = vdiff(v1.vAddr(), v2.vAddr())
	case V_OPTR:
		if v2.vType != V_OPTR {
			return
		}
		r = v1.vOctet().diff(v2.vOctet())
	default:
		return
	}
	*vres = numValue(signum(r))
	if i != 0 {
		*vres = comValue(&Complex{signum(r), signum(i)})
	}
}

// sgnvalue stores the sign of vp in vres, for a complex number the signs of
// its parts.
func sgnvalue(vp *Value, vres *Value) {
	switch vp.vType {
	case V_NUM:
		*vres = numValue(qsign(vp.vNum()))
		vres.vSubtype = vp.vSubtype
	case V_COM:
		*vres = comValue(&Complex{qsign(vp.vCom().real), qsign(vp.vCom().imag)})
	case V_OCTET:
		*vres = boolValue(vp.vOctet().get() != 0)
	case V_OBJ:
		*vres = objcall(OBJ_SGN, vp, NULL_VALUE, NULL_VALUE)
	default:
		*vres = errorOf(vp, E_SGN)
	}
}

// userfunc calls a user function with the address of a value.  It reports
// whether the function is defined.
func userfunc(fname string, vp *Value) bool {
	fp := findfunc(adduserfunc(fname))
	if fp == nil {
		return false
	}
	pushaddr(vp)
	calculate(fp, 1)
	sp--
	return true
}

// printerror prints an error value.
func printerror(vp *Value) {
	if userfunc("error_print", vp) {
		return
	}
	e := -vp.vType
	if e < E__BASE {
		mathStr("System error ")
	} else {
		mathStr("Error ")
	}
	if errsym := errnum2Errsym(e); errsym != "" {
		mathStr(errsym)
	} else {
		mathFmt("%d", e)
	}
}

// printvalue prints a value.  With PRINT_SHORT in flags the elements of
// arrays and lists are not printed.  With PRINT_UNAMBIG strings are quoted and
// the null value is printed explicitly.
func printvalue(vp *Value, flags int) {
	if vp.vType < 0 {
		printerror(vp)
		return
	}
	maxprint := conf.maxprint
	if flags&PRINT_SHORT != 0 {
		maxprint = 0
	}
	unambig := flags&PRINT_UNAMBIG != 0
	switch vp.vType {
	case V_NUM:
		qprintnum(vp.vNum(), MODE_DEFAULT, conf.outdigits)
		if conf.traceflags&TRACE_LINKS != 0 {
			mathStr("#1")
		}
	case V_COM:
		comprint(vp.vCom())
		if conf.traceflags&TRACE_LINKS != 0 {
			mathStr("##1")
		}
	case V_STR:
		if unambig {
			mathChr('"')
		}
		mathStr(vp.vStr().text())
		if unambig {
			mathChr('"')
		}
	case V_NULL:
		if unambig {
			mathStr("NULL")
		}
	case V_OBJ:
		objcall(OBJ_PRINT, vp, NULL_VALUE, NULL_VALUE)
	case V_LIST:
		if !userfunc("list_print", vp) {
			listprint(vp.vList(), maxprint)
		}
	case V_ASSOC:
		assocprint(vp.vAssoc(), maxprint)
	case V_MAT:
		if !userfunc("mat_print", vp) {
			matprint(vp.vMat(), maxprint)
		}
	case V_FILE:
		if !userfunc("file_print", vp) {
			printid(vp.vFile(), flags)
		}
	case V_RAND:
		randprint(vp.vRand(), flags)
	case V_RANDOM:
		randomprint(vp.vRandom(), flags)
	case V_CONFIG:
		configPrint(vp.vConfig())
	case V_HASH:
		hashPrint(vp.vHash())
	case V_BLOCK:
		if !userfunc("blk_print", vp) {
			blkPrint(vp.vBlock())
		}
	case V_OCTET:
		if !userfunc("octet_print", vp) {
			qprintnum(itoq(int(vp.vOctet().get())), MODE_DEFAULT, conf.outdigits)
		}
	case V_OPTR:
		mathFmt("o-ptr: %p", vp.vOctet().ptr())
	case V_VPTR:
		mathFmt("v-ptr: %p", vp.vAddr())
	case V_SPTR:
		mathFmt("s_ptr: %p", vp.vStr())
	case V_NPTR:
		mathFmt("n_ptr: %p", vp.vNum())
	case V_NBLOCK:
		if !userfunc("nblk_print", vp) {
			nblockPrint(vp.vNblock())
		}
	default:
		mathError("Printing unrecognized type of value")
	}
}

// printinit prints an initialization with the elements of s, if there are
// any.
func printinit[T any](s []T, print func(*T)) {
	for i := range s {
		if i == 0 {
			mathStr("={")
		} else {
			mathChr(',')
		}
		print(&s[i])
	}
	if len(s) > 0 {
		mathChr('}')
	}
}

// printestr prints an exact text representation of a value.
func printestr(vp *Value) {
	if vp.vType < 0 {
		mathFmt("error(%d)", -vp.vType)
		return
	}
	switch vp.vType {
	case V_NULL:
		mathStr("\"\"")
	case V_STR:
		mathChr('"')
		strprint(vp.vStr())
		mathChr('"')
	case V_NUM:
		qprintnum(vp.vNum(), MODE_FRAC, conf.outdigits)
	case V_COM:
		mode := mathSetmode(MODE_FRAC)
		comprint(vp.vCom())
		mathSetmode(mode)
	case V_LIST:
		mathStr("list(")
		for ep := vp.vList().lFirst; ep != nil; ep = ep.eNext {
			printestr(&ep.eValue)
			if ep.eNext != nil {
				mathChr(',')
			}
		}
		mathChr(')')
	case V_MAT:
		mp := vp.vMat()
		if mp.mDim == 0 {
			mathStr("(mat[])")
		} else {
			mathStr("mat[")
			for i := range mp.mDim {
				if i > 0 {
					mathChr(',')
				}
				if minv, maxv := mp.mMin[i], mp.mMax[i]; minv != 0 {
					mathFmt("%d:%d", minv, maxv)
				} else {
					mathFmt("%d", maxv+1)
				}
			}
			mathChr(']')
		}
		printinit(mp.mTable, printestr)
	case V_OBJ:
		op := vp.vObj()
		mathFmt("obj %s", objtypename(op.oActions.oaIndex))
		printinit(op.oTable, printestr)
	case V_BLOCK, V_NBLOCK:
		mathStr("blk(")
		if vp.vType == V_NBLOCK {
			mathFmt("\"%s\",", vp.vNblock().name)
		}
		blk := blockOf(vp)
		mathFmt("%d,%d)", blk.datalen, blk.blkchunk)
		printinit(blk.data[:blk.datalen], func(c *uint8) { mathFmt("%d", *c) })
	default:
		mathStr("\"???\"")
	}
}

// configPrint prints the parameters of a configuration.
func configPrint(cfg *Config) {
	if cfg == nil || cfg.epsilon == nil {
		mathError("CONFIG value is invalid")
	}
	tabOver := false
	for i, cp := range configs {
		if cp.typ == CONFIG_ALL || cp.name == "maxerr" || cp.name == "ctrl-d" {
			continue
		}
		if tabOver {
			mathStr("\t")
		} else if conf.tabOk {
			tabOver = true
		}
		mathFmt("%-16s", cp.name)
		var tmp Value
		configValue(cfg, cp.typ, &tmp)
		printvalue(&tmp, PRINT_SHORT|PRINT_UNAMBIG)
		if i+1 < len(configs) {
			mathStr("\n")
		}
	}
}

// TWOVAL combines two value types into one code for switch statements.
func TWOVAL(a, b int) uint32 { return uint32(a)<<8 | uint32(b) }

// TWOVAL_AS_UINT is TWOVAL, or TWOVAL_INVALID if a type is not valid.
func TWOVAL_AS_UINT(a, b int) uint32 {
	if a >= 0 && a <= V_MAX && b >= 0 && b <= V_MAX {
		return TWOVAL(a, b)
	}
	return TWOVAL_INVALID
}

const TWOVAL_INVALID = ^uint32(0)

// NULL_VALUE is the missing value, for calls that need no argument.
var NULL_VALUE *Value

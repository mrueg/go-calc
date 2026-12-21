package calc

// freevalue: Free a value and set its type to undefined.
//
// given:
//
//	vp              value to be freed
func freevalue(vp *Value) {
	typ := vp.vType
	vp.vType = V_NULL
	vp.vSubtype = V_NOSUBTYPE
	if typ <= 0 {
		return
	}
	switch typ {
	case V_ADDR, V_OCTET, V_NBLOCK, V_FILE, V_VPTR, V_OPTR, V_SPTR, V_NPTR:
	case V_STR:
	case V_NUM:
	case V_COM:
	case V_MAT:
	case V_LIST:
	case V_ASSOC:
	case V_OBJ:
	case V_RAND:
	case V_RANDOM:
	case V_CONFIG:
	case V_HASH:
	case V_BLOCK:
	default:
		mathError("Freeing unknown value type")
	}
}

// protecttodepth: Set protection status for a value and all of its components
func protecttodepth(vp *Value, sts int, depth int) {
	var vq []Value
	var i int
	var ep *ListElem
	var ap *Assoc
	if vp.vType == V_NBLOCK {
		if sts > 0 {
			vp.vNblock().subtype |= sts
		} else if sts < 0 {
			vp.vNblock().subtype &= ^-sts
		} else {
			vp.vNblock().subtype = 0
		}
		return
	}
	if sts > 0 {
		vp.vSubtype |= uint32(sts)
	} else if sts < 0 {
		vp.vSubtype &= uint32(^-sts)
	} else {
		vp.vSubtype = 0
	}
	if depth > 0 {
		switch vp.vType {
		case V_MAT:
			vq = vp.vMat().mTable
			i = vp.vMat().mSize
			for postDec(&i) > 0 {
				protecttodepth(nextp(&vq), sts, depth-1)
			}
		case V_LIST:
			for ep = vp.vList().lFirst; ep != nil; ep = ep.eNext {
				protecttodepth(&ep.eValue, sts, depth-1)
			}
		case V_OBJ:
			vq = vp.vObj().oTable
			i = vp.vObj().oActions.oaCount
			for postDec(&i) > 0 {
				protecttodepth(nextp(&vq), sts, depth-1)
			}
		case V_ASSOC:
			ap = vp.vAssoc()
			for i = 0; i < ap.aCount; i++ {
				protecttodepth(assocfindex(ap, i), sts, depth-1)
			}
		}
	}
}

// copyvalue: Copy a value from one location to another.
// This overwrites the specified new value without checking it.
//
// given:
//
//	oldvp           value to be copied from
//	newvp           value to be copied into
func copyvalue(oldvp *Value, newvp *Value) {
	if oldvp == nil {
		return
	}
	newvp.vType = oldvp.vType
	if oldvp.vType >= 0 {
		switch oldvp.vType {
		case V_NULL, V_ADDR, V_VPTR, V_OPTR, V_SPTR, V_NPTR:
			*newvp = *oldvp
		case V_FILE:
			newvp.setFile(oldvp.vFile())
		case V_NUM:
			newvp.setNum(oldvp.vNum())
		case V_COM:
			newvp.setCom(oldvp.vCom())
		case V_STR:
			newvp.setStr(oldvp.vStr())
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
			newvp.vType = V_NUM
			newvp.setNum(itoq(int(oldvp.vOctet().get())))
		case V_NBLOCK:
			newvp.setNblock(oldvp.vNblock())
		default:
			mathError("Copying unknown value type")
		}
	}
	newvp.vSubtype = oldvp.vSubtype
}

// copy2octet: copy the low order 8 bits of a value to an octet
func copy2octet(vp *Value, op []byte) {
	var q *Number
	if vp.vType == V_ADDR {
		vp = vp.vAddr()
	}
	var oval uint8
	oval = 0
	var h uint32
	h = 0
	switch vp.vType {
	case V_NULL:
		return
	case V_INT:
		oval = uint8(vp.vInt() & 0xff)
	case V_NUM:
		if qisint(vp.vNum()) {
			h = zword(vp.vNum().num, 0)
		} else {
			q = qint(vp.vNum())
			h = zword(q.num, 0)
		}
		if qisneg(vp.vNum()) {
			h = -h
		}
		oval = uint8(h)
	case V_COM:
		if cisint(vp.vCom()) {
			h = zword(vp.vCom().real.num, 0)
		} else {
			q = qint(vp.vCom().real)
			h = zword(q.num, 0)
		}
		if qisneg(vp.vCom().real) {
			h = -h
		}
		oval = uint8(h)
	case V_STR:
		oval = uint8(vp.vStr().at(0))
	case V_BLOCK:
		oval = uint8(vp.vBlock().data[0])
	case V_OCTET:
		oval = vp.vOctet().get()
	case V_NBLOCK:
		if vp.vNblock().blk.data == nil {
			return
		}
		oval = uint8(vp.vNblock().blk.data[0])
	default:
		mathError("invalid assignment into an OCTET")
	}
	op[0] = byte(oval)
}

// negvalue: Negate an arbitrary value.
// Result is placed in the indicated location.
func negvalue(vp *Value, vres *Value) {
	vres.vType = vp.vType
	vres.vSubtype = V_NOSUBTYPE
	switch vp.vType {
	case V_NUM:
		vres.setNum(qneg(vp.vNum()))
		return
	case V_COM:
		vres.setCom(cNeg(vp.vCom()))
		return
	case V_MAT:
		vres.setMat(matneg(vp.vMat()))
		return
	case V_STR:
		vres.setStr(stringneg(vp.vStr()))
		if vres.vStr() == nil {
			*vres = errorValue(E_STRNEG)
		}
		return
	case V_OCTET:
		vres.vType = V_NUM
		vres.vSubtype = V_NOSUBTYPE
		vres.setNum(itoq(-int(vp.vOctet().get())))
		return
	case V_OBJ:
		*vres = objcall(OBJ_NEG, vp, NULL_VALUE, NULL_VALUE)
		return
	default:
		if vp.vType <= 0 {
			return
		}
		*vres = errorValue(E_NEG)
		return
	}
}

// addvalue: Add two arbitrary values together.
// Result is placed in the indicated location.
func addvalue(v1 *Value, v2 *Value, vres *Value) {
	var c *Complex
	var tmp Value
	var q *Number
	var i int
	vres.vSubtype = V_NOSUBTYPE
	if v1.vType == V_LIST {
		tmp.vType = V_NULL
		addlistitems(v1.vList(), &tmp)
		addvalue(&tmp, v2, vres)
		return
	}
	if v2.vType == V_LIST {
		copyvalue(v1, vres)
		addlistitems(v2.vList(), vres)
		return
	}
	if v1.vType == V_NULL {
		copyvalue(v2, vres)
		return
	}
	if v2.vType == V_NULL {
		copyvalue(v1, vres)
		return
	}
	vres.vType = v1.vType
	var twovalAsUint uint32
	twovalAsUint = TWOVAL_AS_UINT(v1.vType, v2.vType)
	switch twovalAsUint {
	case TWOVAL(V_NUM, V_NUM):
		vres.setNum(qqadd(v1.vNum(), v2.vNum()))
		return
	case TWOVAL(V_COM, V_NUM):
		vres.setCom(cAddq(v1.vCom(), v2.vNum()))
		return
	case TWOVAL(V_NUM, V_COM):
		vres.setCom(cAddq(v2.vCom(), v1.vNum()))
		vres.vType = V_COM
		return
	case TWOVAL(V_COM, V_COM):
		vres.setCom(cAdd(v1.vCom(), v2.vCom()))
		c = vres.vCom()
		if !cisreal(c) {
			return
		}
		vres.setNum(c.real)
		vres.vType = V_NUM
		return
	case TWOVAL(V_MAT, V_MAT):
		vres.setMat(matadd(v1.vMat(), v2.vMat()))
		return
	case TWOVAL(V_STR, V_STR):
		vres.setStr(stringadd(v1.vStr(), v2.vStr()))
		if vres.vStr() == nil {
			*vres = errorValue(E_STRADD)
		}
		return
	case TWOVAL(V_VPTR, V_NUM):
		*vres = errorValue(E_INVALID_ADDR_OP)
		return
	case TWOVAL(V_VPTR, V_VPTR):
		*vres = errorValue(E_INVALID_ADDR_OP)
		return
	case TWOVAL(V_OPTR, V_NUM):
		q = v2.vNum()
		if qisfrac(q) {
			mathError("Adding non-integer to address")
		}
		i = qtoi(q)
		vres.setOctet(v1.vOctet().add(i))
		vres.vType = V_OPTR
		return
	default:
		if v1.vType != V_OBJ && v2.vType != V_OBJ {
			if v1.vType < 0 {
				return
			}
			if v2.vType > 0 {
				*vres = errorValue(E_ADD)
			} else {
				vres.vType = v2.vType
			}
			return
		}
		*vres = objcall(OBJ_ADD, v1, v2, NULL_VALUE)
		return
	}
}

// subvalue: Subtract one arbitrary value from another one.
// Result is placed in the indicated location.
func subvalue(v1 *Value, v2 *Value, vres *Value) {
	var c *Complex
	var q *Number
	var i int
	vres.vType = v1.vType
	vres.vSubtype = V_NOSUBTYPE
	var twovalAsUint uint32
	twovalAsUint = TWOVAL_AS_UINT(v1.vType, v2.vType)
	switch twovalAsUint {
	case TWOVAL(V_NUM, V_NUM):
		vres.setNum(qsub(v1.vNum(), v2.vNum()))
		return
	case TWOVAL(V_COM, V_NUM):
		vres.setCom(cSubq(v1.vCom(), v2.vNum()))
		return
	case TWOVAL(V_NUM, V_COM):
		c = cSubq(v2.vCom(), v1.vNum())
		vres.vType = V_COM
		vres.setCom(cNeg(c))
		return
	case TWOVAL(V_COM, V_COM):
		vres.setCom(cSub(v1.vCom(), v2.vCom()))
		c = vres.vCom()
		if !cisreal(c) {
			return
		}
		vres.setNum(c.real)
		vres.vType = V_NUM
		return
	case TWOVAL(V_MAT, V_MAT):
		vres.setMat(matsub(v1.vMat(), v2.vMat()))
		return
	case TWOVAL(V_STR, V_STR):
		vres.setStr(stringsub(v1.vStr(), v2.vStr()))
		if vres.vStr() == nil {
			*vres = errorValue(E_STRSUB)
		}
		return
	case TWOVAL(V_VPTR, V_NUM):
		*vres = errorValue(E_INVALID_ADDR_OP)
		return
	case TWOVAL(V_OPTR, V_NUM):
		q = v2.vNum()
		if qisfrac(q) {
			mathError("Adding non-integer to address")
		}
		i = qtoi(q)
		vres.setOctet(v1.vOctet().add(-i))
		vres.vType = V_OPTR
		return
	case TWOVAL(V_VPTR, V_VPTR):
		vres.vType = V_NUM
		vres.setNum(itoq(vdiff(v1.vAddr(), v2.vAddr())))
		return
	case TWOVAL(V_OPTR, V_OPTR):
		vres.vType = V_NUM
		vres.setNum(itoq(v1.vOctet().diff(v2.vOctet())))
		return
	default:
		if v1.vType != V_OBJ && v2.vType != V_OBJ {
			if v1.vType <= 0 {
				return
			}
			if v2.vType <= 0 {
				vres.vType = v2.vType
				return
			}
			*vres = errorValue(E_SUB)
			return
		}
		*vres = objcall(OBJ_SUB, v1, v2, NULL_VALUE)
		return
	}
}

// mulvalue: Multiply two arbitrary values together.
// Result is placed in the indicated location.
func mulvalue(v1 *Value, v2 *Value, vres *Value) {
	vres.vType = v1.vType
	vres.vSubtype = V_NOSUBTYPE
	var twovalAsUint uint32
	twovalAsUint = TWOVAL_AS_UINT(v1.vType, v2.vType)
	switch twovalAsUint {
	case TWOVAL(V_NUM, V_NUM):
		vres.setNum(qmul(v1.vNum(), v2.vNum()))
		return
	case TWOVAL(V_COM, V_NUM):
		vres.setCom(cMulq(v1.vCom(), v2.vNum()))
	case TWOVAL(V_NUM, V_COM):
		vres.setCom(cMulq(v2.vCom(), v1.vNum()))
		vres.vType = V_COM
	case TWOVAL(V_COM, V_COM):
		vres.setCom(cMul(v1.vCom(), v2.vCom()))
	case TWOVAL(V_MAT, V_MAT):
		vres.setMat(matmul(v1.vMat(), v2.vMat()))
		return
	case TWOVAL(V_MAT, V_NUM), TWOVAL(V_MAT, V_COM):
		vres.setMat(matmulval(v1.vMat(), v2))
		return
	case TWOVAL(V_NUM, V_MAT), TWOVAL(V_COM, V_MAT):
		vres.setMat(matmulval(v2.vMat(), v1))
		vres.vType = V_MAT
		return
	case TWOVAL(V_NUM, V_STR):
		vres.vType = V_STR
		vres.setStr(stringmul(v1.vNum(), v2.vStr()))
		if vres.vStr() == nil {
			*vres = errorValue(E_STRMUL)
		}
		return
	case TWOVAL(V_STR, V_NUM):
		vres.setStr(stringmul(v2.vNum(), v1.vStr()))
		if vres.vStr() == nil {
			*vres = errorValue(E_STRMUL)
		}
		return
	default:
		if v1.vType != V_OBJ && v2.vType != V_OBJ {
			if v1.vType <= 0 {
				return
			}
			if v2.vType <= 0 {
				vres.vType = v2.vType
				return
			}
			*vres = errorValue(E_MUL)
			return
		}
		*vres = objcall(OBJ_MUL, v1, v2, NULL_VALUE)
		return
	}
	c := vres.vCom()
	if cisreal(c) {
		vres.setNum(c.real)
		vres.vType = V_NUM
	}
}

// squarevalue: Square an arbitrary value.
// Result is placed in the indicated location.
func squarevalue(vp *Value, vres *Value) {
	var c *Complex
	vres.vType = vp.vType
	vres.vSubtype = V_NOSUBTYPE
	switch vp.vType {
	case V_NUM:
		vres.setNum(qsquare(vp.vNum()))
		return
	case V_COM:
		vres.setCom(cSquare(vp.vCom()))
		c = vres.vCom()
		if !cisreal(c) {
			return
		}
		vres.setNum(c.real)
		vres.vType = V_NUM
		return
	case V_MAT:
		vres.setMat(matsquare(vp.vMat()))
		return
	case V_OBJ:
		*vres = objcall(OBJ_SQUARE, vp, NULL_VALUE, NULL_VALUE)
		return
	default:
		if vp.vType <= 0 {
			vres.vType = vp.vType
			return
		}
		*vres = errorValue(E_SQUARE)
		return
	}
}

// invertvalue: Invert an arbitrary value.
// Result is placed in the indicated location.
func invertvalue(vp *Value, vres *Value) {
	var q1 *Number
	var q2 *Number
	vres.vType = vp.vType
	vres.vSubtype = V_NOSUBTYPE
	switch vp.vType {
	case V_NUM:
		if qiszero(vp.vNum()) {
			*vres = errorValue(E_DIVBYZERO)
		} else {
			vres.setNum(qinv(vp.vNum()))
		}
		return
	case V_COM:
		vres.setCom(cInv(vp.vCom()))
		return
	case V_MAT:
		vres.setMat(matinv(vp.vMat()))
		return
	case V_OCTET:
		if vp.vOctet().get() == 0 {
			*vres = errorValue(E_DIVBYZERO)
			return
		}
		q1 = itoq(int(vp.vOctet().get()))
		q2 = qinv(q1)
		vres.setNum(q2)
		vres.vType = V_NUM
		return
	case V_OBJ:
		*vres = objcall(OBJ_INV, vp, NULL_VALUE, NULL_VALUE)
		return
	default:
		if vp.vType == -E_DIVBYZERO {
			vres.vType = V_NUM
			vres.setNum(qzero)
			return
		}
		if vp.vType <= 0 {
			return
		}
		*vres = errorValue(E_INV)
		return
	}
}

// andvalue: "AND" two arbitrary values together.
// Result is placed in the indicated location.
func andvalue(v1 *Value, v2 *Value, vres *Value) {
	vres.vSubtype = V_NOSUBTYPE
	if v1.vType == V_NULL {
		copyvalue(v2, vres)
		return
	}
	if v2.vType == V_NULL {
		copyvalue(v1, vres)
		return
	}
	vres.vType = v1.vType
	var twovalAsUint uint32
	twovalAsUint = TWOVAL_AS_UINT(v1.vType, v2.vType)
	switch twovalAsUint {
	case TWOVAL(V_NUM, V_NUM):
		vres.setNum(qand(v1.vNum(), v2.vNum()))
		return
	case TWOVAL(V_STR, V_STR):
		vres.setStr(stringand(v1.vStr(), v2.vStr()))
		if vres.vStr() == nil {
			*vres = errorValue(E_STRAND)
		}
		return
	case TWOVAL(V_OCTET, V_OCTET):
		vres.vType = V_STR
		vres.setStr(charstring(int(v1.vOctet().get() & v2.vOctet().get())))
		return
	case TWOVAL(V_STR, V_OCTET):
		vres.setStr(charstring(int(v1.vStr().at(0) & byte(v2.vOctet().get()))))
		return
	case TWOVAL(V_OCTET, V_STR):
		vres.vType = V_STR
		vres.setStr(charstring(int(v1.vOctet().get() & uint8(v2.vStr().at(0)))))
		return
	default:
		if v1.vType != V_OBJ && v2.vType != V_OBJ {
			if v1.vType < 0 {
				return
			}
			if v2.vType < 0 {
				vres.vType = v2.vType
				return
			}
			*vres = errorValue(E_AND)
			return
		}
		*vres = objcall(OBJ_AND, v1, v2, NULL_VALUE)
		return
	}
}

// orvalue: "OR" two arbitrary values together.
// Result is placed in the indicated location.
func orvalue(v1 *Value, v2 *Value, vres *Value) {
	if v1.vType == V_NULL {
		copyvalue(v2, vres)
		return
	}
	if v2.vType == V_NULL {
		copyvalue(v1, vres)
		return
	}
	vres.vType = v1.vType
	vres.vSubtype = V_NOSUBTYPE
	var twovalAsUint uint32
	twovalAsUint = TWOVAL_AS_UINT(v1.vType, v2.vType)
	switch twovalAsUint {
	case TWOVAL(V_NUM, V_NUM):
		vres.setNum(qor(v1.vNum(), v2.vNum()))
		return
	case TWOVAL(V_STR, V_STR):
		vres.setStr(stringor(v1.vStr(), v2.vStr()))
		if vres.vStr() == nil {
			*vres = errorValue(E_STROR)
		}
		return
	case TWOVAL(V_OCTET, V_OCTET):
		vres.vType = V_STR
		vres.setStr(charstring(int(v1.vOctet().get() | v2.vOctet().get())))
		return
	case TWOVAL(V_STR, V_OCTET):
		vres.setStr(charstring(int(v1.vStr().at(0) | byte(v2.vOctet().get()))))
		return
	case TWOVAL(V_OCTET, V_STR):
		vres.vType = V_STR
		vres.setStr(charstring(int(v1.vOctet().get() | uint8(v2.vStr().at(0)))))
		return
	default:
		if v1.vType != V_OBJ && v2.vType != V_OBJ {
			if v1.vType < 0 {
				return
			}
			if v2.vType < 0 {
				vres.vType = v2.vType
				return
			}
			*vres = errorValue(E_OR)
			return
		}
		*vres = objcall(OBJ_OR, v1, v2, NULL_VALUE)
		return
	}
}

// xorvalue: "~" two values, returns the "symmetric difference" bitwise xor(v1, v2) for
// strings, octets and real numbers, and a user-defined function if at least
// one of v1 and v2 is an object.
func xorvalue(v1 *Value, v2 *Value, vres *Value) {
	vres.vType = v1.vType
	vres.vSubtype = V_NOSUBTYPE
	var twovalAsUint uint32
	twovalAsUint = TWOVAL_AS_UINT(v1.vType, v2.vType)
	switch twovalAsUint {
	case TWOVAL(V_NUM, V_NUM):
		vres.setNum(qxor(v1.vNum(), v2.vNum()))
		return
	case TWOVAL(V_STR, V_STR):
		vres.setStr(stringxor(v1.vStr(), v2.vStr()))
		if vres.vStr() == nil {
			*vres = errorValue(E_STRDIFF)
		}
		return
	case TWOVAL(V_STR, V_OCTET):
		if uint64(len(v1.vStr().sStr)) != 0 {
			vres.setStr(stringcopy(v1.vStr()))
			vres.vStr().sStr[0] ^= byte(v2.vOctet().get())
		} else {
			vres.setStr(charstring(int(v2.vOctet().get())))
		}
		return
	case TWOVAL(V_OCTET, V_STR):
		if uint64(len(v2.vStr().sStr)) != 0 {
			vres.setStr(stringcopy(v2.vStr()))
			vres.vStr().sStr[0] ^= byte(v1.vOctet().get())
		} else {
			vres.setStr(charstring(int(v1.vOctet().get())))
		}
		return
	case TWOVAL(V_OCTET, V_OCTET):
		vres.vType = V_STR
		vres.setStr(charstring(int(v1.vOctet().get() ^ v2.vOctet().get())))
		return
	default:
		if v1.vType == V_OBJ || v2.vType == V_OBJ {
			*vres = objcall(OBJ_XOR, v1, v2, NULL_VALUE)
		} else {
			*vres = errorValue(E_XOR)
		}
	}
}

// hashopvalue: "#" two values - abs(v1-v2) for numbers, user-defined for objects
func hashopvalue(v1 *Value, v2 *Value, vres *Value) {
	var q *Number
	vres.vType = v1.vType
	vres.vSubtype = V_NOSUBTYPE
	var twovalAsUint uint32
	twovalAsUint = TWOVAL_AS_UINT(v1.vType, v2.vType)
	switch twovalAsUint {
	case TWOVAL(V_NUM, V_NUM):
		q = qsub(v1.vNum(), v2.vNum())
		vres.setNum(qqabs(q))
		return
	default:
		if v1.vType == V_OBJ || v2.vType == V_OBJ {
			*vres = objcall(OBJ_HASHOP, v1, v2, NULL_VALUE)
		} else {
			*vres = errorValue(E_HASHOP)
		}
	}
}

func compvalue(vp *Value, vres *Value) {
	vres.vType = vp.vType
	vres.vSubtype = V_NOSUBTYPE
	switch vp.vType {
	case V_NUM:
		vres.setNum(qcomp(vp.vNum()))
		return
	case V_STR:
		vres.setStr(stringcomp(vp.vStr()))
		if vres.vStr() == nil {
			*vres = errorValue(E_STRCOMP)
		}
		return
	case V_OCTET:
		vres.vType = V_STR
		vres.setStr(charstring(int(^vp.vOctet().get())))
		return
	case V_OBJ:
		*vres = objcall(OBJ_COMP, vp, NULL_VALUE, NULL_VALUE)
		return
	default:
		*vres = errorValue(E_COMP)
	}
}

// backslashvalue: "\" a value, user-defined only
func backslashvalue(vp *Value, vres *Value) {
	if vp.vType == V_OBJ {
		*vres = objcall(OBJ_BACKSLASH, vp, NULL_VALUE, NULL_VALUE)
	} else {
		*vres = errorValue(E_BACKSLASH)
	}
}

// setminusvalue: "\" two values, for strings performs bitwise "AND-NOT" operation
// User defined for objects
func setminusvalue(v1 *Value, v2 *Value, vres *Value) {
	vres.vType = v1.vType
	vres.vSubtype = V_NOSUBTYPE
	var twovalAsUint uint32
	twovalAsUint = TWOVAL_AS_UINT(v1.vType, v2.vType)
	switch twovalAsUint {
	case TWOVAL(V_NUM, V_NUM):
		vres.setNum(qandnot(v1.vNum(), v2.vNum()))
		return
	case TWOVAL(V_STR, V_STR):
		vres.setStr(stringdiff(v1.vStr(), v2.vStr()))
		return
	case TWOVAL(V_STR, V_OCTET):
		vres.setStr(charstring(int(v1.vStr().at(0) & byte(^v2.vOctet().get()))))
		return
	case TWOVAL(V_OCTET, V_STR):
		vres.vType = V_STR
		vres.setStr(charstring(int(v1.vOctet().get() & uint8(^v2.vStr().at(0)))))
		return
	case TWOVAL(V_OCTET, V_OCTET):
		vres.vType = V_STR
		vres.setStr(charstring(int(v1.vOctet().get() & ^v2.vOctet().get())))
		return
	default:
		if v1.vType == V_OBJ || v2.vType == V_OBJ {
			*vres = objcall(OBJ_SETMINUS, v1, v2, NULL_VALUE)
		} else {
			*vres = errorValue(E_SETMINUS)
		}
	}
}

// contentvalue: "#" a value, for strings and octets returns the number of nonzero bits
// in the value; user-defined for an object
func contentvalue(vp *Value, vres *Value) {
	var u uint8
	vres.vType = V_NUM
	vres.vSubtype = V_NOSUBTYPE
	count := 0
	switch vp.vType {
	case V_STR:
		count = stringcontent(vp.vStr())
	case V_OCTET:
		for u = vp.vOctet().get(); u != 0; u >>= 1 {
			count += int(u & 1)
		}
	case V_NUM:
		count = zpopcnt(vp.vNum().num, 1)
	case V_OBJ:
		*vres = objcall(OBJ_CONTENT, vp, NULL_VALUE, NULL_VALUE)
		return
	default:
		*vres = errorValue(E_CONTENT)
		return
	}
	vres.setNum(itoq(count))
}

// apprvalue: Approximate numbers by multiples of v2 using rounding criterion v3.
// Result is placed in the indicated location.
func apprvalue(v1 *Value, v2 *Value, v3 *Value, vres *Value) {
	var q1 *Number
	var q2 *Number
	var c *Complex
	R := 0
	vres.vType = v1.vType
	vres.vSubtype = V_NOSUBTYPE
	if v1.vType <= 0 {
		return
	}
	var e *Number
	e = nil
	switch v2.vType {
	case V_NUM:
		e = v2.vNum()
	case V_NULL:
		e = conf.epsilon
	default:
		*vres = errorValue(E_APPR_2)
		return
	}
	switch v3.vType {
	case V_NUM:
		if qisfrac(v3.vNum()) {
			*vres = errorValue(E_APPR_3)
			return
		}
		R = qtoi(v3.vNum())
	case V_NULL:
		R = conf.appr
	default:
		*vres = errorValue(E_APPR_3)
		return
	}
	if qiszero(e) {
		copyvalue(v1, vres)
		return
	}
	switch v1.vType {
	case V_NUM:
		vres.setNum(qmappr(v1.vNum(), e, R))
		return
	case V_MAT:
		vres.setMat(matappr(v1.vMat(), v2, v3))
		return
	case V_LIST:
		vres.setList(listappr(v1.vList(), v2, v3))
		return
	case V_COM:
		q1 = qmappr(v1.vCom().real, e, R)
		q2 = qmappr(v1.vCom().imag, e, R)
		if qiszero(q2) {
			vres.vType = V_NUM
			vres.setNum(q1)
			return
		}
		c = comalloc()
		c.real = q1
		c.imag = q2
		vres.setCom(c)
		return
	default:
		*vres = errorValue(E_APPR_1)
		return
	}
}

// roundvalue: Round numbers to number of decimals specified by v2, type of rounding
// specified by v3.  Result placed in location vres.
func roundvalue(v1 *Value, v2 *Value, v3 *Value, vres *Value) {
	var q1 *Number
	var q2 *Number
	var c *Complex
	vres.vType = v1.vType
	vres.vSubtype = V_NOSUBTYPE
	if v1.vType == V_MAT {
		vres.setMat(matround(v1.vMat(), v2, v3))
		return
	}
	if v1.vType == V_LIST {
		vres.setList(listround(v1.vList(), v2, v3))
		return
	}
	if v1.vType == V_OBJ || v2.vType == V_OBJ {
		*vres = objcall(OBJ_ROUND, v1, v2, v3)
		return
	}
	places := 0
	switch v2.vType {
	case V_NUM:
		if qisfrac(v2.vNum()) {
			*vres = errorValue(E_ROUND_2)
			return
		}
		places = qtoi(v2.vNum())
	case V_NULL:
	default:
		*vres = errorValue(E_ROUND_2)
		return
	}
	rnd := 0
	switch v3.vType {
	case V_NUM:
		if qisfrac(v3.vNum()) {
			*vres = errorValue(E_ROUND_3)
			return
		}
		rnd = qtoi(v3.vNum())
	case V_NULL:
		rnd = conf.round
	default:
		*vres = errorValue(E_ROUND_3)
		return
	}
	switch v1.vType {
	case V_NUM:
		vres.setNum(qround(v1.vNum(), places, rnd))
		return
	case V_COM:
		q1 = qround(v1.vCom().real, places, rnd)
		q2 = qround(v1.vCom().imag, places, rnd)
		if qiszero(q2) {
			vres.vType = V_NUM
			vres.setNum(q1)
			return
		}
		c = comalloc()
		c.real = q1
		c.imag = q2
		vres.setCom(c)
		return
	default:
		if v1.vType <= 0 {
			return
		}
		*vres = errorValue(E_ROUND_1)
		return
	}
}

// broundvalue: Round numbers to number of binary digits specified by v2, type of rounding
// specified by v3.  Result placed in location vres.
func broundvalue(v1 *Value, v2 *Value, v3 *Value, vres *Value) {
	var q1 *Number
	var q2 *Number
	var c *Complex
	vres.vType = v1.vType
	vres.vSubtype = V_NOSUBTYPE
	if v1.vType == V_MAT {
		vres.setMat(matbround(v1.vMat(), v2, v3))
		return
	}
	if v1.vType == V_LIST {
		vres.setList(listbround(v1.vList(), v2, v3))
		return
	}
	if v1.vType == V_OBJ || v2.vType == V_OBJ {
		*vres = objcall(OBJ_BROUND, v1, v2, v3)
		return
	}
	places := 0
	switch v2.vType {
	case V_NUM:
		if qisfrac(v2.vNum()) {
			*vres = errorValue(E_BROUND_2)
			return
		}
		places = qtoi(v2.vNum())
	case V_NULL:
	default:
		*vres = errorValue(E_BROUND_2)
		return
	}
	rnd := 0
	switch v3.vType {
	case V_NUM:
		if qisfrac(v3.vNum()) {
			*vres = errorValue(E_BROUND_3)
			return
		}
		rnd = qtoi(v3.vNum())
	case V_NULL:
		rnd = conf.round
	default:
		*vres = errorValue(E_BROUND_3)
		return
	}
	switch v1.vType {
	case V_NUM:
		vres.setNum(qbround(v1.vNum(), places, rnd))
		return
	case V_COM:
		q1 = qbround(v1.vCom().real, places, rnd)
		q2 = qbround(v1.vCom().imag, places, rnd)
		if qiszero(q2) {
			vres.vType = V_NUM
			vres.setNum(q1)
			return
		}
		c = comalloc()
		c.real = q1
		c.imag = q2
		vres.setCom(c)
		return
	default:
		if v1.vType <= 0 {
			return
		}
		*vres = errorValue(E_BROUND_1)
		return
	}
}

// intvalue: Take the integer part of an arbitrary value.
// Result is placed in the indicated location.
func intvalue(vp *Value, vres *Value) {
	var c *Complex
	vres.vType = vp.vType
	vres.vSubtype = V_NOSUBTYPE
	switch vp.vType {
	case V_NUM:
		if qisint(vp.vNum()) {
			vres.setNum(vp.vNum())
		} else {
			vres.setNum(qint(vp.vNum()))
		}
		return
	case V_COM:
		if cisint(vp.vCom()) {
			vres.setCom(vp.vCom())
			return
		}
		vres.setCom(cInt(vp.vCom()))
		c = vres.vCom()
		if cisreal(c) {
			vres.setNum(c.real)
			vres.vType = V_NUM
		}
		return
	case V_MAT:
		vres.setMat(matint(vp.vMat()))
		return
	case V_OBJ:
		*vres = objcall(OBJ_INT, vp, NULL_VALUE, NULL_VALUE)
		return
	default:
		if vp.vType <= 0 {
			return
		}
		*vres = errorValue(E_INT)
		return
	}
}

// fracvalue: Take the fractional part of an arbitrary value.
// Result is placed in the indicated location.
func fracvalue(vp *Value, vres *Value) {
	var c *Complex
	vres.vType = vp.vType
	vres.vSubtype = V_NOSUBTYPE
	switch vp.vType {
	case V_NUM:
		if qisint(vp.vNum()) {
			vres.setNum(qzero)
		} else {
			vres.setNum(qfrac(vp.vNum()))
		}
		return
	case V_COM:
		if cisint(vp.vCom()) {
			vres.setNum(qzero)
			vres.vType = V_NUM
			return
		}
		vres.setCom(cFrac(vp.vCom()))
		c = vres.vCom()
		if cisreal(c) {
			vres.setNum(c.real)
			vres.vType = V_NUM
		}
		return
	case V_MAT:
		vres.setMat(matfrac(vp.vMat()))
		return
	case V_OBJ:
		*vres = objcall(OBJ_FRAC, vp, NULL_VALUE, NULL_VALUE)
		return
	default:
		if vp.vType < 0 {
			return
		}
		*vres = errorValue(E_FRAC)
		return
	}
}

// incvalue: Increment an arbitrary value by one.
// Result is placed in the indicated location.
func incvalue(vp *Value, vres *Value) {
	vres.vType = vp.vType
	switch vp.vType {
	case V_NUM:
		vres.setNum(qinc(vp.vNum()))
	case V_COM:
		vres.setCom(cAddq(vp.vCom(), qone))
	case V_OBJ:
		*vres = objcall(OBJ_INC, vp, NULL_VALUE, NULL_VALUE)
	case V_OCTET:
		vres.vOctet().set(vp.vOctet().get() + 1)
	case V_OPTR:
		vres.setOctet(vp.vOctet().add(1))
	case V_VPTR:
		*vres = errorValue(E_INVALID_ADDR_OP)
	default:
		if vp.vType > 0 {
			*vres = errorValue(E_INCV)
		}
	}
	vres.vSubtype = vp.vSubtype
}

// decvalue: Decrement an arbitrary value by one.
// Result is placed in the indicated location.
func decvalue(vp *Value, vres *Value) {
	vres.vType = vp.vType
	switch vp.vType {
	case V_NUM:
		vres.setNum(qdec(vp.vNum()))
	case V_COM:
		vres.setCom(cAddq(vp.vCom(), qnegone))
	case V_OBJ:
		*vres = objcall(OBJ_DEC, vp, NULL_VALUE, NULL_VALUE)
	case V_OCTET:
		vres.vOctet().set(vp.vOctet().get() - 1)
	case V_OPTR:
		vres.setOctet(vp.vOctet().add(-1))
	case V_VPTR:
		*vres = errorValue(E_INVALID_ADDR_OP)
	default:
		if vp.vType >= 0 {
			*vres = errorValue(E_DECV)
		}
	}
	vres.vSubtype = vp.vSubtype
}

// conjvalue: Produce the 'conjugate' of an arbitrary value.
// Result is placed in the indicated location.
// (Example: complex conjugate.)
func conjvalue(vp *Value, vres *Value) {
	vres.vType = vp.vType
	vres.vSubtype = V_NOSUBTYPE
	switch vp.vType {
	case V_NUM:
		vres.setNum(vp.vNum())
		return
	case V_COM:
		vres.setCom(comalloc())
		vres.vCom().real = vp.vCom().real
		vres.vCom().imag = qneg(vp.vCom().imag)
		return
	case V_MAT:
		vres.setMat(matconj(vp.vMat()))
		return
	case V_OBJ:
		*vres = objcall(OBJ_CONJ, vp, NULL_VALUE, NULL_VALUE)
		return
	default:
		if vp.vType <= 0 {
			vres.vType = vp.vType
			return
		}
		*vres = errorValue(E_CONJ)
		return
	}
}

// sqrtvalue: Take the square root of an arbitrary value within the specified error.
// Result is placed in the indicated location.
func sqrtvalue(v1 *Value, v2 *Value, v3 *Value, vres *Value) {
	var q *Number
	var tmp *Number
	var c *Complex
	var R int
	if v1.vType == V_OBJ || v2.vType == V_OBJ {
		*vres = objcall(OBJ_SQRT, v1, v2, v3)
		return
	}
	vres.vType = v1.vType
	vres.vSubtype = V_NOSUBTYPE
	if v1.vType <= 0 {
		vres.vType = v1.vType
		return
	}
	if v2.vType == V_NULL {
		q = conf.epsilon
	} else {
		if v2.vType != V_NUM || qiszero(v2.vNum()) {
			*vres = errorValue(E_SQRT_2)
			return
		}
		q = v2.vNum()
	}
	if v3.vType == V_NULL {
		R = conf.sqrt
	} else {
		if v3.vType != V_NUM || qisfrac(v3.vNum()) {
			*vres = errorValue(E_SQRT_3)
			return
		}
		R = qtoi(v3.vNum())
	}
	switch v1.vType {
	case V_NUM:
		if !qisneg(v1.vNum()) {
			vres.setNum(qsqrt(v1.vNum(), q, R))
			return
		}
		tmp = qneg(v1.vNum())
		c = comalloc()
		c.imag = qsqrt(tmp, q, R)
		vres.setCom(c)
		vres.vType = V_COM
	case V_COM:
		vres.setCom(cSqrt(v1.vCom(), q, R))
	default:
		*vres = errorValue(E_SQRT_1)
		return
	}
	c = vres.vCom()
	if cisreal(c) {
		vres.setNum(c.real)
		vres.vType = V_NUM
	}
}

// rootvalue: Take the Nth root of an arbitrary value within the specified error.
// Result is placed in the indicated location.
//
// given:
//
//	v1              value to take root of
//	v2              value specifying root to take
//	v3              value specifying error
//	vres            result
func rootvalue(v1 *Value, v2 *Value, v3 *Value, vres *Value) {
	var ctmp Complex
	var c *Complex
	vres.vSubtype = V_NOSUBTYPE
	if v1.vType <= 0 {
		vres.vType = v1.vType
		return
	}
	if v2.vType != V_NUM {
		*vres = errorValue(E_ROOT_2)
		return
	}
	q2 := v2.vNum()
	if qisneg(q2) || qiszero(q2) || qisfrac(q2) {
		*vres = errorValue(E_ROOT_2)
		return
	}
	if v3.vType != V_NUM || qiszero(v3.vNum()) {
		*vres = errorValue(E_ROOT_3)
		return
	}
	q3 := v3.vNum()
	switch v1.vType {
	case V_NUM:
		if !qisneg(v1.vNum()) {
			vres.setNum(qroot(v1.vNum(), q2, q3))
			if vres.vNum() == nil {
				*vres = errorValue(E_ROOT_4)
			}
			vres.vType = V_NUM
			return
		}
		ctmp.real = v1.vNum()
		ctmp.imag = qzero
		c = cRoot(&ctmp, q2, q3)
	case V_COM:
		c = cRoot(v1.vCom(), q2, q3)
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
	vres.setCom(c)
	vres.vType = V_COM
	if cisreal(c) {
		vres.setNum(c.real)
		vres.vType = V_NUM
	}
}

// absvalue: Take the absolute value of an arbitrary value within the specified error.
// Result is placed in the indicated location.
func absvalue(v1 *Value, v2 *Value, vres *Value) {
	var q *Number
	if v1.vType == V_OBJ || v2.vType == V_OBJ {
		*vres = objcall(OBJ_ABS, v1, v2, NULL_VALUE)
		return
	}
	vres.vSubtype = V_NOSUBTYPE
	if v1.vType <= 0 {
		vres.vType = v1.vType
		return
	}
	switch v1.vType {
	case V_NUM:
		if qisneg(v1.vNum()) {
			q = qneg(v1.vNum())
		} else {
			q = v1.vNum()
		}
	case V_COM:
		if v2.vType != V_NUM || qiszero(v2.vNum()) {
			*vres = errorValue(E_ABS_2)
			return
		}
		q = qhypot(v1.vCom().real, v1.vCom().imag, v2.vNum())
	default:
		*vres = errorValue(E_ABS_1)
		return
	}
	vres.setNum(q)
	vres.vType = V_NUM
}

// normvalue: Calculate the norm of an arbitrary value.
// Result is placed in the indicated location.
// The norm is the square of the absolute value.
func normvalue(vp *Value, vres *Value) {
	var q1 *Number
	var q2 *Number
	vres.vType = vp.vType
	vres.vSubtype = V_NOSUBTYPE
	if vp.vType <= 0 {
		vres.vType = vp.vType
		return
	}
	switch vp.vType {
	case V_NUM:
		vres.setNum(qsquare(vp.vNum()))
		return
	case V_COM:
		q1 = qsquare(vp.vCom().real)
		q2 = qsquare(vp.vCom().imag)
		vres.setNum(qqadd(q1, q2))
		vres.vType = V_NUM
		return
	case V_OBJ:
		*vres = objcall(OBJ_NORM, vp, NULL_VALUE, NULL_VALUE)
		return
	default:
		*vres = errorValue(E_NORM)
		return
	}
}

// shiftvalue: Shift a value left or right by the specified number of bits.
// Negative shift value means shift the direction opposite the selected dir.
// Right shifts are defined to lose bits off the low end of the number.
// Result is placed in the indicated location.
//
// given:
//
//	v1              value to shift
//	v2              shift amount
//	rightshift      true if shift right instead of left
//	vres            result
func shiftvalue(v1 *Value, v2 *Value, rightshift bool, vres *Value) {
	var c *Complex
	var ch uint32
	var tmp Value
	n := 0
	vres.vSubtype = V_NOSUBTYPE
	if v1.vType <= 0 {
		vres.vType = v1.vType
		return
	}
	if v2.vType != V_NUM || qisfrac(v2.vNum()) {
		*vres = errorValue(E_SHIFT_2)
		return
	}
	if v1.vType != V_OBJ {
		if zge31b(v2.vNum().num) {
			*vres = errorValue(E_SHIFT_2)
			return
		}
		n = qtoi(v2.vNum())
	}
	if rightshift {
		n = -n
	}
	vres.vType = v1.vType
	switch v1.vType {
	case V_NUM:
		if qisfrac(v1.vNum()) {
			*vres = errorValue(E_SHIFT_1)
			return
		}
		vres.setNum(qshift(v1.vNum(), n))
		return
	case V_COM:
		if qisfrac(v1.vCom().real) || qisfrac(v1.vCom().imag) {
			*vres = errorValue(E_SHIFT_1)
			return
		}
		c = cShift(v1.vCom(), n)
		if !cisreal(c) {
			vres.setCom(c)
			return
		}
		vres.setNum(c.real)
		vres.vType = V_NUM
		return
	case V_MAT:
		vres.setMat(matshift(v1.vMat(), n))
		return
	case V_STR:
		vres.setStr(stringshift(v1.vStr(), n))
		if vres.vStr() == nil {
			*vres = errorValue(E_STRSHIFT)
		}
		return
	case V_OCTET:
		vres.vType = V_STR
		if n >= 8 || n <= -8 {
			ch = 0
		} else if n >= 0 {
			ch = uint32(v1.vOctet().get()) << n
		} else {
			ch = uint32(v1.vOctet().get()) >> -n
		}
		vres.setStr(charstring(int(ch)))
		return
	case V_OBJ:
		if !rightshift {
			*vres = objcall(OBJ_SHIFT, v1, v2, NULL_VALUE)
			return
		}
		tmp.setNum(qneg(v2.vNum()))
		tmp.vType = V_NUM
		*vres = objcall(OBJ_SHIFT, v1, &tmp, NULL_VALUE)
		return
	default:
		*vres = errorValue(E_SHIFT_1)
		return
	}
}

// scalevalue: Scale a value by a power of two.
// Result is placed in the indicated location.
func scalevalue(v1 *Value, v2 *Value, vres *Value) {
	n := 0
	vres.vSubtype = V_NOSUBTYPE
	if v1.vType <= 0 {
		vres.vType = v1.vType
		return
	}
	if v2.vType != V_NUM || qisfrac(v2.vNum()) {
		*vres = errorValue(E_SCALE_2)
		return
	}
	if v1.vType != V_OBJ {
		if zge31b(v2.vNum().num) {
			*vres = errorValue(E_SCALE_2)
			return
		}
		n = qtoi(v2.vNum())
	}
	vres.vType = v1.vType
	switch v1.vType {
	case V_NUM:
		vres.setNum(qscale(v1.vNum(), n))
		return
	case V_COM:
		vres.setCom(cScale(v1.vCom(), n))
		return
	case V_MAT:
		vres.setMat(matscale(v1.vMat(), n))
		return
	case V_OBJ:
		*vres = objcall(OBJ_SCALE, v1, v2, NULL_VALUE)
		return
	default:
		*vres = errorValue(E_SCALE_1)
		return
	}
}

// powvalue: Raise a value to an power.
// Result is placed in the indicated location.
func powvalue(v1 *Value, v2 *Value, vres *Value) {
	var c *Complex
	if v1.vType == V_OBJ || v2.vType == V_OBJ {
		*vres = objcall(OBJ_POW, v1, v2, NULL_VALUE)
		return
	}
	vres.vType = v1.vType
	vres.vSubtype = V_NOSUBTYPE
	if v1.vType <= 0 && v1.vType != -E_DIVBYZERO {
		return
	}
	if v2.vType <= 0 {
		vres.vType = v2.vType
		return
	}
	realV2 := v2.vNum()
	switch v2.vType {
	case V_NUM:
		if v1.vType == -E_DIVBYZERO {
			if qisneg(realV2) {
				vres.vType = V_NUM
				vres.setNum(qzero)
			} else {
				vres.vType = -E_DIVBYZERO
			}
			break
		}
		switch v1.vType {
		case V_NUM:
			if qiszero(v1.vNum()) {
				if qisneg(realV2) {
					*vres = errorValue(E_DIVBYZERO)
					break
				}
				vres.vType = V_NUM
				if qiszero(v2.vNum()) {
					vres.setNum(qone)
				} else {
					vres.setNum(qzero)
				}
			} else if qisint(realV2) {
				vres.setNum(qpowi(v1.vNum(), realV2))
			} else {
				vres.vType = V_NUM
				vres.setNum(qzero)
				powervalue(v1, v2, nil, vres)
			}
		case V_COM:
			if qisint(realV2) {
				vres.setCom(cPowi(v1.vCom(), realV2))
			} else {
				vres.vType = V_NUM
				vres.setNum(qzero)
				powervalue(v1, v2, nil, vres)
			}
			if vres.vType == V_COM {
				c = vres.vCom()
				if !cisreal(c) {
					break
				}
				vres.setNum(c.real)
				vres.vType = V_NUM
			}
		case V_MAT:
			vres.setMat(matpowi(v1.vMat(), realV2))
		default:
			*vres = errorValue(E_POWI_1)
		}
	case V_COM:
		if v1.vType == -E_DIVBYZERO {
			if cisreal(v2.vCom()) && qisneg(realV2) {
				vres.vType = V_NUM
				vres.setNum(qzero)
			} else {
				vres.vType = -E_DIVBYZERO
			}
			break
		}
		switch v1.vType {
		case V_NUM:
			if qiszero(v1.vNum()) {
				if cisreal(v2.vCom()) && qisneg(realV2) {
					*vres = errorValue(E_DIVBYZERO)
					break
				}
				vres.vType = V_NUM
				vres.setNum(qzero)
			}
			if cisreal(v2.vCom()) && qisint(realV2) {
				vres.setNum(qpowi(v1.vNum(), realV2))
			} else {
				vres.vType = V_NUM
				vres.setNum(qzero)
				powervalue(v1, v2, nil, vres)
			}
			if vres.vType == V_COM {
				c = vres.vCom()
				if !cisreal(c) {
					break
				}
				vres.setNum(c.real)
				vres.vType = V_NUM
			}
		case V_COM:
			if cisreal(v2.vCom()) && qisint(realV2) {
				vres.setCom(cPowi(v1.vCom(), realV2))
			} else {
				vres.vType = V_NUM
				vres.setNum(qzero)
				powervalue(v1, v2, nil, vres)
			}
			if vres.vType == V_COM {
				c = vres.vCom()
				if !cisreal(c) {
					break
				}
				vres.setNum(c.real)
				vres.vType = V_NUM
			}
		default:
			*vres = errorValue(E_POWI_1)
		}
	default:
		*vres = errorValue(E_POWI_2)
	}
	return
}

// powervalue: Raise one value to another value's power, within the specified error.
// Result is placed in the indicated location.  If v3 is NULL, the
// value conf->epsilon is used.
func powervalue(v1 *Value, v2 *Value, v3 *Value, vres *Value) {
	var epsilon *Number
	var ctmp1 Complex
	var ctmp2 Complex
	var c *Complex = nil
	vres.vSubtype = V_NOSUBTYPE
	if v1.vType <= 0 {
		vres.vType = v1.vType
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
	if v3 == nil {
		epsilon = conf.epsilon
	} else {
		if v3.vType != V_NUM || qiszero(v3.vNum()) {
			*vres = errorValue(E_POWER_3)
			return
		}
		epsilon = v3.vNum()
	}
	if qiszero(epsilon) {
		*vres = errorValue(E_POWER_3)
		return
	}
	var twovalAsUint uint32
	twovalAsUint = TWOVAL_AS_UINT(v1.vType, v2.vType)
	switch twovalAsUint {
	case TWOVAL(V_NUM, V_NUM):
		if qisneg(v1.vNum()) {
			ctmp1.real = v1.vNum()
			ctmp1.imag = qzero
			ctmp2.real = v2.vNum()
			ctmp2.imag = qzero
			c = cPower(&ctmp1, &ctmp2, epsilon)
			break
		}
		vres.setNum(qpower(v1.vNum(), v2.vNum(), epsilon))
		vres.vType = V_NUM
		if vres.vNum() == nil {
			*vres = errorValue(E_POWER_4)
		}
		return
	case TWOVAL(V_NUM, V_COM):
		ctmp1.real = v1.vNum()
		ctmp1.imag = qzero
		c = cPower(&ctmp1, v2.vCom(), epsilon)
	case TWOVAL(V_COM, V_NUM):
		ctmp2.real = v2.vNum()
		ctmp2.imag = qzero
		c = cPower(v1.vCom(), &ctmp2, epsilon)
	case TWOVAL(V_COM, V_COM):
		c = cPower(v1.vCom(), v2.vCom(), epsilon)
	default:
		*vres = errorValue(E_POWER_1)
		return
	}
	if c == nil {
		*vres = errorValue(E_POWER_4)
		return
	}
	vres.vType = V_COM
	vres.setCom(c)
	if cisreal(c) {
		vres.setNum(c.real)
		vres.vType = V_NUM
	}
}

// divvalue: Divide one arbitrary value by another one.
// Result is placed in the indicated location.
func divvalue(v1 *Value, v2 *Value, vres *Value) {
	var c *Complex
	var ctmp Complex
	var q *Number
	var tmpval Value
	vres.vType = v1.vType
	vres.vSubtype = V_NOSUBTYPE
	if v1.vType <= 0 {
		return
	}
	if v2.vType <= 0 {
		if testvalue(v1) && v2.vType == -E_DIVBYZERO {
			vres.vType = V_NUM
			vres.setNum(qzero)
		} else {
			vres.vType = v2.vType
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
	vres.vType = v1.vType
	var twovalAsUint uint32
	twovalAsUint = TWOVAL_AS_UINT(v1.vType, v2.vType)
	switch twovalAsUint {
	case TWOVAL(V_NUM, V_NUM):
		vres.setNum(qqdiv(v1.vNum(), v2.vNum()))
		return
	case TWOVAL(V_COM, V_NUM):
		vres.setCom(cDivq(v1.vCom(), v2.vNum()))
		return
	case TWOVAL(V_NUM, V_COM):
		if qiszero(v1.vNum()) {
			vres.setNum(qzero)
			return
		}
		ctmp.real = v1.vNum()
		ctmp.imag = qzero
		vres.setCom(cDiv(&ctmp, v2.vCom()))
		vres.vType = V_COM
		return
	case TWOVAL(V_COM, V_COM):
		vres.setCom(cDiv(v1.vCom(), v2.vCom()))
		c = vres.vCom()
		if cisreal(c) {
			vres.setNum(c.real)
			vres.vType = V_NUM
		}
		return
	case TWOVAL(V_MAT, V_NUM), TWOVAL(V_MAT, V_COM):
		invertvalue(v2, &tmpval)
		vres.setMat(matmulval(v1.vMat(), &tmpval))
		freevalue(&tmpval)
		return
	case TWOVAL(V_STR, V_NUM):
		q = qinv(v2.vNum())
		vres.setStr(stringmul(q, v1.vStr()))
		if vres.vStr() == nil {
			*vres = errorValue(E_DIV)
		}
		return
	default:
		if v1.vType != V_OBJ && v2.vType != V_OBJ {
			*vres = errorValue(E_DIV)
			return
		}
		*vres = objcall(OBJ_DIV, v1, v2, NULL_VALUE)
		return
	}
}

// quovalue: Divide one arbitrary value by another one keeping only the integer part.
// Result is placed in the indicated location.
func quovalue(v1 *Value, v2 *Value, v3 *Value, vres *Value) {
	var c *Complex
	var q1 *Number
	var q2 *Number
	vres.vType = v1.vType
	vres.vSubtype = V_NOSUBTYPE
	if v1.vType <= 0 {
		return
	}
	if v1.vType == V_MAT {
		vres.setMat(matquoval(v1.vMat(), v2, v3))
		return
	}
	if v1.vType == V_LIST {
		vres.setList(listquo(v1.vList(), v2, v3))
		return
	}
	if v1.vType == V_OBJ || v2.vType == V_OBJ {
		*vres = objcall(OBJ_QUO, v1, v2, v3)
		return
	}
	if v2.vType <= 0 {
		vres.vType = v2.vType
		return
	}
	if v2.vType != V_NUM {
		*vres = errorValue(E_QUO_2)
		return
	}
	rnd := 0
	switch v3.vType {
	case V_NUM:
		if qisfrac(v3.vNum()) {
			*vres = errorValue(E_QUO_3)
			return
		}
		rnd = qtoi(v3.vNum())
	case V_NULL:
		rnd = conf.quo
	default:
		*vres = errorValue(E_QUO_3)
		return
	}
	switch v1.vType {
	case V_NUM:
		vres.setNum(qquo(v1.vNum(), v2.vNum(), rnd))
		return
	case V_COM:
		q1 = qquo(v1.vCom().real, v2.vNum(), rnd)
		q2 = qquo(v1.vCom().imag, v2.vNum(), rnd)
		if qiszero(q2) {
			vres.vType = V_NUM
			vres.setNum(q1)
			return
		}
		c = comalloc()
		c.real = q1
		c.imag = q2
		vres.setCom(c)
		return
	default:
		*vres = errorValue(E_QUO_1)
		return
	}
}

// modvalue: Divide one arbitrary value by another one keeping only the remainder.
// Result is placed in the indicated location.
func modvalue(v1 *Value, v2 *Value, v3 *Value, vres *Value) {
	var c *Complex
	var q1 *Number
	var q2 *Number
	vres.vType = v1.vType
	vres.vSubtype = V_NOSUBTYPE
	if v1.vType <= 0 {
		return
	}
	if v1.vType == V_MAT {
		vres.setMat(matmodval(v1.vMat(), v2, v3))
		return
	}
	if v1.vType == V_LIST {
		vres.setList(listmod(v1.vList(), v2, v3))
		return
	}
	if v1.vType == V_OBJ || v2.vType == V_OBJ {
		*vres = objcall(OBJ_MOD, v1, v2, v3)
		return
	}
	if v2.vType <= 0 {
		vres.vType = v2.vType
		return
	}
	if v2.vType != V_NUM {
		*vres = errorValue(E_MOD_2)
		return
	}
	rnd := 0
	switch v3.vType {
	case V_NUM:
		if qisfrac(v3.vNum()) {
			*vres = errorValue(E_MOD_3)
			return
		}
		rnd = qtoi(v3.vNum())
	case V_NULL:
		rnd = conf.mod
	default:
		*vres = errorValue(E_MOD_3)
		return
	}
	switch v1.vType {
	case V_NUM:
		vres.setNum(qmod(v1.vNum(), v2.vNum(), rnd))
		return
	case V_COM:
		q1 = qmod(v1.vCom().real, v2.vNum(), rnd)
		q2 = qmod(v1.vCom().imag, v2.vNum(), rnd)
		if qiszero(q2) {
			vres.vType = V_NUM
			vres.setNum(q1)
			return
		}
		c = comalloc()
		c.real = q1
		c.imag = q2
		vres.setCom(c)
		return
	default:
		*vres = errorValue(E_MOD_1)
		return
	}
}

// testvalue: Test an arbitrary value to see if it is equal to "zero".
// The definition of zero varies depending on the value type.  For example,
// the null string is "zero", and a matrix with zero values is "zero".
// Returns true if value is not equal to zero.
func testvalue(vp *Value) bool {
	var val Value
	var ep *ListElem
	var i int
	switch vp.vType {
	case V_NUM:
		return !qiszero(vp.vNum())
	case V_COM:
		return !ciszero(vp.vCom())
	case V_STR:
		return stringtest(vp.vStr())
	case V_MAT:
		return mattest(vp.vMat())
	case V_LIST:
		for ep = vp.vList().lFirst; ep != nil; ep = ep.eNext {
			if testvalue(&ep.eValue) {
				return true
			}
		}
		return false
	case V_ASSOC:
		return vp.vAssoc().aCount != 0
	case V_FILE:
		return validid(vp.vFile())
	case V_NULL:
	case V_OBJ:
		val = objcall(OBJ_TEST, vp, NULL_VALUE, NULL_VALUE)
		return val.vInt() != 0
	case V_BLOCK:
		for i = 0; i < vp.vBlock().datalen; i++ {
			if vp.vBlock().data[i] != 0 {
				return true
			}
		}
		return false
	case V_OCTET:
		return vp.vOctet().get() != 0
	case V_NBLOCK:
		if vp.vNblock().blk.data == nil {
			return false
		}
		for i = 0; i < vp.vNblock().blk.datalen; i++ {
			if vp.vNblock().blk.data[i] != 0 {
				return true
			}
		}
		return false
	default:
		return true
	}
	return false
}

// comparevalue: Compare two values for equality.
// Returns true if the two values differ.
func comparevalue(v1 *Value, v2 *Value) bool {
	r := b2i(false)
	if v1.vType == V_OBJ || v2.vType == V_OBJ {
		val := objcall(OBJ_CMP, v1, v2, NULL_VALUE)
		return val.vInt() != 0
	}
	if v1 == v2 {
		return false
	}
	if v1.vType == V_OCTET {
		if v2.vType == V_OCTET {
			return v1.vOctet().get() != v2.vOctet().get()
		}
		if v2.vType == V_STR {
			return v1.vOctet().get() != uint8(v2.vStr().at(0)) || uint64(len(v2.vStr().sStr)) != 1
		}
		if v2.vType != V_NUM || qisfrac(v2.vNum()) || qisneg(v2.vNum()) || zhalves(v2.vNum().num) > 1 {
			return true
		}
		return zword(v2.vNum().num, 0) != uint32(v1.vOctet().get())
	}
	if v2.vType == V_OCTET {
		return comparevalue(v2, v1)
	}
	if v1.vType != v2.vType {
		return true
	}
	if v1.vType <= 0 {
		return false
	}
	switch v1.vType {
	case V_NUM:
		r = b2i(qcmp(v1.vNum(), v2.vNum()))
	case V_COM:
		r = b2i(cCmp(v1.vCom(), v2.vCom()))
	case V_STR:
		r = b2i(stringcmp(v1.vStr(), v2.vStr()))
	case V_MAT:
		r = b2i(matcmp(v1.vMat(), v2.vMat()))
	case V_LIST:
		r = b2i(listcmp(v1.vList(), v2.vList()))
	case V_ASSOC:
		r = b2i(assoccmp(v1.vAssoc(), v2.vAssoc()))
	case V_FILE:
		r = b2i(v1.vFile() != v2.vFile())
	case V_RAND:
		r = b2i(randcmp(v1.vRand(), v2.vRand()))
	case V_RANDOM:
		r = b2i(randomcmp(v1.vRandom(), v2.vRandom()))
	case V_CONFIG:
		r = b2i(configCmp(v1.vConfig(), v2.vConfig()))
	case V_HASH:
		r = hashCmp(v1.vHash(), v2.vHash())
	case V_BLOCK:
		r = blkCmp(v1.vBlock(), v2.vBlock())
	case V_OCTET:
		r = b2i(v1.vOctet() != v2.vOctet())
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
	default:
		mathError("Illegal values for comparevalue")
	}
	return r != 0
}

func acceptvalue(v1 *Value, v2 *Value) bool {
	index := adduserfunc("accept")
	fp := findfunc(index)
	if fp != nil {
		sp++
		stk(0).vType = V_ADDR
		stk(0).vSubtype = V_NOSUBTYPE
		stk(0).setAddr(v1)
		sp++
		stk(0).vType = V_ADDR
		stk(0).vSubtype = V_NOSUBTYPE
		stk(0).setAddr(v2)
		calculate(fp, 2)
		ret := testvalue(stk(0))
		sp--
		return ret
	}
	return !comparevalue(v1, v2)
}

func precvalue(v1 *Value, v2 *Value) bool {
	var val Value
	r := 0
	index := adduserfunc("precedes")
	fp := findfunc(index)
	if fp != nil {
		sp++
		stk(0).vType = V_ADDR
		stk(0).vSubtype = V_NOSUBTYPE
		stk(0).setAddr(v1)
		sp++
		stk(0).vType = V_ADDR
		stk(0).vSubtype = V_NOSUBTYPE
		stk(0).setAddr(v2)
		calculate(fp, 2)
		ret := testvalue(stk(0))
		sp--
		return ret
	}
	relvalue(v1, v2, &val)
	if (val.vType == V_NUM && qisneg(val.vNum())) || (val.vType == V_COM && qisneg(val.vCom().imag)) {
		r = 1
	}
	if val.vType == V_NULL {
		r = b2i(v1.vType < v2.vType)
	}
	freevalue(&val)
	return r != 0
}

func signval(r int) Value {
	var val Value
	val.vType = V_NUM
	val.vSubtype = V_NOSUBTYPE
	if r > 0 {
		val.setNum(qone)
	} else if r < 0 {
		val.setNum(qnegone)
	} else {
		val.setNum(qzero)
	}
	return val
}

// relvalue: Compare two values for their relative values.
// Result is placed in the indicated location.
func relvalue(v1 *Value, v2 *Value, vres *Value) {
	var q *Number
	r := 0
	i := 0
	vres.vSubtype = V_NOSUBTYPE
	vres.vType = V_NULL
	if v1.vType == V_OBJ || v2.vType == V_OBJ {
		*vres = objcall(OBJ_REL, v1, v2, NULL_VALUE)
		return
	}
	switch v1.vType {
	case V_NUM:
		switch v2.vType {
		case V_NUM:
			r = qrel(v1.vNum(), v2.vNum())
		case V_OCTET:
			q = itoq(int(v2.vOctet().get()))
			r = qrel(v1.vNum(), q)
		case V_COM:
			r = qrel(v1.vNum(), v2.vCom().real)
			i = qrel(qzero, v2.vCom().imag)
		default:
			return
		}
	case V_COM:
		switch v2.vType {
		case V_NUM:
			r = qrel(v1.vCom().real, v2.vNum())
			i = qrel(v1.vCom().imag, qzero)
		case V_COM:
			r = qrel(v1.vCom().real, v2.vCom().real)
			i = qrel(v1.vCom().imag, v2.vCom().imag)
		case V_OCTET:
			q = itoq(int(v2.vOctet().get()))
			r = qrel(v1.vCom().real, q)
			i = qrel(v1.vCom().imag, qzero)
		default:
			return
		}
	case V_STR:
		switch v2.vType {
		case V_STR:
			r = stringrel(v1.vStr(), v2.vStr())
		case V_OCTET:
			r = int(uint8(v1.vStr().at(0)) - v2.vOctet().get())
			if r == 0 {
				if uint64(len(v1.vStr().sStr)) == 0 {
					r = -1
				} else {
					r = b2i(uint64(len(v1.vStr().sStr)) > 1)
				}
			}
		default:
			return
		}
	case V_OCTET:
		switch v2.vType {
		case V_NUM:
			q = itoq(int(v1.vOctet().get()))
			r = qrel(q, v2.vNum())
		case V_COM:
			q = itoq(int(v1.vOctet().get()))
			r = qrel(q, v2.vCom().real)
			i = qrel(qzero, v2.vCom().imag)
		case V_OCTET:
			r = int(v1.vOctet().get() - v2.vOctet().get())
		case V_STR:
			r = int(v1.vOctet().get() - uint8(v2.vStr().at(0)))
			if r == 0 {
				if uint64(len(v2.vStr().sStr)) == 0 {
					r = 1
				} else {
					r = -b2i((uint64(len(v2.vStr().sStr)) > 1))
				}
			}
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
	vres.vType = V_NUM
	*vres = signval(r)
	if i == 0 {
		return
	}
	c := comalloc()
	c.real = vres.vNum()
	*vres = signval(i)
	c.imag = vres.vNum()
	vres.vType = V_COM
	vres.setCom(c)
	return
}

// sgnvalue: Find a value representing sign or signs in a value
// Result is placed in the indicated location.
func sgnvalue(vp *Value, vres *Value) {
	var c *Complex
	vres.vType = vp.vType
	switch vp.vType {
	case V_NUM:
		vres.setNum(qsign(vp.vNum()))
		vres.vSubtype = vp.vSubtype
		return
	case V_COM:
		c = comalloc()
		c.real = qsign(vp.vCom().real)
		c.imag = qsign(vp.vCom().imag)
		vres.setCom(c)
		vres.vType = V_COM
		vres.vSubtype = V_NOSUBTYPE
		return
	case V_OCTET:
		vres.vType = V_NUM
		vres.vSubtype = V_NOSUBTYPE
		vres.setNum(itoq(b2i(vp.vOctet().get() != 0)))
		return
	case V_OBJ:
		*vres = objcall(OBJ_SGN, vp, NULL_VALUE, NULL_VALUE)
		return
	default:
		if vp.vType > 0 {
			*vres = errorValue(E_SGN)
		}
		return
	}
}

func userfunc(fname string, vp *Value) int {
	fp := findfunc(adduserfunc(fname))
	if fp == nil {
		return 0
	}
	sp++
	stk(0).setAddr(vp)
	stk(0).vType = V_ADDR
	stk(0).vSubtype = V_NOSUBTYPE
	calculate(fp, 1)
	sp--
	return 1
}

// printvalue: Print the value of a descriptor in one of several formats.
// If flags contains PRINT_SHORT, then elements of arrays and lists
// will not be printed.  If flags contains PRINT_UNAMBIG, then quotes
// are placed around strings and the null value is explicitly printed.
func printvalue(vp *Value, flags int) {
	var qtemp *Number
	typ := vp.vType
	if typ < 0 {
		if userfunc("error_print", vp) != 0 {
			return
		}
		errsym := errnum2Errsym(-typ)
		if errsym == "" {
			if -typ >= E__BASE {
				mathFmt("Error %d", -typ)
			} else {
				mathFmt("System error %d", -typ)
			}
		} else {
			if -typ >= E__BASE {
				mathFmt("Error %s", errsym)
			} else {
				mathFmt("System error %s", errsym)
			}
		}
		return
	}
	switch typ {
	case V_NUM:
		qprintnum(vp.vNum(), MODE_DEFAULT, conf.outdigits)
		if conf.traceflags&TRACE_LINKS != 0 {
			mathFmt("#%d", 1)
		}
	case V_COM:
		comprint(vp.vCom())
		if conf.traceflags&TRACE_LINKS != 0 {
			mathFmt("##%d", 1)
		}
	case V_STR:
		if flags&PRINT_UNAMBIG != 0 {
			mathChr('"')
		}
		mathStr(vp.vStr().text())
		if flags&PRINT_UNAMBIG != 0 {
			mathChr('"')
		}
	case V_NULL:
		if flags&PRINT_UNAMBIG != 0 {
			mathStr("NULL")
		}
	case V_OBJ:
		objcall(OBJ_PRINT, vp, NULL_VALUE, NULL_VALUE)
	case V_LIST:
		if userfunc("list_print", vp) == 0 {
			listprint(vp.vList(), tern(flags&PRINT_SHORT != 0, 0, conf.maxprint))
		}
	case V_ASSOC:
		assocprint(vp.vAssoc(), tern(flags&PRINT_SHORT != 0, 0, conf.maxprint))
	case V_MAT:
		if userfunc("mat_print", vp) == 0 {
			matprint(vp.vMat(), tern(flags&PRINT_SHORT != 0, 0, conf.maxprint))
		}
	case V_FILE:
		if userfunc("file_print", vp) == 0 {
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
		if userfunc("blk_print", vp) == 0 {
			blkPrint(vp.vBlock())
		}
	case V_OCTET:
		if userfunc("octet_print", vp) != 0 {
			break
		}
		qtemp = itoq(int(vp.vOctet().get()))
		qprintnum(qtemp, MODE_DEFAULT, conf.outdigits)
	case V_OPTR:
		mathFmt("o-ptr: %p", vp.vOctet().ptr())
	case V_VPTR:
		mathFmt("v-ptr: %p", vp.vAddr())
	case V_SPTR:
		mathFmt("s_ptr: %p", vp.vStr())
	case V_NPTR:
		mathFmt("n_ptr: %p", vp.vNum())
	case V_NBLOCK:
		if userfunc("nblk_print", vp) == 0 {
			nblockPrint(vp.vNblock())
		}
	default:
		mathError("Printing unrecognized type of value")
	}
}

// printestr: Print an exact text representation of a value
func printestr(vp *Value) {
	var ep *ListElem
	var mp *Matrix
	var op *Object
	var bp *Block
	var mode int
	var i int
	var table []Value
	var minv int
	var maxv int
	if vp.vType < 0 {
		mathFmt("error(%d)", -vp.vType)
		return
	}
	switch vp.vType {
	case V_NULL:
		mathStr("\"\"")
		return
	case V_STR:
		mathChr('"')
		strprint(vp.vStr())
		mathChr('"')
		return
	case V_NUM:
		qprintnum(vp.vNum(), MODE_FRAC, conf.outdigits)
		return
	case V_COM:
		mode = mathSetmode(MODE_FRAC)
		comprint(vp.vCom())
		mathSetmode(mode)
		return
	case V_LIST:
		mathStr("list(")
		ep = vp.vList().lFirst
		if ep != nil {
			printestr(&ep.eValue)
			for {
				ep = ep.eNext
				if !(ep != nil) {
					break
				}
				mathChr(',')
				printestr(&ep.eValue)
			}
		}
		mathChr(')')
		return
	case V_MAT:
		mp = vp.vMat()
		if mp.mDim == 0 {
			mathStr("(mat[])")
		} else {
			mathStr("mat[")
			for i = 0; i < mp.mDim; i++ {
				minv = mp.mMin[i]
				maxv = mp.mMax[i]
				if i > 0 {
					mathChr(',')
				}
				if minv != 0 {
					mathFmt("%d:%d", minv, maxv)
				} else {
					mathFmt("%d", maxv+1)
				}
			}
			mathChr(']')
		}
		table = mp.mTable[:mp.mSize]
	case V_OBJ:
		op = vp.vObj()
		mathFmt("obj %s", objtypename(op.oActions.oaIndex))
		table = op.oTable[:op.oActions.oaCount]
	case V_BLOCK, V_NBLOCK:
		mathStr("blk(")
		if vp.vType == V_BLOCK {
			bp = vp.vBlock()
		} else {
			mathFmt("\"%s\",", vp.vNblock().name)
			bp = vp.vNblock().blk
		}
		i = bp.datalen
		mathFmt("%d,%d)", i, bp.blkchunk)
		if i > 0 {
			mathStr("={")
			for j, c := range bp.data[:i] {
				if j > 0 {
					mathChr(',')
				}
				mathFmt("%d", c)
			}
			mathChr('}')
		}
		return
	default:
		mathStr("\"???\"")
		return
	}
	if len(table) > 0 {
		mathStr("={")
		for j := range table {
			if j > 0 {
				mathChr(',')
			}
			printestr(&table[j])
		}
		mathChr('}')
	}
}

// configPrint: print a configuration value
//
// given:
//
//	cfg             what to print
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

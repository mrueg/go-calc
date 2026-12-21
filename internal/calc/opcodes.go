package calc

// initstack: Initialize the stack.

// oNop: The various opcodes
func oNop(fp *Func) {

}

func oLocaladdr(fp *Func, locals []Value, index int) {
	if uint64(index) >= uint64(fp.fLocalcount) {
		mathError("Bad local variable index")
	}
	lv := &locals[index]
	sp++
	stk(0).setAddr(lv)
	stk(0).vType = V_ADDR
	stk(0).vSubtype = V_NOSUBTYPE
}

func oGlobaladdr(fp *Func, gp *Global) {
	if gp == nil {
		mathError("Global variable \"%s\" not initialized", gp.gName)
	}
	sp++
	stk(0).setAddr(&gp.gValue)
	stk(0).vType = V_ADDR
	stk(0).vSubtype = V_NOSUBTYPE
}

func oParamaddr(fp *Func, argcount int, args []Value, index int) {
	if index >= argcount {
		mathError("Bad parameter index")
	}
	av := &args[index]
	sp++
	if av.vType == V_OCTET || av.vType == V_ADDR {
		*stk(0) = *av
		return
	}
	stk(0).setAddr(av)
	stk(0).vType = V_ADDR
}

func oLocalvalue(fp *Func, locals []Value, index int) {
	if uint64(index) >= uint64(fp.fLocalcount) {
		mathError("Bad local variable index")
	}
	lv := &locals[index]
	sp++
	copyvalue(lv, stk(0))
}

func oGlobalvalue(fp *Func, gp *Global) {
	if gp == nil {
		mathError("Global variable not defined")
	}
	sp++
	copyvalue(&gp.gValue, stk(0))
}

func oParamvalue(fp *Func, argcount int, args []Value, index int) {
	if index >= argcount {
		mathError("Bad parameter index")
	}
	av := &args[index]
	if av.vType == V_ADDR {
		av = av.vAddr()
	}
	sp++
	copyvalue(av, stk(0))
}

func oArgvalue(fp *Func, argcount int, args []Value) {
	vp := stk(0)
	if vp.vType == V_ADDR {
		vp = vp.vAddr()
	}
	if vp.vType != V_NUM || qisneg(vp.vNum()) || qisfrac(vp.vNum()) {
		mathError("Illegal argument for arg function")
	}
	if qiszero(vp.vNum()) {
		stk(0).setNum(itoq(argcount))
		stk(0).vType = V_NUM
		stk(0).vSubtype = V_NOSUBTYPE
		return
	}
	index := qtoi(vp.vNum()) - 1
	sp--
	oParamaddr(fp, argcount, args, index)
}

func oNumber(fp *Func, arg int) {
	q := constvalue(arg)
	if q == nil {
		mathError("Numeric constant value not found")
	}
	sp++
	stk(0).setNum(q)
	stk(0).vType = V_NUM
	stk(0).vSubtype = V_NOSUBTYPE
}

func oImaginary(fp *Func, arg int) {
	q := constvalue(arg)
	if q == nil {
		mathError("Numeric constant value not found")
	}
	sp++
	stk(0).vSubtype = V_NOSUBTYPE
	if qiszero(q) {
		stk(0).setNum(q)
		stk(0).vType = V_NUM
		return
	}
	c := comalloc()
	c.imag = q
	stk(0).setCom(c)
	stk(0).vType = V_COM
}

func oString(fp *Func, arg int) {
	sp++
	stk(0).setStr(findstring(arg))
	stk(0).vType = V_STR
	stk(0).vSubtype = V_NOSUBTYPE
}

func oUndef(fp *Func) {
	sp++
	stk(0).vType = V_NULL
	stk(0).vSubtype = V_NOSUBTYPE
}

func oMatcreate(fp *Func, dim int) {
	var minv [MAXDIM]int
	var maxv [MAXDIM]int
	var i int
	if dim < 0 || dim > MAXDIM {
		mathError("Bad dimension %d for matrix", dim)
	}
	size := 1
	for i = dim - 1; i >= 0; i-- {
		v1 := stk(-1)
		v2 := stk(0)
		if v1.vType == V_ADDR {
			v1 = v1.vAddr()
		}
		if v2.vType == V_ADDR {
			v2 = v2.vAddr()
		}
		if v1.vType != V_NUM || v2.vType != V_NUM {
			mathError("Non-numeric bounds for matrix")
		}
		num1 := v1.vNum()
		num2 := v2.vNum()
		if qisfrac(num1) || qisfrac(num2) {
			mathError("Non-integral bounds for matrix")
		}
		if zge31b(num1.num) || zge31b(num2.num) {
			mathError("Very large bounds for matrix")
		}
		minv[i] = qtoi(num1)
		maxv[i] = qtoi(num2)
		if minv[i] > maxv[i] {
			tmp := minv[i]
			minv[i] = maxv[i]
			maxv[i] = tmp
		}
		size *= (maxv[i] - minv[i]) + 1
		if size > 10000000 {
			mathError("Very large size for matrix")
		}
		sp--
		sp--
	}
	mp := matalloc(size)
	mp.mDim = dim
	for i = 0; i < dim; i++ {
		mp.mMin[i] = minv[i]
		mp.mMax[i] = maxv[i]
	}
	sp++
	stk(0).vType = V_MAT
	stk(0).vSubtype = V_NOSUBTYPE
	stk(0).setMat(mp)
}

func oEleminit(fp *Func, index int) {
	var oldvp *Value
	var tmp Value
	var ptr []byte
	var blk *Block
	vp := stk(-1)
	if vp.vType == V_ADDR {
		vp = vp.vAddr()
	}
	if vp.vType < 0 {
		sp--
		errorValue(E_INIT_01)
		return
	}
	if vp.vSubtype&V_NOCOPYTO != 0 {
		sp--
		errorValue(E_INIT_02)
		return
	}
	switch vp.vType {
	case V_MAT:
		if index < 0 || index >= vp.vMat().mSize {
			sp--
			errorValue(E_INIT_03)
			return
		}
		oldvp = &vp.vMat().mTable[index]
	case V_OBJ:
		if index < 0 || index >= vp.vObj().oActions.oaCount {
			sp--
			errorValue(E_INIT_03)
			return
		}
		oldvp = &vp.vObj().oTable[index]
	case V_LIST:
		oldvp = listfindex(vp.vList(), index)
		if oldvp == nil {
			sp--
			errorValue(E_INIT_03)
			return
		}
	case V_STR:
		if index < 0 || uint64(index) >= uint64(len(vp.vStr().sStr)) {
			sp--
			errorValue(E_INIT_03)
			return
		}
		ptr = vp.vStr().sStr[index : index+1]
		vp = stk(0)
		if vp.vType == V_ADDR {
			vp = vp.vAddr()
		}
		copy2octet(vp, ptr)
		sp--
		return
	case V_NBLOCK, V_BLOCK:
		if vp.vType == V_NBLOCK {
			blk = vp.vNblock().blk
			if blk.data == nil {
				sp--
				errorValue(E_INIT_04)
				return
			}
		} else {
			blk = vp.vBlock()
		}
		if index >= blk.maxsize {
			sp--
			errorValue(E_INIT_03)
			return
		}
		ptr = blk.data[index : index+1]
		vp = stk(0)
		if vp.vType == V_ADDR {
			vp = vp.vAddr()
		}
		copy2octet(vp, ptr)
		if index >= blk.datalen {
			blk.datalen = index + 1
		}
		sp--
		return
	default:
		sp--
		errorValue(E_INIT_05)
		return
	}
	vp = popv()
	subtype := uint16(oldvp.vSubtype)
	if subtype&V_NOASSIGNTO != 0 {
		freevalue(vp)
		errorValue(E_INIT_06)
		return
	}
	if vp.vType == V_ADDR {
		vp = vp.vAddr()
		if vp == oldvp {
			return
		}
		copyvalue(vp, &tmp)
	} else {
		tmp = *vp
	}
	if subtype&V_NONEWVALUE != 0 && comparevalue(oldvp, &tmp) {
		freevalue(&tmp)
		errorValue(E_INIT_07)
		return
	}
	if subtype&V_NONEWTYPE != 0 && oldvp.vType != tmp.vType {
		freevalue(&tmp)
		errorValue(E_INIT_08)
		return
	}
	if subtype&V_NOERROR != 0 && tmp.vType < 0 {
		errorValue(E_INIT_09)
		return
	}
	if tmp.vSubtype&(V_NOASSIGNFROM|V_NOCOPYFROM) != 0 {
		freevalue(&tmp)
		errorValue(E_INIT_10)
		return
	}
	tmp.vSubtype |= oldvp.vSubtype
	freevalue(oldvp)
	*oldvp = tmp
}

// oIndexaddr is described as follows.
//
// given:
//
//	fp              function to calculate
//	dim             dimension of matrix
//	writeflag       nonzero if element will be written
func oIndexaddr(fp *Func, dim int, writeflag int) {
	var i int
	var indices [MAXDIM]*Value
	var index int
	var ret Value
	flag := writeflag != 0
	if dim < 0 {
		mathError("Negative dimension for indexing")
	}
	val := stk(-dim)
	if val.vType != V_NBLOCK && val.vType != V_FILE {
		if val.vType != V_ADDR {
			mathError("Non-pointer for indexaddr")
		}
		val = val.vAddr()
	}
	var blk *Block
	blk = nil
	vp := stk(-dim + 1)
	for i = 0; i < dim; i++ {
		if vp.vType == V_ADDR {
			indices[i] = vp.vAddr()
		} else {
			indices[i] = vp
		}
		vp = vinc(vp, 1)
	}
	switch val.vType {
	case V_MAT:
		vp = matindex(val.vMat(), flag, dim, indices[:])
	case V_ASSOC:
		vp = associndex(val.vAssoc(), flag, dim, indices[:])
	case V_NBLOCK, V_BLOCK:
		if val.vType == V_BLOCK {
			blk = val.vBlock()
		} else {
			blk = val.vNblock().blk
		}
		if blk.data == nil {
			mathError("Freed block")
		}
		if dim != 1 {
			mathError("block has only one dimension")
		}
		if indices[0].vType != V_NUM {
			mathError("Non-numeric index for block")
		}
		if qisfrac(indices[0].vNum()) {
			mathError("Non-integral index for block")
		}
		if zge31b(indices[0].vNum().num) || zisneg(indices[0].vNum().num) {
			mathError("Index out of bounds for block")
		}
		index = ztoi(indices[0].vNum().num)
		if index >= blk.maxsize {
			mathError("Index out of bounds for block")
		}
		if index >= blk.datalen {
			blk.datalen = index + 1
		}
		ret.vType = V_OCTET
		ret.vSubtype = val.vSubtype
		ret.setOctet(Octet{blk: blk, i: index})
		sp--
		*stk(0) = ret
		return
	case V_STR:
		if dim != 1 {
			mathError("string has only one dimension")
		}
		if indices[0].vType != V_NUM {
			mathError("Non-numeric index for string")
		}
		if qisfrac(indices[0].vNum()) {
			mathError("Non-integral index for string")
		}
		if zge31b(indices[0].vNum().num) || zisneg(indices[0].vNum().num) {
			mathError("Index out of bounds for string")
		}
		index = ztoi(indices[0].vNum().num)
		if index < 0 || uint64(index) >= uint64(len(val.vStr().sStr)) {
			mathError("Index out of bounds for string")
		}
		ret.vType = V_OCTET
		ret.vSubtype = val.vSubtype
		ret.setOctet(Octet{str: val.vStr(), i: index})
		sp--
		*stk(0) = ret
		return
	case V_LIST:
		if dim != 1 {
			mathError("list has only one dimension")
		}
		if indices[0].vType != V_NUM {
			mathError("Non-numeric index for list")
		}
		if qisfrac(indices[0].vNum()) {
			mathError("Non-integral index for list")
		}
		if zge31b(indices[0].vNum().num) || zisneg(indices[0].vNum().num) {
			mathError("Index out of bounds for list")
		}
		index = ztoi(indices[0].vNum().num)
		vp = listfindex(val.vList(), index)
		if vp == nil {
			mathError("Index out of bounds for list")
		}
	default:
		mathError("Illegal value for indexing")
	}
	for postDec(&dim) > 0 {
		sp--
	}
	stk(0).vType = V_ADDR
	stk(0).setAddr(vp)
}

func oElemaddr(fp *Func, index int) {
	var mp *Matrix
	var op *Object
	var offset int
	vp := stk(0)
	if vp.vType == V_ADDR {
		vp = stk(0).vAddr()
	}
	switch vp.vType {
	case V_MAT:
		mp = vp.vMat()
		if index < 0 || index >= mp.mSize {
			mathError("Non-existent element for matrix")
		}
		vp = &mp.mTable[index]
	case V_OBJ:
		op = vp.vObj()
		offset = objoffset(op, index)
		if offset < 0 {
			mathError("Non-existent element for object")
		}
		vp = &op.oTable[offset]
	case V_LIST:
		vp = listfindex(vp.vList(), index)
		if vp == nil {
			mathError("Index out of bounds for list")
		}
	default:
		mathError("Not initializing matrix, object or list")
	}
	stk(0).vType = V_ADDR
	stk(0).setAddr(vp)
}

func oElemvalue(fp *Func, index int) {
	oElemaddr(fp, index)
	copyvalue(stk(0).vAddr(), stk(0))
}

func oObjcreate(fp *Func, arg int) {
	sp++
	stk(0).vType = V_OBJ
	stk(0).vSubtype = V_NOSUBTYPE
	stk(0).setObj(objalloc(arg))
}

func oAssign(fp *Func) {
	var vp *Value
	var tmp Value
	var octet uint8
	vr := stk(-1)
	if vr.vType == V_OCTET {
		if vr.vSubtype&V_NOCOPYTO != 0 {
			sp--
			*stk(0) = errorValue(E_ASSIGN_1)
			return
		}
		vp = stk(0)
		if vp.vType == V_ADDR {
			vp = vp.vAddr()
		}
		if vp.vSubtype&V_NOCOPYFROM != 0 || vp.vType < 0 {
			sp--
			*stk(0) = errorValue(E_ASSIGN_2)
			return
		}
		octet = copyoctet(vp)
		sp--
		if vr.vSubtype&V_NONEWVALUE != 0 && vr.vOctet().get() != octet {
			*stk(0) = errorValue(E_ASSIGN_3)
			return
		}
		vr.vOctet().set(octet)
		return
	}
	if vr.vType != V_ADDR {
		sp--
		*stk(0) = errorValue(E_ASSIGN_4)
		return
	}
	vr = vr.vAddr()
	subtype := uint16(vr.vSubtype)
	if subtype&V_NOASSIGNTO != 0 {
		sp--
		*stk(0) = errorValue(E_ASSIGN_5)
		return
	}
	vp = stk(0)
	if vr.vType == V_OBJ {
		if vp.vType == V_ADDR {
			vp = vp.vAddr()
		}
		objcall(OBJ_ASSIGN, vr, vp, NULL_VALUE)
		sp--
		return
	}
	sp--
	if vp.vType == V_ADDR {
		vp = vp.vAddr()
		if vp == vr {
			return
		}
		if vp.vSubtype&V_NOASSIGNFROM != 0 {
			*stk(0) = errorValue(E_ASSIGN_6)
			return
		}
		copyvalue(vp, &tmp)
	} else if vp.vType == V_OCTET {
		copyvalue(vp, &tmp)
	} else {
		tmp = *vp
	}
	if subtype&V_NONEWVALUE != 0 && comparevalue(vr, &tmp) {
		freevalue(&tmp)
		*stk(0) = errorValue(E_ASSIGN_7)
		return
	}
	if subtype&V_NONEWTYPE != 0 && vr.vType != tmp.vType {
		freevalue(&tmp)
		*stk(0) = errorValue(E_ASSIGN_8)
		return
	}
	if subtype&V_NOERROR != 0 && tmp.vType < 0 {
		*stk(0) = errorValue(E_ASSIGN_9)
		return
	}
	freevalue(vr)
	*vr = tmp
	vr.vSubtype |= uint32(subtype)
}

func oAssignback(fp *Func) {
	tmp := *stk(-1)
	*stk(-1) = *stk(0)
	*stk(0) = tmp
	oAssign(fp)
}

func oAssignpop(fp *Func) {
	oAssign(fp)
	sp--
}

func oPtr(fp *Func) {
	switch stk(0).vType {
	case V_ADDR:
		stk(0).vType = V_VPTR
	case V_OCTET:
		stk(0).vType = V_OPTR
	case V_STR:
		stk(0).vType = V_SPTR
	case V_NUM:
		stk(0).vType = V_NPTR
	default:
		mathError("Addressing non-addressable type")
	}
}

func oDeref(fp *Func) {
	vp := stk(0)
	if stk(0).vType == V_OCTET {
		stk(0).setNum(itoq(int(vp.vOctet().get())))
		stk(0).vType = V_NUM
		return
	}
	if stk(0).vType == V_OPTR {
		stk(0).vType = V_OCTET
		return
	}
	if stk(0).vType == V_VPTR {
		stk(0).vType = V_ADDR
		return
	}
	if stk(0).vType == V_SPTR {
		stk(0).vType = V_STR
		return
	}
	if stk(0).vType == V_NPTR {
		if isFreed(stk(0).vNum()) {
			stk(0).vType = V_NULL
			return
		}
		stk(0).vType = V_NUM
		return
	}
	if stk(0).vType != V_ADDR {
		*stk(0) = errorValue(E_INVALID_DEREF)
		return
	}
	vp = vp.vAddr()
	switch vp.vType {
	case V_ADDR, V_OCTET:
		*stk(0) = *vp
	case V_OPTR:
		*stk(0) = *vp
		stk(0).vType = V_OCTET
	case V_VPTR:
		*stk(0) = *vp
		stk(0).vType = V_ADDR
	case V_SPTR:
		*stk(0) = *vp
		stk(0).vType = V_STR
	case V_NPTR:
		if isFreed(vp.vNum()) {
			stk(0).vType = V_NULL
			break
		}
		stk(0).vType = V_NUM
		stk(0).setNum(vp.vNum())
	default:
		copyvalue(vp, stk(0))
	}
}

func oSwap(fp *Func) {
	var tmp Value
	v1 := popv()
	v2 := stk(0)
	if v1.vType == V_OCTET && v2.vType == V_OCTET {
		if v1.vOctet() != v2.vOctet() && (v1.vSubtype|v2.vSubtype)&(V_NOCOPYTO|V_NOCOPYFROM) != 0 {
			*stk(0) = errorValue(E_SWAP_1)
			return
		}
		usb := v1.vOctet().get()
		v1.vOctet().set(v2.vOctet().get())
		v2.vOctet().set(usb)
	} else if v1.vType == V_ADDR && v2.vType == V_ADDR {
		v1 = v1.vAddr()
		v2 = v2.vAddr()
		if v1 != v2 && (v1.vSubtype|v2.vSubtype)&(V_NOASSIGNTO|V_NOASSIGNFROM) != 0 {
			*stk(0) = errorValue(E_SWAP_2)
			return
		}
		tmp = *v1
		*v1 = *v2
		*v2 = tmp
	} else {
		*stk(0) = errorValue(E_SWAP_3)
		return
	}
	stk(0).vType = V_NULL
	stk(0).vSubtype = V_NOSUBTYPE
}

func oAdd(fp *Func) {
	var tmp Value
	var w1 Value
	var w2 Value
	v1 := stk(-1)
	v2 := stk(0)
	if v1.vType == V_ADDR {
		v1 = v1.vAddr()
	}
	if v2.vType == V_ADDR {
		v2 = v2.vAddr()
	}
	if v1.vType == V_OCTET {
		w1.vType = V_NUM
		w1.vSubtype = V_NOSUBTYPE
		w1.setNum(itoq(int(v1.vOctet().get())))
		v1 = &w1
	}
	if v2.vType == V_OCTET {
		w2.vType = V_NUM
		w2.vSubtype = V_NOSUBTYPE
		w2.setNum(itoq(int(v2.vOctet().get())))
		v2 = &w2
	}
	addvalue(v1, v2, &tmp)
	sp--
	freevalue(stk(0))
	*stk(0) = tmp
}

func oSub(fp *Func) {
	var tmp Value
	var w1 Value
	var w2 Value
	v1 := stk(-1)
	v2 := stk(0)
	if v1.vType == V_ADDR {
		v1 = v1.vAddr()
	}
	if v2.vType == V_ADDR {
		v2 = v2.vAddr()
	}
	if v1.vType == V_OCTET {
		w1.vType = V_NUM
		w1.vSubtype = V_NOSUBTYPE
		w1.setNum(itoq(int(v1.vOctet().get())))
		v1 = &w1
	}
	if v2.vType == V_OCTET {
		w2.vType = V_NUM
		w2.vSubtype = V_NOSUBTYPE
		w2.setNum(itoq(int(v2.vOctet().get())))
		v2 = &w2
	}
	subvalue(v1, v2, &tmp)
	sp--
	freevalue(stk(0))
	*stk(0) = tmp
}

func oMul(fp *Func) {
	var tmp Value
	var w1 Value
	var w2 Value
	v1 := stk(-1)
	v2 := stk(0)
	if v1.vType == V_ADDR {
		v1 = v1.vAddr()
	}
	if v2.vType == V_ADDR {
		v2 = v2.vAddr()
	}
	if v1.vType == V_OCTET {
		w1.vType = V_NUM
		w1.vSubtype = V_NOSUBTYPE
		w1.setNum(itoq(int(v1.vOctet().get())))
		v1 = &w1
	}
	if v2.vType == V_OCTET {
		w2.vType = V_NUM
		w2.vSubtype = V_NOSUBTYPE
		w2.setNum(itoq(int(v2.vOctet().get())))
		v2 = &w2
	}
	mulvalue(v1, v2, &tmp)
	sp--
	freevalue(stk(0))
	*stk(0) = tmp
}

func oPower(fp *Func) {
	var tmp Value
	v1 := stk(-1)
	v2 := stk(0)
	if v1.vType == V_ADDR {
		v1 = v1.vAddr()
	}
	if v2.vType == V_ADDR {
		v2 = v2.vAddr()
	}
	powvalue(v1, v2, &tmp)
	sp--
	freevalue(stk(0))
	*stk(0) = tmp
}

func oDiv(fp *Func) {
	var tmp Value
	var w1 Value
	var w2 Value
	v1 := stk(-1)
	v2 := stk(0)
	if v1.vType == V_ADDR {
		v1 = v1.vAddr()
	}
	if v2.vType == V_ADDR {
		v2 = v2.vAddr()
	}
	if v1.vType == V_OCTET {
		w1.vType = V_NUM
		w1.vSubtype = V_NOSUBTYPE
		w1.setNum(itoq(int(v1.vOctet().get())))
		v1 = &w1
	}
	if v2.vType == V_OCTET {
		w2.vType = V_NUM
		w2.vSubtype = V_NOSUBTYPE
		w2.setNum(itoq(int(v2.vOctet().get())))
		v2 = &w2
	}
	divvalue(v1, v2, &tmp)
	sp--
	freevalue(stk(0))
	*stk(0) = tmp
}

func oQuo(fp *Func) {
	var tmp Value
	var null Value
	v1 := stk(-1)
	v2 := stk(0)
	if v1.vType == V_ADDR {
		v1 = v1.vAddr()
	}
	if v2.vType == V_ADDR {
		v2 = v2.vAddr()
	}
	null.vType = V_NULL
	null.vSubtype = V_NOSUBTYPE
	quovalue(v1, v2, &null, &tmp)
	sp--
	freevalue(stk(0))
	*stk(0) = tmp
}

func oMod(fp *Func) {
	var tmp Value
	var null Value
	v1 := stk(-1)
	v2 := stk(0)
	if v1.vType == V_ADDR {
		v1 = v1.vAddr()
	}
	if v2.vType == V_ADDR {
		v2 = v2.vAddr()
	}
	null.vType = V_NULL
	null.vSubtype = V_NOSUBTYPE
	modvalue(v1, v2, &null, &tmp)
	sp--
	freevalue(stk(0))
	*stk(0) = tmp
}

func oAnd(fp *Func) {
	var tmp Value
	v1 := stk(-1)
	v2 := stk(0)
	if v1.vType == V_ADDR {
		v1 = v1.vAddr()
	}
	if v2.vType == V_ADDR {
		v2 = v2.vAddr()
	}
	andvalue(v1, v2, &tmp)
	sp--
	freevalue(stk(0))
	*stk(0) = tmp
}

func oOr(fp *Func) {
	var tmp Value
	v1 := stk(-1)
	v2 := stk(0)
	if v1.vType == V_ADDR {
		v1 = v1.vAddr()
	}
	if v2.vType == V_ADDR {
		v2 = v2.vAddr()
	}
	orvalue(v1, v2, &tmp)
	sp--
	freevalue(stk(0))
	*stk(0) = tmp
}

func oXor(fp *Func) {
	var tmp Value
	v1 := stk(-1)
	v2 := stk(0)
	if v1.vType == V_ADDR {
		v1 = v1.vAddr()
	}
	if v2.vType == V_ADDR {
		v2 = v2.vAddr()
	}
	xorvalue(v1, v2, &tmp)
	sp--
	freevalue(stk(0))
	*stk(0) = tmp
}

func oComp(fp *Func) {
	var tmp Value
	vp := stk(0)
	if vp.vType == V_ADDR {
		vp = vp.vAddr()
	}
	compvalue(vp, &tmp)
	freevalue(stk(0))
	*stk(0) = tmp
}

func oNot(fp *Func) {
	r := 0
	vp := stk(0)
	if vp.vType == V_ADDR {
		vp = vp.vAddr()
	}
	if vp.vType == V_OBJ {
		val := objcall(OBJ_NOT, vp, NULL_VALUE, NULL_VALUE)
		freevalue(stk(0))
		*stk(0) = val
		return
	}
	r = b2i(testvalue(vp))
	freevalue(stk(0))
	stk(0).setNum(tern(r != 0, qzero, qone))
	stk(0).vType = V_NUM
	stk(0).vSubtype = V_NOSUBTYPE
}

func oPlus(fp *Func) {
	var tmp Value
	vp := stk(0)
	if vp.vType == V_ADDR {
		vp = vp.vAddr()
	}
	tmp.vType = V_NULL
	tmp.vSubtype = V_NOSUBTYPE
	switch vp.vType {
	case V_OBJ:
		tmp = objcall(OBJ_PLUS, vp, NULL_VALUE, NULL_VALUE)
	case V_LIST:
		addlistitems(vp.vList(), &tmp)
	default:
		return
	}
	freevalue(stk(0))
	*stk(0) = tmp
}

func oNegate(fp *Func) {
	var tmp Value
	vp := stk(0)
	if vp.vType == V_ADDR {
		vp = vp.vAddr()
	}
	if vp.vType == V_NUM {
		q := qneg(vp.vNum())
		stk(0).setNum(q)
		stk(0).vType = V_NUM
		stk(0).vSubtype = V_NOSUBTYPE
		return
	}
	negvalue(vp, &tmp)
	freevalue(stk(0))
	*stk(0) = tmp
}

func oInvert(fp *Func) {
	var tmp Value
	vp := stk(0)
	if vp.vType == V_ADDR {
		vp = vp.vAddr()
	}
	invertvalue(vp, &tmp)
	freevalue(stk(0))
	*stk(0) = tmp
}

func oScale(fp *Func) {
	var tmp Value
	v1 := stk(0)
	v2 := stk(-1)
	if v1.vType == V_ADDR {
		v1 = v1.vAddr()
	}
	if v2.vType == V_ADDR {
		v2 = v2.vAddr()
	}
	scalevalue(v2, v1, &tmp)
	sp--
	freevalue(stk(0))
	*stk(0) = tmp
}

func oInt(fp *Func) {
	var tmp Value
	vp := stk(0)
	if vp.vType == V_ADDR {
		vp = vp.vAddr()
	}
	intvalue(vp, &tmp)
	freevalue(stk(0))
	*stk(0) = tmp
}

func oFrac(fp *Func) {
	var tmp Value
	vp := stk(0)
	if vp.vType == V_ADDR {
		vp = vp.vAddr()
	}
	fracvalue(vp, &tmp)
	freevalue(stk(0))
	*stk(0) = tmp
}

func oAbs(fp *Func) {
	var tmp Value
	v1 := stk(-1)
	v2 := stk(0)
	if v1.vType == V_ADDR {
		v1 = v1.vAddr()
	}
	if v2.vType == V_ADDR {
		v2 = v2.vAddr()
	}
	if v1.vType != V_NUM || v2.vType != V_NUM || !qispos(v2.vNum()) {
		absvalue(v1, v2, &tmp)
		sp--
		freevalue(stk(0))
		*stk(0) = tmp
		return
	}
	sp--
	if stk(0).vType == V_NUM && !qisneg(v1.vNum()) {
		return
	}
	q := qqabs(v1.vNum())
	stk(0).setNum(q)
	stk(0).vType = V_NUM
	stk(0).vSubtype = V_NOSUBTYPE
}

func oNorm(fp *Func) {
	var tmp Value
	vp := stk(0)
	if vp.vType == V_ADDR {
		vp = vp.vAddr()
	}
	if vp.vType == V_NUM {
		q := qsquare(vp.vNum())
		stk(0).setNum(q)
		stk(0).vType = V_NUM
		stk(0).vSubtype = V_NOSUBTYPE
		return
	}
	normvalue(vp, &tmp)
	freevalue(stk(0))
	*stk(0) = tmp
}

func oSquare(fp *Func) {
	var tmp Value
	vp := stk(0)
	if vp.vType == V_ADDR {
		vp = vp.vAddr()
	}
	if vp.vType == V_NUM {
		q := qsquare(vp.vNum())
		stk(0).setNum(q)
		stk(0).vType = V_NUM
		stk(0).vSubtype = V_NOSUBTYPE
		return
	}
	squarevalue(vp, &tmp)
	freevalue(stk(0))
	*stk(0) = tmp
}

func oTest(fp *Func) {
	vp := stk(0)
	if vp.vType == V_ADDR {
		vp = vp.vAddr()
	}
	i := b2i(testvalue(vp))
	freevalue(stk(0))
	stk(0).vType = V_NUM
	stk(0).vSubtype = V_NOSUBTYPE
	stk(0).setNum(tern(i != 0, qone, qzero))
}

func oLinks(fp *Func) {
	var links int
	vp := stk(0)
	haveaddress := vp.vType == V_ADDR
	if haveaddress {
		vp = vp.vAddr()
	}
	switch vp.vType {
	case V_NUM, V_COM, V_STR:
		// Values are not reference counted.
		links = 1 + b2i(haveaddress)
	default:
		freevalue(stk(0))
		return
	}
	if links <= 0 {
		mathError("Non-positive links!!!")
	}
	freevalue(stk(0))
	if !haveaddress {
		links--
	}
	stk(0).vType = V_NUM
	stk(0).vSubtype = V_NOSUBTYPE
	stk(0).setNum(itoq(links))
}

func oBit(fp *Func) {
	var r int
	v1 := stk(-1)
	v2 := stk(0)
	if v1.vType == V_ADDR {
		v1 = v1.vAddr()
	}
	if v2.vType == V_ADDR {
		v2 = v2.vAddr()
	}
	if v2.vType != V_NUM || qisfrac(v2.vNum()) {
		sp--
		freevalue(stk(0))
		*stk(0) = errorValue(E_BIT_1)
		return
	}
	if zge31b(v2.vNum().num) {
		sp--
		freevalue(stk(0))
		*stk(0) = errorValue(E_BIT_2)
		return
	}
	index := qtoi(v2.vNum())
	switch v1.vType {
	case V_NUM:
		r = b2i(qisset(v1.vNum(), index))
	case V_STR:
		r = stringbit(v1.vStr(), index)
	default:
		r = 2
	}
	sp--
	freevalue(stk(0))
	if r > 1 {
		*stk(0) = errorValue(E_BIT_1)
	} else if r < 0 {
		stk(0).vType = V_NULL
	} else {
		stk(0).vType = V_NUM
		stk(0).setNum(itoq(r))
	}
	stk(0).vSubtype = V_NOSUBTYPE
}

func oHighbit(fp *Func) {
	var index int
	var u uint32
	vp := stk(0)
	if vp.vType == V_ADDR {
		vp = vp.vAddr()
	}
	switch vp.vType {
	case V_NUM:
		if qiszero(vp.vNum()) {
			index = -1
			break
		}
		if qisfrac(vp.vNum()) {
			index = -2
			break
		}
		index = zhighbit(vp.vNum().num)
	case V_STR:
		index = stringhighbit(vp.vStr())
	case V_OCTET:
		u = uint32(vp.vOctet().get())
		for index = -1; u != 0; u, index = u>>1, index+1 {
		}
	default:
		index = -3
	}
	freevalue(stk(0))
	switch index {
	case -3:
		*stk(0) = errorValue(E_HIGHBIT_1)
		return
	case -2:
		*stk(0) = errorValue(E_HIGHBIT_2)
		return
	default:
		stk(0).vType = V_NUM
		stk(0).vSubtype = V_NOSUBTYPE
		stk(0).setNum(itoq(index))
	}
}

func oLowbit(fp *Func) {
	var index int
	var u uint32
	vp := stk(0)
	if vp.vType == V_ADDR {
		vp = vp.vAddr()
	}
	switch vp.vType {
	case V_NUM:
		if qiszero(vp.vNum()) {
			index = -1
			break
		}
		if qisfrac(vp.vNum()) {
			index = -2
			break
		}
		index = zlowbit(vp.vNum().num)
	case V_STR:
		index = stringlowbit(vp.vStr())
	case V_OCTET:
		u = uint32(vp.vOctet().get())
		index = -1
		if u != 0 {
			for {
				index++
				u >>= 1
				if !(u&1 == 0) {
					break
				}
			}
		}
	default:
		index = -3
	}
	freevalue(stk(0))
	switch index {
	case -3:
		*stk(0) = errorValue(E_LOWBIT_1)
		return
	case -2:
		*stk(0) = errorValue(E_LOWBIT_2)
		return
	default:
		stk(0).vType = V_NUM
		stk(0).vSubtype = V_NOSUBTYPE
		stk(0).setNum(itoq(index))
	}
}

func oContent(fp *Func) {
	var tmp Value
	vp := stk(0)
	if vp.vType == V_ADDR {
		vp = vp.vAddr()
	}
	contentvalue(vp, &tmp)
	freevalue(stk(0))
	*stk(0) = tmp
}

func oHashop(fp *Func) {
	var tmp Value
	v1 := stk(-1)
	v2 := stk(0)
	if v1.vType == V_ADDR {
		v1 = v1.vAddr()
	}
	if v2.vType == V_ADDR {
		v2 = v2.vAddr()
	}
	hashopvalue(v1, v2, &tmp)
	sp--
	freevalue(stk(0))
	*stk(0) = tmp
}

func oBackslash(fp *Func) {
	var tmp Value
	vp := stk(0)
	if vp.vType == V_ADDR {
		vp = vp.vAddr()
	}
	backslashvalue(vp, &tmp)
	freevalue(stk(0))
	*stk(0) = tmp
}

func oSetminus(fp *Func) {
	var tmp Value
	v1 := stk(-1)
	v2 := stk(0)
	if v1.vType == V_ADDR {
		v1 = v1.vAddr()
	}
	if v2.vType == V_ADDR {
		v2 = v2.vAddr()
	}
	setminusvalue(v1, v2, &tmp)
	sp--
	freevalue(stk(0))
	*stk(0) = tmp
}

func oIstype(fp *Func) {
	var r int
	v1 := stk(-1)
	v2 := stk(0)
	if v1.vType == V_ADDR {
		v1 = v1.vAddr()
	}
	if v2.vType == V_ADDR {
		v2 = v2.vAddr()
	}
	if v1.vType != V_OBJ || v2.vType != V_OBJ {
		r = b2i(v1.vType == v2.vType)
	} else {
		r = b2i(v1.vObj().oActions == v2.vObj().oActions)
	}
	sp--
	freevalue(stk(0))
	stk(0).setNum(itoq(r))
	stk(0).vType = V_NUM
	stk(0).vSubtype = V_NOSUBTYPE
}

func oIsint(fp *Func) {
	var q *Number
	vp := stk(0)
	if vp.vType == V_ADDR {
		vp = stk(0).vAddr()
	}
	if vp.vType != V_NUM {
		freevalue(stk(0))
		stk(0).setNum(qzero)
		stk(0).vType = V_NUM
		stk(0).vSubtype = V_NOSUBTYPE
		return
	}
	if qisint(vp.vNum()) {
		q = qone
	} else {
		q = qzero
	}
	stk(0).setNum(q)
	stk(0).vType = V_NUM
	stk(0).vSubtype = V_NOSUBTYPE
}

func oIsnum(fp *Func) {
	vp := stk(0)
	if vp.vType == V_ADDR {
		vp = vp.vAddr()
	}
	switch vp.vType {
	case V_NUM:
	case V_COM:
	default:
		freevalue(stk(0))
		stk(0).setNum(qzero)
		stk(0).vType = V_NUM
		stk(0).vSubtype = V_NOSUBTYPE
		return
	}
	stk(0).setNum(qone)
	stk(0).vType = V_NUM
	stk(0).vSubtype = V_NOSUBTYPE
}

func oIsmat(fp *Func) {
	vp := stk(0)
	if vp.vType == V_ADDR {
		vp = vp.vAddr()
	}
	if vp.vType != V_MAT {
		freevalue(stk(0))
		stk(0).setNum(qzero)
		stk(0).vType = V_NUM
		stk(0).vSubtype = V_NOSUBTYPE
		return
	}
	freevalue(stk(0))
	stk(0).vType = V_NUM
	stk(0).vSubtype = V_NOSUBTYPE
	stk(0).setNum(qone)
}

func oIslist(fp *Func) {
	vp := stk(0)
	if vp.vType == V_ADDR {
		vp = vp.vAddr()
	}
	r := b2i(vp.vType == V_LIST)
	freevalue(stk(0))
	stk(0).setNum(tern(r != 0, qone, qzero))
	stk(0).vType = V_NUM
	stk(0).vSubtype = V_NOSUBTYPE
}

func oIsobj(fp *Func) {
	vp := stk(0)
	if vp.vType == V_ADDR {
		vp = vp.vAddr()
	}
	r := b2i(vp.vType == V_OBJ)
	freevalue(stk(0))
	stk(0).setNum(tern(r != 0, qone, qzero))
	stk(0).vType = V_NUM
	stk(0).vSubtype = V_NOSUBTYPE
}

func oIsstr(fp *Func) {
	vp := stk(0)
	if vp.vType == V_ADDR {
		vp = vp.vAddr()
	}
	r := b2i(vp.vType == V_STR)
	freevalue(stk(0))
	stk(0).setNum(tern(r != 0, qone, qzero))
	stk(0).vType = V_NUM
	stk(0).vSubtype = V_NOSUBTYPE
}

func oIsfile(fp *Func) {
	vp := stk(0)
	if vp.vType == V_ADDR {
		vp = vp.vAddr()
	}
	r := b2i(vp.vType == V_FILE)
	freevalue(stk(0))
	stk(0).setNum(tern(r != 0, qone, qzero))
	stk(0).vType = V_NUM
	stk(0).vSubtype = V_NOSUBTYPE
}

func oIsrand(fp *Func) {
	vp := stk(0)
	if vp.vType == V_ADDR {
		vp = vp.vAddr()
	}
	r := b2i(vp.vType == V_RAND)
	freevalue(stk(0))
	stk(0).setNum(tern(r != 0, qone, qzero))
	stk(0).vType = V_NUM
	stk(0).vSubtype = V_NOSUBTYPE
}

func oIsrandom(fp *Func) {
	vp := stk(0)
	if vp.vType == V_ADDR {
		vp = vp.vAddr()
	}
	r := b2i(vp.vType == V_RANDOM)
	freevalue(stk(0))
	stk(0).setNum(tern(r != 0, qone, qzero))
	stk(0).vType = V_NUM
	stk(0).vSubtype = V_NOSUBTYPE
}

func oIsconfig(fp *Func) {
	vp := stk(0)
	if vp.vType == V_ADDR {
		vp = vp.vAddr()
	}
	r := b2i(vp.vType == V_CONFIG)
	freevalue(stk(0))
	stk(0).setNum(tern(r != 0, qone, qzero))
	stk(0).vType = V_NUM
	stk(0).vSubtype = V_NOSUBTYPE
}

func oIshash(fp *Func) {
	vp := stk(0)
	if vp.vType == V_ADDR {
		vp = vp.vAddr()
	}
	r := b2i(vp.vType == V_HASH)
	if r != 0 {
		r = vp.vHash().hashtype
	}
	freevalue(stk(0))
	stk(0).setNum(itoq(r))
	stk(0).vType = V_NUM
	stk(0).vSubtype = V_NOSUBTYPE
}

func oIsassoc(fp *Func) {
	vp := stk(0)
	if vp.vType == V_ADDR {
		vp = vp.vAddr()
	}
	r := b2i(vp.vType == V_ASSOC)
	freevalue(stk(0))
	stk(0).setNum(tern(r != 0, qone, qzero))
	stk(0).vType = V_NUM
	stk(0).vSubtype = V_NOSUBTYPE
}

func oIsblock(fp *Func) {
	vp := stk(0)
	if vp.vType == V_ADDR {
		vp = vp.vAddr()
	}
	r := 0
	if vp.vType == V_NBLOCK {
		r = 2
	} else if vp.vType == V_BLOCK {
		r = 1
	}
	freevalue(stk(0))
	stk(0).setNum(itoq(r))
	stk(0).vType = V_NUM
	stk(0).vSubtype = V_NOSUBTYPE
}

func oIsoctet(fp *Func) {
	vp := stk(0)
	if vp.vType == V_ADDR {
		vp = vp.vAddr()
	}
	r := b2i(vp.vType == V_OCTET)
	freevalue(stk(0))
	stk(0).setNum(itoq(r))
	stk(0).vType = V_NUM
	stk(0).vSubtype = V_NOSUBTYPE
}

func oIsptr(fp *Func) {
	vp := stk(0)
	if vp.vType == V_ADDR {
		vp = vp.vAddr()
	}
	r := 0
	switch vp.vType {
	case V_OPTR:
		r = 1
	case V_VPTR:
		r = 2
	case V_SPTR:
		r = 3
	case V_NPTR:
		r = 4
	}
	freevalue(stk(0))
	stk(0).setNum(itoq(r))
	stk(0).vType = V_NUM
	stk(0).vSubtype = V_NOSUBTYPE
}

func oIsdefined(fp *Func) {
	vp := stk(0)
	if vp.vType == V_ADDR {
		vp = vp.vAddr()
	}
	if vp.vType != V_STR {
		mathError("Non-string argument for isdefined")
	}
	r := 0
	index := getbuiltinfunc(vp.vStr().text())
	if index >= 0 {
		r = 1
	} else {
		index = getuserfunc(vp.vStr().text())
		if index >= 0 {
			r = 2
		}
	}
	freevalue(stk(0))
	stk(0).setNum(itoq(r))
	stk(0).vType = V_NUM
	stk(0).vSubtype = V_NOSUBTYPE
}

func oIsobjtype(fp *Func) {
	vp := stk(0)
	if vp.vType == V_ADDR {
		vp = vp.vAddr()
	}
	if vp.vType != V_STR {
		mathError("Non-string argument for isobjtype")
	}
	index := checkobject(vp.vStr().text())
	freevalue(stk(0))
	stk(0).setNum(itoq(b2i(index >= 0)))
	stk(0).vType = V_NUM
	stk(0).vSubtype = V_NOSUBTYPE
}

func oIssimple(fp *Func) {
	vp := stk(0)
	if vp.vType == V_ADDR {
		vp = vp.vAddr()
	}
	r := 0
	switch vp.vType {
	case V_NULL, V_NUM, V_COM, V_STR:
		r = 1
	}
	freevalue(stk(0))
	stk(0).setNum(tern(r != 0, qone, qzero))
	stk(0).vType = V_NUM
	stk(0).vSubtype = V_NOSUBTYPE
}

func oIsodd(fp *Func) {
	vp := stk(0)
	if vp.vType == V_ADDR {
		vp = vp.vAddr()
	}
	if vp.vType == V_NUM && qisodd(vp.vNum()) {
		stk(0).setNum(qone)
		stk(0).vType = V_NUM
		stk(0).vSubtype = V_NOSUBTYPE
		return
	}
	freevalue(stk(0))
	stk(0).setNum(qzero)
	stk(0).vType = V_NUM
	stk(0).vSubtype = V_NOSUBTYPE
}

func oIseven(fp *Func) {
	vp := stk(0)
	if vp.vType == V_ADDR {
		vp = vp.vAddr()
	}
	if vp.vType == V_NUM && qiseven(vp.vNum()) {
		stk(0).setNum(qone)
		stk(0).vType = V_NUM
		stk(0).vSubtype = V_NOSUBTYPE
		return
	}
	freevalue(stk(0))
	stk(0).setNum(qzero)
	stk(0).vType = V_NUM
	stk(0).vSubtype = V_NOSUBTYPE
}

func oIsreal(fp *Func) {
	vp := stk(0)
	if vp.vType == V_ADDR {
		vp = vp.vAddr()
	}
	if vp.vType == V_NUM {
		stk(0).setNum(qone)
		stk(0).vType = V_NUM
		stk(0).vSubtype = V_NOSUBTYPE
		return
	}
	freevalue(stk(0))
	stk(0).setNum(qzero)
	stk(0).vType = V_NUM
	stk(0).vSubtype = V_NOSUBTYPE
}

func oIsnull(fp *Func) {
	vp := stk(0)
	if vp.vType == V_ADDR {
		vp = vp.vAddr()
	}
	if vp.vType != V_NULL {
		freevalue(stk(0))
		stk(0).setNum(qzero)
		stk(0).vType = V_NUM
		stk(0).vSubtype = V_NOSUBTYPE
		return
	}
	freevalue(stk(0))
	stk(0).setNum(qone)
	stk(0).vType = V_NUM
	stk(0).vSubtype = V_NOSUBTYPE
}

func oRe(fp *Func) {
	vp := stk(0)
	if vp.vType == V_ADDR {
		vp = vp.vAddr()
	}
	if vp.vType == V_NUM {
		if stk(0).vType == V_ADDR {
			stk(0).setNum(vp.vNum())
			stk(0).vType = V_NUM
			stk(0).vSubtype = V_NOSUBTYPE
		}
		return
	}
	if vp.vType != V_COM {
		mathError("Taking real part of non-number")
	}
	q := vp.vCom().real
	stk(0).setNum(q)
	stk(0).vType = V_NUM
	stk(0).vSubtype = V_NOSUBTYPE
}

func oIm(fp *Func) {
	vp := stk(0)
	if vp.vType == V_ADDR {
		vp = vp.vAddr()
	}
	if vp.vType == V_NUM {
		stk(0).setNum(qzero)
		stk(0).vType = V_NUM
		stk(0).vSubtype = V_NOSUBTYPE
		return
	}
	if vp.vType != V_COM {
		mathError("Taking imaginary part of non-number")
	}
	q := vp.vCom().imag
	stk(0).setNum(q)
	stk(0).vType = V_NUM
	stk(0).vSubtype = V_NOSUBTYPE
}

func oConjugate(fp *Func) {
	var tmp Value
	vp := stk(0)
	if vp.vType == V_ADDR {
		vp = vp.vAddr()
	}
	if vp.vType == V_NUM {
		if stk(0).vType == V_ADDR {
			stk(0).setNum(vp.vNum())
			stk(0).vType = V_NUM
			stk(0).vSubtype = V_NOSUBTYPE
		}
		return
	}
	conjvalue(vp, &tmp)
	freevalue(stk(0))
	*stk(0) = tmp
}

func oFiaddr(fp *Func) {
	var m *Matrix
	var lp *List
	var ap *Assoc
	vp := stk(0)
	var res *Value
	res = nil
	if vp.vType == V_ADDR {
		vp = vp.vAddr()
	}
	if vp.vType != V_NUM || qisfrac(vp.vNum()) {
		mathError("Fast indexing by non-integer")
	}
	index := qtoi(vp.vNum())
	if zge31b(vp.vNum().num) || index < 0 {
		mathError("Index out of range for fast indexing")
	}
	sp--
	vp = stk(0)
	if vp.vType != V_ADDR {
		mathError("Non-pointer for fast indexing")
	}
	vp = vp.vAddr()
	switch vp.vType {
	case V_OBJ:
		if index >= vp.vObj().oActions.oaCount {
			mathError("Index out of bounds for object")
		}
		res = &vp.vObj().oTable[index]
	case V_MAT:
		m = vp.vMat()
		if index >= m.mSize {
			mathError("Index out of bounds for matrix")
		}
		res = &m.mTable[index]
	case V_LIST:
		lp = vp.vList()
		res = listfindex(lp, index)
		if res == nil {
			mathError("Index out of bounds for list")
		}
	case V_ASSOC:
		ap = vp.vAssoc()
		res = assocfindex(ap, index)
		if res == nil {
			mathError("Index out of bounds for association")
		}
	default:
		mathError("Bad variable type for fast indexing")
	}
	stk(0).setAddr(res)
}

func oFivalue(fp *Func) {
	oFiaddr(fp)
	oGetvalue(fp)
}

func oSgn(fp *Func) {
	var tmp Value
	vp := stk(0)
	if vp.vType == V_ADDR {
		vp = vp.vAddr()
	}
	if vp.vType == V_NUM {
		q := qsign(vp.vNum())
		stk(0).setNum(q)
		stk(0).vType = V_NUM
		stk(0).vSubtype = V_NOSUBTYPE
		return
	}
	sgnvalue(vp, &tmp)
	freevalue(stk(0))
	*stk(0) = tmp
}

func oNumerator(fp *Func) {
	vp := stk(0)
	if vp.vType == V_ADDR {
		vp = vp.vAddr()
	}
	if vp.vType != V_NUM {
		mathError("Numerator of non-number")
	}
	if stk(0).vType == V_NUM && qisint(vp.vNum()) {
		return
	}
	q := qnum(vp.vNum())
	stk(0).setNum(q)
	stk(0).vType = V_NUM
	stk(0).vSubtype = V_NOSUBTYPE
}

func oDenominator(fp *Func) {
	vp := stk(0)
	if vp.vType == V_ADDR {
		vp = vp.vAddr()
	}
	if vp.vType != V_NUM {
		mathError("Denominator of non-number")
	}
	q := qden(vp.vNum())
	stk(0).setNum(q)
	stk(0).vType = V_NUM
	stk(0).vSubtype = V_NOSUBTYPE
}

func oDuplicate(fp *Func) {
	vp := stk(0)
	sp++
	*stk(0) = *vp
}

func oDupvalue(fp *Func) {
	if stk(0).vType == V_ADDR {
		copyvalue(stk(0).vAddr(), stk(1))
	} else {
		copyvalue(stk(0), stk(1))
	}
	sp++
}

func oPop(fp *Func) {
	sp--
}

func oReturn(fp *Func) {

}

func oJumpz(fp *Func, dojump *bool) {
	var i int
	vp := stk(0)
	if vp.vType == V_ADDR {
		vp = vp.vAddr()
	}
	if vp.vType == V_NUM {
		i = b2i(!qiszero(vp.vNum()))
	} else {
		i = b2i(testvalue(vp))
		freevalue(stk(0))
	}
	sp--
	if i == 0 {
		*dojump = true
	}
}

func oJumpnz(fp *Func, dojump *bool) {
	var i int
	vp := stk(0)
	if vp.vType == V_ADDR {
		vp = vp.vAddr()
	}
	if vp.vType == V_NUM {
		i = b2i(!qiszero(vp.vNum()))
	} else {
		i = b2i(testvalue(vp))
		freevalue(stk(0))
	}
	sp--
	if i != 0 {
		*dojump = true
	}
}

// oJumpnn: jumpnn invokes a jump if top value points to a null value
func oJumpnn(fp *Func, dojump *bool) {
	if stk(0).vAddr().vType != 0 {
		*dojump = true
		sp--
	}
}

func oCondorjump(fp *Func, dojump *bool) {
	vp := stk(0)
	if vp.vType == V_ADDR {
		vp = vp.vAddr()
	}
	if vp.vType == V_NUM {
		if !qiszero(vp.vNum()) {
			*dojump = true
			return
		}
		sp--
		return
	}
	if testvalue(vp) {
		*dojump = true
	} else {
		sp--
	}
}

func oCondandjump(fp *Func, dojump *bool) {
	vp := stk(0)
	if vp.vType == V_ADDR {
		vp = vp.vAddr()
	}
	if vp.vType == V_NUM {
		if qiszero(vp.vNum()) {
			*dojump = true
			return
		}
		sp--
		return
	}
	if !testvalue(vp) {
		*dojump = true
	} else {
		sp--
	}
}

// oCasejump: Compare the top two values on the stack for equality and jump if they are
// different, popping off the top element, leaving the first one on the stack.
// If they are equal, pop both values and do not jump.
func oCasejump(fp *Func, dojump *bool) {
	v1 := stk(-1)
	v2 := stk(0)
	if v1.vType == V_ADDR {
		v1 = v1.vAddr()
	}
	if v2.vType == V_ADDR {
		v2 = v2.vAddr()
	}
	r := b2i(comparevalue(v1, v2))
	sp--
	if r != 0 {
		*dojump = true
	} else {
		sp--
	}
}

func oJump(fp *Func, dojump *bool) {
	*dojump = true
}

func oUsercall(fp *Func, index int, argcount int) {
	ufp := findfunc(index)
	if ufp == nil {
		mathError("Function \"%s\" is undefined", namefunc(index))
	}
	calculate(ufp, argcount)
}

func oCall(fp *Func, index int, argcount int) {
	result := builtinfunc(index, argcount, stk(0))
	for preDec(&argcount) >= 0 {
		sp--
	}
	sp++
	*stk(0) = result
}

func oGetvalue(fp *Func) {
	if stk(0).vType == V_ADDR {
		copyvalue(stk(0).vAddr(), stk(0))
	}
}

func oCmp(fp *Func) {
	var tmp Value
	v1 := stk(-1)
	v2 := stk(0)
	if v1.vType == V_ADDR {
		v1 = v1.vAddr()
	}
	if v2.vType == V_ADDR {
		v2 = v2.vAddr()
	}
	relvalue(v1, v2, &tmp)
	sp--
	freevalue(stk(0))
	*stk(0) = tmp
}

func oEq(fp *Func) {
	v1 := stk(-1)
	v2 := stk(0)
	if v1.vType == V_ADDR {
		v1 = v1.vAddr()
	}
	if v2.vType == V_ADDR {
		v2 = v2.vAddr()
	}
	r := b2i(comparevalue(v1, v2))
	sp--
	freevalue(stk(0))
	stk(0).setNum(itoq(b2i(r == 0)))
	stk(0).vType = V_NUM
	stk(0).vSubtype = V_NOSUBTYPE
}

func oNe(fp *Func) {
	v1 := stk(-1)
	v2 := stk(0)
	if v1.vType == V_ADDR {
		v1 = v1.vAddr()
	}
	if v2.vType == V_ADDR {
		v2 = v2.vAddr()
	}
	r := b2i(comparevalue(v1, v2))
	sp--
	freevalue(stk(0))
	stk(0).setNum(itoq(b2i(r != 0)))
	stk(0).vType = V_NUM
	stk(0).vSubtype = V_NOSUBTYPE
}

func oLe(fp *Func) {
	var tmp Value
	v1 := stk(-1)
	v2 := stk(0)
	if v1.vType == V_ADDR {
		v1 = v1.vAddr()
	}
	if v2.vType == V_ADDR {
		v2 = v2.vAddr()
	}
	relvalue(v1, v2, &tmp)
	sp--
	freevalue(stk(0))
	stk(0).vType = V_NUM
	stk(0).vSubtype = V_NOSUBTYPE
	if tmp.vType == V_NUM {
		stk(0).setNum(tern(!qispos(tmp.vNum()), qone, qzero))
	} else if tmp.vType == V_COM {
		stk(0).setNum(qzero)
	} else {
		stk(0).vType = V_NULL
	}
	freevalue(&tmp)
}

func oGe(fp *Func) {
	var tmp Value
	v1 := stk(-1)
	v2 := stk(0)
	if v1.vType == V_ADDR {
		v1 = v1.vAddr()
	}
	if v2.vType == V_ADDR {
		v2 = v2.vAddr()
	}
	relvalue(v1, v2, &tmp)
	sp--
	freevalue(stk(0))
	stk(0).vType = V_NUM
	stk(0).vSubtype = V_NOSUBTYPE
	if tmp.vType == V_NUM {
		stk(0).setNum(tern(!qisneg(tmp.vNum()), qone, qzero))
	} else if tmp.vType == V_COM {
		stk(0).setNum(qzero)
	} else {
		stk(0).vType = V_NULL
	}
	freevalue(&tmp)
}

func oLt(fp *Func) {
	var tmp Value
	v1 := stk(-1)
	v2 := stk(0)
	if v1.vType == V_ADDR {
		v1 = v1.vAddr()
	}
	if v2.vType == V_ADDR {
		v2 = v2.vAddr()
	}
	relvalue(v1, v2, &tmp)
	sp--
	freevalue(stk(0))
	stk(0).vType = V_NUM
	stk(0).vSubtype = V_NOSUBTYPE
	if tmp.vType == V_NUM {
		stk(0).setNum(tern(qisneg(tmp.vNum()), qone, qzero))
	} else if tmp.vType == V_COM {
		stk(0).setNum(qzero)
	} else {
		stk(0).vType = V_NULL
	}
	freevalue(&tmp)
}

func oGt(fp *Func) {
	var tmp Value
	v1 := stk(-1)
	v2 := stk(0)
	if v1.vType == V_ADDR {
		v1 = v1.vAddr()
	}
	if v2.vType == V_ADDR {
		v2 = v2.vAddr()
	}
	relvalue(v1, v2, &tmp)
	sp--
	freevalue(stk(0))
	stk(0).vType = V_NUM
	stk(0).vSubtype = V_NOSUBTYPE
	if tmp.vType == V_NUM {
		stk(0).setNum(tern(qispos(tmp.vNum()), qone, qzero))
	} else if tmp.vType == V_COM {
		stk(0).setNum(qzero)
	} else {
		stk(0).vType = V_NULL
	}
	freevalue(&tmp)
}

func oPreinc(fp *Func) {
	var tmp Value
	if stk(0).vType == V_OCTET {
		if stk(0).vSubtype&(V_NONEWVALUE|V_NOCOPYTO) != 0 {
			*stk(0) = errorValue(E_PREINC_1)
			return
		}
		stk(0).vOctet().set(stk(0).vOctet().get() + 1)
		return
	}
	if stk(0).vType != V_ADDR {
		freevalue(stk(0))
		*stk(0) = errorValue(E_PREINC_2)
		return
	}
	vp := stk(0).vAddr()
	if vp.vSubtype&(V_NONEWVALUE|V_NOASSIGNTO) != 0 {
		*stk(0) = errorValue(E_PREINC_3)
		return
	}
	incvalue(vp, &tmp)
	freevalue(vp)
	*vp = tmp
}

func oPredec(fp *Func) {
	var tmp Value
	if stk(0).vType == V_OCTET {
		if stk(0).vSubtype&(V_NONEWVALUE|V_NOCOPYTO) != 0 {
			*stk(0) = errorValue(E_PREDEC_1)
			return
		}
		stk(0).vOctet().set(stk(0).vOctet().get() - 1)
		return
	}
	if stk(0).vType != V_ADDR {
		freevalue(stk(0))
		*stk(0) = errorValue(E_PREDEC_2)
		return
	}
	vp := stk(0).vAddr()
	if vp.vSubtype&(V_NONEWVALUE|V_NOASSIGNTO) != 0 {
		*stk(0) = errorValue(E_PREDEC_3)
		return
	}
	decvalue(vp, &tmp)
	freevalue(vp)
	*vp = tmp
}

func oPostinc(fp *Func) {
	var tmp Value
	if stk(0).vType == V_OCTET {
		if stk(0).vSubtype&(V_NONEWVALUE|V_NOCOPYTO) != 0 {
			*stk(0) = errorValue(E_POSTINC_1)
			sp++
			*stk(0) = Value{}
			return
		}
		*stk(1) = *stk(0)
		stk(0).vType = V_NUM
		stk(0).vSubtype = V_NOSUBTYPE
		stk(0).setNum(itoq(int(stk(0).vOctet().get())))
		sp++
		stk(0).vOctet().set(stk(0).vOctet().get() + 1)
		return
	}
	if stk(0).vType != V_ADDR {
		*stk(1) = *stk(0)
		*stk(0) = errorValue(E_POSTINC_2)
		sp++
		return
	}
	vp := stk(0).vAddr()
	if vp.vSubtype&V_NONEWVALUE != 0 {
		*stk(1) = *stk(0)
		*stk(0) = errorValue(E_POSTINC_3)
		sp++
		return
	}
	copyvalue(vp, stk(0))
	sp++
	incvalue(vp, &tmp)
	freevalue(vp)
	*vp = tmp
	stk(0).vType = V_ADDR
	stk(0).vSubtype = V_NOSUBTYPE
	stk(0).setAddr(vp)
}

func oPostdec(fp *Func) {
	var tmp Value
	if stk(0).vType == V_OCTET {
		if stk(0).vSubtype&(V_NONEWVALUE|V_NOCOPYTO) != 0 {
			*stk(0) = errorValue(E_POSTDEC_1)
			sp++
			*stk(0) = Value{}
			return
		}
		*stk(1) = *stk(0)
		stk(0).vType = V_NUM
		stk(0).setNum(itoq(int(stk(0).vOctet().get())))
		sp++
		stk(0).vOctet().set(stk(0).vOctet().get() - 1)
		return
	}
	if stk(0).vType != V_ADDR {
		*stk(1) = *stk(0)
		*stk(0) = errorValue(E_POSTDEC_2)
		sp++
		return
	}
	vp := stk(0).vAddr()
	if vp.vSubtype&(V_NONEWVALUE|V_NOASSIGNTO) != 0 {
		*stk(1) = *stk(0)
		*stk(0) = errorValue(E_POSTDEC_3)
		sp++
		return
	}
	copyvalue(vp, stk(0))
	sp++
	decvalue(vp, &tmp)
	freevalue(vp)
	*vp = tmp
	stk(0).vType = V_ADDR
	stk(0).vSubtype = V_NOSUBTYPE
	stk(0).setAddr(vp)
}

func oLeftshift(fp *Func) {
	var tmp Value
	v1 := stk(-1)
	v2 := stk(0)
	if v1.vType == V_ADDR {
		v1 = v1.vAddr()
	}
	if v2.vType == V_ADDR {
		v2 = v2.vAddr()
	}
	shiftvalue(v1, v2, false, &tmp)
	sp--
	freevalue(stk(0))
	*stk(0) = tmp
}

func oRightshift(fp *Func) {
	var tmp Value
	v1 := stk(-1)
	v2 := stk(0)
	if v1.vType == V_ADDR {
		v1 = v1.vAddr()
	}
	if v2.vType == V_ADDR {
		v2 = v2.vAddr()
	}
	shiftvalue(v1, v2, true, &tmp)
	sp--
	freevalue(stk(0))
	*stk(0) = tmp
}

func oDebug(fp *Func, line int) {
	funcline = line
	if abortlevel.Load() >= ABORT_STATEMENT {
		mathError("Calculation aborted at statement boundary")
	}
}

func oPrintresult(fp *Func) {
	vp := stk(0)
	if vp == nil {
		return
	}
	if vp.vType == V_ADDR {
		vp = vp.vAddr()
	}
	if vp == nil {
		return
	}
	if vp.vType != V_NULL {
		if conf.tabOk {
			mathChr('\t')
		}
		printvalue(vp, PRINT_UNAMBIG)
		mathChr('\n')
		mathFlush()
	}
	sp--
}

func oPrint(fp *Func, flags int) {
	vp := stk(0)
	if vp.vType == V_ADDR {
		vp = vp.vAddr()
	}
	printvalue(vp, flags)
	sp--
	if conf.traceflags&TRACE_OPCODES != 0 {
		printf("\n")
	}
	mathFlush()
}

func oPrinteol(fp *Func) {
	mathChr('\n')
	mathFlush()
}

func oPrintspace(fp *Func) {
	mathChr(' ')
	if conf.traceflags&TRACE_OPCODES != 0 {
		printf("\n")
	}
}

func oPrintstring(fp *Func, index int) {
	s := findstring(index)
	var cp string
	cp = s.text()
	mathStr(cp)
	if conf.traceflags&TRACE_OPCODES != 0 {
		printf("\n")
	}
	mathFlush()
}

func oZero(fp *Func) {
	sp++
	stk(0).vType = V_NUM
	stk(0).vSubtype = V_NOSUBTYPE
	stk(0).setNum(qzero)
}

func oOne(fp *Func) {
	sp++
	stk(0).vType = V_NUM
	stk(0).vSubtype = V_NOSUBTYPE
	stk(0).setNum(qone)
}

func oSave(fp *Func) {
	if saveval || len(fp.fName) > 1 && fp.fName[1] == '*' {
		vp := stk(0)
		if vp.vType == V_ADDR {
			vp = vp.vAddr()
		}
		freevalue(&fp.fSavedvalue)
		copyvalue(vp, &fp.fSavedvalue)
	}
}

func oOldvalue(fp *Func) {
	sp++
	stk(0).vType = V_ADDR
	stk(0).setAddr(&oldvalue)
}

func oSetsaveval(fp *Func) {
	vp := stk(0)
	if vp.vType == V_ADDR {
		vp = vp.vAddr()
	}
	saveval = testvalue(vp)
	freevalue(stk(0))
}

func oQuit(fp *Func, index int) {
	var cp string
	cp = ""
	if index >= 0 {
		s := findstring(index)
		cp = s.text()
	}
	if inputisterminal() && fp.fName == "*" {
		if cp != "" {
			printf("%s\n", cp)
		}
		histTerm()
		initstack()
		runState = RUN_EXIT
		panic(jumpMain{50})
	}
	if cp != "" {
		printf("%s\n", cp)
	} else if conf.verboseQuit {
		printf("quit or abort executed\n")
	}
	if !inputisterminal() && fp.fName == "*" {
		closeinput()
	}
	goo = false
}

func oAbort(fp *Func, index int) {
	abortNow = true
	oQuit(fp, index)
}

func oGetepsilon(fp *Func) {
	sp++
	stk(0).vType = V_NUM
	stk(0).vSubtype = V_NOSUBTYPE
	stk(0).setNum(conf.epsilon)
}

func oSetepsilon(fp *Func) {
	vp := stk(0)
	if vp.vType == V_ADDR {
		vp = vp.vAddr()
	}
	if vp.vType != V_NUM {
		mathError("Non-numeric for epsilon")
	}
	newep := vp.vNum()
	stk(0).setNum(conf.epsilon)
	setepsilon(newep)
	stk(0).vType = V_NUM
	stk(0).vSubtype = V_NOSUBTYPE
}

func oSetconfig(fp *Func) {
	var tmp Value
	v1 := stk(-1)
	v2 := stk(0)
	if v1.vType == V_ADDR {
		v1 = v1.vAddr()
	}
	if v2.vType == V_ADDR {
		v2 = v2.vAddr()
	}
	if v1.vType != V_STR {
		mathError("Non-string for config")
	}
	typ := configtype(v1.vStr().text())
	if typ < 0 {
		mathError("Unknown config name \"%s\"", v1.vStr().text())
	}
	configValue(conf, typ, &tmp)
	setconfig(typ, v2)
	sp--
	freevalue(stk(0))
	*stk(0) = tmp
}

func oGetconfig(fp *Func) {
	vp := stk(0)
	if vp.vType == V_ADDR {
		vp = vp.vAddr()
	}
	if vp.vType != V_STR {
		mathError("Non-string for config")
	}
	typ := configtype(vp.vStr().text())
	if typ < 0 {
		mathError("Unknown config name \"%s\"", vp.vStr().text())
	}
	freevalue(stk(0))
	configValue(conf, typ, stk(0))
}

// updateoldvalue: Set the 'old' value to the last value saved during the calculation.
func updateoldvalue(fp *Func) {
	if fp.fSavedvalue.vType == V_NULL {
		return
	}
	freevalue(&oldvalue)
	oldvalue = fp.fSavedvalue
	fp.fSavedvalue.vType = V_NULL
	fp.fSavedvalue.vSubtype = V_NOSUBTYPE
}

// errorValue: return error as a value and store type in calc_errno
func errorValue(e int) Value {
	var res Value
	if -e > 0 {
		e = 0
	}
	calcErrno = e
	if e > 0 {
		errcount++
	}
	if errmax >= 0 && errcount > errmax {
		mathError("Error %d caused errcount to exceed errmax", e)
	}
	res.vType = -e
	res.vSubtype = V_NOSUBTYPE
	return res
}

// setErrno: return and set calc_errno if e is a valid errnum value
func setErrno(e int) int {
	res := calcErrno
	if isValidErrnum(e) {
		calcErrno = e
	}
	return res
}

// setErrcount: return and set errcount
func setErrcount(e int) int {
	res := errcount
	if e >= 0 {
		errcount = e
	}
	return res
}

// oInitfill: Fill a newly created matrix at v1 with copies of value at v2.
func oInitfill(fp *Func) {
	v1 := stk(-1)
	v2 := stk(0)
	if v1.vType == V_ADDR {
		v1 = v1.vAddr()
	}
	if v2.vType == V_ADDR {
		v2 = v2.vAddr()
	}
	if v1.vType != V_MAT {
		mathError("Non-matrix argument for o_initfill")
	}
	s := v1.vMat().mSize
	var vp []Value
	vp = v1.vMat().mTable
	for postDec(&s) > 0 {
		copyvalue(v2, nextp(&vp))
	}
	sp--
}

func oShow(fp *Func, arg int) {
	switch arg {
	case 1:
		showbuiltins()
		return
	case 2:
		showglobals()
		return
	case 3:
		showfunctions()
		return
	case 4:
		showobjfuncs()
		return
	case 5:
		configPrint(conf)
		putchar('\n')
		return
	case 6:
		showobjtypes()
		return
	case 7:
		showfiles()
		return
	case 8:
		showsizes()
		return
	case 9:
		showerrors()
		return
	case 10:
		showcustom()
		return
	case 11:
		shownblocks()
		return
	case 12:
		showconstants()
		return
	case 13:
		showallglobals()
		return
	case 14:
		showstatics()
		return
	case 15:
		shownumbers()
		return
	case 16:
		showredcdata()
		return
	case 17:
		showstrings()
		return
	case 18:
		showliterals()
		return
	}
	sfp := findfunc(arg - 19)
	if sfp == nil {
		printf("Function not defined\n")
		return
	}
	dumpnames = false
	dumpfunc(sfp)
}

// showsizes prints the sizes of the C data types of calc on a 64-bit
// system.
func showsizes() {
	for _, e := range []struct {
		name string
		size int
	}{{"char\t", 1}, {"short\t", 2}, {"int\t", 4}, {"long\t", 8}, {"unsigned long", 8},
		{"long long", 8}, {"pointer\t", 8}, {"off_t\t", 8}, {"HALF\t", 4}, {"FULL\t", 8},
		{"VALUE\t", sizeofValue}, {"NUMBER\t", sizeofNumber}, {"ZVALUE\t", sizeofZvalue},
		{"COMPLEX\t", sizeofComplex}, {"STRING\t", sizeofString}, {"MATRIX\t", sizeofMatrix},
		{"LIST\t", sizeofList}, {"LISTELEM", sizeofListelem}, {"OBJECT\t", sizeofObject},
		{"OBJECTACTIONS", sizeofObjectactions}, {"ASSOC\t", sizeofAssoc},
		{"ASSOCELEM", sizeofAssocelem}, {"BLOCK\t", sizeofBlock}, {"NBLOCK\t", sizeofNblock},
		{"CONFIG\t", sizeofConfig}, {"FILEIO\t", sizeofFileio}, {"RAND\t", sizeofRand},
		{"RANDOM\t", sizeofRandom}} {
		if e.name == "long long" {
			printf("\tlong long\t%4d\n", 8)
			printf("\tunsigned long long%2d\n", 8)
			continue
		}
		printf("\t%s\t%4d\n", e.name, e.size)
	}
	// The limits of the original implementation, as the C version
	// prints them on a 64-bit system.
	printf("\tMODE_LEN\t   3\n\tCHAR_BIT\t   8\n\tOFF_T_BITS\t  64\n\tOFF_T_LEN\t   8\n")
	printf("\tOFF_T_MIN\t-9223372036854775807\n\tOFF_T_MAX\t9223372036854775807\n")
	printf("\tBASEB_LOG2\t   5\n\tBASEB\t\t  32\n\tHALF_BITS\t  32\n\tHALF_LEN\t   4\n")
	printf("\tFULL_BITS\t  64\n\tFULL_LEN\t   8\n\tINTPTR_LEN\t   8\n\tINTPTR_WIDTH\t  64\n")
	printf("\tADDR_REDUCT\t   4\n\tMAXDATA_LOG2\t  28\n\tMAXDATA\t\t268435455\n")
	printf("\tMAXLEN_LOG2\t  23\n\tMAXLEN\t\t8388607\n\tTEN_MAX\t\t  31\n")
}

// calculate computes the result of a function by interpreting its opcodes.
// The arguments have just been pushed onto the stack.
func calculate(fp *Func, argcount int) {
	oldname := funcname
	oldline := funcline
	funcname = fp.fName
	funcline = 0
	goo = true
	calcDepth++
	origargcount := argcount
	for argcount < fp.fParamcount {
		push(Value{})
		argcount++
	}
	locals := make([]Value, fp.fLocalcount)
	for i := range locals {
		locals[i] = numValue(qzero)
	}
	pc := 0
	beginstack := sp
	args := stackarray[beginstack-(argcount-1):]
	code := fp.fOpcodes
	for goo {
		if abortlevel.Load() >= ABORT_OPCODE {
			mathError("Calculation aborted in opcode")
		}
		if pc >= len(code) {
			mathError("Function pc out of range")
		}
		if sp > MAXSTACK-3 {
			mathError("Evaluation stack depth exceeded")
		}
		opnum := code[pc]
		if opnum < 0 || opnum > MAX_OPCODE {
			mathError("Function opcode out of range")
		}
		op := &opcodes[opnum]
		if conf.traceflags&TRACE_OPCODES != 0 {
			dumpnames = false
			printf("%8s, pc %4d:  ", fp.fName, pc)
			dumpop(fp, pc)
		}
		pc++
		switch op.typ {
		case OPNUL:
			op.fnNul(fp)
		case OPONE:
			pc++
			op.fnOne(fp, code[pc-1])
		case OPTWO:
			pc += 2
			op.fnTwo(fp, code[pc-2], code[pc-1])
		case OPJMP:
			dojump := false
			op.fnJmp(fp, &dojump)
			if dojump {
				pc = code[pc]
			} else {
				pc++
			}
		case OPGLB:
			pc += PTR_SIZE
			op.fnGlb(fp, fp.fPtrs[code[pc-1]].(*Global))
		case OPLOC:
			pc++
			op.fnLoc(fp, locals, code[pc-1])
		case OPPAR:
			pc++
			op.fnPar(fp, argcount, args, code[pc-1])
		case OPARG:
			op.fnArg(fp, origargcount, args)
		case OPRET:
			if stk(0).vType == V_ADDR {
				copyvalue(stk(0).vAddr(), stk(0))
			}
			if sp != beginstack+1 {
				mathError("Misaligned stack")
			}
			if argcount > 0 {
				retval := pop()
				for ; argcount > 0; argcount-- {
					pop()
				}
				push(retval)
			}
			funcname = oldname
			funcline = oldline
			calcDepth--
			return
		case OPSTI:
			code[pc-1] = OP_JUMP
			pc++
		default:
			mathError("Unknown opcode type: %d", op.typ)
		}
	}
	if conf.calcDebug&CALCDBG_FUNC_QUIT != 0 {
		printf("\t\"%s\": line %d\n", funcname, funcline)
	}
	for sp > beginstack {
		pop()
	}
	funcname = oldname
	funcline = oldline
	calcDepth--
}

// dumpop prints the opcode of a function at pc and returns its length.
func dumpop(fp *Func, pc int) int {
	op := fp.fOpcodes[pc]
	arg := func(i int) int { return fp.fOpcodes[pc+1+i] }
	if op >= 0 && op <= MAX_OPCODE {
		printf("%s", opcodes[op].name)
	} else {
		printf("OP%d", op)
	}
	switch op {
	case OP_LOCALADDR, OP_LOCALVALUE:
		if dumpnames {
			printf(" %s\n", localname(arg(0)))
		} else {
			printf(" %d\n", arg(0))
		}
		return 2
	case OP_GLOBALADDR, OP_GLOBALVALUE:
		gp := fp.fPtrs[arg(0)].(*Global)
		printf(" %s", gp.gName)
		if gp.gFilescope > SCOPE_GLOBAL {
			printf(" %p", &gp.gValue)
		}
		putchar('\n')
		return 1 + PTR_SIZE
	case OP_PARAMADDR, OP_PARAMVALUE:
		if dumpnames {
			printf(" %s\n", paramname(arg(0)))
		} else {
			printf(" %d\n", arg(0))
		}
		return 2
	case OP_PRINTSTRING, OP_STRING:
		printf(" \"%s\"\n", findstring(arg(0)).text())
		return 2
	case OP_QUIT, OP_ABORT:
		if arg(0) >= 0 {
			printf(" \"%s\"", findstring(arg(0)).text())
		}
		putchar('\n')
		return 2
	case OP_INDEXADDR:
		printf(" %d %d\n", arg(0), arg(1))
		return 3
	case OP_PRINT, OP_JUMPZ, OP_JUMPNZ, OP_JUMP, OP_CONDORJUMP, OP_CONDANDJUMP, OP_CASEJUMP,
		OP_INITSTATIC, OP_MATCREATE, OP_SHOW, OP_ELEMINIT, OP_ELEMADDR, OP_ELEMVALUE, OP_JUMPNN:
		printf(" %d\n", arg(0))
		return 2
	case OP_OBJCREATE:
		printf(" %s\n", objtypename(arg(0)))
		return 2
	case OP_NUMBER, OP_IMAGINARY:
		printf(" ")
		qprintfr(constvalue(arg(0)), 0, false)
		printf("\n")
		return 2
	case OP_DEBUG:
		printf(" line %d\n", arg(0))
		return 2
	case OP_CALL:
		printf(" %s with %d args\n", builtinname(arg(0)), arg(1))
		return 3
	case OP_USERCALL:
		printf(" %s with %d args\n", namefunc(arg(0)), arg(1))
		return 3
	}
	printf("\n")
	return 1
}

func calclevel() int { return calcDepth - 1 }

// opcodeInfo describes an opcode: how to call its function and its name.
type opcodeInfo struct {
	typ   int
	fn    any
	name  string
	fnNul func(*Func)
	fnOne func(*Func, int)
	fnTwo func(*Func, int, int)
	fnJmp func(*Func, *bool)
	fnGlb func(*Func, *Global)
	fnLoc func(*Func, []Value, int)
	fnPar func(*Func, int, []Value, int)
	fnArg func(*Func, int, []Value)
}

// Kinds of opcode functions.
const (
	OPNUL = 1 + iota // no arguments
	OPONE            // one integer argument
	OPTWO            // two integer arguments
	OPJMP            // jump
	OPRET            // return
	OPGLB            // global variable
	OPPAR            // parameter
	OPLOC            // local variable
	OPSTR            // string
	OPARG            // argument count
	OPSTI            // static initialization
)

var opcodes []opcodeInfo

func init() {
	opcodes = []opcodeInfo{
		opc(OPNUL, oNop, "NOP"),
		opc(OPLOC, oLocaladdr, "LOCALADDR"),
		opc(OPGLB, oGlobaladdr, "GLOBALADDR"),
		opc(OPPAR, oParamaddr, "PARAMADDR"),
		opc(OPLOC, oLocalvalue, "LOCALVALUE"),
		opc(OPGLB, oGlobalvalue, "GLOBALVALUE"),
		opc(OPPAR, oParamvalue, "PARAMVALUE"),
		opc(OPONE, oNumber, "NUMBER"),
		opc(OPTWO, oIndexaddr, "INDEXADDR"),
		opc(OPNUL, oPrintresult, "PRINTRESULT"),
		opc(OPNUL, oAssign, "ASSIGN"),
		opc(OPNUL, oAdd, "ADD"),
		opc(OPNUL, oSub, "SUB"),
		opc(OPNUL, oMul, "MUL"),
		opc(OPNUL, oDiv, "DIV"),
		opc(OPNUL, oMod, "MOD"),
		opc(OPNUL, oSave, "SAVE"),
		opc(OPNUL, oNegate, "NEGATE"),
		opc(OPNUL, oInvert, "INVERT"),
		opc(OPNUL, oInt, "INT"),
		opc(OPNUL, oFrac, "FRAC"),
		opc(OPNUL, oNumerator, "NUMERATOR"),
		opc(OPNUL, oDenominator, "DENOMINATOR"),
		opc(OPNUL, oDuplicate, "DUPLICATE"),
		opc(OPNUL, oPop, "POP"),
		opc(OPRET, oReturn, "RETURN"),
		opc(OPJMP, oJumpz, "JUMPZ"),
		opc(OPJMP, oJumpnz, "JUMPNZ"),
		opc(OPJMP, oJump, "JUMP"),
		opc(OPTWO, oUsercall, "USERCALL"),
		opc(OPNUL, oGetvalue, "GETVALUE"),
		opc(OPNUL, oEq, "EQ"),
		opc(OPNUL, oNe, "NE"),
		opc(OPNUL, oLe, "LE"),
		opc(OPNUL, oGe, "GE"),
		opc(OPNUL, oLt, "LT"),
		opc(OPNUL, oGt, "GT"),
		opc(OPNUL, oPreinc, "PREINC"),
		opc(OPNUL, oPredec, "PREDEC"),
		opc(OPNUL, oPostinc, "POSTINC"),
		opc(OPNUL, oPostdec, "POSTDEC"),
		opc(OPONE, oDebug, "DEBUG"),
		opc(OPONE, oPrint, "PRINT"),
		opc(OPNUL, oAssignpop, "ASSIGNPOP"),
		opc(OPNUL, oZero, "ZERO"),
		opc(OPNUL, oOne, "ONE"),
		opc(OPNUL, oPrinteol, "PRINTEOL"),
		opc(OPNUL, oPrintspace, "PRINTSPACE"),
		opc(OPONE, oPrintstring, "PRINTSTR"),
		opc(OPNUL, oDupvalue, "DUPVALUE"),
		opc(OPNUL, oOldvalue, "OLDVALUE"),
		opc(OPNUL, oQuo, "QUO"),
		opc(OPNUL, oPower, "POWER"),
		opc(OPONE, oQuit, "QUIT"),
		opc(OPTWO, oCall, "CALL"),
		opc(OPNUL, oGetepsilon, "GETEPSILON"),
		opc(OPNUL, oAnd, "AND"),
		opc(OPNUL, oOr, "OR"),
		opc(OPNUL, oNot, "NOT"),
		opc(OPNUL, oAbs, "ABS"),
		opc(OPNUL, oSgn, "SGN"),
		opc(OPNUL, oIsint, "ISINT"),
		opc(OPJMP, oCondorjump, "CONDORJUMP"),
		opc(OPJMP, oCondandjump, "CONDANDJUMP"),
		opc(OPNUL, oSquare, "SQUARE"),
		opc(OPONE, oString, "STRING"),
		opc(OPNUL, oIsnum, "ISNUM"),
		opc(OPNUL, oUndef, "UNDEF"),
		opc(OPNUL, oIsnull, "ISNULL"),
		opc(OPARG, oArgvalue, "ARGVALUE"),
		opc(OPONE, oMatcreate, "MATCREATE"),
		opc(OPNUL, oIsmat, "ISMAT"),
		opc(OPNUL, oIsstr, "ISSTR"),
		opc(OPNUL, oGetconfig, "GETCONFIG"),
		opc(OPNUL, oLeftshift, "LEFTSHIFT"),
		opc(OPNUL, oRightshift, "RIGHTSHIFT"),
		opc(OPJMP, oCasejump, "CASEJUMP"),
		opc(OPNUL, oIsodd, "ISODD"),
		opc(OPNUL, oIseven, "ISEVEN"),
		opc(OPNUL, oFiaddr, "FIADDR"),
		opc(OPNUL, oFivalue, "FIVALUE"),
		opc(OPNUL, oIsreal, "ISREAL"),
		opc(OPONE, oImaginary, "IMAGINARY"),
		opc(OPNUL, oRe, "RE"),
		opc(OPNUL, oIm, "IM"),
		opc(OPNUL, oConjugate, "CONJUGATE"),
		opc(OPONE, oObjcreate, "OBJCREATE"),
		opc(OPNUL, oIsobj, "ISOBJ"),
		opc(OPNUL, oNorm, "NORM"),
		opc(OPONE, oElemaddr, "ELEMADDR"),
		opc(OPONE, oElemvalue, "ELEMVALUE"),
		opc(OPNUL, oIstype, "ISTYPE"),
		opc(OPNUL, oScale, "SCALE"),
		opc(OPNUL, oIslist, "ISLIST"),
		opc(OPNUL, oSwap, "SWAP"),
		opc(OPNUL, oIssimple, "ISSIMPLE"),
		opc(OPNUL, oCmp, "CMP"),
		opc(OPNUL, oSetconfig, "SETCONFIG"),
		opc(OPNUL, oSetepsilon, "SETEPSILON"),
		opc(OPNUL, oIsfile, "ISFILE"),
		opc(OPNUL, oIsassoc, "ISASSOC"),
		opc(OPSTI, oNop, "INITSTATIC"),
		opc(OPONE, oEleminit, "ELEMINIT"),
		opc(OPNUL, oIsconfig, "ISCONFIG"),
		opc(OPNUL, oIshash, "ISHASH"),
		opc(OPNUL, oIsrand, "ISRAND"),
		opc(OPNUL, oIsrandom, "ISRANDOM"),
		opc(OPONE, oShow, "SHOW"),
		opc(OPNUL, oInitfill, "INITFILL"),
		opc(OPNUL, oAssignback, "ASSIGNBACK"),
		opc(OPNUL, oTest, "TEST"),
		opc(OPNUL, oIsdefined, "ISDEFINED"),
		opc(OPNUL, oIsobjtype, "ISOBJTYPE"),
		opc(OPNUL, oIsblock, "ISBLK"),
		opc(OPNUL, oPtr, "PTR"),
		opc(OPNUL, oDeref, "DEREF"),
		opc(OPNUL, oIsoctet, "ISOCTET"),
		opc(OPNUL, oIsptr, "ISPTR"),
		opc(OPNUL, oSetsaveval, "SAVEVAL"),
		opc(OPNUL, oLinks, "LINKS"),
		opc(OPNUL, oBit, "BIT"),
		opc(OPNUL, oComp, "COMP"),
		opc(OPNUL, oXor, "XOR"),
		opc(OPNUL, oHighbit, "HIGHBIT"),
		opc(OPNUL, oLowbit, "LOWBIT"),
		opc(OPNUL, oContent, "CONTENT"),
		opc(OPNUL, oHashop, "HASHOP"),
		opc(OPNUL, oBackslash, "BACKSLASH"),
		opc(OPNUL, oSetminus, "SETMINUS"),
		opc(OPNUL, oPlus, "PLUS"),
		opc(OPJMP, oJumpnn, "JUMPNN"),
		opc(OPONE, oAbort, "ABORT"),
	}
	for i := range opcodes {
		op := &opcodes[i]
		switch f := op.fn.(type) {
		case func(*Func):
			op.fnNul = f
		case func(*Func, int):
			op.fnOne = f
		case func(*Func, int, int):
			op.fnTwo = f
		case func(*Func, *bool):
			op.fnJmp = f
		case func(*Func, *Global):
			op.fnGlb = f
		case func(*Func, []Value, int):
			op.fnLoc = f
		case func(*Func, int, []Value, int):
			op.fnPar = f
		case func(*Func, int, []Value):
			op.fnArg = f
		}
	}
}

func opc(typ int, fn any, name string) opcodeInfo { return opcodeInfo{typ: typ, fn: fn, name: name} }

// State of the interpreter.
var (
	funcname  string // name of the function being executed
	funcline  int    // line being executed
	goo       bool   // whether to continue executing opcodes
	dumpnames bool   // whether dumpop prints names of variables
	oldvalue  Value  // the value of the last expression, "."
	saveval   = true // whether to save values in oldvalue
	errcount  int    // number of errors since the counter was reset
	calcErrno int    // the last error
)

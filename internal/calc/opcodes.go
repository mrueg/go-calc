package calc

import "math/bits"

func oNop(fp *Func) {}

func oLocaladdr(fp *Func, locals []Value, index int) {
	if uint(index) >= uint(len(locals)) {
		mathError("Bad local variable index")
	}
	push(Value{vType: V_ADDR, p: &locals[index]})
}

func oGlobaladdr(fp *Func, gp *Global) {
	push(Value{vType: V_ADDR, p: &gp.gValue})
}

func oParamaddr(fp *Func, argcount int, args []Value, index int) {
	if index >= argcount {
		mathError("Bad parameter index")
	}
	av := &args[index]
	if av.vType == V_OCTET || av.vType == V_ADDR {
		push(*av)
		return
	}
	push(Value{vType: V_ADDR, p: av})
}

func oLocalvalue(fp *Func, locals []Value, index int) {
	if uint(index) >= uint(len(locals)) {
		mathError("Bad local variable index")
	}
	sp++
	copyvalue(&locals[index], stk(0))
}

func oGlobalvalue(fp *Func, gp *Global) {
	sp++
	copyvalue(&gp.gValue, stk(0))
}

func oParamvalue(fp *Func, argcount int, args []Value, index int) {
	if index >= argcount {
		mathError("Bad parameter index")
	}
	sp++
	copyvalue(deref(&args[index]), stk(0))
}

func oArgvalue(fp *Func, argcount int, args []Value) {
	vp := top()
	if vp.vType != V_NUM || qisneg(vp.vNum()) || qisfrac(vp.vNum()) {
		mathError("Illegal argument for arg function")
	}
	if qiszero(vp.vNum()) {
		*stk(0) = numValue(itoq(argcount))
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
	push(numValue(q))
}

func oImaginary(fp *Func, arg int) {
	q := constvalue(arg)
	if q == nil {
		mathError("Numeric constant value not found")
	}
	push(complexValue(&Complex{qzero, q}))
}

func oString(fp *Func, arg int) { push(strValue(findstring(arg))) }

func oUndef(fp *Func) { push(Value{}) }

func oMatcreate(fp *Func, dim int) {
	if dim < 0 || dim > MAXDIM {
		mathError("Bad dimension %d for matrix", dim)
	}
	var minv, maxv [MAXDIM]int
	size := 1
	for i := dim - 1; i >= 0; i-- {
		v1, v2 := top2()
		if v1.vType != V_NUM || v2.vType != V_NUM {
			mathError("Non-numeric bounds for matrix")
		}
		num1, num2 := v1.vNum(), v2.vNum()
		if qisfrac(num1) || qisfrac(num2) {
			mathError("Non-integral bounds for matrix")
		}
		if zge31b(num1.num) || zge31b(num2.num) {
			mathError("Very large bounds for matrix")
		}
		b1, b2 := qtoi(num1), qtoi(num2)
		minv[i], maxv[i] = min(b1, b2), max(b1, b2)
		size *= maxv[i] - minv[i] + 1
		if size > 10000000 {
			mathError("Very large size for matrix")
		}
		sp -= 2
	}
	mp := matalloc(size)
	mp.mDim = dim
	mp.mMin = minv
	mp.mMax = maxv
	push(matValue(mp))
}

// blockOf returns the block of an unnamed or named block value.
func blockOf(vp *Value) *Block {
	if vp.vType == V_BLOCK {
		return vp.vBlock()
	}
	return vp.vNblock().blk
}

// oEleminit initializes the element at an index of the value below the top
// with the top value, which it pops.  Errors are only counted.
func oEleminit(fp *Func, index int) {
	v1, v2 := top2()
	fromaddr := stk(0).vType == V_ADDR
	sp--
	if v1.vType < 0 {
		errorValue(E_INIT_01)
		return
	}
	if v1.vSubtype&V_NOCOPYTO != 0 {
		errorValue(E_INIT_02)
		return
	}
	var oldvp *Value
	switch v1.vType {
	case V_MAT:
		if tbl := v1.vMat().mTable; index >= 0 && index < len(tbl) {
			oldvp = &tbl[index]
		}
	case V_OBJ:
		if tbl := v1.vObj().oTable; index >= 0 && index < len(tbl) {
			oldvp = &tbl[index]
		}
	case V_LIST:
		oldvp = listfindex(v1.vList(), index)
	case V_STR:
		s := v1.vStr().sStr
		if index < 0 || index >= len(s) {
			errorValue(E_INIT_03)
			return
		}
		copy2octet(v2, s[index:])
		return
	case V_NBLOCK, V_BLOCK:
		blk := blockOf(v1)
		if v1.vType == V_NBLOCK && blk.data == nil {
			errorValue(E_INIT_04)
			return
		}
		if index < 0 || index >= blk.maxsize {
			errorValue(E_INIT_03)
			return
		}
		copy2octet(v2, blk.data[index:])
		blk.datalen = max(blk.datalen, index+1)
		return
	default:
		errorValue(E_INIT_05)
		return
	}
	if oldvp == nil {
		errorValue(E_INIT_03)
		return
	}
	subtype := oldvp.vSubtype
	if subtype&V_NOASSIGNTO != 0 {
		errorValue(E_INIT_06)
		return
	}
	if v2 == oldvp {
		return
	}
	var tmp Value
	if fromaddr {
		copyvalue(v2, &tmp)
	} else {
		tmp = *v2
	}
	switch {
	case subtype&V_NONEWVALUE != 0 && compareCopy(oldvp, tmp):
		errorValue(E_INIT_07)
	case subtype&V_NONEWTYPE != 0 && oldvp.vType != tmp.vType:
		errorValue(E_INIT_08)
	case subtype&V_NOERROR != 0 && tmp.vType < 0:
		errorValue(E_INIT_09)
	case tmp.vSubtype&(V_NOASSIGNFROM|V_NOCOPYFROM) != 0:
		errorValue(E_INIT_10)
	default:
		tmp.vSubtype |= subtype
		*oldvp = tmp
	}
}

// singleindex returns the index into a value with one dimension: what names
// its kind in error messages.
func singleindex(what string, dim int, indices []*Value) int {
	if dim != 1 {
		mathError("%s has only one dimension", what)
	}
	if indices[0].vType != V_NUM {
		mathError("Non-numeric index for %s", what)
	}
	q := indices[0].vNum()
	if qisfrac(q) {
		mathError("Non-integral index for %s", what)
	}
	if zge31b(q.num) || zisneg(q.num) {
		mathError("Index out of bounds for %s", what)
	}
	return ztoi(q.num)
}

// oIndexaddr replaces a value and dim indices by the address of the indexed
// element.  A nonzero writeflag creates missing elements of an association.
func oIndexaddr(fp *Func, dim int, writeflag int) {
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
	var buf [MAXDIM]*Value
	indices := buf[:]
	if dim > MAXDIM {
		indices = make([]*Value, dim)
	}
	for i := range dim {
		indices[i] = deref(stk(i - dim + 1))
	}
	var vp *Value
	switch val.vType {
	case V_MAT:
		vp = matindex(val.vMat(), writeflag != 0, dim, indices)
	case V_ASSOC:
		vp = associndex(val.vAssoc(), writeflag != 0, dim, indices)
	case V_NBLOCK, V_BLOCK:
		blk := blockOf(val)
		if blk.data == nil {
			mathError("Freed block")
		}
		index := singleindex("block", dim, indices)
		if index >= blk.maxsize {
			mathError("Index out of bounds for block")
		}
		blk.datalen = max(blk.datalen, index+1)
		replace2(Value{vType: V_OCTET, vSubtype: val.vSubtype, p: Octet{blk: blk, i: index}})
		return
	case V_STR:
		index := singleindex("string", dim, indices)
		if index >= len(val.vStr().sStr) {
			mathError("Index out of bounds for string")
		}
		replace2(Value{vType: V_OCTET, vSubtype: val.vSubtype, p: Octet{str: val.vStr(), i: index}})
		return
	case V_LIST:
		vp = listfindex(val.vList(), singleindex("list", dim, indices))
		if vp == nil {
			mathError("Index out of bounds for list")
		}
	default:
		mathError("Illegal value for indexing")
	}
	sp -= dim
	stk(0).vType = V_ADDR
	stk(0).setAddr(vp)
}

func oElemaddr(fp *Func, index int) {
	vp := top()
	switch vp.vType {
	case V_MAT:
		mp := vp.vMat()
		if index < 0 || index >= mp.mSize {
			mathError("Non-existent element for matrix")
		}
		vp = &mp.mTable[index]
	case V_OBJ:
		op := vp.vObj()
		offset := objoffset(op, index)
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
	push(Value{vType: V_OBJ, p: objalloc(arg)})
}

func oAssign(fp *Func) {
	vr := stk(-1)
	if vr.vType == V_OCTET {
		vp := top()
		sp--
		switch {
		case vr.vSubtype&V_NOCOPYTO != 0:
			*stk(0) = errorValue(E_ASSIGN_1)
			return
		case vp.vSubtype&V_NOCOPYFROM != 0 || vp.vType < 0:
			*stk(0) = errorValue(E_ASSIGN_2)
			return
		}
		octet := copyoctet(vp)
		if vr.vSubtype&V_NONEWVALUE != 0 && vr.vOctet().get() != octet {
			*stk(0) = errorValue(E_ASSIGN_3)
			return
		}
		vr.vOctet().set(octet)
		return
	}
	if vr.vType != V_ADDR {
		replace2(errorValue(E_ASSIGN_4))
		return
	}
	vr = vr.vAddr()
	subtype := vr.vSubtype
	if subtype&V_NOASSIGNTO != 0 {
		replace2(errorValue(E_ASSIGN_5))
		return
	}
	if vr.vType == V_OBJ {
		objcall(OBJ_ASSIGN, vr, top(), NULL_VALUE)
		sp--
		return
	}
	vp := popv()
	var tmp Value
	switch vp.vType {
	case V_ADDR:
		vp = vp.vAddr()
		if vp == vr {
			return
		}
		if vp.vSubtype&V_NOASSIGNFROM != 0 {
			*stk(0) = errorValue(E_ASSIGN_6)
			return
		}
		copyvalue(vp, &tmp)
	case V_OCTET:
		copyvalue(vp, &tmp)
	default:
		tmp = *vp
	}
	if subtype != 0 {
		// comparevalue may keep its argument's address, so it is given a
		// copy: passing &tmp would move tmp to the heap on every assignment.
		switch {
		case subtype&V_NONEWVALUE != 0 && compareCopy(vr, tmp):
			*stk(0) = errorValue(E_ASSIGN_7)
			return
		case subtype&V_NONEWTYPE != 0 && vr.vType != tmp.vType:
			*stk(0) = errorValue(E_ASSIGN_8)
			return
		case subtype&V_NOERROR != 0 && tmp.vType < 0:
			*stk(0) = errorValue(E_ASSIGN_9)
			return
		}
	}
	tmp.vSubtype |= subtype
	*vr = tmp
}

func oAssignback(fp *Func) {
	*stk(-1), *stk(0) = *stk(0), *stk(-1)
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

// derefptr turns a pointer into what it points to, and reports whether vp
// was a pointer.
func derefptr(vp *Value) bool {
	switch vp.vType {
	case V_OPTR:
		vp.vType = V_OCTET
	case V_VPTR:
		vp.vType = V_ADDR
	case V_SPTR:
		vp.vType = V_STR
	case V_NPTR:
		vp.vType = V_NUM
		if isFreed(vp.vNum()) {
			vp.vType = V_NULL
		}
	default:
		return false
	}
	return true
}

func oDeref(fp *Func) {
	vp := stk(0)
	switch vp.vType {
	case V_OCTET:
		vp.setNum(itoq(int(vp.vOctet().get())))
		vp.vType = V_NUM
		return
	case V_ADDR:
	default:
		if !derefptr(vp) {
			*vp = errorValue(E_INVALID_DEREF)
		}
		return
	}
	vp = vp.vAddr()
	switch vp.vType {
	case V_ADDR, V_OCTET:
		*stk(0) = *vp
	case V_NPTR:
		stk(0).setNum(vp.vNum())
		stk(0).vType = V_NPTR
		derefptr(stk(0))
	case V_OPTR, V_VPTR, V_SPTR:
		*stk(0) = *vp
		derefptr(stk(0))
	default:
		copyvalue(vp, stk(0))
	}
}

func oSwap(fp *Func) {
	v1 := popv()
	v2 := stk(0)
	switch {
	case v1.vType == V_OCTET && v2.vType == V_OCTET:
		o1, o2 := v1.vOctet(), v2.vOctet()
		if o1 != o2 && (v1.vSubtype|v2.vSubtype)&(V_NOCOPYTO|V_NOCOPYFROM) != 0 {
			*stk(0) = errorValue(E_SWAP_1)
			return
		}
		b1, b2 := o1.get(), o2.get()
		o1.set(b2)
		o2.set(b1)
	case v1.vType == V_ADDR && v2.vType == V_ADDR:
		v1, v2 = v1.vAddr(), v2.vAddr()
		if v1 != v2 && (v1.vSubtype|v2.vSubtype)&(V_NOASSIGNTO|V_NOASSIGNFROM) != 0 {
			*stk(0) = errorValue(E_SWAP_2)
			return
		}
		*v1, *v2 = *v2, *v1
	default:
		*stk(0) = errorValue(E_SWAP_3)
		return
	}
	*stk(0) = Value{}
}

// octetAsNum returns v, or for an octet a new number value with its value.
// The value is allocated only for octets: a local Value would escape to the
// heap on every arithmetic operation.
func octetAsNum(v *Value) *Value {
	if v.vType != V_OCTET {
		return v
	}
	w := numValue(itoq(int(v.vOctet().get())))
	return &w
}

// top2num is top2 with octets replaced by numbers.
func top2num() (v1, v2 *Value) {
	v1, v2 = top2()
	return octetAsNum(v1), octetAsNum(v2)
}

func oAdd(fp *Func) {
	var tmp Value
	v1, v2 := top2num()
	addvalue(v1, v2, &tmp)
	replace2(tmp)
}

func oSub(fp *Func) {
	var tmp Value
	v1, v2 := top2num()
	subvalue(v1, v2, &tmp)
	replace2(tmp)
}

func oMul(fp *Func) {
	var tmp Value
	v1, v2 := top2num()
	mulvalue(v1, v2, &tmp)
	replace2(tmp)
}

func oPower(fp *Func) {
	var tmp Value
	v1, v2 := top2()
	powvalue(v1, v2, &tmp)
	replace2(tmp)
}

func oDiv(fp *Func) {
	var tmp Value
	v1, v2 := top2num()
	divvalue(v1, v2, &tmp)
	replace2(tmp)
}

func oQuo(fp *Func) {
	var tmp Value
	v1, v2 := top2()
	quovalue(v1, v2, &Value{}, &tmp)
	replace2(tmp)
}

func oMod(fp *Func) {
	var tmp Value
	v1, v2 := top2()
	modvalue(v1, v2, &Value{}, &tmp)
	replace2(tmp)
}

func oAnd(fp *Func) {
	var tmp Value
	v1, v2 := top2()
	andvalue(v1, v2, &tmp)
	replace2(tmp)
}

func oOr(fp *Func) {
	var tmp Value
	v1, v2 := top2()
	orvalue(v1, v2, &tmp)
	replace2(tmp)
}

func oXor(fp *Func) {
	var tmp Value
	v1, v2 := top2()
	xorvalue(v1, v2, &tmp)
	replace2(tmp)
}

func oComp(fp *Func) {
	var tmp Value
	compvalue(top(), &tmp)
	*stk(0) = tmp
}

func oNot(fp *Func) {
	vp := top()
	if vp.vType == V_OBJ {
		*stk(0) = objcall(OBJ_NOT, vp, NULL_VALUE, NULL_VALUE)
		return
	}
	*stk(0) = boolValue(!testvalue(vp))
}

func oPlus(fp *Func) {
	vp := top()
	switch vp.vType {
	case V_OBJ:
		*stk(0) = objcall(OBJ_PLUS, vp, NULL_VALUE, NULL_VALUE)
	case V_LIST:
		var tmp Value
		addlistitems(vp.vList(), &tmp)
		*stk(0) = tmp
	}
}

func oNegate(fp *Func) {
	var tmp Value
	negvalue(top(), &tmp)
	*stk(0) = tmp
}

func oInvert(fp *Func) {
	var tmp Value
	invertvalue(top(), &tmp)
	*stk(0) = tmp
}

func oScale(fp *Func) {
	var tmp Value
	v1, v2 := top2()
	scalevalue(v1, v2, &tmp)
	replace2(tmp)
}

func oInt(fp *Func) {
	var tmp Value
	intvalue(top(), &tmp)
	*stk(0) = tmp
}

func oFrac(fp *Func) {
	var tmp Value
	fracvalue(top(), &tmp)
	*stk(0) = tmp
}

func oAbs(fp *Func) {
	var tmp Value
	v1, v2 := top2()
	if v1.vType == V_NUM && v2.vType == V_NUM && !qisneg(v1.vNum()) && qispos(v2.vNum()) && stk(-1).vType == V_NUM {
		// The value stays as it is, with its subtype.
		sp--
		return
	}
	absvalue(v1, v2, &tmp)
	replace2(tmp)
}

func oNorm(fp *Func) {
	var tmp Value
	normvalue(top(), &tmp)
	*stk(0) = tmp
}

func oSquare(fp *Func) {
	var tmp Value
	squarevalue(top(), &tmp)
	*stk(0) = tmp
}

func oTest(fp *Func) { *stk(0) = boolValue(testvalue(top())) }

// oLinks gives the number of references to a value.  Values are not
// reference counted, so it is 2 for a variable and 0 for other values.
func oLinks(fp *Func) {
	switch top().vType {
	case V_NUM, V_COM, V_STR:
		*stk(0) = numValue(itoq(2 * b2i(stk(0).vType == V_ADDR)))
	default:
		*stk(0) = Value{}
	}
}

func oBit(fp *Func) {
	v1, v2 := top2()
	sp--
	if v2.vType != V_NUM || qisfrac(v2.vNum()) {
		*stk(0) = errorValue(E_BIT_1)
		return
	}
	if zge31b(v2.vNum().num) {
		*stk(0) = errorValue(E_BIT_2)
		return
	}
	index := qtoi(v2.vNum())
	switch v1.vType {
	case V_NUM:
		*stk(0) = boolValue(qisset(v1.vNum(), index))
	case V_STR:
		if r := stringbit(v1.vStr(), index); r >= 0 {
			*stk(0) = numValue(itoq(r))
		} else {
			*stk(0) = Value{}
		}
	default:
		*stk(0) = errorValue(E_BIT_1)
	}
}

func oHighbit(fp *Func) {
	vp := top()
	index := -1
	switch vp.vType {
	case V_NUM:
		q := vp.vNum()
		if qisfrac(q) {
			*stk(0) = errorValue(E_HIGHBIT_2)
			return
		}
		if !qiszero(q) {
			index = zhighbit(q.num)
		}
	case V_STR:
		index = stringhighbit(vp.vStr())
	case V_OCTET:
		index = bits.Len8(vp.vOctet().get()) - 1
	default:
		*stk(0) = errorValue(E_HIGHBIT_1)
		return
	}
	*stk(0) = numValue(itoq(index))
}

func oLowbit(fp *Func) {
	vp := top()
	index := -1
	switch vp.vType {
	case V_NUM:
		q := vp.vNum()
		if qisfrac(q) {
			*stk(0) = errorValue(E_LOWBIT_2)
			return
		}
		if !qiszero(q) {
			index = zlowbit(q.num)
		}
	case V_STR:
		index = stringlowbit(vp.vStr())
	case V_OCTET:
		// Like C, this gives the lowest bit above bit 0, less one.  C does
		// not terminate for the octet 1.
		if u := vp.vOctet().get(); u == 1 {
			index = 0
		} else if u != 0 {
			index = bits.TrailingZeros8(u >> 1)
		}
	default:
		*stk(0) = errorValue(E_LOWBIT_1)
		return
	}
	*stk(0) = numValue(itoq(index))
}

func oContent(fp *Func) {
	var tmp Value
	contentvalue(top(), &tmp)
	*stk(0) = tmp
}

func oHashop(fp *Func) {
	var tmp Value
	v1, v2 := top2()
	hashopvalue(v1, v2, &tmp)
	replace2(tmp)
}

func oBackslash(fp *Func) {
	var tmp Value
	backslashvalue(top(), &tmp)
	*stk(0) = tmp
}

func oSetminus(fp *Func) {
	var tmp Value
	v1, v2 := top2()
	setminusvalue(v1, v2, &tmp)
	replace2(tmp)
}

func oIstype(fp *Func) {
	v1, v2 := top2()
	same := v1.vType == v2.vType
	if same && v1.vType == V_OBJ {
		same = v1.vObj().oActions == v2.vObj().oActions
	}
	replace2(boolValue(same))
}

func oIsint(fp *Func) {
	vp := top()
	*stk(0) = boolValue(vp.vType == V_NUM && qisint(vp.vNum()))
}

func oIsnum(fp *Func) {
	vp := top()
	*stk(0) = boolValue(vp.vType == V_NUM || vp.vType == V_COM)
}

func oIsmat(fp *Func) { *stk(0) = boolValue(top().vType == V_MAT) }

func oIslist(fp *Func) { *stk(0) = boolValue(top().vType == V_LIST) }

func oIsobj(fp *Func) { *stk(0) = boolValue(top().vType == V_OBJ) }

func oIsstr(fp *Func) { *stk(0) = boolValue(top().vType == V_STR) }

func oIsfile(fp *Func) { *stk(0) = boolValue(top().vType == V_FILE) }

func oIsrand(fp *Func) { *stk(0) = boolValue(top().vType == V_RAND) }

func oIsrandom(fp *Func) { *stk(0) = boolValue(top().vType == V_RANDOM) }

func oIsconfig(fp *Func) { *stk(0) = boolValue(top().vType == V_CONFIG) }

func oIshash(fp *Func) {
	r := 0
	if vp := top(); vp.vType == V_HASH {
		r = vp.vHash().hashtype
	}
	*stk(0) = numValue(itoq(r))
}

func oIsassoc(fp *Func) { *stk(0) = boolValue(top().vType == V_ASSOC) }

func oIsblock(fp *Func) {
	r := 0
	switch top().vType {
	case V_BLOCK:
		r = 1
	case V_NBLOCK:
		r = 2
	}
	*stk(0) = numValue(itoq(r))
}

func oIsoctet(fp *Func) { *stk(0) = boolValue(top().vType == V_OCTET) }

func oIsptr(fp *Func) {
	r := 0
	switch top().vType {
	case V_OPTR:
		r = 1
	case V_VPTR:
		r = 2
	case V_SPTR:
		r = 3
	case V_NPTR:
		r = 4
	}
	*stk(0) = numValue(itoq(r))
}

func oIsdefined(fp *Func) {
	vp := top()
	if vp.vType != V_STR {
		mathError("Non-string argument for isdefined")
	}
	name := vp.vStr().text()
	r := 0
	if getbuiltinfunc(name) >= 0 {
		r = 1
	} else if getuserfunc(name) >= 0 {
		r = 2
	}
	*stk(0) = numValue(itoq(r))
}

func oIsobjtype(fp *Func) {
	vp := top()
	if vp.vType != V_STR {
		mathError("Non-string argument for isobjtype")
	}
	*stk(0) = boolValue(checkobject(vp.vStr().text()) >= 0)
}

func oIssimple(fp *Func) {
	switch top().vType {
	case V_NULL, V_NUM, V_COM, V_STR:
		*stk(0) = boolValue(true)
	default:
		*stk(0) = boolValue(false)
	}
}

func oIsodd(fp *Func) {
	vp := top()
	*stk(0) = boolValue(vp.vType == V_NUM && qisodd(vp.vNum()))
}

func oIseven(fp *Func) {
	vp := top()
	*stk(0) = boolValue(vp.vType == V_NUM && qiseven(vp.vNum()))
}

func oIsreal(fp *Func) { *stk(0) = boolValue(top().vType == V_NUM) }

func oIsnull(fp *Func) { *stk(0) = boolValue(top().vType == V_NULL) }

func oRe(fp *Func) {
	vp := top()
	switch vp.vType {
	case V_NUM:
		// A number on the stack keeps its subtype.
		if stk(0).vType == V_ADDR {
			*stk(0) = numValue(vp.vNum())
		}
	case V_COM:
		*stk(0) = numValue(vp.vCom().real)
	default:
		mathError("Taking real part of non-number")
	}
}

func oIm(fp *Func) {
	vp := top()
	switch vp.vType {
	case V_NUM:
		*stk(0) = numValue(qzero)
	case V_COM:
		*stk(0) = numValue(vp.vCom().imag)
	default:
		mathError("Taking imaginary part of non-number")
	}
}

func oConjugate(fp *Func) {
	var tmp Value
	if stk(0).vType == V_NUM {
		return
	}
	conjvalue(top(), &tmp)
	*stk(0) = tmp
}

func oFiaddr(fp *Func) {
	vp := top()
	if vp.vType != V_NUM || qisfrac(vp.vNum()) {
		mathError("Fast indexing by non-integer")
	}
	index := qtoi(vp.vNum())
	if zge31b(vp.vNum().num) || index < 0 {
		mathError("Index out of range for fast indexing")
	}
	sp--
	if stk(0).vType != V_ADDR {
		mathError("Non-pointer for fast indexing")
	}
	vp = stk(0).vAddr()
	var res *Value
	switch vp.vType {
	case V_OBJ:
		if index >= vp.vObj().oActions.oaCount {
			mathError("Index out of bounds for object")
		}
		res = &vp.vObj().oTable[index]
	case V_MAT:
		if index >= vp.vMat().mSize {
			mathError("Index out of bounds for matrix")
		}
		res = &vp.vMat().mTable[index]
	case V_LIST:
		res = listfindex(vp.vList(), index)
		if res == nil {
			mathError("Index out of bounds for list")
		}
	case V_ASSOC:
		res = assocfindex(vp.vAssoc(), index)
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
	vp := top()
	if vp.vType == V_NUM {
		*stk(0) = numValue(qsign(vp.vNum()))
		return
	}
	sgnvalue(vp, &tmp)
	*stk(0) = tmp
}

func oNumerator(fp *Func) {
	vp := top()
	if vp.vType != V_NUM {
		mathError("Numerator of non-number")
	}
	if stk(0).vType == V_NUM && qisint(vp.vNum()) {
		return
	}
	*stk(0) = numValue(qnum(vp.vNum()))
}

func oDenominator(fp *Func) {
	vp := top()
	if vp.vType != V_NUM {
		mathError("Denominator of non-number")
	}
	*stk(0) = numValue(qden(vp.vNum()))
}

func oDuplicate(fp *Func) { push(*stk(0)) }

func oDupvalue(fp *Func) {
	copyvalue(top(), stk(1))
	sp++
}

func oPop(fp *Func) { sp-- }

func oReturn(fp *Func) {}

func oJumpz(fp *Func, dojump *bool) {
	*dojump = !testvalue(top())
	sp--
}

func oJumpnz(fp *Func, dojump *bool) {
	*dojump = testvalue(top())
	sp--
}

// oJumpnn pops the top value and jumps if it points to a value that is not
// null.
func oJumpnn(fp *Func, dojump *bool) {
	if stk(0).vAddr().vType != V_NULL {
		*dojump = true
		sp--
	}
}

func oCondorjump(fp *Func, dojump *bool) {
	if testvalue(top()) {
		*dojump = true
	} else {
		sp--
	}
}

func oCondandjump(fp *Func, dojump *bool) {
	if !testvalue(top()) {
		*dojump = true
	} else {
		sp--
	}
}

// oCasejump pops the top value and jumps if it differs from the one below.
// If they are equal it pops both and does not jump.
func oCasejump(fp *Func, dojump *bool) {
	v1, v2 := top2()
	*dojump = comparevalue(v1, v2)
	sp--
	if !*dojump {
		sp--
	}
}

func oJump(fp *Func, dojump *bool) { *dojump = true }

func oUsercall(fp *Func, index int, argcount int) {
	ufp := findfunc(index)
	if ufp == nil {
		mathError("Function \"%s\" is undefined", namefunc(index))
	}
	calculate(ufp, argcount)
}

func oCall(fp *Func, index int, argcount int) {
	result := builtinfunc(index, argcount)
	sp -= argcount
	push(result)
}

func oGetvalue(fp *Func) {
	if stk(0).vType == V_ADDR {
		copyvalue(stk(0).vAddr(), stk(0))
	}
}

func oCmp(fp *Func) {
	var tmp Value
	v1, v2 := top2()
	relvalue(v1, v2, &tmp)
	replace2(tmp)
}

func oEq(fp *Func) {
	v1, v2 := top2()
	replace2(boolValue(!comparevalue(v1, v2)))
}

func oNe(fp *Func) {
	v1, v2 := top2()
	replace2(boolValue(comparevalue(v1, v2)))
}

// relate compares the two top values.  Numbers are ordered: sign is that of
// their difference.  Complex numbers are not, and other values are not
// comparable.
func relate() (sign int, ordered, known bool) {
	var tmp Value
	v1, v2 := top2()
	relvalue(v1, v2, &tmp)
	switch tmp.vType {
	case V_NUM:
		return tmp.vNum().num.Sign(), true, true
	case V_COM:
		return 0, false, true
	}
	return 0, false, false
}

// replacerel replaces the two top values by the result of a relation, null if
// they are not comparable.
func replacerel(holds, known bool) {
	if known {
		replace2(boolValue(holds))
	} else {
		replace2(Value{})
	}
}

func oLe(fp *Func) {
	sign, ordered, known := relate()
	replacerel(ordered && sign <= 0, known)
}

func oGe(fp *Func) {
	sign, ordered, known := relate()
	replacerel(ordered && sign >= 0, known)
}

func oLt(fp *Func) {
	sign, ordered, known := relate()
	replacerel(ordered && sign < 0, known)
}

func oGt(fp *Func) {
	sign, ordered, known := relate()
	replacerel(ordered && sign > 0, known)
}

func oPreinc(fp *Func) {
	vp := stk(0)
	switch vp.vType {
	case V_OCTET:
		if vp.vSubtype&(V_NONEWVALUE|V_NOCOPYTO) != 0 {
			*vp = errorValue(E_PREINC_1)
			return
		}
		vp.vOctet().set(vp.vOctet().get() + 1)
	case V_ADDR:
		vp = vp.vAddr()
		if vp.vSubtype&(V_NONEWVALUE|V_NOASSIGNTO) != 0 {
			*stk(0) = errorValue(E_PREINC_3)
			return
		}
		var tmp Value
		incvalue(vp, &tmp)
		*vp = tmp
	default:
		*vp = errorValue(E_PREINC_2)
	}
}

func oPredec(fp *Func) {
	vp := stk(0)
	switch vp.vType {
	case V_OCTET:
		if vp.vSubtype&(V_NONEWVALUE|V_NOCOPYTO) != 0 {
			*vp = errorValue(E_PREDEC_1)
			return
		}
		vp.vOctet().set(vp.vOctet().get() - 1)
	case V_ADDR:
		vp = vp.vAddr()
		if vp.vSubtype&(V_NONEWVALUE|V_NOASSIGNTO) != 0 {
			*stk(0) = errorValue(E_PREDEC_3)
			return
		}
		var tmp Value
		decvalue(vp, &tmp)
		*vp = tmp
	default:
		*vp = errorValue(E_PREDEC_2)
	}
}

// oPostinc puts the old value below the address of the incremented one.
func oPostinc(fp *Func) {
	old := *stk(0)
	switch old.vType {
	case V_OCTET:
		if old.vSubtype&(V_NONEWVALUE|V_NOCOPYTO) != 0 {
			*stk(0) = errorValue(E_POSTINC_1)
			push(Value{})
			return
		}
		c := old.vOctet().get()
		*stk(0) = numValue(itoq(int(c)))
		old.vOctet().set(c + 1)
		push(old)
	case V_ADDR:
		vp := old.vAddr()
		if vp.vSubtype&V_NONEWVALUE != 0 {
			*stk(0) = errorValue(E_POSTINC_3)
			push(old)
			return
		}
		copyvalue(vp, stk(0))
		sp++
		var tmp Value
		incvalue(vp, &tmp)
		*vp = tmp
		*stk(0) = Value{vType: V_ADDR, p: vp}
	default:
		*stk(0) = errorValue(E_POSTINC_2)
		push(old)
	}
}

// oPostdec puts the old value below the address of the decremented one.
func oPostdec(fp *Func) {
	old := *stk(0)
	switch old.vType {
	case V_OCTET:
		if old.vSubtype&(V_NONEWVALUE|V_NOCOPYTO) != 0 {
			*stk(0) = errorValue(E_POSTDEC_1)
			push(Value{})
			return
		}
		c := old.vOctet().get()
		*stk(0) = numValue(itoq(int(c)))
		stk(0).vSubtype = old.vSubtype
		old.vOctet().set(c - 1)
		push(old)
	case V_ADDR:
		vp := old.vAddr()
		if vp.vSubtype&(V_NONEWVALUE|V_NOASSIGNTO) != 0 {
			*stk(0) = errorValue(E_POSTDEC_3)
			push(old)
			return
		}
		copyvalue(vp, stk(0))
		sp++
		var tmp Value
		decvalue(vp, &tmp)
		*vp = tmp
		*stk(0) = Value{vType: V_ADDR, p: vp}
	default:
		*stk(0) = errorValue(E_POSTDEC_2)
		push(old)
	}
}

func oLeftshift(fp *Func) {
	var tmp Value
	v1, v2 := top2()
	shiftvalue(v1, v2, false, &tmp)
	replace2(tmp)
}

func oRightshift(fp *Func) {
	var tmp Value
	v1, v2 := top2()
	shiftvalue(v1, v2, true, &tmp)
	replace2(tmp)
}

func oDebug(fp *Func, line int) {
	funcline = line
	if abortlevel.Load() >= ABORT_STATEMENT {
		mathError("Calculation aborted at statement boundary")
	}
}

func oPrintresult(fp *Func) {
	vp := top()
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
	printvalue(top(), flags)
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
	mathStr(findstring(index).text())
	if conf.traceflags&TRACE_OPCODES != 0 {
		printf("\n")
	}
	mathFlush()
}

func oZero(fp *Func) { push(numValue(qzero)) }

func oOne(fp *Func) { push(numValue(qone)) }

func oSave(fp *Func) {
	if saveval || len(fp.fName) > 1 && fp.fName[1] == '*' {
		copyvalue(top(), &fp.fSavedvalue)
	}
}

func oOldvalue(fp *Func) { push(Value{vType: V_ADDR, p: &oldvalue}) }

func oSetsaveval(fp *Func) {
	saveval = testvalue(top())
	*stk(0) = Value{}
}

func oQuit(fp *Func, index int) {
	atTop := fp.fName == "*"
	terminal := inputisterminal()
	switch {
	case index >= 0:
		printf("%s\n", findstring(index).text())
	case conf.verboseQuit && !(atTop && terminal):
		printf("quit or abort executed\n")
	}
	if atTop {
		if terminal {
			histTerm()
			initstack()
			runState = RUN_EXIT
			panic(jumpMain{50})
		}
		closeinput()
	}
	goo = false
}

func oAbort(fp *Func, index int) {
	abortNow = true
	oQuit(fp, index)
}

func oGetepsilon(fp *Func) { push(numValue(conf.epsilon)) }

func oSetepsilon(fp *Func) {
	vp := top()
	if vp.vType != V_NUM {
		mathError("Non-numeric for epsilon")
	}
	old := conf.epsilon
	setepsilon(vp.vNum())
	*stk(0) = numValue(old)
}

// configname returns the type of the configuration parameter a value names.
func configname(vp *Value) int {
	if vp.vType != V_STR {
		mathError("Non-string for config")
	}
	name := vp.vStr().text()
	typ := configtype(name)
	if typ < 0 {
		mathError("Unknown config name \"%s\"", name)
	}
	return typ
}

func oSetconfig(fp *Func) {
	var tmp Value
	v1, v2 := top2()
	typ := configname(v1)
	configValue(conf, typ, &tmp)
	setconfig(typ, v2)
	replace2(tmp)
}

func oGetconfig(fp *Func) {
	typ := configname(top())
	*stk(0) = Value{}
	configValue(conf, typ, stk(0))
}

// updateoldvalue sets the old value to the last value saved during the
// calculation of fp.
func updateoldvalue(fp *Func) {
	if fp.fSavedvalue.vType == V_NULL {
		return
	}
	oldvalue = fp.fSavedvalue
	fp.fSavedvalue = Value{}
}

// errorValue returns an error as a value and stores it as the last error.
func errorValue(e int) Value {
	e = max(e, 0)
	calcErrno = e
	if e > 0 {
		errcount++
	}
	if errmax >= 0 && errcount > errmax {
		mathError("Error %d caused errcount to exceed errmax", e)
	}
	return Value{vType: -e}
}

// setErrno sets the last error to e, if that is valid, and returns the old
// one.
func setErrno(e int) int {
	old := calcErrno
	if isValidErrnum(e) {
		calcErrno = e
	}
	return old
}

// setErrcount sets the number of errors to e, unless that is negative, and
// returns the old one.
func setErrcount(e int) int {
	old := errcount
	if e >= 0 {
		errcount = e
	}
	return old
}

// oInitfill fills a newly created matrix with copies of the top value.
func oInitfill(fp *Func) {
	v1, v2 := top2()
	if v1.vType != V_MAT {
		mathError("Non-matrix argument for o_initfill")
	}
	tbl := v1.vMat().mTable
	for i := range tbl {
		copyvalue(v2, &tbl[i])
	}
	sp--
}

func oShow(fp *Func, arg int) {
	switch arg {
	case 1:
		showbuiltins()
	case 2:
		showglobals()
	case 3:
		showfunctions()
	case 4:
		showobjfuncs()
	case 5:
		configPrint(conf)
		putchar('\n')
	case 6:
		showobjtypes()
	case 7:
		showfiles()
	case 8:
		showsizes()
	case 9:
		showerrors()
	case 10:
		showcustom()
	case 11:
		shownblocks()
	case 12:
		showconstants()
	case 13:
		showallglobals()
	case 14:
		showstatics()
	case 15:
		shownumbers()
	case 16:
		showredcdata()
	case 17:
		showstrings()
	case 18:
		showliterals()
	default:
		sfp := findfunc(arg - 19)
		if sfp == nil {
			printf("Function not defined\n")
			return
		}
		dumpnames = false
		dumpfunc(sfp)
	}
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
	if sp+fp.fParamcount-argcount > MAXSTACK-3 {
		mathError("Evaluation stack depth exceeded")
	}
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
	// dojump is declared once: passed to the jump functions, it is on the
	// heap.
	var dojump bool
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
			dojump = false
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

// opcodeInfo describes an opcode: its name, its kind, and its function in the
// field for that kind.
type opcodeInfo struct {
	typ   int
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

var opcodes [MAX_OPCODE + 1]opcodeInfo

// The table refers to functions that use the table, so it cannot be
// initialized in its declaration.
func init() {
	opcodes = [...]opcodeInfo{
		{typ: OPNUL, name: "NOP", fnNul: oNop},
		{typ: OPLOC, name: "LOCALADDR", fnLoc: oLocaladdr},
		{typ: OPGLB, name: "GLOBALADDR", fnGlb: oGlobaladdr},
		{typ: OPPAR, name: "PARAMADDR", fnPar: oParamaddr},
		{typ: OPLOC, name: "LOCALVALUE", fnLoc: oLocalvalue},
		{typ: OPGLB, name: "GLOBALVALUE", fnGlb: oGlobalvalue},
		{typ: OPPAR, name: "PARAMVALUE", fnPar: oParamvalue},
		{typ: OPONE, name: "NUMBER", fnOne: oNumber},
		{typ: OPTWO, name: "INDEXADDR", fnTwo: oIndexaddr},
		{typ: OPNUL, name: "PRINTRESULT", fnNul: oPrintresult},
		{typ: OPNUL, name: "ASSIGN", fnNul: oAssign},
		{typ: OPNUL, name: "ADD", fnNul: oAdd},
		{typ: OPNUL, name: "SUB", fnNul: oSub},
		{typ: OPNUL, name: "MUL", fnNul: oMul},
		{typ: OPNUL, name: "DIV", fnNul: oDiv},
		{typ: OPNUL, name: "MOD", fnNul: oMod},
		{typ: OPNUL, name: "SAVE", fnNul: oSave},
		{typ: OPNUL, name: "NEGATE", fnNul: oNegate},
		{typ: OPNUL, name: "INVERT", fnNul: oInvert},
		{typ: OPNUL, name: "INT", fnNul: oInt},
		{typ: OPNUL, name: "FRAC", fnNul: oFrac},
		{typ: OPNUL, name: "NUMERATOR", fnNul: oNumerator},
		{typ: OPNUL, name: "DENOMINATOR", fnNul: oDenominator},
		{typ: OPNUL, name: "DUPLICATE", fnNul: oDuplicate},
		{typ: OPNUL, name: "POP", fnNul: oPop},
		{typ: OPRET, name: "RETURN", fnNul: oReturn},
		{typ: OPJMP, name: "JUMPZ", fnJmp: oJumpz},
		{typ: OPJMP, name: "JUMPNZ", fnJmp: oJumpnz},
		{typ: OPJMP, name: "JUMP", fnJmp: oJump},
		{typ: OPTWO, name: "USERCALL", fnTwo: oUsercall},
		{typ: OPNUL, name: "GETVALUE", fnNul: oGetvalue},
		{typ: OPNUL, name: "EQ", fnNul: oEq},
		{typ: OPNUL, name: "NE", fnNul: oNe},
		{typ: OPNUL, name: "LE", fnNul: oLe},
		{typ: OPNUL, name: "GE", fnNul: oGe},
		{typ: OPNUL, name: "LT", fnNul: oLt},
		{typ: OPNUL, name: "GT", fnNul: oGt},
		{typ: OPNUL, name: "PREINC", fnNul: oPreinc},
		{typ: OPNUL, name: "PREDEC", fnNul: oPredec},
		{typ: OPNUL, name: "POSTINC", fnNul: oPostinc},
		{typ: OPNUL, name: "POSTDEC", fnNul: oPostdec},
		{typ: OPONE, name: "DEBUG", fnOne: oDebug},
		{typ: OPONE, name: "PRINT", fnOne: oPrint},
		{typ: OPNUL, name: "ASSIGNPOP", fnNul: oAssignpop},
		{typ: OPNUL, name: "ZERO", fnNul: oZero},
		{typ: OPNUL, name: "ONE", fnNul: oOne},
		{typ: OPNUL, name: "PRINTEOL", fnNul: oPrinteol},
		{typ: OPNUL, name: "PRINTSPACE", fnNul: oPrintspace},
		{typ: OPONE, name: "PRINTSTR", fnOne: oPrintstring},
		{typ: OPNUL, name: "DUPVALUE", fnNul: oDupvalue},
		{typ: OPNUL, name: "OLDVALUE", fnNul: oOldvalue},
		{typ: OPNUL, name: "QUO", fnNul: oQuo},
		{typ: OPNUL, name: "POWER", fnNul: oPower},
		{typ: OPONE, name: "QUIT", fnOne: oQuit},
		{typ: OPTWO, name: "CALL", fnTwo: oCall},
		{typ: OPNUL, name: "GETEPSILON", fnNul: oGetepsilon},
		{typ: OPNUL, name: "AND", fnNul: oAnd},
		{typ: OPNUL, name: "OR", fnNul: oOr},
		{typ: OPNUL, name: "NOT", fnNul: oNot},
		{typ: OPNUL, name: "ABS", fnNul: oAbs},
		{typ: OPNUL, name: "SGN", fnNul: oSgn},
		{typ: OPNUL, name: "ISINT", fnNul: oIsint},
		{typ: OPJMP, name: "CONDORJUMP", fnJmp: oCondorjump},
		{typ: OPJMP, name: "CONDANDJUMP", fnJmp: oCondandjump},
		{typ: OPNUL, name: "SQUARE", fnNul: oSquare},
		{typ: OPONE, name: "STRING", fnOne: oString},
		{typ: OPNUL, name: "ISNUM", fnNul: oIsnum},
		{typ: OPNUL, name: "UNDEF", fnNul: oUndef},
		{typ: OPNUL, name: "ISNULL", fnNul: oIsnull},
		{typ: OPARG, name: "ARGVALUE", fnArg: oArgvalue},
		{typ: OPONE, name: "MATCREATE", fnOne: oMatcreate},
		{typ: OPNUL, name: "ISMAT", fnNul: oIsmat},
		{typ: OPNUL, name: "ISSTR", fnNul: oIsstr},
		{typ: OPNUL, name: "GETCONFIG", fnNul: oGetconfig},
		{typ: OPNUL, name: "LEFTSHIFT", fnNul: oLeftshift},
		{typ: OPNUL, name: "RIGHTSHIFT", fnNul: oRightshift},
		{typ: OPJMP, name: "CASEJUMP", fnJmp: oCasejump},
		{typ: OPNUL, name: "ISODD", fnNul: oIsodd},
		{typ: OPNUL, name: "ISEVEN", fnNul: oIseven},
		{typ: OPNUL, name: "FIADDR", fnNul: oFiaddr},
		{typ: OPNUL, name: "FIVALUE", fnNul: oFivalue},
		{typ: OPNUL, name: "ISREAL", fnNul: oIsreal},
		{typ: OPONE, name: "IMAGINARY", fnOne: oImaginary},
		{typ: OPNUL, name: "RE", fnNul: oRe},
		{typ: OPNUL, name: "IM", fnNul: oIm},
		{typ: OPNUL, name: "CONJUGATE", fnNul: oConjugate},
		{typ: OPONE, name: "OBJCREATE", fnOne: oObjcreate},
		{typ: OPNUL, name: "ISOBJ", fnNul: oIsobj},
		{typ: OPNUL, name: "NORM", fnNul: oNorm},
		{typ: OPONE, name: "ELEMADDR", fnOne: oElemaddr},
		{typ: OPONE, name: "ELEMVALUE", fnOne: oElemvalue},
		{typ: OPNUL, name: "ISTYPE", fnNul: oIstype},
		{typ: OPNUL, name: "SCALE", fnNul: oScale},
		{typ: OPNUL, name: "ISLIST", fnNul: oIslist},
		{typ: OPNUL, name: "SWAP", fnNul: oSwap},
		{typ: OPNUL, name: "ISSIMPLE", fnNul: oIssimple},
		{typ: OPNUL, name: "CMP", fnNul: oCmp},
		{typ: OPNUL, name: "SETCONFIG", fnNul: oSetconfig},
		{typ: OPNUL, name: "SETEPSILON", fnNul: oSetepsilon},
		{typ: OPNUL, name: "ISFILE", fnNul: oIsfile},
		{typ: OPNUL, name: "ISASSOC", fnNul: oIsassoc},
		{typ: OPSTI, name: "INITSTATIC", fnNul: oNop},
		{typ: OPONE, name: "ELEMINIT", fnOne: oEleminit},
		{typ: OPNUL, name: "ISCONFIG", fnNul: oIsconfig},
		{typ: OPNUL, name: "ISHASH", fnNul: oIshash},
		{typ: OPNUL, name: "ISRAND", fnNul: oIsrand},
		{typ: OPNUL, name: "ISRANDOM", fnNul: oIsrandom},
		{typ: OPONE, name: "SHOW", fnOne: oShow},
		{typ: OPNUL, name: "INITFILL", fnNul: oInitfill},
		{typ: OPNUL, name: "ASSIGNBACK", fnNul: oAssignback},
		{typ: OPNUL, name: "TEST", fnNul: oTest},
		{typ: OPNUL, name: "ISDEFINED", fnNul: oIsdefined},
		{typ: OPNUL, name: "ISOBJTYPE", fnNul: oIsobjtype},
		{typ: OPNUL, name: "ISBLK", fnNul: oIsblock},
		{typ: OPNUL, name: "PTR", fnNul: oPtr},
		{typ: OPNUL, name: "DEREF", fnNul: oDeref},
		{typ: OPNUL, name: "ISOCTET", fnNul: oIsoctet},
		{typ: OPNUL, name: "ISPTR", fnNul: oIsptr},
		{typ: OPNUL, name: "SAVEVAL", fnNul: oSetsaveval},
		{typ: OPNUL, name: "LINKS", fnNul: oLinks},
		{typ: OPNUL, name: "BIT", fnNul: oBit},
		{typ: OPNUL, name: "COMP", fnNul: oComp},
		{typ: OPNUL, name: "XOR", fnNul: oXor},
		{typ: OPNUL, name: "HIGHBIT", fnNul: oHighbit},
		{typ: OPNUL, name: "LOWBIT", fnNul: oLowbit},
		{typ: OPNUL, name: "CONTENT", fnNul: oContent},
		{typ: OPNUL, name: "HASHOP", fnNul: oHashop},
		{typ: OPNUL, name: "BACKSLASH", fnNul: oBackslash},
		{typ: OPNUL, name: "SETMINUS", fnNul: oSetminus},
		{typ: OPNUL, name: "PLUS", fnNul: oPlus},
		{typ: OPJMP, name: "JUMPNN", fnJmp: oJumpnn},
		{typ: OPONE, name: "ABORT", fnOne: oAbort},
	}
}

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

// compareCopy is comparevalue on a copy of v2, so that the caller's own
// variable does not escape.
func compareCopy(v1 *Value, v2 Value) bool { return comparevalue(v1, &v2) }

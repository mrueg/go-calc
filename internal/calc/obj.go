package calc

// Objects: user defined types with user defined operations.

// Kinds of return values of object routines.
const (
	A_VALUE = 0 // returns a value
	A_INT   = 1 // returns an integer
	A_UNDEF = 2 // returns nothing
)

// Defaults for undefined object routines.
const (
	ERR_NONE   = 0 // no default, an error
	ERR_PRINT  = 1 // print the elements
	ERR_CMP    = 2 // compare the elements
	ERR_TEST   = 3 // test the elements
	ERR_POW    = 4 // multiply
	ERR_ONE    = 5 // return 1
	ERR_INC    = 6 // add 1
	ERR_DEC    = 7 // subtract 1
	ERR_SQUARE = 8 // multiply by itself
	ERR_VALUE  = 9 // return the value
	ERR_ASSIGN = 10
)

type objectinfoEntry struct {
	args    int
	retval  int
	error   int
	name    string
	comment string
}

var objectinfo = []objectinfoEntry{
	{1, A_UNDEF, ERR_PRINT, "print", "print value, default prints elements"},
	{1, A_VALUE, ERR_ONE, "one", "multiplicative identity, default is 1"},
	{1, A_INT, ERR_TEST, "test", "logical test (false,true => 0,1), default tests elements"},
	{2, A_VALUE, ERR_NONE, "add", ""},
	{2, A_VALUE, ERR_NONE, "sub", ""},
	{1, A_VALUE, ERR_NONE, "neg", "negative"},
	{2, A_VALUE, ERR_NONE, "mul", ""},
	{2, A_VALUE, ERR_NONE, "div", "non-integral division"},
	{1, A_VALUE, ERR_NONE, "inv", "multiplicative inverse"},
	{2, A_VALUE, ERR_NONE, "abs", "absolute value within given error"},
	{1, A_VALUE, ERR_NONE, "norm", "square of absolute value"},
	{1, A_VALUE, ERR_NONE, "conj", "conjugate"},
	{2, A_VALUE, ERR_POW, "pow", "integer power, default does multiply, square, inverse"},
	{1, A_VALUE, ERR_NONE, "sgn", "sign of value (-1, 0, 1)"},
	{2, A_INT, ERR_CMP, "cmp", "equality (equal,nonequal => 0,1), default tests elements"},
	{2, A_VALUE, ERR_NONE, "rel", "relative order, positive for >, etc."},
	{3, A_VALUE, ERR_NONE, "quo", "integer quotient"},
	{3, A_VALUE, ERR_NONE, "mod", "remainder of division"},
	{1, A_VALUE, ERR_NONE, "int", "integer part"},
	{1, A_VALUE, ERR_NONE, "frac", "fractional part"},
	{1, A_VALUE, ERR_INC, "inc", "increment, default adds 1"},
	{1, A_VALUE, ERR_DEC, "dec", "decrement, default subtracts 1"},
	{1, A_VALUE, ERR_SQUARE, "square", "default multiplies by itself"},
	{2, A_VALUE, ERR_NONE, "scale", "multiply by power of 2"},
	{2, A_VALUE, ERR_NONE, "shift", "shift left by n bits (right if negative)"},
	{3, A_VALUE, ERR_NONE, "round", "round to given number of decimal places"},
	{3, A_VALUE, ERR_NONE, "bround", "round to given number of binary places"},
	{3, A_VALUE, ERR_NONE, "root", "root of value within given error"},
	{3, A_VALUE, ERR_NONE, "sqrt", "square root within given error"},
	{2, A_VALUE, ERR_NONE, "or", "bitwise or"},
	{2, A_VALUE, ERR_NONE, "and", "bitwise and"},
	{1, A_VALUE, ERR_NONE, "not", "logical not"},
	{1, A_VALUE, ERR_NONE, "fact", "factorial or postfix !"},
	{1, A_VALUE, ERR_VALUE, "min", "value for min(...)"},
	{1, A_VALUE, ERR_VALUE, "max", "value for max(...)"},
	{1, A_VALUE, ERR_VALUE, "sum", "value for sum(...)"},
	{2, A_UNDEF, ERR_ASSIGN, "assign", "assign, defaults to a = b"},
	{2, A_VALUE, ERR_NONE, "xor", "value for binary ~"},
	{1, A_VALUE, ERR_NONE, "comp", "value for unary ~"},
	{1, A_VALUE, ERR_NONE, "content", "unary hash op"},
	{2, A_VALUE, ERR_NONE, "hashop", "binary hash op"},
	{1, A_VALUE, ERR_NONE, "backslash", "unary backslash op"},
	{2, A_VALUE, ERR_NONE, "setminus", "binary backslash op"},
	{1, A_VALUE, ERR_NONE, "plus", "unary + op"},
}

var (
	objectnames StringHead       // names of object types
	elements    StringHead       // names of elements of objects
	objects     []*ObjectActions // object types, by index
)

// showobjfuncs lists the object routines that can be defined.
func showobjfuncs() {
	printf("\nThe following object routines are definable.\n")
	printf("Note: xx represents the actual object type name.\n\n")
	printf("Name    Args    Comments\n")
	for _, oip := range objectinfo {
		printf("xx_%-8s %d      %s\n", oip.name, oip.args, oip.comment)
	}
	printf("\n")
}

// objcall performs an action on objects, calling the user defined routine
// for it or doing the default action.
func objcall(action int, v1, v2, v3 *Value) Value {
	var val, tmp Value
	if action < 0 || action > OBJ_MAXFUNC {
		mathError("Illegal action for object call")
	}
	oip := &objectinfo[action]
	var oap *ObjectActions
	switch {
	case v1 != nil && v1.vType == V_OBJ:
		oap = v1.vObj().oActions
	case v2 != nil && v2.vType == V_OBJ:
		oap = v2.vObj().oActions
	default:
		mathError("Object routine called with non-object")
	}
	index := oap.oaIndices[action]
	if index < 0 {
		tname := namestr(&objectnames, oap.oaIndex)
		if len(tname) > SYMBOLSIZE-1-len(oip.name) {
			mathError("namestr returned a strong too long!!!")
		}
		index = adduserfunc(tname + "_" + oip.name)
		oap.oaIndices[action] = index
	}
	var fp *Func
	if index >= 0 {
		fp = findfunc(index)
	}
	if fp == nil {
		switch oip.error {
		case ERR_PRINT:
			objprint(v1.vObj())
			val.vType = V_NULL
		case ERR_CMP:
			val.vType = V_INT
			if v1.vType != v2.vType {
				val.setInt(1)
				return val
			}
			val.setInt(b2i(objcmp(v1.vObj(), v2.vObj())))
		case ERR_TEST:
			val.vType = V_INT
			val.setInt(b2i(objtest(v1.vObj())))
		case ERR_POW:
			if v2.vType != V_NUM {
				mathError("Non-real power")
			}
			val = objpowi(v1, v2.vNum())
		case ERR_ONE:
			val.vType = V_NUM
			val.setNum(qone)
		case ERR_INC:
			tmp.vType = V_NUM
			tmp.setNum(qone)
			val = objcall(OBJ_ADD, v1, &tmp, nil)
		case ERR_DEC:
			tmp.vType = V_NUM
			tmp.setNum(qone)
			val = objcall(OBJ_SUB, v1, &tmp, nil)
		case ERR_SQUARE:
			val = objcall(OBJ_MUL, v1, v1, nil)
		case ERR_VALUE:
			copyvalue(v1, &val)
		case ERR_ASSIGN:
			copyvalue(v2, &tmp)
			tmp.vSubtype |= v1.vSubtype
			freevalue(v1)
			*v1 = tmp
			val = Value{}
		default:
			mathError("Function \"%s\" is undefined", namefunc(index))
		}
		return val
	}
	if oip.args > 3 {
		mathError("Bad number of args to calculate")
	}
	for _, v := range []*Value{v1, v2, v3}[:oip.args] {
		sp++
		stk(0).vType = V_ADDR
		stk(0).vSubtype = V_NOSUBTYPE
		stk(0).setAddr(v)
	}
	calculate(fp, oip.args)
	switch oip.retval {
	case A_VALUE:
		val = *stk(0)
		*stk(0) = Value{}
		sp--
		return val
	case A_UNDEF:
		freevalue(stk(0))
		sp--
		val.vType = V_NULL
	case A_INT:
		if stk(0).vType != V_NUM || qisfrac(stk(0).vNum()) {
			mathError("Integer return value required")
		}
		index = qtoi(stk(0).vNum())
		*stk(0) = Value{}
		sp--
		val.vType = V_INT
		val.setInt(index)
	default:
		mathError("Bad object return")
	}
	return val
}

// objprint prints the elements of an object.
func objprint(op *Object) {
	mathFmt("obj %s {", namestr(&objectnames, op.oActions.oaIndex))
	for i := 0; i < op.oActions.oaCount; i++ {
		if i != 0 {
			mathStr(", ")
		}
		printvalue(&op.oTable[i], PRINT_SHORT|PRINT_UNAMBIG)
	}
	mathChr('}')
}

// objtest reports whether an object has a nonzero element.
func objtest(op *Object) bool {
	for i := op.oActions.oaCount - 1; i >= 0; i-- {
		if testvalue(&op.oTable[i]) {
			return true
		}
	}
	return false
}

// objcmp reports whether two objects differ.
func objcmp(op1, op2 *Object) bool {
	if op1.oActions != op2.oActions {
		return true
	}
	for i := op1.oActions.oaCount - 1; i >= 0; i-- {
		if comparevalue(&op1.oTable[i], &op2.oTable[i]) {
			return true
		}
	}
	return false
}

// objpowi raises an object to an integer power with the object routines
// for squaring, multiplying and inverting.
func objpowi(vp *Value, q *Number) Value {
	if qisfrac(q) {
		mathError("Raising object to non-integral power")
	}
	if zge31b(q.num) {
		mathError("Raising object to very large power")
	}
	power := ztolong(q.num)
	if qisneg(q) {
		power = -power
	}
	switch power {
	case 0:
		return objcall(OBJ_ONE, vp, nil, nil)
	case 1:
		var res Value
		res.vType = V_OBJ
		res.setObj(objcopy(vp.vObj()))
		return res
	case -1:
		return objcall(OBJ_INV, vp, nil, nil)
	case 2:
		return objcall(OBJ_SQUARE, vp, nil, nil)
	}
	if power < 0 {
		power = -power
	}
	bit := uint64(TOPFULL)
	for bit&uint64(power) == 0 {
		bit >>= 1
	}
	bit >>= 1
	res := objcall(OBJ_SQUARE, vp, nil, nil)
	if bit&uint64(power) != 0 {
		res = objcall(OBJ_MUL, &res, vp, nil)
	}
	for bit >>= 1; bit != 0; bit >>= 1 {
		res = objcall(OBJ_SQUARE, &res, nil, nil)
		if bit&uint64(power) != 0 {
			res = objcall(OBJ_MUL, &res, vp, nil)
		}
	}
	if qisneg(q) {
		return objcall(OBJ_INV, &res, nil, nil)
	}
	return res
}

// defineobject defines an object type with the given element indices.  It
// returns 0 on success or if the same type is defined again, and 1 if a
// different type of that name exists.
func defineobject(name string, indices []int, count int) int {
	hp := &objectnames
	if index := findstr(hp, name); index >= 0 {
		oap := objects[index]
		if oap.oaCount == count {
			for i := 0; ; i++ {
				if i >= count {
					return 0
				}
				if oap.oaElements[i] != indices[i] {
					break
				}
			}
		}
		return 1
	}
	oap := &ObjectActions{oaCount: count, oaElements: make([]int, count)}
	for i := range oap.oaIndices {
		oap.oaIndices[i] = -1
	}
	copy(oap.oaElements, indices[:count])
	addstr(hp, name)
	oap.oaIndex = findstr(hp, name)
	objects = append(objects, nil)
	objects[oap.oaIndex] = oap
	return 0
}

// checkobject returns the index of an object type or -1.
func checkobject(name string) int { return findstr(&objectnames, name) }

// addelement returns the index of an element name, adding it if needed.
func addelement(name string) int {
	if index := findstr(&elements, name); index >= 0 {
		return index
	}
	addstr(&elements, name)
	return findstr(&elements, name)
}

// findelement returns the index of an element name or -1.
func findelement(name string) int { return findstr(&elements, name) }

func objtypename(index int) string { return namestr(&objectnames, index) }

// objoffset returns the position of an element in an object or -1.
func objoffset(op *Object, index int) int {
	oap := op.oActions
	for offset := oap.oaCount - 1; offset >= 0; offset-- {
		if oap.oaElements[offset] == index {
			return offset
		}
	}
	return -1
}

// objalloc returns a new object of a type with all elements zero.
func objalloc(index int) *Object {
	if index < 0 || index >= len(objects) {
		mathError("Allocating bad object index")
	}
	oap := objects[index]
	if oap == nil {
		mathError("Object type not defined")
	}
	op := &Object{oActions: oap, oTable: make([]Value, oap.oaCount)}
	for i := range op.oTable {
		op.oTable[i].vType = V_NUM
		op.oTable[i].setNum(qzero)
	}
	return op
}

func objfree(op *Object) {}

// objcopy returns a copy of an object.
func objcopy(op *Object) *Object {
	np := &Object{oActions: op.oActions, oTable: make([]Value, op.oActions.oaCount)}
	for i := range np.oTable {
		copyvalue(&op.oTable[i], &np.oTable[i])
	}
	return np
}

// showobjtypes lists the object types.
func showobjtypes() {
	if len(objectnames.list) == 0 {
		printf("No object types defined\n")
		return
	}
	for index := range objectnames.list {
		oap := objects[index]
		printf("\t%s\t{", namestr(&objectnames, index))
		for i := 0; i < oap.oaCount; i++ {
			if i != 0 {
				printf(",")
			}
			printf("%s", namestr(&elements, oap.oaElements[i]))
		}
		printf("}\n")
	}
}

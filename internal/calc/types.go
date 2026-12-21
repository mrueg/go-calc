package calc

// Value is a value of the calc language.  The integer payload is used by
// V_INT and V_FILE, all other types keep a pointer to their data in p.
// Negative types are error codes.
type Value struct {
	vType    int
	vSubtype uint32
	i        int
	p        any
}

func (v *Value) vInt() int      { return v.i }
func (v *Value) vFile() int     { return v.i }
func (v *Value) vNum() *Number  { x, _ := v.p.(*Number); return x }
func (v *Value) vCom() *Complex { x, _ := v.p.(*Complex); return x }
func (v *Value) vAddr() *Value  { x, _ := v.p.(*Value); return x }

// isNilNumber reports whether the number in v is missing, whether v holds a
// real or a complex number.  It stands for C's test of v_num or v_com
// against NULL, which share a union; the setters store a nil pointer as nil.
func (v *Value) isNilNumber() bool { return v.p == nil }

func (v *Value) vStr() *String    { x, _ := v.p.(*String); return x }
func (v *Value) vMat() *Matrix    { x, _ := v.p.(*Matrix); return x }
func (v *Value) vList() *List     { x, _ := v.p.(*List); return x }
func (v *Value) vAssoc() *Assoc   { x, _ := v.p.(*Assoc); return x }
func (v *Value) vObj() *Object    { x, _ := v.p.(*Object); return x }
func (v *Value) vRand() *Rand     { x, _ := v.p.(*Rand); return x }
func (v *Value) vRandom() *Random { x, _ := v.p.(*Random); return x }
func (v *Value) vConfig() *Config { x, _ := v.p.(*Config); return x }
func (v *Value) vHash() *Hash     { x, _ := v.p.(*Hash); return x }
func (v *Value) vBlock() *Block   { x, _ := v.p.(*Block); return x }
func (v *Value) vOctet() Octet    { x, _ := v.p.(Octet); return x }
func (v *Value) vNblock() *Nblock { x, _ := v.p.(*Nblock); return x }

// setp stores the pointer x in v, a nil pointer as nil, so that a missing
// value is always v.p == nil whatever its type.
func setp[T any](v *Value, x *T) {
	if x == nil {
		v.p = nil
	} else {
		v.p = x
	}
}

func (v *Value) setInt(x int)        { v.i = x }
func (v *Value) setFile(x int)       { v.i = x }
func (v *Value) setNum(x *Number)    { setp(v, x) }
func (v *Value) setCom(x *Complex)   { setp(v, x) }
func (v *Value) setAddr(x *Value)    { setp(v, x) }
func (v *Value) setStr(x *String)    { setp(v, x) }
func (v *Value) setMat(x *Matrix)    { setp(v, x) }
func (v *Value) setList(x *List)     { setp(v, x) }
func (v *Value) setAssoc(x *Assoc)   { setp(v, x) }
func (v *Value) setObj(x *Object)    { setp(v, x) }
func (v *Value) setRand(x *Rand)     { setp(v, x) }
func (v *Value) setRandom(x *Random) { setp(v, x) }
func (v *Value) setConfig(x *Config) { setp(v, x) }
func (v *Value) setHash(x *Hash)     { setp(v, x) }
func (v *Value) setBlock(x *Block)   { setp(v, x) }
func (v *Value) setOctet(x Octet)    { v.p = x }
func (v *Value) setNblock(x *Nblock) { setp(v, x) }

// String is a calc string.  Strings may contain NUL bytes, and their
// contents may be changed in place by assignments to octets.
type String struct {
	sStr []byte
}

// Octet refers to a single byte of a string or block.
type Octet struct {
	str *String
	blk *Block
	i   int
}

// buf returns the bytes the octet points into.
func (o Octet) buf() []byte {
	if o.str != nil {
		return o.str.sStr
	}
	if o.blk != nil {
		return o.blk.data
	}
	return nil
}

func (o Octet) get() uint8 {
	if b := o.buf(); o.i < len(b) {
		return b[o.i]
	}
	return 0
}

func (o Octet) set(c uint8) {
	if b := o.buf(); o.i < len(b) {
		b[o.i] = c
	}
}

// Matrix is a matrix of up to MAXDIM dimensions.
type Matrix struct {
	mDim   int
	mSize  int
	mMin   [MAXDIM]int
	mMax   [MAXDIM]int
	mTable []Value
}

// ListElem is an element of a doubly linked List.
type ListElem struct {
	eNext, ePrev *ListElem
	eValue       Value
}

// List is a list of values.  The most recently indexed element is cached.
type List struct {
	lFirst, lLast, lCache *ListElem
	lCacheindex, lCount   int
}

// AssocElem is an element of an association.
type AssocElem struct {
	eNext    *AssocElem
	eDim     int
	eHash    uint32
	eValue   Value
	eIndices []Value
}

// Assoc is an association: a hash table indexed by up to MAXDIM values.
type Assoc struct {
	aCount, aSize int
	aTable        []*AssocElem
}

// ObjectActions describes an object type.
type ObjectActions struct {
	oaIndex    int                  // index of the object type
	oaCount    int                  // number of elements
	oaIndices  [OBJ_MAXFUNC + 1]int // function indices for actions
	oaElements []int                // element indices
}

// Object is an instance of an object type.
type Object struct {
	oActions *ObjectActions
	oTable   []Value
}

// Global is a global or static variable.
type Global struct {
	gFilescope int
	gFuncscope int
	gName      string
	gValue     Value
	gNext      *Global
}

// Func is a compiled function.  Pointer operands of opcodes are stored in
// fPtrs, with the opcode stream holding the index.
type Func struct {
	fLocalcount int
	fParamcount int
	fName       string
	fSavedvalue Value
	fOpcodes    []int
	fPtrs       []any
}

// Label is a jump target during compilation.
type Label struct {
	lOffset int
	lChain  int
	lName   string
}

// NameType associates a name with a code.
type NameType struct {
	name string
	typ  int
}

// StringHead is a table of names, referred to by index.
type StringHead struct {
	list  []string
	index map[string]int
}

// add returns the octet n places further.
func (o Octet) add(n int) Octet { o.i += n; return o }

// diff returns the distance from o2 to o.
func (o Octet) diff(o2 Octet) int { return o.i - o2.i }

// ptr returns the address of the octet, for printing.
func (o Octet) ptr() *byte {
	if b := o.buf(); o.i < len(b) {
		return &b[o.i]
	}
	return nil
}

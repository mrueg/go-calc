package calc

import "unsafe"

// The evaluation stack.  sp is the index of the top element; element 0 is
// never used.  The interpreter stops above MAXSTACK-3; the additional elements
// are for an opcode that pushes the three arguments of an object function.
var (
	stackarray [MAXSTACK + 1]Value
	sp         int
	calcDepth  int
)

// stk returns a pointer to the value n places above the top of the stack.
func stk(n int) *Value { return &stackarray[sp+n] }

// push puts a value on the stack.
func push(v Value) {
	sp++
	stackarray[sp] = v
}

// pop removes the top value from the stack and returns it.
func pop() Value {
	v := stackarray[sp]
	stackarray[sp] = Value{}
	sp--
	return v
}

// deref returns the value that v is the address of, or v itself.
func deref(v *Value) *Value {
	if v.vType == V_ADDR {
		return v.vAddr()
	}
	return v
}

// top returns the top value of the stack, following an address.
func top() *Value { return deref(stk(0)) }

// top2 returns the two top values of the stack, following addresses.
func top2() (v1, v2 *Value) { return deref(stk(-1)), deref(stk(0)) }

// replace2 replaces the two top values of the stack by v.
func replace2(v Value) {
	sp--
	stackarray[sp] = v
}

// initstack empties the stack.
func initstack() {
	clear(stackarray[:])
	sp = 0
	calcDepth = 0
}

// The functions below return a value of the calc type for their argument.  A
// nil pointer gives a value without data.

func numValue(q *Number) Value {
	v := Value{vType: V_NUM}
	v.setNum(q)
	return v
}

// boolValue returns the number 1 or 0.
func boolValue(b bool) Value {
	if b {
		return numValue(qone)
	}
	return numValue(qzero)
}

func comValue(c *Complex) Value {
	v := Value{vType: V_COM}
	v.setCom(c)
	return v
}

// complexValue returns a complex number, as a real one if it is real.
func complexValue(c *Complex) Value {
	if cisreal(c) {
		return numValue(c.real)
	}
	return comValue(c)
}

func strValue(s *String) Value {
	v := Value{vType: V_STR}
	v.setStr(s)
	return v
}

func listValue(lp *List) Value {
	v := Value{vType: V_LIST}
	v.setList(lp)
	return v
}

func matValue(mp *Matrix) Value {
	v := Value{vType: V_MAT}
	v.setMat(mp)
	return v
}

func fileValue(id int) Value { return Value{vType: V_FILE, i: id} }

func blockValue(blk *Block) Value {
	v := Value{vType: V_BLOCK}
	v.setBlock(blk)
	return v
}

func nblockValue(nblk *Nblock) Value {
	v := Value{vType: V_NBLOCK}
	v.setNblock(nblk)
	return v
}

// popv removes the top value from the stack and returns a pointer to it,
// which stays valid until the next push.
func popv() *Value {
	sp--
	return &stackarray[sp+1]
}

// copyoctet returns the octet a value assigns.
func copyoctet(vp *Value) uint8 {
	var b [1]byte
	copy2octet(vp, b[:])
	return b[0]
}

// vdiff returns the distance between two values of the same array.
func vdiff(p, q *Value) int {
	return int((int64(uintptr(unsafe.Pointer(p))) - int64(uintptr(unsafe.Pointer(q)))) / int64(unsafe.Sizeof(Value{})))
}

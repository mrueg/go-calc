package calc

import "unsafe"

// The evaluation stack.  sp is the index of the top element; element 0 is
// never used.
var (
	stackarray [MAXSTACK]Value
	sp         int
	calcDepth  int
)

// stk returns a pointer to the value n places above the top of the stack.
func stk(n int) *Value { return &stackarray[sp+n] }

// vinc returns p moved by n values.  p must point into an array of values
// and the result must stay within it, as with C pointer arithmetic.
func vinc(p *Value, n int) *Value {
	return (*Value)(unsafe.Add(unsafe.Pointer(p), n*int(unsafe.Sizeof(Value{}))))
}

// stackindex returns the index in the stack of a value on it.
func stackindex(p *Value) int {
	return int((uintptr(unsafe.Pointer(p)) - uintptr(unsafe.Pointer(&stackarray[0]))) / unsafe.Sizeof(Value{}))
}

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

// initstack empties the stack.
func initstack() {
	for sp > 0 {
		pop()
	}
	calcDepth = 0
}

func numValue(q *Number) Value {
	v := Value{vType: V_NUM}
	v.setNum(q)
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

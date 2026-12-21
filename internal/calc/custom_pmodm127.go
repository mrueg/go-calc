package calc

import "math/big"

// cPmodm127 computes 2^(2^127-1) mod q (custom/c_pmodm127.c).  The C
// version uses its own Barrett style reduction; the result is the same.
func cPmodm127(name string, count int, vals []*Value) Value {
	if vals[0].vType != V_NUM {
		mathError("Non-numeric argument for pmodm127")
	}
	if qisfrac(vals[0].vNum()) {
		mathError("Non-integer argument for pmodm127")
	}
	if qisneg(vals[0].vNum()) || qiszero(vals[0].vNum()) {
		mathError("argument for pmodm127 <= 0")
	}
	q := vals[0].vNum().num
	r := new(big.Int).Lsh(big.NewInt(1), 255)
	for i := 8; i < 127; i++ {
		if r.Cmp(q) >= 0 {
			r.Mod(r, q)
		}
		r.Mul(r, r)
		r.Lsh(r, 1)
	}
	if r.Cmp(q) >= 0 {
		r.Mod(r, q)
	}
	var result Value
	n := qalloc()
	n.num = r
	result.vType = V_NUM
	result.setNum(n)
	return result
}

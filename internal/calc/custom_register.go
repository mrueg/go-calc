package calc

// CUSTOM_REG_MAX is the highest custom register number.
const CUSTOM_REG_MAX = 31

var customReg [CUSTOM_REG_MAX + 1]Value

func init() {
	for i := range customReg {
		customReg[i].vType = V_NUM
		customReg[i].setNum(itoq(0))
	}
}

// cRegister gets, and optionally sets, a custom register
// (custom/c_register.c).
func cRegister(name string, count int, vals []*Value) Value {
	var result Value
	if vals[0].vType != V_NUM {
		mathError("Non-numeric register number")
	}
	if qisfrac(vals[0].vNum()) {
		mathError("Non-integer register number")
	}
	if qisneg(vals[0].vNum()) {
		mathError("register number < 0")
	}
	if !qistiny(vals[0].vNum()) {
		mathError("register is huge")
	}
	reg := qtoi(vals[0].vNum())
	if reg > CUSTOM_REG_MAX {
		mathError("register is larger than CUSTOM_REG_MAX")
	}
	copyvalue(&customReg[reg], &result)
	if count == 2 {
		copyvalue(vals[1], &customReg[reg])
	}
	return result
}

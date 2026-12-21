package calc

// cDevnull does nothing (custom/c_devnull.c).
func cDevnull(name string, count int, vals []*Value) Value {
	return Value{vType: V_NULL}
}

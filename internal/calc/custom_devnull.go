package calc

// cDevnull does nothing (custom/c_devnull.c).
func cDevnull(name string, vals []*Value) Value {
	return Value{}
}

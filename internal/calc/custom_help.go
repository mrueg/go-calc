package calc

// cHelp gives help for a custom function (custom/c_help.c).
func cHelp(name string, count int, vals []*Value) Value {
	if vals[0].vType != V_STR {
		mathError("custom help arg 1 must be a string")
	}
	customhelp(vals[0].vStr().text())
	return Value{vType: V_NULL}
}

// customhelp shows the help file custhelp/name.
func customhelp(name string) {
	if name == "" {
		name = "help"
	}
	givehelp("custhelp/" + name)
}

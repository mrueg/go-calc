package calc

// MAX_CUSTOM_ARGS is the most arguments a custom function may take.
const MAX_CUSTOM_ARGS = 100

// customFunc describes a custom builtin, called through custom().
type customFunc struct {
	name    string
	desc    string
	minargs int
	maxargs int
	fn      func(name string, count int, vals []*Value) Value
}

// cust lists the custom functions; filled in by custtbl.go.
var cust []customFunc

// E_CUSTOM_ERROR is returned when custom() is used without -C.
const E_CUSTOM_ERROR = E_NO_C_ARG

// custom calls a custom function by name.
func custom(name string, count int, vals []*Value) Value {
	for i := range cust {
		p := &cust[i]
		if name == p.name {
			if count < p.minargs {
				mathError("Too few arguments for custom function \"%s\"", p.name)
			}
			if count > p.maxargs {
				mathError("Too many arguments for custom function \"%s\"", p.name)
			}
			return p.fn(name, count, vals)
		}
	}
	return errorValue(E_UNK_CUSTOM)
}

// showcustom lists the custom functions.
func showcustom() {
	if !allowCustom {
		eprintf("%sCalc must be run with a -C argument to show custom functions\n", tern(conf.tabOk, "\t", ""))
		return
	}
	printf("\nName\tArgs\tDescription\n\n")
	for _, p := range cust {
		printf("%-9s ", p.name)
		switch {
		case p.maxargs == MAX_CUSTOM_ARGS:
			printf("%d+    ", p.minargs)
		case p.minargs == p.maxargs:
			printf("%-6d", p.minargs)
		default:
			printf("%d-%-4d", p.minargs, p.maxargs)
		}
		printf("%s\n", p.desc)
	}
	printf("\n")
}

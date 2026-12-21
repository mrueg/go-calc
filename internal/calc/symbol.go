package calc

const HASHSIZE = 37 // number of buckets of the symbol table

var (
	filescope   int // file scope level for static variables
	funcscope   int // function scope level for static variables
	localnames  StringHead
	paramnames  StringHead
	globalhash  [HASHSIZE]*Global
	statictable []*Global // static variables no longer in scope
)

func hashsym(n string) int {
	return (int(n[0])*123 + int(n[len(n)-1])*135 + len(n)*157) % HASHSIZE
}

// initglobals empties the symbol table.
func initglobals() {
	clear(globalhash[:])
	filescope = SCOPE_STATIC
	funcscope = 0
}

// addglobal returns the global or static variable of a name in the current
// scope, defining it if needed.
func addglobal(name string, isstatic bool) *Global {
	newfilescope, newfuncscope := SCOPE_GLOBAL, 0
	if isstatic {
		newfilescope, newfuncscope = filescope, funcscope
	}
	if name == "" {
		return nil
	}
	hp := &globalhash[hashsym(name)]
	for sp := *hp; sp != nil; sp = sp.gNext {
		if sp.gName == name && sp.gFilescope == newfilescope && sp.gFuncscope == newfuncscope {
			return sp
		}
	}
	sp := &Global{gName: name, gFilescope: newfilescope, gFuncscope: newfuncscope, gNext: *hp}
	sp.gValue = numValue(qzero)
	*hp = sp
	return sp
}

// findglobal returns the variable of a name in the innermost scope or nil.
func findglobal(name string) *Global {
	if name == "" {
		return nil
	}
	var best *Global
	for sp := globalhash[hashsym(name)]; sp != nil; sp = sp.gNext {
		if sp.gName == name && (best == nil || sp.gFilescope > best.gFilescope || sp.gFuncscope > best.gFuncscope) {
			best = sp
		}
	}
	return best
}

// globalname: Return the name of a global variable given its address.
//
// given:
//
//	sp              address of global pointer
func globalname(sp *Global) string {
	if sp != nil {
		return sp.gName
	}
	return ""
}

// showglobals: Show the value of all real-number valued global variables, displaying
// only the head and tail of very large numerators and denominators.
// Static variables are not included.
func showglobals() {
	var sp *Global
	count := 0
	for h := len(globalhash) - 1; h >= 0; h-- {
		for sp = globalhash[h]; sp != nil; sp = sp.gNext {
			if sp.gValue.vType != V_NUM {
				continue
			}
			if postInc(&count) == 0 {
				printf("\nName    Digits           Value\n")
				printf("----    ------           -----\n")
			}
			printf("%-8s", sp.gName)
			if sp.gFilescope != SCOPE_GLOBAL {
				printf(" (s)")
			}
			fitprint(sp.gValue.vNum(), 50)
			printf("\n")
		}
	}
	if count == 0 {
		printf("No real-valued global variables\n")
	}
	putchar('\n')
}

func showallglobals() {
	var sp *Global
	count := 0
	for h := len(globalhash) - 1; h >= 0; h-- {
		for sp = globalhash[h]; sp != nil; sp = sp.gNext {
			if postInc(&count) == 0 {
				printf("\nName    Level    Type\n")
				printf("----    -----    -----\n")
			}
			printf("%-8s%4d     ", sp.gName, sp.gFilescope)
			printtype(&sp.gValue)
			printf("\n")
		}
	}
	if count > 0 {
		printf("\nNumber: %d\n", count)
	} else {
		printf("No global variables\n")
	}
}

func printtype(vp *Value) {
	var s string
	typ := vp.vType
	if typ < 0 {
		errsym := errnum2Errsym(-typ)
		if errsym == "" {
			printf("Error %d", -typ)
		} else {
			printf("Error %s", errsym)
		}
		return
	}
	switch typ {
	case V_NUM:
		printf("real = ")
		fitprint(vp.vNum(), 32)
		return
	case V_COM:
		printf("complex = ")
		fitprint(vp.vCom().real, 8)
		if !zisneg(vp.vCom().imag.num) {
			printf("+")
		}
		fitprint(vp.vCom().imag, 8)
		printf("i")
		return
	case V_STR:
		printf("string = \"")
		fitstring(vp.vStr().sStr, len(vp.vStr().sStr), 50)
		printf("\"")
		return
	case V_NULL:
		s = "null"
	case V_MAT:
		s = "matrix"
	case V_LIST:
		s = "list"
	case V_ASSOC:
		s = "association"
	case V_OBJ:
		printf("%s ", objtypename(vp.vObj().oActions.oaIndex))
		s = "object"
	case V_FILE:
		s = "file id"
	case V_RAND:
		s = "subtractive 100 random state"
	case V_RANDOM:
		s = "Blum random state"
	case V_CONFIG:
		s = "config state"
	case V_HASH:
		s = "hash state"
	case V_BLOCK:
		s = "unnamed block"
	case V_NBLOCK:
		s = "named block"
	case V_VPTR:
		s = "value pointer"
	case V_OPTR:
		s = "octet pointer"
	case V_SPTR:
		s = "string pointer"
	case V_NPTR:
		s = "number pointer"
	default:
		s = "???"
	}
	printf("%s", s)
}

// writeglobals: Write all normal global variables to an output file.
// Note: Currently only simple types are saved.
// Returns nonzero on error.
func writeglobals(name string) int {
	var sp *Global
	var savemode int
	fp, err := fopen(name, "w")
	if err != nil {
		return 1
	}
	mathSetfp(fp)
	for h := len(globalhash) - 1; h >= 0; h-- {
		for sp = globalhash[h]; sp != nil; sp = sp.gNext {
			switch sp.gValue.vType {
			case V_NUM, V_COM, V_STR:
			default:
				continue
			}
			mathFmt("%s = ", sp.gName)
			savemode = mathSetmode(MODE_HEX)
			printvalue(&sp.gValue, PRINT_UNAMBIG)
			mathSetmode(savemode)
			mathStr(";\n")
		}
	}
	mathSetfp(stdout)
	if fp.close() != nil {
		return 1
	}
	return 0
}

// freeglobals releases the values of all variables in scope.
func freeglobals() {
	for _, sp := range globalhash {
		for ; sp != nil; sp = sp.gNext {
			sp.gValue = Value{}
		}
	}
}

// freestatics releases the values of the static variables out of scope.
func freestatics() {
	for _, sp := range statictable {
		sp.gValue = Value{}
	}
}

// resetscopes: Reset the file and function scope levels back to the original values.
// This is called on errors to forget any static variables which were being
// defined.
func resetscopes() {
	filescope = SCOPE_STATIC
	funcscope = 0
	unscope()
}

// enterfilescope: Enter a new file scope level so that newly defined static variables
// will have the appropriate scope, and so that previously defined static
// variables will temporarily be unaccessible.  This should only be called
// when the function scope level is zero.
func enterfilescope() {
	filescope++
	funcscope = 0
}

// exitfilescope: Exit from a file scope level.  This deletes from the global symbol table
// all of the static variables that were defined within this file scope level.
// The function scope level is also reset to zero.
func exitfilescope() {
	if filescope > SCOPE_STATIC {
		filescope--
	}
	funcscope = 0
	unscope()
}

// enterfuncscope: Enter a new function scope level within the current file scope level.
// This allows newly defined static variables to override previously defined
// static variables in the same file scope level.
func enterfuncscope() {
	funcscope++
}

// exitfuncscope: Exit from a function scope level.  This deletes static symbols which were
// defined within the current function scope level, and makes previously
// defined symbols with the same name within the same file scope level
// accessible again.
func exitfuncscope() {
	if funcscope > 0 {
		funcscope--
	}
	unscope()
}

// endscope: To end the scope of any static variable with identifier id when
// id is being declared as global, or when id is declared as static and the
// variable is at the same file and function level.
func endscope(name string, isglobal bool) {
	var sp *Global
	var prevsp *Global
	prevsp = nil
	hp := &globalhash[hashsym(name)]
	for sp = *hp; sp != nil; sp = sp.gNext {
		if sp.gName == name && sp.gFilescope > SCOPE_GLOBAL {
			if isglobal || (sp.gFilescope == filescope && sp.gFuncscope == funcscope) {
				addstatic(sp)
				if prevsp != nil {
					prevsp.gNext = sp.gNext
				} else {
					*hp = sp.gNext
				}
				continue
			}
		}
		prevsp = sp
	}
}

// addstatic remembers a static variable that went out of scope.
func addstatic(sp *Global) { statictable = append(statictable, sp) }

// showstatics: To display all static variables whose scope has been ended
func showstatics() {
	count := len(statictable)
	for i, sp := range statictable {
		if i == 0 {
			printf("\nName    Scopes    Type\n")
			printf("----    ------    -----\n")
		}
		printf("%-8s", sp.gName)
		printf("%3d", sp.gFilescope)
		printf("%3d    ", sp.gFuncscope)
		printtype(&sp.gValue)
		printf("\n")
	}
	if count > 0 {
		printf("\nNumber: %d\n", count)
	} else {
		printf("No un-scoped static variables\n")
	}
}

// unscope removes the static variables that are not in scope any more from
// the symbol table.
func unscope() {
	for h := len(globalhash) - 1; h >= 0; h-- {
		link := &globalhash[h]
		for sp := *link; sp != nil; sp = sp.gNext {
			if sp.gFilescope == SCOPE_GLOBAL || sp.gFilescope < filescope ||
				(sp.gFilescope == filescope && sp.gFuncscope <= funcscope) {
				link = &sp.gNext
				continue
			}
			addstatic(sp)
			*link = sp.gNext
		}
	}
}

// initlocals: Initialize the local and parameter symbol table information.
func initlocals() {
	initstr(&localnames)
	initstr(&paramnames)
	curfunc.fLocalcount = 0
	curfunc.fParamcount = 0
}

// addlocal: Add a possibly new local variable definition.
// Returns the index of the variable into the local symbol table.
// Minus one indicates the symbol could not be added.
//
// given:
//
//	name            name of local variable
func addlocal(name string) int {
	index := findstr(&localnames, name)
	if index >= 0 {
		return index
	}
	index = len(localnames.list)
	addstr(&localnames, name)
	curfunc.fLocalcount++
	return index
}

// findlocal: Find a local variable name and return its index.
// Returns minus one if the variable name is not defined.
//
// given:
//
//	name            name of local variable
func findlocal(name string) int {
	return findstr(&localnames, name)
}

// localname: Return the name of a local variable.
func localname(n int) string {
	return namestr(&localnames, n)
}

// addparam: Add a possibly new parameter variable definition.
// Returns the index of the variable into the parameter symbol table.
// Minus one indicates the symbol could not be added.
//
// given:
//
//	name            name of parameter variable
func addparam(name string) int {
	index := findstr(&paramnames, name)
	if index >= 0 {
		return index
	}
	index = len(paramnames.list)
	addstr(&paramnames, name)
	curfunc.fParamcount++
	return index
}

// findparam: Find a parameter variable name and return its index.
// Returns minus one if the variable name is not defined.
//
// given:
//
//	name            name of parameter variable
func findparam(name string) int {
	return findstr(&paramnames, name)
}

// paramname: Return the name of a parameter variable.
func paramname(n int) string {
	return namestr(&paramnames, n)
}

// symboltype: Return the type of a variable name.
// This is either local, parameter, global, static, or undefined.
//
// given:
//
//	name            variable name to find
func symboltype(name string) int {
	if findparam(name) >= 0 {
		return SYM_PARAM
	}
	if findlocal(name) >= 0 {
		return SYM_LOCAL
	}
	sp := findglobal(name)
	if sp != nil {
		if sp.gFilescope == SCOPE_GLOBAL {
			return SYM_GLOBAL
		}
		return SYM_STATIC
	}
	return SYM_UNDEFINED
}

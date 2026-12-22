package calc

import (
	"iter"
	"slices"
)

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

// allGlobals yields the variables of the symbol table in the order in which
// calc lists them.
func allGlobals() iter.Seq[*Global] {
	return func(yield func(*Global) bool) {
		for _, sp := range slices.Backward(globalhash[:]) {
			for ; sp != nil; sp = sp.gNext {
				if !yield(sp) {
					return
				}
			}
		}
	}
}

// showglobals lists the variables in scope that are real numbers.  Of long
// numerators and denominators it shows only the first and last digits.
func showglobals() {
	count := 0
	for sp := range allGlobals() {
		if sp.gValue.vType != V_NUM {
			continue
		}
		if count == 0 {
			printf("\nName    Digits           Value\n")
			printf("----    ------           -----\n")
		}
		count++
		printf("%-8s", sp.gName)
		if sp.gFilescope != SCOPE_GLOBAL {
			printf(" (s)")
		}
		fitprint(sp.gValue.vNum(), 50)
		printf("\n")
	}
	if count == 0 {
		printf("No real-valued global variables\n")
	}
	putchar('\n')
}

// showallglobals lists the type of every variable in scope.
func showallglobals() {
	count := 0
	for sp := range allGlobals() {
		if count == 0 {
			printf("\nName    Level    Type\n")
			printf("----    -----    -----\n")
		}
		count++
		printf("%-8s%4d     ", sp.gName, sp.gFilescope)
		printtype(&sp.gValue)
		printf("\n")
	}
	if count > 0 {
		printf("\nNumber: %d\n", count)
	} else {
		printf("No global variables\n")
	}
}

// printtype prints the type of a value, and the value itself if it is a
// number or a string.
func printtype(vp *Value) {
	typ := vp.vType
	if typ < 0 {
		if errsym := errnum2Errsym(-typ); errsym != "" {
			printf("Error %s", errsym)
		} else {
			printf("Error %d", -typ)
		}
		return
	}
	var s string
	switch typ {
	case V_NUM:
		printf("real = ")
		fitprint(vp.vNum(), 32)
		return
	case V_COM:
		c := vp.vCom()
		printf("complex = ")
		fitprint(c.real, 8)
		if !zisneg(c.imag.num) {
			printf("+")
		}
		fitprint(c.imag, 8)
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

// writeglobals writes the variables in scope that are numbers or strings to
// a file, as assignments that calc can read back.  It reports whether that
// succeeded.
func writeglobals(name string) bool {
	fp := fOpen(name, "w")
	if fp == nil {
		return false
	}
	mathSetfp(fp)
	for sp := range allGlobals() {
		switch sp.gValue.vType {
		case V_NUM, V_COM, V_STR:
			mathFmt("%s = ", sp.gName)
			savemode := mathSetmode(MODE_HEX)
			printvalue(&sp.gValue, PRINT_UNAMBIG)
			mathSetmode(savemode)
			mathStr(";\n")
		}
	}
	mathSetfp(stdout)
	return fp.close() == nil
}

// freeglobals releases the values of all variables in scope.
func freeglobals() {
	for sp := range allGlobals() {
		sp.gValue = Value{}
	}
}

// freestatics releases the values of the static variables out of scope.
func freestatics() {
	for _, sp := range statictable {
		sp.gValue = Value{}
	}
}

// resetscopes sets the scope levels back to the original values, and so ends
// the scope of static variables whose definition was interrupted by an error.
func resetscopes() {
	filescope = SCOPE_STATIC
	funcscope = 0
	unscope()
}

// enterfilescope starts a new file scope level.  Static variables defined
// from now on belong to it, and those defined before are not accessible
// until it ends.  The function scope level must be zero.
func enterfilescope() {
	filescope++
	funcscope = 0
}

// exitfilescope ends the current file scope level and the scope of the static
// variables defined in it.  It also sets the function scope level to zero.
func exitfilescope() {
	if filescope > SCOPE_STATIC {
		filescope--
	}
	funcscope = 0
	unscope()
}

// enterfuncscope starts a new function scope level, in which static variables
// can hide those of the same name defined in the file before.
func enterfuncscope() { funcscope++ }

// exitfuncscope ends the current function scope level and the scope of the
// static variables defined in it.  Those they hid are accessible again.
func exitfuncscope() {
	if funcscope > 0 {
		funcscope--
	}
	unscope()
}

// endscope ends the scope of the static variables of a name because the name
// is being declared again: of all of them if that makes it global, otherwise
// only of the one at the current file and function scope level.
func endscope(name string, isglobal bool) {
	link := &globalhash[hashsym(name)]
	for sp := *link; sp != nil; sp = sp.gNext {
		if sp.gName == name && sp.gFilescope > SCOPE_GLOBAL &&
			(isglobal || sp.gFilescope == filescope && sp.gFuncscope == funcscope) {
			addstatic(sp)
			*link = sp.gNext
			continue
		}
		link = &sp.gNext
	}
}

// addstatic remembers a static variable that went out of scope.
func addstatic(sp *Global) { statictable = append(statictable, sp) }

// showstatics lists the static variables whose scope has ended.
func showstatics() {
	if len(statictable) == 0 {
		printf("No un-scoped static variables\n")
		return
	}
	printf("\nName    Scopes    Type\n")
	printf("----    ------    -----\n")
	for _, sp := range statictable {
		printf("%-8s%3d%3d    ", sp.gName, sp.gFilescope, sp.gFuncscope)
		printtype(&sp.gValue)
		printf("\n")
	}
	printf("\nNumber: %d\n", len(statictable))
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

// initlocals empties the tables of local variables and parameters.
func initlocals() {
	initstr(&localnames)
	initstr(&paramnames)
	curfunc.fLocalcount = 0
	curfunc.fParamcount = 0
}

// addlocal returns the index of a local variable, defining it if needed.
func addlocal(name string) int {
	if index := findlocal(name); index >= 0 {
		return index
	}
	addstr(&localnames, name)
	curfunc.fLocalcount++
	return len(localnames.list) - 1
}

// findlocal returns the index of a local variable, or a negative number if
// there is none of that name.
func findlocal(name string) int { return findstr(&localnames, name) }

// localname returns the name of a local variable.
func localname(n int) string { return namestr(&localnames, n) }

// addparam returns the index of a parameter, defining it if needed.
func addparam(name string) int {
	if index := findparam(name); index >= 0 {
		return index
	}
	addstr(&paramnames, name)
	curfunc.fParamcount++
	return len(paramnames.list) - 1
}

// findparam returns the index of a parameter, or a negative number if there
// is none of that name.
func findparam(name string) int { return findstr(&paramnames, name) }

// paramname returns the name of a parameter.
func paramname(n int) string { return namestr(&paramnames, n) }

// symboltype returns the SYM_ type of a variable name.
func symboltype(name string) int {
	if findparam(name) >= 0 {
		return SYM_PARAM
	}
	if findlocal(name) >= 0 {
		return SYM_LOCAL
	}
	sp := findglobal(name)
	switch {
	case sp == nil:
		return SYM_UNDEFINED
	case sp.gFilescope == SCOPE_GLOBAL:
		return SYM_GLOBAL
	default:
		return SYM_STATIC
	}
}

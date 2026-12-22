package calc

// Function tables and the state of the function being compiled.
var (
	newindex   int
	newname    string
	oldop      int
	oldoldop   int
	debugline  int
	funccount  int
	functions  []*Func
	funcnames  StringHead
	curfunc    *Func
	errorcount int
)

// initfunctions initializes the table of user defined functions.
func initfunctions() {
	initstr(&funcnames)
	functions = nil
	funccount = 0
}

// showfunctions prints the list of user defined functions.
func showfunctions() {
	info := conf.resourceDebug&RSCDBG_FUNC_INFO != 0
	if funccount > 0 {
		if info {
			mathStr("Index\tName        \tArgs\tOpcodes\n-----\t------     \t---- \t------\n")
		} else {
			mathStr("Name\tArguments\n----\t---------\n")
		}
	}
	count := 0
	for index, fp := range functions {
		if fp != nil {
			count++
		}
		name := namefunc(index)
		switch {
		case info && fp != nil:
			mathFmt("%5d\t%-12s\t%-5d\t%-5d\n", index, name, fp.fParamcount, len(fp.fOpcodes))
		case info:
			mathFmt("%5d\t%-12s\tnull\t0\n", index, name)
		case fp != nil:
			mathFmt("%-12s\t%-2d\n", name, fp.fParamcount)
		}
	}
	switch {
	case info:
		mathFmt("\nNumber non-null: %d\n", count)
		mathFmt("Number null: %d\n", funccount-count)
		mathFmt("Total number: %d\n", funccount)
	case count > 0:
		mathFmt("\nNumber: %d\n", count)
	default:
		mathStr("No user functions defined\n")
	}
}

// beginfunc starts the compilation of a function.
func beginfunc(name string, newflag bool) {
	newindex = adduserfunc(name)
	newname = namestr(&funcnames, newindex)
	curfunc = &Func{fName: newname}
	initlocals()
	initlabels()
	clearopt()
	errorcount = 0
}

// endfunc finishes the current function and defines it unless there were
// errors.
func endfunc() {
	if oldop != OP_RETURN {
		addop(OP_UNDEF)
		addop(OP_RETURN)
	}
	checklabels()
	if errorcount != 0 {
		scanerror(T_NULL, "Compilation of \"%s\" failed: %d error(s)", newname, errorcount)
		return
	}
	fp := curfunc
	if newname[0] != '*' && conf.traceflags&TRACE_FNCODES != 0 {
		dumpnames = true
		dumpfunc(fp)
	}
	if funcmessages() {
		printf("%s(", newname)
		for index := range fp.fParamcount {
			if index != 0 {
				putchar(',')
			}
			printf("%s", paramname(index))
		}
		printf(") ")
		if functions[newindex] != nil {
			printf("re")
		}
		printf("defined\n")
	}
	functions[newindex] = fp
}

// funcmessages reports whether definitions of functions are to be announced.
func funcmessages() bool {
	if inputisterminal() {
		return conf.resourceDebug&RSCDBG_STDIN_FUNC != 0
	}
	return conf.resourceDebug&RSCDBG_FILE_FUNC != 0
}

// dumpfunc prints the opcodes of a function.
func dumpfunc(fp *Func) {
	for pc := 0; pc < len(fp.fOpcodes); {
		printf("%d: ", pc)
		pc += dumpop(fp, pc)
	}
}

// adduserfunc returns the index of a function name, adding it if needed.
func adduserfunc(name string) int {
	index := findstr(&funcnames, name)
	if index >= 0 {
		return index
	}
	if name == "" {
		mathError("Cannot save function name") // addstr() fails in C
	}
	addstr(&funcnames, name)
	functions = append(functions, nil)
	funccount = len(functions)
	return funccount - 1
}

// rmuserfunc undefines a user defined function.
func rmuserfunc(name string) {
	index := findstr(&funcnames, name)
	if index < 0 {
		warning("No function named \"%s\" to be undefined", name)
		return
	}
	if functions[index] == nil {
		warning("No defined function \"%s\" to be undefined", name)
		return
	}
	if funcmessages() {
		printf("%s() undefined\n", name)
	}
	functions[index] = nil
}

// rmalluserfunc undefines all user defined functions.
func rmalluserfunc() { clear(functions) }

// getuserfunc returns the index of the user function with the given name, or
// -1 if there is none or if it has been undefined.
func getuserfunc(name string) int {
	index := findstr(&funcnames, name)
	if index >= 0 && functions[index] != nil {
		return index
	}
	return -1
}

// clearopt prevents an optimization of the next opcode together with the
// previous ones.  This is used when defining a label.
func clearopt() {
	oldop = OP_NOP
	oldoldop = OP_NOP
	debugline = 0
}

// findfunc returns the function with the given index, nil if it is not defined.
func findfunc(index int) *Func {
	if index >= funccount {
		mathError("Undefined function")
	}
	return functions[index]
}

// namefunc returns the name of the function with the given index.
func namefunc(index int) string { return namestr(&funcnames, index) }

// writeindexop marks the last index operation as one that creates elements.
func writeindexop() {
	if oldop == OP_INDEXADDR {
		curfunc.fOpcodes[len(curfunc.fOpcodes)-1] = 1
	}
}

// addop adds an opcode to the current function.  Where possible it is
// combined with the previous ones instead.
func addop(op int) {
	fp := curfunc
	code := fp.fOpcodes
	count := len(code)
	switch op {
	case OP_GETVALUE:
		if mergegetvalue(code) {
			return
		}
	case OP_POP:
		if mergepop(fp) {
			return
		}
	case OP_NEGATE:
		if oldop == OP_NUMBER {
			code[count-1] = addqconstant(qneg(constvalue(code[count-1])))
			return
		}
	}
	switch {
	case oldop != OP_NUMBER:
	case oldoldop == OP_NUMBER:
		if q := foldconst(op, constvalue(code[count-3]), constvalue(code[count-1])); q != nil {
			code[count-3] = addqconstant(q)
			fp.fOpcodes = code[:count-2]
			oldoldop = OP_NOP
			return
		}
	case op != OP_NUMBER:
		q := constvalue(code[count-1])
		switch {
		case op == OP_POWER && !qcmpi(q, 2):
			code[count-2] = OP_SQUARE
			fp.fOpcodes = code[:count-1]
			oldop = OP_SQUARE
			return
		case op == OP_POWER && !qcmpi(q, 4):
			code[count-2] = OP_SQUARE
			code[count-1] = OP_SQUARE
			oldop = OP_SQUARE
			return
		case qiszero(q):
			code[count-2] = OP_ZERO
			fp.fOpcodes = code[:count-1]
		case qisone(q):
			code[count-2] = OP_ONE
			fp.fOpcodes = code[:count-1]
		}
	}
	emit(op)
	oldoldop = oldop
	oldop = op
}

// mergegetvalue combines OP_GETVALUE with the last opcode of code, if that
// gives a value already or has a variant that does.
func mergegetvalue(code []int) bool {
	size := 2 // of the last opcode with its operands
	switch oldop {
	case OP_NUMBER, OP_ZERO, OP_ONE, OP_IMAGINARY, OP_GETEPSILON, OP_SETEPSILON,
		OP_STRING, OP_UNDEF, OP_GETCONFIG, OP_SETCONFIG:
		return true
	case OP_DUPLICATE:
		size = 1
		oldop = OP_DUPVALUE
	case OP_FIADDR:
		size = 1
		oldop = OP_FIVALUE
	case OP_GLOBALADDR:
		size = 1 + PTR_SIZE
		oldop = OP_GLOBALVALUE
	case OP_LOCALADDR:
		oldop = OP_LOCALVALUE
	case OP_PARAMADDR:
		oldop = OP_PARAMVALUE
	case OP_ELEMADDR:
		oldop = OP_ELEMVALUE
	default:
		return false
	}
	code[len(code)-size] = oldop
	return true
}

// mergepop combines OP_POP with the last opcode of fp: an assignment, or a
// constant or variable, which is removed.
func mergepop(fp *Func) bool {
	size := 2 // of the last opcode with its operands
	switch oldop {
	case OP_ASSIGN:
		fp.fOpcodes[len(fp.fOpcodes)-1] = OP_ASSIGNPOP
		oldop = OP_ASSIGNPOP
		return true
	case OP_NUMBER, OP_IMAGINARY, OP_STRING, OP_LOCALADDR, OP_PARAMADDR:
	case OP_GLOBALADDR:
		size = 1 + PTR_SIZE
	case OP_UNDEF:
		size = 1
	default:
		return false
	}
	fp.fOpcodes = fp.fOpcodes[:len(fp.fOpcodes)-size]
	if oldop != OP_UNDEF {
		warning("Constant before comma operator")
	}
	oldop = OP_NOP
	oldoldop = OP_NOP
	return true
}

// foldconst returns the result of an operation with two constants, or nil if
// that is left to the execution.
func foldconst(op int, q1, q2 *Number) *Number {
	switch op {
	case OP_DIV:
		if !qiszero(q2) {
			return qqdiv(q1, q2)
		}
	case OP_MUL:
		return qmul(q1, q2)
	case OP_ADD:
		return qqadd(q1, q2)
	case OP_SUB:
		return qsub(q1, q2)
	case OP_POWER:
		if !qisfrac(q2) && !qisneg(q2) {
			return qpowi(q1, q2)
		}
	}
	return nil
}

// addopone adds an opcode and one integer argument to the current function.
// An OP_DEBUG for the same line as the last one is left out.
func addopone(op int, arg int) {
	if op == OP_DEBUG {
		if conf.traceflags&TRACE_NODEBUG != 0 || arg == debugline {
			return
		}
		debugline = arg
		if oldop == OP_DEBUG {
			curfunc.fOpcodes[len(curfunc.fOpcodes)-1] = arg
			return
		}
	}
	addop(op)
	emit(arg)
}

// addoptwo adds an opcode and two integer arguments to the current function.
func addoptwo(op int, arg1 int, arg2 int) {
	addop(op)
	emit(arg1)
	emit(arg2)
}

// addopptr adds an opcode and a pointer to the current function.
func addopptr(op int, ptr any) {
	addop(op)
	curfunc.fPtrs = append(curfunc.fPtrs, ptr)
	emit(len(curfunc.fPtrs) - 1)
}

// emit appends an opcode or operand to the current function.
func emit(x int) { curfunc.fOpcodes = append(curfunc.fOpcodes, x) }

// addopfunction adds a function call: an opcode with the index of the function
// and the number of arguments.  Some builtin functions have opcodes of their
// own.
func addopfunction(op int, index int, count int) {
	newop := builtinopcode(index)
	if op == OP_CALL && newop != OP_NOP {
		switch {
		case newop == OP_SETCONFIG && count == 1:
			newop = OP_GETCONFIG
		case newop == OP_SETEPSILON && count == 0:
			newop = OP_GETEPSILON
		case newop == OP_ABS && count == 1:
			addop(OP_GETEPSILON)
		}
		addop(newop)
		return
	}
	addoptwo(op, index, count)
}

// addoplabel adds a jump opcode and its target label to the current function.
func addoplabel(op int, label *Label) {
	addop(op)
	uselabel(label)
}

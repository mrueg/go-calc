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

// showfunctions: Show the list of user defined functions.
func showfunctions() {
	var fp *Func
	var index int
	count := 0
	if funccount > 0 {
		if conf.resourceDebug&RSCDBG_FUNC_INFO != 0 {
			mathStr("Index\tName        \tArgs\tOpcodes\n-----\t------     \t---- \t------\n")
		} else {
			mathStr("Name\tArguments\n----\t---------\n")
		}
		for index = 0; index < funccount; index++ {
			fp = functions[index]
			if conf.resourceDebug&RSCDBG_FUNC_INFO != 0 {
				mathFmt("%5d\t%-12s\t", index, namestr(&funcnames, index))
				if fp != nil {
					count++
					mathFmt("%-5d\t%-5d\n", fp.fParamcount, len(fp.fOpcodes))
				} else {
					mathStr("null\t0\n")
				}
			} else {
				if fp == nil {
					continue
				}
				count++
				mathFmt("%-12s\t%-2d\n", namestr(&funcnames, index), fp.fParamcount)
			}
		}
	}
	if conf.resourceDebug&RSCDBG_FUNC_INFO != 0 {
		mathFmt("\nNumber non-null: %d\n", count)
		mathFmt("Number null: %d\n", funccount-count)
		mathFmt("Total number: %d\n", funccount)
	} else {
		if count > 0 {
			mathFmt("\nNumber: %d\n", count)
		} else {
			mathStr("No user functions defined\n")
		}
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
		for index := 0; index < fp.fParamcount; index++ {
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
	addstr(&funcnames, name)
	functions = append(functions, nil)
	funccount = len(functions)
	return funccount - 1
}

// rmuserfunc: Remove user defined function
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

// getuserfunc: get index of defined user function with specified name, or -1 if there
// is none or if it has been undefined
func getuserfunc(name string) int {
	index := findstr(&funcnames, name)
	if index >= 0 && functions[index] != nil {
		return index
	}
	return -1
}

// clearopt: Clear any optimization that may be done for the next opcode.
// This is used when defining a label.
func clearopt() {
	oldop = OP_NOP
	oldoldop = OP_NOP
	debugline = 0
}

// findfunc: Find a function structure given its index.
func findfunc(index int) *Func {
	if index >= funccount {
		mathError("Undefined function")
	}
	return functions[index]
}

// namefunc: Return the name of a function given its index.
func namefunc(index int) string {
	return namestr(&funcnames, index)
}

// writeindexop marks the last index operation as one that creates elements.
func writeindexop() {
	if oldop == OP_INDEXADDR {
		curfunc.fOpcodes[len(curfunc.fOpcodes)-1] = 1
	}
}

// addop: Add an opcode to the current function being compiled.
// Note: This can change the curfunc global variable when the
// function needs expanding.
func addop(op int) {
	fp := curfunc
	count := len(fp.fOpcodes)
	cut := true
	diff := 2
	var q *Number
	q = nil
	switch op {
	case OP_GETVALUE:
		switch oldop {
		case OP_NUMBER, OP_ZERO, OP_ONE, OP_IMAGINARY, OP_GETEPSILON, OP_SETEPSILON, OP_STRING, OP_UNDEF, OP_GETCONFIG, OP_SETCONFIG:
			return
		case OP_DUPLICATE:
			diff = 1
			oldop = OP_DUPVALUE
		case OP_FIADDR:
			diff = 1
			oldop = OP_FIVALUE
		case OP_GLOBALADDR:
			diff = 1 + PTR_SIZE
			oldop = OP_GLOBALVALUE
		case OP_LOCALADDR:
			oldop = OP_LOCALVALUE
		case OP_PARAMADDR:
			oldop = OP_PARAMVALUE
		case OP_ELEMADDR:
			oldop = OP_ELEMVALUE
		default:
			cut = false
		}
		if cut {
			fp.fOpcodes[count-diff] = oldop
			return
		}
	case OP_POP:
		switch oldop {
		case OP_ASSIGN:
			fp.fOpcodes[count-1] = OP_ASSIGNPOP
			oldop = OP_ASSIGNPOP
			return
		case OP_NUMBER, OP_IMAGINARY:
			q = constvalue(fp.fOpcodes[count-1])
		case OP_STRING:
		case OP_LOCALADDR, OP_PARAMADDR:
		case OP_GLOBALADDR:
			diff = 1 + PTR_SIZE
		case OP_UNDEF:
			fp.fOpcodes = fp.fOpcodes[:count-1]
			oldop = OP_NOP
			oldoldop = OP_NOP
			return
		default:
			cut = false
		}
		if cut {
			fp.fOpcodes = fp.fOpcodes[:count-diff]
			oldop = OP_NOP
			oldoldop = OP_NOP
			warning("Constant before comma operator")
			return
		}
	case OP_NEGATE:
		if oldop == OP_NUMBER {
			q = constvalue(fp.fOpcodes[count-1])
			fp.fOpcodes[count-1] = addqconstant(qneg(q))
			return
		}
	}
	if oldop == OP_NUMBER {
		if oldoldop == OP_NUMBER {
			q1 := constvalue(fp.fOpcodes[count-3])
			q2 := constvalue(fp.fOpcodes[count-1])
			switch op {
			case OP_DIV:
				if qiszero(q2) {
					cut = false
					break
				}
				q = qqdiv(q1, q2)
			case OP_MUL:
				q = qmul(q1, q2)
			case OP_ADD:
				q = qqadd(q1, q2)
			case OP_SUB:
				q = qsub(q1, q2)
			case OP_POWER:
				if qisfrac(q2) || qisneg(q2) {
					cut = false
				} else {
					q = qpowi(q1, q2)
				}
			default:
				cut = false
			}
			if cut {
				fp.fOpcodes[count-3] = addqconstant(q)
				fp.fOpcodes = fp.fOpcodes[:count-2]
				oldoldop = OP_NOP
				return
			}
		} else if op != OP_NUMBER {
			q = constvalue(fp.fOpcodes[count-1])
			if op == OP_POWER {
				if !qcmpi(q, 2) {
					fp.fOpcodes = fp.fOpcodes[:count-1]
					fp.fOpcodes[count-2] = OP_SQUARE
					oldop = OP_SQUARE
					return
				}
				if !qcmpi(q, 4) {
					fp.fOpcodes[count-2] = OP_SQUARE
					fp.fOpcodes[count-1] = OP_SQUARE
					oldop = OP_SQUARE
					return
				}
			}
			if qiszero(q) {
				fp.fOpcodes[count-2] = OP_ZERO
				fp.fOpcodes = fp.fOpcodes[:count-1]
			} else if qisone(q) {
				fp.fOpcodes[count-2] = OP_ONE
				fp.fOpcodes = fp.fOpcodes[:count-1]
			}
		}
	}
	emit(op)
	oldoldop = oldop
	oldop = op
}

// addopone: Add an opcode and and one integer argument to the current function
// being compiled.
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

// addoptwo: Add an opcode and and two integer arguments to the current function
// being compiled.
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

func emit(x int) { curfunc.fOpcodes = append(curfunc.fOpcodes, x) }

// addopfunction: Add an opcode and an index and an argument count for a function call.
func addopfunction(op int, index int, count int) {
	var newop int
	newop = builtinopcode(index)
	if op == OP_CALL && newop != OP_NOP {
		if newop == OP_SETCONFIG && count == 1 {
			newop = OP_GETCONFIG
		}
		if newop == OP_SETEPSILON && count == 0 {
			newop = OP_GETEPSILON
		}
		if newop == OP_ABS && count == 1 {
			addop(OP_GETEPSILON)
		}
		addop(newop)
		return
	}
	addop(op)
	emit(index)
	emit(count)
}

// addoplabel: Add a jump-type opcode and a label to the function being compiled.
//
// given:
//
//	label           label to be added
func addoplabel(op int, label *Label) {
	addop(op)
	uselabel(label)
}

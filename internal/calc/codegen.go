package calc

import (
	"os"
	"slices"
)

// getcommands reads commands from the current input and runs them until the
// end of file.  A command is a definition or something to be executed now, and
// ends at a newline or a semicolon.  Newlines within functions and escaped
// newlines do not count.  toplevel tells whether this is the interactive level.
func getcommands(toplevel bool) {
	abortNow = false
	if !toplevel {
		enterfilescope()
	}
	for {
		tokenmode(TM_NEWLINES)
		switch gettoken() {
		case T_DEFINE:
			getfunction()
		case T_EOF:
			if !toplevel {
				exitfilescope()
			}
			return
		case T_HELP:
			name, _, ok := getfilename(false)
			if !ok {
				givehelp(DEFAULTCALCHELP)
			}
			for ok {
				givehelp(name)
				name, _, ok = getfilename(false)
			}
		case T_READ:
			if !allowRead {
				scanerror(T_NULL, "read command disallowed by -m mode\n")
				break
			}
			readfiles()
		case T_WRITE:
			if !allowWrite {
				scanerror(T_NULL, "write command disallowed by -m mode\n")
				break
			}
			if name, _, ok := getfilename(false); ok && !writeglobals(name) {
				scanerror(T_NULL, "Error writing \"%s\"\n", name)
			}
		case T_CD:
			doChangedir()
		case T_NEWLINE, T_SEMICOLON:
		default:
			rescantoken()
			initstack()
			if evaluate(false) {
				updateoldvalue(curfunc)
			}
			if abortNow {
				if !stdinTty {
					runState = RUN_EXIT
				} else if runState < RUN_PRE_TOP_LEVEL {
					runState = RUN_PRE_TOP_LEVEL
				}
				panic(jumpMain{30})
			}
		}
	}
}

// readfiles runs the files named in the rest of a read command.
func readfiles() {
	for {
		name, once, ok := getfilename(true)
		if !ok {
			return
		}
		switch opensearchfile(name, calcpath, CALCEXT, once) {
		case 0:
			getcommands(false)
			closeinput()
		case 1: // read before
		case -2:
			scanerror(T_NULL, "Maximum input depth reached")
			return
		default:
			scanerror(T_NULL, "Cannot open \"%s\"", name)
		}
	}
}

// evaluate compiles a line of statements as the body of a function and runs
// it.  It returns false if there was an error in the line.  The value of the
// last expression is saved in the function.  nestflag is false for a command
// and true for an evaluation within another one, as by the eval function.
func evaluate(nestflag bool) bool {
	funcname := "*" // the asterisk marks it as special
	if nestflag {
		funcname = "**"
	}
	beginfunc(funcname, nestflag)
	if gettoken() == T_LEFTBRACE {
		getbody(nil, nil, nil, nil)
	} else {
		if nestflag {
			tokenmode(TM_DEFAULT)
		}
		rescantoken()
	line:
		for {
			switch gettoken() {
			case T_SEMICOLON:
			case T_NEWLINE, T_EOF:
				break line
			default:
				rescantoken()
				getstatement(nil, nil, nil, nil)
			}
		}
	}
	addop(OP_UNDEF)
	addop(OP_RETURN)
	checklabels()
	if errorcount != 0 {
		return false
	}
	calculate(curfunc, 0)
	return true
}

// ungetfunction compiles the rest of an undefine statement.
func ungetfunction() {
	for {
		switch gettoken() {
		case T_COMMA:
		case T_SYMBOL:
			name := tokensymbol()
			if getbuiltinfunc(name) >= 0 {
				warning("Cannot undefine builtin function \"%s\"", name)
			} else {
				rmuserfunc(name)
			}
		case T_MULT:
			rmalluserfunc()
		case T_STATIC:
			if gettoken() != T_SYMBOL {
				scanerror(T_SEMICOLON, "Non-identifier following \"undefine static\"")
				return
			}
			endscope(tokensymbol(), false)
		case T_NEWLINE, T_SEMICOLON, T_EOF:
			rescantoken()
			return
		default:
			scanerror(T_SEMICOLON, "Non-name arg for undefine")
			return
		}
	}
}

// getfunction compiles a function definition:
//
//	name '(' [ param [ ',' param ] ... ] ')' simplebody
//	name '(' [ param [ ',' param ] ... ] ')' body
//
// where param is a name that '=' and a default value may follow.
func getfunction() {
	tokenmode(TM_DEFAULT)
	if gettoken() != T_SYMBOL {
		scanerror(T_NULL, "Function name was expected")
		return
	}
	name := tokensymbol()
	if getbuiltinfunc(name) >= 0 {
		scanerror(T_SEMICOLON, "Using builtin function name")
		return
	}
	beginfunc(name, false)
	enterfuncscope()
	if gettoken() != T_LEFTPAREN {
		scanerror(T_SEMICOLON, "Left parenthesis expected for function")
		return
	}
	index := 0
	for {
		typ := gettoken()
		if typ == T_RIGHTPAREN {
			break
		}
		if typ != T_SYMBOL {
			scanerror(T_COMMA, "Using non-identifier as function parameter")
			return
		}
		name = tokensymbol()
		switch symboltype(name) {
		case SYM_UNDEFINED, SYM_GLOBAL, SYM_STATIC:
			index = addparam(name)
		default:
			scanerror(T_NULL, "Parameter \"%s\" is already defined", name)
		}
		typ = gettoken()
		if typ == T_ASSIGN {
			label := newlabel()
			addopone(OP_PARAMADDR, index)
			addoplabel(OP_JUMPNN, label)
			getopassignment()
			addop(OP_ASSIGNPOP)
			setlabel(label)
			typ = gettoken()
		}
		if typ == T_RIGHTPAREN {
			break
		}
		if typ != T_COMMA {
			scanerror(T_COMMA, "Using other than comma to separate parameters")
			return
		}
	}
	switch gettoken() {
	case T_ASSIGN:
		getsimplebody()
	case T_LEFTBRACE:
		getbody(nil, nil, nil, nil)
	default:
		scanerror(T_NULL, "Left brace or equals sign expected for function")
		return
	}
	endfunc()
	exitfuncscope()
}

// getsimplebody compiles the body of a function defined by an expression
// list after an equals sign.  It ends at the end of the line.
func getsimplebody() {
	tokenmode(TM_NEWLINES)
	getexprlist()
	addop(OP_RETURN)
}

// getbody compiles statements up to the right brace that ends them.  The
// labels are those of getstatement.
func getbody(contlabel, breaklabel, nextcaselabel, defaultlabel *Label) {
	oldmode := tokenmode(TM_DEFAULT)
	for {
		switch gettoken() {
		case T_RIGHTBRACE:
			tokenmode(oldmode)
			return
		case T_EOF:
			scanerror(T_NULL, "End-of-file in function body")
			return
		default:
			rescantoken()
			getstatement(contlabel, breaklabel, nextcaselabel, defaultlabel)
		}
	}
}

// getdeclarations compiles the rest of a declaration of local, global or
// static variables.  It reports whether that takes any code, to set the
// variables.
func getdeclarations(symtype int) bool {
	res := false
	for {
		switch gettoken() {
		case T_COMMA:
		case T_NEWLINE, T_SEMICOLON, T_RIGHTBRACE, T_EOF:
			rescantoken()
			return res
		case T_SYMBOL:
			addopone(OP_DEBUG, linenumber())
			rescantoken()
			if getsimpledeclaration(symtype) {
				res = true
			}
		case T_MAT:
			addopone(OP_DEBUG, linenumber())
			getmatdeclaration(symtype)
			res = true
		case T_OBJ:
			addopone(OP_DEBUG, linenumber())
			getobjdeclaration(symtype)
			addop(OP_POP)
			res = true
		default:
			scanerror(T_SEMICOLON, "Bad syntax in declaration statement")
			return res
		}
	}
}

// getsimpledeclaration compiles the declaration of a sequence of variables,
// as in
//
//	global a, b = 1, c d = 2, d;
//
// Names separated by spaces are set to the same value: "c d = 2" has the
// effect of "c = 2, d = 2".  It reports whether any variable is set.
func getsimpledeclaration(symtype int) bool {
	res := false
	for {
		switch gettoken() {
		case T_SYMBOL:
			rescantoken()
			if getonevariable(symtype) {
				res = true
				addop(OP_POP)
			}
		case T_COMMA:
		default:
			rescantoken()
			return res
		}
	}
}

// getonevariable compiles the declaration of the variables up to the next
// comma.  It reports whether they are set, as b, c and d are in
//
//	static a, b = 1, c d = 2, d;
func getonevariable(symtype int) bool {
	defer nest()()
	switch gettoken() {
	case T_SYMBOL:
		name := addliteral(tokensymbol())
		res := getonevariable(symtype)
		definesymbol(name, symtype)
		if res {
			usesymbol(name, 0)
			addop(OP_ASSIGNBACK)
		}
		return res
	case T_ASSIGN:
		getopassignment()
		rescantoken()
		return true
	default:
		rescantoken()
		return false
	}
}

// getstatement compiles a statement, which is one of
//
//	IF condition statement [ ELSE statement ]
//	FOR '(' [ exprlist ] ';' [ exprlist ] ';' [ exprlist ] ')' statement
//	WHILE condition statement
//	DO statement WHILE condition ';'
//	SWITCH condition '{' [ caseclause ] ... '}'
//	CONTINUE ';'
//	BREAK ';'
//	RETURN [ exprlist ] ';'
//	GOTO label ';'
//	PRINT assignment [ ',' assignment ] ... ';'
//	QUIT [ string ] ';'
//	ABORT [ string ] ';'
//	SHOW item ';'
//	body
//	exprlist ';'
//	label ':' statement
//	';'
//
// contlabel and breaklabel are where continue and break statements jump to,
// and nextcaselabel and defaultlabel are for the clauses of a switch
// statement.  They are nil where such a statement or clause is not allowed.
func getstatement(contlabel, breaklabel, nextcaselabel, defaultlabel *Label) {
	defer nest()()
	addopone(OP_DEBUG, linenumber())
	switch tok := gettoken(); tok {
	case T_NEWLINE, T_SEMICOLON:
		return
	case T_GLOBAL:
		getdeclarations(SYM_GLOBAL)
	case T_STATIC:
		label := newlabel()
		addoplabel(OP_INITSTATIC, label)
		if getdeclarations(SYM_STATIC) {
			setlabel(label)
		} else {
			curfunc.fOpcodes = curfunc.fOpcodes[:len(curfunc.fOpcodes)-2]
		}
	case T_LOCAL:
		getdeclarations(SYM_LOCAL)
	case T_UNDEFINE:
		ungetfunction()
	case T_RIGHTBRACE:
		scanerror(T_NULL, "Extraneous right brace")
		return
	case T_CONTINUE, T_BREAK, T_GOTO:
		if !getjump(tok, OP_JUMP, contlabel, breaklabel) {
			return
		}
	case T_RETURN:
		switch gettoken() {
		case T_NEWLINE, T_SEMICOLON:
			addop(OP_UNDEF)
			addop(OP_RETURN)
			return
		}
		rescantoken()
		getexprlist()
		if curfunc.fName[0] == '*' {
			addop(OP_SAVE)
		}
		addop(OP_RETURN)
	case T_LEFTBRACE:
		getbody(contlabel, breaklabel, nextcaselabel, defaultlabel)
		return
	case T_IF:
		getif(contlabel, breaklabel)
		return
	case T_FOR:
		getfor()
		return
	case T_WHILE:
		getwhile()
		return
	case T_DO:
		getdo()
		return
	case T_SWITCH:
		getswitch(contlabel)
		return
	case T_CASE:
		if nextcaselabel == nil {
			scanerror(T_SEMICOLON, "CASE not within SWITCH statement")
			return
		}
		label := newlabel()
		addoplabel(OP_JUMP, label)
		setlabel(nextcaselabel)
		clearlabel(nextcaselabel)
		getexprlist()
		if gettoken() != T_COLON {
			scanerror(T_SEMICOLON, "Colon expected after CASE expression")
			return
		}
		addoplabel(OP_CASEJUMP, nextcaselabel)
		setlabel(label)
		getstatement(contlabel, breaklabel, nextcaselabel, defaultlabel)
		return
	case T_DEFAULT:
		if gettoken() != T_COLON {
			scanerror(T_SEMICOLON, "Colon expected after DEFAULT keyword")
			return
		}
		if defaultlabel == nil {
			scanerror(T_SEMICOLON, "DEFAULT not within SWITCH statement")
			return
		}
		if defaultlabel.lOffset > 0 {
			scanerror(T_SEMICOLON, "Multiple DEFAULT clauses in SWITCH")
			return
		}
		label := newlabel()
		addoplabel(OP_JUMP, label)
		setlabel(defaultlabel)
		addop(OP_POP)
		setlabel(label)
		getstatement(contlabel, breaklabel, nextcaselabel, defaultlabel)
		return
	case T_ELSE:
		scanerror(T_SEMICOLON, "ELSE without preceding IF")
		return
	case T_SHOW:
		getshowstatement()
	case T_PRINT:
		getprint()
		return
	case T_QUIT:
		getquit(OP_QUIT)
	case T_ABORT:
		getquit(OP_ABORT)
	case T_SYMBOL:
		if nextchar() == ':' {
			definelabel(tokensymbol())
			tok := gettoken()
			rescantoken()
			if tok != T_RIGHTBRACE {
				getstatement(contlabel, breaklabel, nil, nil)
			}
			return
		}
		reread()
		fallthrough
	default:
		rescantoken()
		typ := getexprlist()
		if contlabel != nil || breaklabel != nil || curfunc.fName[0] != '*' {
			addop(OP_POP)
			break
		}
		addop(OP_SAVE)
		if isassign(typ) || curfunc.fName != "*" {
			addop(OP_POP)
			break
		}
		addop(OP_PRINTRESULT)
	}
	for {
		switch gettoken() {
		case T_RIGHTBRACE, T_NEWLINE, T_EOF, T_ELSE:
			rescantoken()
			return
		case T_SEMICOLON:
			return
		case T_NUMBER, T_IMAGINARY:
			addopone(OP_NUMBER, tokennumber())
			scanerror(T_NULL, "Unexpected number")
		default:
			scanerror(T_NULL, "Semicolon expected")
			return
		}
	}
}

// getjump compiles a continue, break or goto statement, whose keyword is tok,
// as a jump with the opcode op.  It returns false if there was an error.
func getjump(tok, op int, contlabel, breaklabel *Label) bool {
	switch tok {
	case T_CONTINUE:
		if contlabel == nil {
			scanerror(T_SEMICOLON, "CONTINUE not within FOR, WHILE, or DO")
			return false
		}
		addoplabel(op, contlabel)
	case T_BREAK:
		if breaklabel == nil {
			scanerror(T_SEMICOLON, "BREAK not within FOR, WHILE, or DO")
			return false
		}
		addoplabel(op, breaklabel)
	case T_GOTO:
		if gettoken() != T_SYMBOL {
			scanerror(T_SEMICOLON, "Missing label in goto")
			return false
		}
		addop(op)
		addlabel(tokensymbol())
	}
	return true
}

// getif compiles the rest of an if statement.
func getif(contlabel, breaklabel *Label) {
	getcondition()
	switch tok := gettoken(); tok {
	case T_CONTINUE, T_BREAK, T_GOTO:
		if !getjump(tok, OP_JUMPNZ, contlabel, breaklabel) {
			return
		}
		if gettoken() != T_SEMICOLON {
			rescantoken()
		}
		if gettoken() != T_ELSE {
			rescantoken()
			return
		}
		getstatement(contlabel, breaklabel, nil, nil)
	default:
		elselabel, endlabel := newlabel(), newlabel()
		addoplabel(OP_JUMPZ, elselabel)
		rescantoken()
		getstatement(contlabel, breaklabel, nil, nil)
		if gettoken() != T_ELSE {
			setlabel(elselabel)
			rescantoken()
			return
		}
		addoplabel(OP_JUMP, endlabel)
		setlabel(elselabel)
		getstatement(contlabel, breaklabel, nil, nil)
		setlabel(endlabel)
	}
}

// getfor compiles the rest of a for statement.
func getfor() {
	oldmode := tokenmode(TM_DEFAULT)
	fail := func(msg string) {
		tokenmode(oldmode)
		scanerror(T_SEMICOLON, "%s", msg)
	}
	var contlabel *Label
	condlabel, nextlabel, bodylabel, breaklabel := newlabel(), newlabel(), newlabel(), newlabel()
	if gettoken() != T_LEFTPAREN {
		fail("Left parenthesis expected")
		return
	}
	if gettoken() != T_SEMICOLON {
		rescantoken()
		getexprlist()
		addop(OP_POP)
		if gettoken() != T_SEMICOLON {
			fail("Missing semicolon")
			return
		}
	}
	if gettoken() != T_SEMICOLON {
		setlabel(condlabel)
		contlabel = condlabel
		rescantoken()
		getexprlist()
		addoplabel(OP_JUMPNZ, bodylabel)
		addoplabel(OP_JUMP, breaklabel)
		if gettoken() != T_SEMICOLON {
			fail("Missing semicolon")
			return
		}
	}
	if gettoken() != T_RIGHTPAREN {
		if contlabel == nil {
			addoplabel(OP_JUMP, bodylabel)
		}
		setlabel(nextlabel)
		rescantoken()
		getexprlist()
		addop(OP_POP)
		if contlabel != nil {
			addoplabel(OP_JUMP, condlabel)
		}
		contlabel = nextlabel
		if gettoken() != T_RIGHTPAREN {
			fail("Right parenthesis expected")
			return
		}
	}
	setlabel(bodylabel)
	if contlabel == nil {
		contlabel = bodylabel
	}
	tokenmode(oldmode)
	getstatement(contlabel, breaklabel, nil, nil)
	addoplabel(OP_JUMP, contlabel)
	setlabel(breaklabel)
}

// getwhile compiles the rest of a while statement.
func getwhile() {
	oldmode := tokenmode(TM_DEFAULT)
	contlabel := newlabel()
	setlabel(contlabel)
	getcondition()
	tokenmode(oldmode)
	if gettoken() == T_SEMICOLON {
		addoplabel(OP_JUMPNZ, contlabel)
		return
	}
	breaklabel := newlabel()
	addoplabel(OP_JUMPZ, breaklabel)
	rescantoken()
	getstatement(contlabel, breaklabel, nil, nil)
	addoplabel(OP_JUMP, contlabel)
	setlabel(breaklabel)
}

// getdo compiles the rest of a do statement.
func getdo() {
	oldmode := tokenmode(TM_DEFAULT)
	contlabel, breaklabel, bodylabel := newlabel(), newlabel(), newlabel()
	setlabel(bodylabel)
	getstatement(contlabel, breaklabel, nil, nil)
	if gettoken() != T_WHILE {
		tokenmode(oldmode)
		scanerror(T_SEMICOLON, "WHILE keyword expected for DO statement")
		return
	}
	setlabel(contlabel)
	getcondition()
	addoplabel(OP_JUMPNZ, bodylabel)
	setlabel(breaklabel)
	tokenmode(oldmode)
}

// getswitch compiles the rest of a switch statement.
func getswitch(contlabel *Label) {
	oldmode := tokenmode(TM_DEFAULT)
	breaklabel, nextcaselabel, defaultlabel := newlabel(), newlabel(), newlabel()
	getcondition()
	if gettoken() != T_LEFTBRACE {
		tokenmode(oldmode)
		scanerror(T_SEMICOLON, "Missing left brace for switch statement")
		return
	}
	addoplabel(OP_JUMP, nextcaselabel)
	rescantoken()
	getstatement(contlabel, breaklabel, nextcaselabel, defaultlabel)
	addoplabel(OP_JUMP, breaklabel)
	setlabel(nextcaselabel)
	if defaultlabel.lOffset > 0 {
		addoplabel(OP_JUMP, defaultlabel)
	} else {
		addop(OP_POP)
	}
	setlabel(breaklabel)
	tokenmode(oldmode)
}

// getprint compiles the rest of a print statement.
func getprint() {
	printeol := true
	for {
		switch gettoken() {
		case T_RIGHTPAREN, T_RIGHTBRACKET, T_RIGHTBRACE, T_NEWLINE, T_ELSE, T_EOF:
			rescantoken()
			fallthrough
		case T_SEMICOLON:
			if printeol {
				addop(OP_PRINTEOL)
			}
			return
		case T_COMMA:
			addop(OP_PRINTSPACE)
			printeol = false
		case T_COLON:
			printeol = false
		case T_STRING:
			printeol = true
			addopone(OP_PRINTSTRING, tokenstring())
		default:
			printeol = true
			rescantoken()
			getopassignment()
			addopone(OP_PRINT, PRINT_NORMAL)
		}
	}
}

// getquit compiles the rest of a quit or abort statement with the opcode op.
func getquit(op int) {
	if gettoken() == T_STRING {
		addopone(op, tokenstring())
		return
	}
	addopone(op, -1)
	rescantoken()
}

// getobjdeclaration compiles the rest of an object declaration:
//
//	OBJ type [ '{' id [ ',' id ] ... '}' ] [ objlist ]
//
// symtype is the type of the variables that objlist defines, or SYM_UNDEFINED
// for an OBJ expression, which defines none.
func getobjdeclaration(symtype int) {
	if gettoken() != T_SYMBOL {
		scanerror(T_SEMICOLON, "Object type name missing")
		return
	}
	name := addliteral(tokensymbol())
	if gettoken() != T_LEFTBRACE {
		rescantoken()
		getobjvars(name, symtype)
		return
	}
	var indices []int
	oldmode := tokenmode(TM_DEFAULT)
	for {
		switch gettoken() {
		case T_SYMBOL:
			index := addelement(tokensymbol())
			if slices.Contains(indices, index) {
				scanerror(T_SEMICOLON, "Duplicate element name \"%s\"", tokensymbol())
				tokenmode(oldmode)
				return
			}
			indices = append(indices, index)
			switch gettoken() {
			case T_COMMA:
				continue
			case T_RIGHTBRACE:
			default:
				scanerror(T_SEMICOLON, "Bad object type definition")
				tokenmode(oldmode)
				return
			}
			fallthrough
		case T_RIGHTBRACE:
			tokenmode(oldmode)
			if !defineobject(name, indices) {
				scanerror(T_NULL, "Object type \"%s\" is already defined", name)
				return
			}
			getobjvars(name, symtype)
			return
		case T_NEWLINE:
		default:
			scanerror(T_SEMICOLON, "Bad object type definition")
			tokenmode(oldmode)
			return
		}
	}
}

// getoneobj compiles the creation of an object of the type with the given
// index, and its assignment to the variables named in front of a comma.
func getoneobj(index, symtype int) {
	defer nest()()
	if gettoken() == T_SYMBOL {
		if symtype == SYM_UNDEFINED {
			rescantoken()
			getidexpr(true, 1)
		} else {
			symname := tokensymbol()
			definesymbol(symname, symtype)
			usesymbol(symname, 0)
		}
		getoneobj(index, symtype)
		addop(OP_ASSIGN)
		return
	}
	rescantoken()
	addopone(OP_OBJCREATE, index)
	for gettoken() == T_ASSIGN {
		getinitlist()
	}
	rescantoken()
}

// getobjvars compiles the list of variables in an object declaration, and the
// assignment of a new object of the type name to each.  If symtype is
// SYM_UNDEFINED it creates only one object.
func getobjvars(name string, symtype int) {
	index := checkobject(name)
	if index < 0 {
		scanerror(T_SEMICOLON, "Object %s has not been defined yet", name)
		return
	}
	for {
		getoneobj(index, symtype)
		if symtype == SYM_UNDEFINED {
			return
		}
		if gettoken() != T_COMMA {
			rescantoken()
			return
		}
		addop(OP_POP)
	}
}

// getmatdeclaration compiles the rest of a declaration of matrices.
func getmatdeclaration(symtype int) {
	for {
		switch gettoken() {
		case T_SYMBOL:
			rescantoken()
			getonematrix(symtype)
			addop(OP_POP)
		case T_COMMA:
		default:
			rescantoken()
			return
		}
	}
}

// getonematrix compiles the creation of a matrix and its assignment to the
// variables named in front of its dimensions.
func getonematrix(symtype int) {
	defer nest()()
	if gettoken() == T_SYMBOL {
		if symtype == SYM_UNDEFINED {
			rescantoken()
			getidexpr(false, 1)
		} else {
			name := tokensymbol()
			definesymbol(name, symtype)
			usesymbol(name, 0)
		}
		for gettoken() == T_COMMA {
		}
		rescantoken()
		getonematrix(symtype)
		addop(OP_ASSIGN)
		return
	}
	rescantoken()
	if gettoken() == T_LEFTPAREN {
		if isrvalue(getexprlist()) {
			scanerror(T_SEMICOLON, "Lvalue expected")
			return
		}
		if gettoken() != T_RIGHTPAREN {
			scanerror(T_SEMICOLON, "Missing right parenthesis")
			return
		}
		getonematrix(symtype)
		addop(OP_ASSIGN)
		return
	}
	rescantoken()
	if gettoken() != T_LEFTBRACKET {
		rescantoken()
		scanerror(T_SEMICOLON, "Left-bracket expected")
		return
	}
	if gettoken() == T_RIGHTBRACKET {
		if gettoken() == T_ASSIGN {
			clearopt()
			patchpc := len(curfunc.fOpcodes) + 1
			addopone(OP_NUMBER, -1)
			clearopt()
			addop(OP_ZERO)
			addopone(OP_MATCREATE, 1)
			addop(OP_ZERO)
			addop(OP_INITFILL)
			count := getinitlist() // may move fOpcodes
			curfunc.fOpcodes[patchpc] = addqconstant(itoq(count))
			return
		}
		rescantoken()
		addopone(OP_MATCREATE, 0)
		if gettoken() == T_LEFTBRACKET {
			creatematrix()
		} else {
			rescantoken()
			addop(OP_ZERO)
		}
		addop(OP_INITFILL)
		return
	}
	rescantoken()
	creatematrix()
	for gettoken() == T_ASSIGN {
		getinitlist()
	}
	rescantoken()
}

// creatematrix compiles the dimensions of a matrix up to the right bracket,
// and those of the matrices that are its elements if more follow.
func creatematrix() {
	defer nest()()
	for dim := 1; ; dim++ {
		if gettoken() == T_RIGHTBRACKET {
			addopone(OP_MATCREATE, dim-1)
			if gettoken() == T_LEFTBRACKET {
				creatematrix()
			} else {
				rescantoken()
				addop(OP_ZERO)
			}
			addop(OP_INITFILL)
			return
		}
		rescantoken()
		if dim > MAXDIM {
			scanerror(T_SEMICOLON, "Only %d dimensions allowed", MAXDIM)
			return
		}
		getopassignment()
		switch gettoken() {
		case T_RIGHTBRACKET:
			rescantoken()
			fallthrough
		case T_COMMA:
			addop(OP_ONE)
			addop(OP_SUB)
			addop(OP_ZERO)
		case T_COLON:
			getopassignment()
			switch gettoken() {
			case T_RIGHTBRACKET:
				rescantoken()
				fallthrough
			case T_COMMA:
				continue
			}
			fallthrough
		default:
			rescantoken()
			scanerror(T_SEMICOLON, "Illegal matrix definition")
			return
		}
	}
}

// getinitlist compiles the list of initial values of a matrix or object:
//
//	'{' [ assignment ] [ ',' [ assignment ] ] ... '}'
//
// where an assignment can also be a list in braces.  It returns the index of
// the last element, or -1 on a syntax error.
func getinitlist() int {
	defer nest()()
	oldmode := tokenmode(TM_DEFAULT)
	if gettoken() != T_LEFTBRACE {
		scanerror(T_SEMICOLON, "Missing left brace for initialization list")
		tokenmode(oldmode)
		return -1
	}
	for index := 0; ; index++ {
		switch gettoken() {
		case T_COMMA, T_NEWLINE:
			continue
		case T_RIGHTBRACE:
			tokenmode(oldmode)
			return index
		case T_LEFTBRACE:
			rescantoken()
			addop(OP_DUPLICATE)
			addopone(OP_ELEMADDR, index)
			getinitlist()
		default:
			rescantoken()
			getopassignment()
		}
		addopone(OP_ELEMINIT, index)
		switch gettoken() {
		case T_COMMA, T_NEWLINE:
			continue
		case T_RIGHTBRACE:
			tokenmode(oldmode)
			return index
		default:
			scanerror(T_SEMICOLON, "Missing right brace for initialization list")
			tokenmode(oldmode)
			return -1
		}
	}
}

// getcondition compiles an expression list in parentheses.
func getcondition() {
	if gettoken() != T_LEFTPAREN {
		scanerror(T_SEMICOLON, "Missing left parenthesis for condition")
		return
	}
	getexprlist()
	if gettoken() != T_RIGHTPAREN {
		scanerror(T_SEMICOLON, "Missing right parenthesis for condition")
	}
}

// getexprlist compiles expressions separated by commas, of which the last one
// is the value of the list.  Like the functions below, which compile the parts
// of an expression in order of precedence, it returns the EXPR_ flags of the
// result.
//
//	exprlist = assignment [ ',' assignment ] ...
func getexprlist() int {
	typ := getopassignment()
	for gettoken() == T_COMMA {
		addop(OP_POP)
		typ = getopassignment()
	}
	rescantoken()
	return typ
}

// assignop returns the opcode for an assignment token such as T_PLUSEQUALS.
func assignop(tok int) (op int, ok bool) {
	switch tok {
	case T_PLUSEQUALS:
		return OP_ADD, true
	case T_MINUSEQUALS:
		return OP_SUB, true
	case T_MULTEQUALS:
		return OP_MUL, true
	case T_DIVEQUALS:
		return OP_DIV, true
	case T_SLASHSLASHEQUALS:
		return OP_QUO, true
	case T_MODEQUALS:
		return OP_MOD, true
	case T_ANDEQUALS:
		return OP_AND, true
	case T_OREQUALS:
		return OP_OR, true
	case T_LSHIFTEQUALS:
		return OP_LEFTSHIFT, true
	case T_RSHIFTEQUALS:
		return OP_RIGHTSHIFT, true
	case T_POWEREQUALS:
		return OP_POWER, true
	case T_HASHEQUALS:
		return OP_HASHOP, true
	case T_TILDEEQUALS:
		return OP_XOR, true
	case T_BACKSLASHEQUALS:
		return OP_SETMINUS, true
	}
	return 0, false
}

// getopassignment compiles an assignment, possibly with an operator:
//
//	lvalue { '+=' | '-=' | '*=' | '/=' | '//=' | '%=' | '&=' | '|=' |
//		'<<=' | '>>=' | '^=' | '**=' | '#=' | '~=' | '\=' } assignment
func getopassignment() int {
	typ := getassignment()
	op, ok := assignop(gettoken())
	if !ok {
		rescantoken()
		return typ
	}
	if isrvalue(typ) {
		scanerror(T_NULL, "Illegal assignment")
		getopassignment()
		return EXPR_RVALUE | EXPR_ASSIGN
	}
	writeindexop()
	for ok {
		addop(OP_DUPLICATE)
		if gettoken() == T_LEFTBRACE {
			rescantoken()
			addop(OP_DUPVALUE)
			getinitlists()
		} else {
			rescantoken()
			getassignment()
		}
		addop(op)
		addop(OP_ASSIGN)
		op, ok = assignop(gettoken())
	}
	rescantoken()
	return EXPR_ASSIGN
}

// getinitlists compiles one or more initialization lists, with equals signs
// between them.
func getinitlists() {
	getinitlist()
	for gettoken() == T_ASSIGN {
		getinitlist()
	}
	rescantoken()
}

// getassignment compiles an assignment (lvalue = ...) or just an expression.
func getassignment() int {
	defer nest()()
	switch gettoken() {
	case T_COMMA, T_SEMICOLON, T_NEWLINE, T_RIGHTPAREN, T_RIGHTBRACKET, T_RIGHTBRACE, T_EOF:
		addop(OP_UNDEF)
		rescantoken()
		return EXPR_RVALUE
	}
	rescantoken()
	typ := getaltcond()
	switch gettoken() {
	case T_NUMBER, T_IMAGINARY:
		addopone(OP_NUMBER, tokennumber())
		typ = EXPR_RVALUE | EXPR_CONST
		fallthrough
	case T_STRING, T_SYMBOL, T_OLDVALUE, T_LEFTPAREN, T_PLUSPLUS, T_MINUSMINUS, T_NOT:
		scanerror(T_NULL, "Missing operator")
		return typ
	case T_ASSIGN:
	default:
		rescantoken()
		return typ
	}
	if isrvalue(typ) {
		scanerror(T_SEMICOLON, "Illegal assignment")
		getassignment()
		return EXPR_RVALUE | EXPR_ASSIGN
	}
	writeindexop()
	if gettoken() == T_LEFTBRACE {
		rescantoken()
		getinitlists()
		return EXPR_ASSIGN
	}
	rescantoken()
	getassignment()
	addop(OP_ASSIGN)
	return EXPR_ASSIGN
}

// getaltcond compiles an expression that may be conditional:
//
//	altcond = orcond [ '?' altcond ':' altcond ]
func getaltcond() int {
	defer nest()()
	typ := getorcond()
	if gettoken() != T_QUESTIONMARK {
		rescantoken()
		return typ
	}
	donelab, altlab := newlabel(), newlabel()
	addoplabel(OP_JUMPZ, altlab)
	typ = getaltcond()
	if gettoken() != T_COLON {
		scanerror(T_SEMICOLON, "Missing colon for conditional expression")
		return EXPR_RVALUE
	}
	addoplabel(OP_JUMP, donelab)
	setlabel(altlab)
	typ |= getaltcond()
	setlabel(donelab)
	return typ
}

// getorcond compiles andcond [ '||' andcond ] ...
func getorcond() int {
	donelab := newlabel()
	typ := getandcond()
	for gettoken() == T_OROR {
		addoplabel(OP_CONDORJUMP, donelab)
		typ |= getandcond()
	}
	rescantoken()
	if donelab.lChain >= 0 {
		setlabel(donelab)
	}
	return typ
}

// getandcond compiles relation [ '&&' relation ] ...
func getandcond() int {
	donelab := newlabel()
	typ := getrelation()
	for gettoken() == T_ANDAND {
		addoplabel(OP_CONDANDJUMP, donelab)
		typ |= getrelation()
	}
	rescantoken()
	if donelab.lChain >= 0 {
		setlabel(donelab)
	}
	return typ
}

// getrelation compiles sum [ { '==' | '!=' | '<' | '>' | '<=' | '>=' } sum ].
func getrelation() int {
	var op int
	typ := getsum()
	switch gettoken() {
	case T_EQ:
		op = OP_EQ
	case T_NE:
		op = OP_NE
	case T_LT:
		op = OP_LT
	case T_GT:
		op = OP_GT
	case T_LE:
		op = OP_LE
	case T_GE:
		op = OP_GE
	default:
		rescantoken()
		return typ
	}
	if islvalue(typ) {
		addop(OP_GETVALUE)
	}
	getsum()
	addop(op)
	return EXPR_RVALUE
}

// getsum compiles [ '+' | '-' ] product [ { '+' | '-' | '#' } product ] ...
func getsum() int {
	var op int
	typ := EXPR_RVALUE
	switch gettoken() {
	case T_PLUS:
		getproduct()
		addop(OP_PLUS)
	case T_MINUS:
		getproduct()
		addop(OP_NEGATE)
	default:
		rescantoken()
		typ = getproduct()
	}
	for {
		switch gettoken() {
		case T_PLUS:
			op = OP_ADD
		case T_MINUS:
			op = OP_SUB
		case T_HASH:
			op = OP_HASHOP
		default:
			rescantoken()
			return typ
		}
		if islvalue(typ) {
			addop(OP_GETVALUE)
		}
		getproduct()
		addop(op)
		typ = EXPR_RVALUE
	}
}

// getproduct compiles orexpr [ { '*' | '/' | '//' | '%' } orexpr ] ...
func getproduct() int {
	var op int
	typ := getorexpr()
	for {
		switch gettoken() {
		case T_MULT:
			op = OP_MUL
		case T_DIV:
			op = OP_DIV
		case T_MOD:
			op = OP_MOD
		case T_SLASHSLASH:
			op = OP_QUO
		default:
			rescantoken()
			return typ
		}
		if islvalue(typ) {
			addop(OP_GETVALUE)
		}
		getorexpr()
		addop(op)
		typ = EXPR_RVALUE
	}
}

// getorexpr compiles andexpr [ '|' andexpr ] ...
func getorexpr() int {
	typ := getandexpr()
	for gettoken() == T_OR {
		if islvalue(typ) {
			addop(OP_GETVALUE)
		}
		getandexpr()
		addop(OP_OR)
		typ = EXPR_RVALUE
	}
	rescantoken()
	return typ
}

// getandexpr compiles shiftexpr [ { '&' | '~' | '\' } shiftexpr ] ...
func getandexpr() int {
	var op int
	typ := getshiftexpr()
	for {
		switch gettoken() {
		case T_AND:
			op = OP_AND
		case T_TILDE:
			op = OP_XOR
		case T_BACKSLASH:
			op = OP_SETMINUS
		default:
			rescantoken()
			return typ
		}
		if islvalue(typ) {
			addop(OP_GETVALUE)
		}
		getshiftexpr()
		addop(op)
		typ = EXPR_RVALUE
	}
}

// getshiftexpr compiles a shift or power expression, or a unary operator:
//
//	{ '+' | '-' | '!' | '/' | '\' | '~' | '#' } shiftexpr
//	reference [ { '^' | '<<' | '>>' } shiftexpr ]
func getshiftexpr() int {
	defer nest()()
	op := 0
	switch gettoken() {
	case T_PLUS:
		op = OP_PLUS
	case T_MINUS:
		op = OP_NEGATE
	case T_NOT:
		op = OP_NOT
	case T_DIV:
		op = OP_INVERT
	case T_BACKSLASH:
		op = OP_BACKSLASH
	case T_TILDE:
		op = OP_COMP
	case T_HASH:
		op = OP_CONTENT
	}
	if op != 0 {
		getshiftexpr()
		addop(op)
		return EXPR_RVALUE
	}
	rescantoken()
	typ := getreference()
	switch gettoken() {
	case T_POWER:
		op = OP_POWER
	case T_LEFTSHIFT:
		op = OP_LEFTSHIFT
	case T_RIGHTSHIFT:
		op = OP_RIGHTSHIFT
	default:
		rescantoken()
		return typ
	}
	if islvalue(typ) {
		addop(OP_GETVALUE)
	}
	getshiftexpr()
	addop(op)
	return EXPR_RVALUE
}

// getreference compiles an address, a dereference or an increment expression:
//
//	{ '&' | '*' | '**' } reference
//	incdecexpr
func getreference() int {
	defer nest()()
	switch gettoken() {
	case T_ANDAND:
		scanerror(T_NULL, "&& used as prefix operator")
		fallthrough
	case T_AND:
		getreference()
		addop(OP_PTR)
		return EXPR_RVALUE
	case T_MULT:
		getreference()
		addop(OP_DEREF)
		return 0
	case T_POWER:
		getreference()
		addop(OP_DEREF)
		addop(OP_DEREF)
		return 0
	default:
		rescantoken()
		return getincdecexpr()
	}
}

// getincdecexpr compiles a term that '++', '--' or '!' may follow.
func getincdecexpr() int {
	typ := getterm()
	tok := gettoken()
	if tok == T_PLUSPLUS || tok == T_MINUSMINUS {
		if isrvalue(typ) {
			scanerror(T_NULL, "Bad ++ usage")
		}
		writeindexop()
		if tok == T_PLUSPLUS {
			addop(OP_POSTINC)
		} else {
			addop(OP_POSTDEC)
		}
		tok = gettoken()
		for tok == T_PLUSPLUS || tok == T_MINUSMINUS {
			if tok == T_PLUSPLUS {
				addop(OP_PREINC)
			} else {
				addop(OP_PREDEC)
			}
			tok = gettoken()
		}
		addop(OP_POP)
		typ = EXPR_RVALUE | EXPR_ASSIGN
	}
	if tok == T_NOT {
		addopfunction(OP_CALL, getbuiltinfunc("fact"), 1)
		gettoken()
		typ = EXPR_RVALUE
	}
	rescantoken()
	return typ
}

// getterm compiles a single term, which is one of
//
//	lvalue
//	lvalue '[' assignment ']'
//	'++' term
//	'--' term
//	number
//	'.'
//	string
//	'(' exprlist ')'
//	function '(' [ assignment [ ',' assignment ] ... ] ')'
//	'*' term
func getterm() int {
	defer nest()()
	typ := 0
	switch gettoken() {
	case T_NUMBER:
		addopone(OP_NUMBER, tokennumber())
		typ = EXPR_RVALUE | EXPR_CONST
	case T_IMAGINARY:
		addopone(OP_IMAGINARY, tokennumber())
		typ = EXPR_RVALUE | EXPR_CONST
	case T_OLDVALUE:
		addop(OP_OLDVALUE)
	case T_STRING:
		addopone(OP_STRING, tokenstring())
		typ = EXPR_RVALUE
	case T_PLUSPLUS:
		if isrvalue(getterm()) {
			scanerror(T_NULL, "Bad ++ usage")
		}
		writeindexop()
		addop(OP_PREINC)
		typ = EXPR_ASSIGN
	case T_MINUSMINUS:
		if isrvalue(getterm()) {
			scanerror(T_NULL, "Bad -- usage")
		}
		writeindexop()
		addop(OP_PREDEC)
		typ = EXPR_ASSIGN
	case T_LEFTPAREN:
		oldmode := tokenmode(TM_DEFAULT)
		typ = getexprlist()
		if gettoken() != T_RIGHTPAREN {
			scanerror(T_SEMICOLON, "Missing right parenthesis")
		}
		tokenmode(oldmode)
	case T_MAT:
		getonematrix(SYM_UNDEFINED)
		typ = EXPR_ASSIGN
	case T_OBJ:
		getobjdeclaration(SYM_UNDEFINED)
		typ = EXPR_ASSIGN
	case T_SYMBOL:
		rescantoken()
		typ = getidexpr(true, 0)
	case T_MULT:
		getterm()
		addop(OP_DEREF)
	case T_POWER:
		getterm()
		addop(OP_DEREF)
		addop(OP_DEREF)
	case T_GLOBAL:
		typ = getscopedid(T_GLOBAL, "global")
	case T_LOCAL:
		typ = getscopedid(T_LOCAL, "local")
	case T_STATIC:
		typ = getscopedid(T_STATIC, "static")
	case T_LEFTBRACKET:
		scanerror(T_NULL, "Left bracket with no preceding lvalue")
	case T_PERIOD:
		scanerror(T_NULL, "Period with no preceding lvalue")
	default:
		rescantoken()
		scanerror(T_COMMA, "Missing expression")
	}
	if typ != 0 {
		return typ
	}
	for {
		switch gettoken() {
		case T_LEFTBRACKET:
			rescantoken()
			getmatargs()
		case T_PERIOD:
			getelement()
		case T_LEFTPAREN:
			scanerror(T_NULL, "Function calls not allowed as expressions")
			fallthrough
		default:
			rescantoken()
			return 0
		}
	}
}

// getscopedid compiles an identifier expression after the keyword name, whose
// token tok is the scope of the identifier.
func getscopedid(tok int, name string) int {
	if gettoken() != T_SYMBOL {
		scanerror(T_NULL, "No identifier after %s specifier", name)
		return 0
	}
	rescantoken()
	return getidexpr(true, tok)
}

// getidexpr compiles an identifier, which arguments in parentheses, indices in
// square brackets and element names can follow.  If okmat is false it stops in
// front of a square bracket.  autodef is that of usesymbol.
func getidexpr(okmat bool, autodef int) int {
	name, ok := getid()
	if !ok {
		return 0
	}
	switch gettoken() {
	case T_LEFTPAREN:
		oldmode := tokenmode(TM_DEFAULT)
		getcallargs(name)
		tokenmode(oldmode)
	case T_ASSIGN:
		if autodef != T_GLOBAL && autodef != T_LOCAL && autodef != T_STATIC {
			autodef = 1
		}
		fallthrough
	default:
		rescantoken()
		usesymbol(name, autodef)
	}
	for {
		switch gettoken() {
		case T_LEFTBRACKET:
			rescantoken()
			if !okmat {
				return 0
			}
			getmatargs()
		case T_ARROW:
			addop(OP_DEREF)
			fallthrough
		case T_PERIOD:
			getelement()
		case T_LEFTPAREN:
			scanerror(T_NULL, "Function calls not allowed as expressions")
			fallthrough
		default:
			rescantoken()
			return 0
		}
	}
}

// getsymvalue returns the value of a global variable, for getfilename.
func getsymvalue(name string) (Value, bool) {
	gp := findglobal(name)
	if gp == nil {
		return Value{}, false
	}
	return gp.gValue, true
}

// getfilename reads a file name of a read, write or help command, either
// quoted or up to the next space or semicolon.  $name stands for the value of
// a global variable.  With onceOk, the option -once can precede the name, and
// once reports whether it does.  At the end of the command ok is false.
func getfilename(onceOk bool) (name string, once, ok bool) {
	tokenmode(TM_NEWLINES | TM_ALLSYMS)
	for {
		switch gettoken() {
		case T_STRING:
			name = findstring(tokenstring()).text()
		case T_SYMBOL:
			name = tokensymbol()
			if name[0] != '$' {
				break
			}
			val, found := getsymvalue(name[1:])
			if !found {
				mathError("no such global variable")
			}
			if val.vType != V_STR {
				mathError("a filename variable must be a string")
			}
			name = val.vStr().text()
		default:
			rescantoken()
			return "", once, false
		}
		if !onceOk || once || name != "-once" {
			return name, once, true
		}
		once = true
	}
}

// showNames are the first four letters of the items of the show statement.
// The number of an item is its position, counted from 1.
var showNames = []string{
	"buil", "real", "func", "objf", "conf", "objt", "file", "size", "erro", "cust",
	"bloc", "cons", "glob", "stat", "numb", "redc", "stri", "lite", "opco",
}

// stringindex returns the position of a string in a list, counted from 1, or
// 0 if it is not there.
func stringindex(list []string, test string) int { return slices.Index(list, test) + 1 }

// getshowstatement compiles the rest of a show statement.
func getshowstatement() {
	var arg int
	switch gettoken() {
	case T_SYMBOL:
		name := tokensymbol()
		if len(name) > 4 {
			name = name[:4]
		}
		arg = stringindex(showNames, name)
	case T_GLOBAL:
		arg = 13
	case T_STATIC:
		arg = 14
	default:
		printf("SHOW command to be followed by at least ")
		printf("four letters of one of:\n")
		printf("\tblocks, builtin, config, constants, ")
		printf("custom, errors, files, functions,\n")
		printf("\tglobaltypes, objfunctions, objtypes, opcodes, sizes, ")
		printf("realglobals,\n")
		printf("\tstatics, numbers, redcdata, strings, literals\n")
		rescantoken()
		return
	}
	if arg == 19 {
		if gettoken() != T_SYMBOL {
			rescantoken()
			scanerror(T_SEMICOLON, "Function name expected for show statement")
			return
		}
		index := adduserfunc(tokensymbol())
		addopone(OP_SHOW, index+19)
		return
	}
	if arg > 0 {
		addopone(OP_SHOW, arg)
	} else {
		warning("Unknown parameter for show statement")
	}
}

// getmatargs compiles matrix indices in square brackets, or the index in
// double square brackets for fast indexing.
func getmatargs() {
	if gettoken() != T_LEFTBRACKET {
		scanerror(T_NULL, "Matrix indexing expected")
		return
	}
	if gettoken() == T_LEFTBRACKET {
		getopassignment()
		// The second closing bracket of "[[" ... "]]" is read only
		// if the first one is there.
		if tok := gettoken(); tok != T_RIGHTBRACKET || gettoken() != T_RIGHTBRACKET {
			scanerror(T_NULL, "Bad fast index usage")
			return
		}
		addop(OP_FIADDR)
		return
	}
	rescantoken()
	if gettoken() == T_RIGHTBRACKET {
		addoptwo(OP_INDEXADDR, 0, 0)
		return
	}
	rescantoken()
	for dim := 1; ; dim++ {
		getopassignment()
		switch gettoken() {
		case T_RIGHTBRACKET:
			addoptwo(OP_INDEXADDR, dim, 0)
			return
		case T_COMMA:
		default:
			rescantoken()
			scanerror(T_NULL, "Missing right bracket in array reference")
			return
		}
	}
}

// getelement compiles a reference to an element of an object.  The period in
// front of its name has already been read.
func getelement() {
	name, ok := getid()
	if !ok {
		return
	}
	index := findelement(name)
	if index < 0 {
		scanerror(T_NULL, "Element \"%s\" is undefined", name)
		return
	}
	addopone(OP_ELEMADDR, index)
}

// getid reads the name of a symbol.
func getid() (string, bool) {
	typ := gettoken()
	if iskeyword(typ) {
		scanerror(T_NULL, "Reserved keyword used as symbol name")
		return "", false
	}
	if typ != T_SYMBOL {
		rescantoken()
		scanerror(T_NULL, "Symbol name expected")
		return "", false
	}
	return tokensymbol(), true
}

// definesymbol declares a variable of the type symtype.  That ends the scope
// of a static variable of the same name if the new one is global, or is
// static at the same scope level.  Declaring a variable again, or one that
// hides another of the function, causes a warning.
func definesymbol(name string, symtype int) {
	switch symboltype(name) {
	case SYM_STATIC:
		if symtype == SYM_GLOBAL || symtype == SYM_STATIC {
			endscope(name, symtype == SYM_GLOBAL)
		}
	case SYM_GLOBAL:
		if symtype == SYM_GLOBAL && conf.redeclWarn {
			warning("redeclaration of global \"%s\"", name)
			return
		}
	case SYM_LOCAL:
		if symtype == SYM_LOCAL && conf.redeclWarn {
			warning("redeclaration of local \"%s\"", name)
			return
		}
		if conf.dupvarWarn {
			if symtype == SYM_GLOBAL {
				warning("both local and global \"%s\" defined", name)
			} else {
				warning("both local and static \"%s\" defined", name)
			}
		}
	case SYM_PARAM:
		if conf.dupvarWarn {
			switch symtype {
			case SYM_LOCAL:
				warning("both local and parameter \"%s\" defined", name)
			case SYM_GLOBAL:
				warning("both global and parameter \"%s\" defined", name)
			default:
				warning("both static and parameter \"%s\" defined", name)
			}
		}
	}
	if symtype == SYM_LOCAL {
		addlocal(name)
	} else {
		addglobal(name, symtype == SYM_STATIC)
	}
}

// usesymbol compiles a reference to a variable.  autodef tells what to do:
// T_GLOBAL, T_LOCAL or T_STATIC means the variable of that scope, which is
// defined if needed; 1 means the one in the innermost scope, and to define a
// global one if there is none, outside of functions; 0 means not to define any.
func usesymbol(name string, autodef int) {
	typ := symboltype(name)
	if autodef == T_GLOBAL {
		if typ == SYM_GLOBAL {
			warning("Unnecessary global specifier")
		}
		addopptr(OP_GLOBALADDR, addglobal(name, false))
		return
	}
	if autodef == T_STATIC {
		addopptr(OP_GLOBALADDR, addglobal(name, true))
		return
	}
	if autodef == T_LOCAL {
		if typ == SYM_LOCAL {
			warning("Unnecessary local specifier")
		}
		addopone(OP_LOCALADDR, addlocal(name))
		return
	}
	switch typ {
	case SYM_LOCAL:
		addopone(OP_LOCALADDR, findlocal(name))
		return
	case SYM_PARAM:
		addopone(OP_PARAMADDR, findparam(name))
		return
	case SYM_GLOBAL, SYM_STATIC:
		addopptr(OP_GLOBALADDR, findglobal(name))
		return
	}
	if curfunc.fName[0] != '*' || autodef == 0 {
		scanerror(T_NULL, "\"%s\" is undefined", name)
		return
	}
	addglobal(name, false)
	addopptr(OP_GLOBALADDR, findglobal(name))
}

// getcallargs compiles the arguments of a call of the function name, after the
// left parenthesis:
//
//	[ [ '`' ] assignment ] [ ',' [ [ '`' ] assignment ] ] ... ')'
func getcallargs(name string) {
	op := OP_CALL
	index := getbuiltinfunc(name)
	if index < 0 {
		op = OP_USERCALL
		index = adduserfunc(name)
	}
	call := func(argcount int) {
		if op == OP_CALL {
			builtincheck(index, argcount)
		}
		addopfunction(op, index, argcount)
	}
	if gettoken() == T_RIGHTPAREN {
		call(0)
		return
	}
	rescantoken()
	for argcount := 1; ; argcount++ {
		if gettoken() == T_RIGHTPAREN {
			addop(OP_UNDEF)
			call(argcount)
			return
		}
		rescantoken()
		if gettoken() == T_COMMA {
			addop(OP_UNDEF)
			continue
		}
		rescantoken()
		addrflag := gettoken() == T_BACKQUOTE
		if !addrflag {
			rescantoken()
		}
		getopassignment()
		if addrflag {
			writeindexop()
		} else if op != OP_CALL {
			addop(OP_GETVALUE)
		}
		if name == "quomod" && argcount > 2 {
			writeindexop()
		}
		switch gettoken() {
		case T_RIGHTPAREN:
			call(argcount)
			return
		case T_COMMA:
		default:
			scanerror(T_SEMICOLON, "Missing right parenthesis in function call")
			return
		}
	}
}

// doChangedir runs the cd command.  Without a directory it changes to the
// home directory.
func doChangedir() {
	tokenmode(TM_NEWLINES | TM_ALLSYMS)
	p := home
	switch gettoken() {
	case T_STRING:
		p = findstring(tokenstring()).text()
	case T_SYMBOL:
		p = tokensymbol()
	}
	if err := os.Chdir(p); err != nil {
		if p != "" { // like perror(3)
			p += ": "
		}
		eprintf("%s%s\n", p, strerror(errnoOf(err)))
	}
}

// maxNesting limits how deep the parser calls itself.  Go cannot recover
// from running out of stack, which deeper nested source could cause.
const maxNesting = 600000

var nesting int

// nest counts a call of a recursive parsing function.  The function it
// returns is to be deferred, and ends the call.
func nest() func() {
	if nesting >= maxNesting {
		mathError("Expression or statement nested too deeply")
	}
	nesting++
	return unnest
}

func unnest() { nesting-- }

func isrvalue(x int) bool  { return x&EXPR_RVALUE != 0 }
func isassign(x int) bool  { return x&EXPR_ASSIGN != 0 }
func islvalue(x int) bool  { return x&EXPR_RVALUE == 0 }
func iskeyword(n int) bool { return n > 100 }

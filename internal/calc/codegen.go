package calc

import (
	"os"
	"strings"
)

// getcommands: Read all the commands from an input file.
// These are either declarations, or else are commands to execute now.
// In general, commands are terminated by newlines or semicolons.
// Exceptions are function definitions and escaped newlines.
// Commands are read and executed until the end of file.
// The toplevel flag indicates whether we are at the top interactive level.
func getcommands(toplevel bool) {
	var name string
	var rdonce bool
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
			for i := 1; ; i++ {
				switch getfilename(&name, nil) {
				case 1, -1:
					if i == 1 {
						givehelp(DEFAULTCALCHELP)
					}
				case 0:
					givehelp(name)
					continue
				}
				break
			}
		case T_READ:
			if !allowRead {
				scanerror(T_NULL, "read command disallowed by -m mode\n")
				break
			}
			for getfilename(&name, &rdonce) == 0 {
				openRet := opensearchfile(name, calcpath, CALCEXT, rdonce)
				if openRet == 0 {
					getcommands(false)
					closeinput()
					continue
				}
				if openRet == 1 {
					continue
				}
				if openRet == -2 {
					scanerror(T_NULL, "Maximum input depth reached")
					break
				}
				scanerror(T_NULL, "Cannot open \"%s\"", name)
			}
		case T_WRITE:
			if !allowWrite {
				scanerror(T_NULL, "write command disallowed by -m mode\n")
				break
			}
			if getfilename(&name, nil) != 0 {
				break
			}
			if writeglobals(name) != 0 {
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

// evaluate: Evaluate a line of statements.
// This is done by treating the current line as a function body,
// compiling it, and then executing it.  Returns true if the line
// successfully compiled and executed.  The last expression result
// is saved in the f_savedvalue element of the current function.
// The nestflag variable should be false for the outermost evaluation
// level, and true for all other calls (such as the 'eval' function).
// The function name begins with an asterisk to indicate specialness.
//
// given:
//
//	nestflag                true if this is a nested evaluation
func evaluate(nestflag bool) bool {
	loop := 1
	var funcname string
	if nestflag {
		funcname = "**"
	} else {
		funcname = "*"
	}
	beginfunc(funcname, nestflag)
	if gettoken() == T_LEFTBRACE {
		getbody(nil, nil, nil, nil)
	} else {
		if nestflag {
			tokenmode(TM_DEFAULT)
		}
		rescantoken()
		for loop != 0 {
			switch gettoken() {
			case T_SEMICOLON:
			case T_NEWLINE, T_EOF:
				loop = 0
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

// ungetfunction: Undefine one or more functions
func ungetfunction() {
	var name string
	var typ int
	for {
		switch gettoken() {
		case T_COMMA:
			continue
		case T_SYMBOL:
			name = tokensymbol()
			typ = getbuiltinfunc(name)
			if typ >= 0 {
				warning("Cannot undefine builtin function \"%s\"", name)
				continue
			}
			rmuserfunc(name)
			continue
		case T_MULT:
			rmalluserfunc()
			continue
		case T_STATIC:
			if gettoken() != T_SYMBOL {
				scanerror(T_SEMICOLON, "Non-identifier following \"undefine static\"")
				return
			}
			name = tokensymbol()
			endscope(name, false)
			continue
		case T_NEWLINE, T_SEMICOLON, T_EOF:
			rescantoken()
			return
		default:
			scanerror(T_SEMICOLON, "Non-name arg for undefine")
			return
		}
	}
}

// getfunction: Get a function declaration.
// func = name '(' ” | name [ ',' name] ... ')' simplebody
//
//	| name '(' '' | name [ ',' name] ... ')' body.
func getfunction() {
	var label Label
	tokenmode(TM_DEFAULT)
	if gettoken() != T_SYMBOL {
		scanerror(T_NULL, "Function name was expected")
		return
	}
	name := tokensymbol()
	typ := getbuiltinfunc(name)
	if typ >= 0 {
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
		typ = gettoken()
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
			clearlabel(&label)
			addopone(OP_PARAMADDR, index)
			addoplabel(OP_JUMPNN, &label)
			getopassignment()
			addop(OP_ASSIGNPOP)
			setlabel(&label)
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

// getsimplebody: Get a simple assignment style body for a function declaration.
// simplebody = '=' assignment '\n'.
func getsimplebody() {
	tokenmode(TM_NEWLINES)
	getexprlist()
	addop(OP_RETURN)
}

func getbody(contlabel *Label, breaklabel *Label, nextcaselabel *Label, defaultlabel *Label) {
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

// getdeclarations: Get a line of possible local, global, or static variable declarations.
// declarations = { LOCAL | GLOBAL | STATIC } onedeclaration
//
//	[ ',' onedeclaration ] ... ';'.
func getdeclarations(symtype int) int {
	res := 0
	for {
		switch gettoken() {
		case T_COMMA:
			continue
		case T_NEWLINE, T_SEMICOLON, T_RIGHTBRACE, T_EOF:
			rescantoken()
			return res
		case T_SYMBOL:
			addopone(OP_DEBUG, linenumber())
			rescantoken()
			if getsimpledeclaration(symtype) != 0 {
				res = 1
			}
		case T_MAT:
			addopone(OP_DEBUG, linenumber())
			getmatdeclaration(symtype)
			res = 1
		case T_OBJ:
			addopone(OP_DEBUG, linenumber())
			getobjdeclaration(symtype)
			addop(OP_POP)
			res = 1
		default:
			scanerror(T_SEMICOLON, "Bad syntax in declaration statement")
			return res
		}
	}
}

// getsimpledeclaration: Get declaration of a sequence of simple identifiers, as in
//
//	global a, b = 1, c d = 2, d;
//
// Subsequences end with "," or at end of line; spaces indicate
// repeated assignment, e.g. "c d = 2" has the effect of "c = 2, d = 2".
func getsimpledeclaration(symtype int) int {
	res := 0
	for {
		switch gettoken() {
		case T_SYMBOL:
			rescantoken()
			if getonevariable(symtype) != 0 {
				res = 1
				addop(OP_POP)
			}
			continue
		case T_COMMA:
			continue
		default:
			rescantoken()
			return res
		}
	}
}

// getonevariable: Get one variable in a sequence of simple identifiers.
// Returns 1 if the subsequence in which the variable occurs ends with
// an assignment, e.g. for the variables b, c, d, in
//
//	static a, b = 1, c d = 2, d;
func getonevariable(symtype int) int {
	var name string
	res := 0
	switch gettoken() {
	case T_SYMBOL:
		name = addliteral(tokensymbol())
		res = getonevariable(symtype)
		definesymbol(name, symtype)
		if res != 0 {
			usesymbol(name, 0)
			addop(OP_ASSIGNBACK)
		}
		return res
	case T_ASSIGN:
		getopassignment()
		rescantoken()
		return 1
	default:
		rescantoken()
		return 0
	}
}

// getstatement: Get a statement.
// statement = IF condition statement [ELSE statement]
//
//	| FOR '(' [assignment] ';' [assignment] ';' [assignment] ')' statement
//	| WHILE condition statement
//	| DO statement WHILE condition ';'
//	| SWITCH condition '{' [caseclause] ... '}'
//	| CONTINUE ';'
//	| BREAK ';'
//	| RETURN assignment ';'
//	| GOTO label ';'
//	| PRINT assignment [, assignment ] ... ';'
//	| QUIT [ string ] ';'
//	| ABORT [ string ] ';'
//	| SHOW item ';'
//	| body
//	| assignment ';'
//	| label ':' statement
//	| ';'.
//
// given:
//
//	contlabel               label for continue statement
//	breaklabel              label for break statement
//	nextcaselabel           label for next case statement
//	defaultlabel            label for default case
func getstatement(contlabel *Label, breaklabel *Label, nextcaselabel *Label, defaultlabel *Label) {
	var label Label
	var label1 Label
	var label2 Label
	var label3 Label
	var label4 Label
	var typ int
	var printeol bool
	var oldmode int
	addopone(OP_DEBUG, linenumber())
	switch gettoken() {
	case T_NEWLINE, T_SEMICOLON:
		return
	case T_GLOBAL:
		getdeclarations(SYM_GLOBAL)
	case T_STATIC:
		clearlabel(&label)
		addoplabel(OP_INITSTATIC, &label)
		if getdeclarations(SYM_STATIC) != 0 {
			setlabel(&label)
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
	case T_CONTINUE:
		if contlabel == nil {
			scanerror(T_SEMICOLON, "CONTINUE not within FOR, WHILE, or DO")
			return
		}
		addoplabel(OP_JUMP, contlabel)
	case T_BREAK:
		if breaklabel == nil {
			scanerror(T_SEMICOLON, "BREAK not within FOR, WHILE, or DO")
			return
		}
		addoplabel(OP_JUMP, breaklabel)
	case T_GOTO:
		if gettoken() != T_SYMBOL {
			scanerror(T_SEMICOLON, "Missing label in goto")
			return
		}
		addop(OP_JUMP)
		addlabel(tokensymbol())
	case T_RETURN:
		switch gettoken() {
		case T_NEWLINE, T_SEMICOLON:
			addop(OP_UNDEF)
			addop(OP_RETURN)
			return
		default:
			rescantoken()
			getexprlist()
			if curfunc.fName[0] == '*' {
				addop(OP_SAVE)
			}
			addop(OP_RETURN)
		}
	case T_LEFTBRACE:
		getbody(contlabel, breaklabel, nextcaselabel, defaultlabel)
		return
	case T_IF:
		clearlabel(&label1)
		clearlabel(&label2)
		getcondition()
		switch gettoken() {
		case T_CONTINUE:
			if contlabel == nil {
				scanerror(T_SEMICOLON, "CONTINUE not within FOR, WHILE, or DO")
				return
			}
			addoplabel(OP_JUMPNZ, contlabel)
		case T_BREAK:
			if breaklabel == nil {
				scanerror(T_SEMICOLON, "BREAK not within FOR, WHILE, or DO")
				return
			}
			addoplabel(OP_JUMPNZ, breaklabel)
		case T_GOTO:
			if gettoken() != T_SYMBOL {
				scanerror(T_SEMICOLON, "Missing label in goto")
				return
			}
			addop(OP_JUMPNZ)
			addlabel(tokensymbol())
		default:
			addoplabel(OP_JUMPZ, &label1)
			rescantoken()
			getstatement(contlabel, breaklabel, nil, nil)
			if gettoken() != T_ELSE {
				setlabel(&label1)
				rescantoken()
				return
			}
			addoplabel(OP_JUMP, &label2)
			setlabel(&label1)
			getstatement(contlabel, breaklabel, nil, nil)
			setlabel(&label2)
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
		return
	case T_FOR:
		oldmode = tokenmode(TM_DEFAULT)
		clearlabel(&label1)
		clearlabel(&label2)
		clearlabel(&label3)
		clearlabel(&label4)
		contlabel = nil
		breaklabel = &label4
		if gettoken() != T_LEFTPAREN {
			tokenmode(oldmode)
			scanerror(T_SEMICOLON, "Left parenthesis expected")
			return
		}
		if gettoken() != T_SEMICOLON {
			rescantoken()
			getexprlist()
			addop(OP_POP)
			if gettoken() != T_SEMICOLON {
				tokenmode(oldmode)
				scanerror(T_SEMICOLON, "Missing semicolon")
				return
			}
		}
		if gettoken() != T_SEMICOLON {
			setlabel(&label1)
			contlabel = &label1
			rescantoken()
			getexprlist()
			addoplabel(OP_JUMPNZ, &label3)
			addoplabel(OP_JUMP, breaklabel)
			if gettoken() != T_SEMICOLON {
				tokenmode(oldmode)
				scanerror(T_SEMICOLON, "Missing semicolon")
				return
			}
		}
		if gettoken() != T_RIGHTPAREN {
			if label1.lOffset < 0 {
				addoplabel(OP_JUMP, &label3)
			}
			setlabel(&label2)
			contlabel = &label2
			rescantoken()
			getexprlist()
			addop(OP_POP)
			if label1.lOffset >= 0 {
				addoplabel(OP_JUMP, &label1)
			}
			if gettoken() != T_RIGHTPAREN {
				tokenmode(oldmode)
				scanerror(T_SEMICOLON, "Right parenthesis expected")
				return
			}
		}
		setlabel(&label3)
		if contlabel == nil {
			contlabel = &label3
		}
		tokenmode(oldmode)
		getstatement(contlabel, breaklabel, nil, nil)
		addoplabel(OP_JUMP, contlabel)
		setlabel(breaklabel)
		return
	case T_WHILE:
		oldmode = tokenmode(TM_DEFAULT)
		contlabel = &label1
		clearlabel(contlabel)
		setlabel(contlabel)
		getcondition()
		tokenmode(oldmode)
		if gettoken() != T_SEMICOLON {
			breaklabel = &label2
			clearlabel(breaklabel)
			addoplabel(OP_JUMPZ, breaklabel)
			rescantoken()
			getstatement(contlabel, breaklabel, nil, nil)
			addoplabel(OP_JUMP, contlabel)
			setlabel(breaklabel)
		} else {
			addoplabel(OP_JUMPNZ, contlabel)
		}
		return
	case T_DO:
		oldmode = tokenmode(TM_DEFAULT)
		contlabel = &label1
		breaklabel = &label2
		clearlabel(contlabel)
		clearlabel(breaklabel)
		clearlabel(&label3)
		setlabel(&label3)
		getstatement(contlabel, breaklabel, nil, nil)
		if gettoken() != T_WHILE {
			tokenmode(oldmode)
			scanerror(T_SEMICOLON, "WHILE keyword expected for DO statement")
			return
		}
		setlabel(contlabel)
		getcondition()
		addoplabel(OP_JUMPNZ, &label3)
		setlabel(breaklabel)
		tokenmode(oldmode)
		return
	case T_SWITCH:
		oldmode = tokenmode(TM_DEFAULT)
		breaklabel = &label1
		nextcaselabel = &label2
		defaultlabel = &label3
		clearlabel(breaklabel)
		clearlabel(nextcaselabel)
		clearlabel(defaultlabel)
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
		return
	case T_CASE:
		if nextcaselabel == nil {
			scanerror(T_SEMICOLON, "CASE not within SWITCH statement")
			return
		}
		clearlabel(&label1)
		addoplabel(OP_JUMP, &label1)
		setlabel(nextcaselabel)
		clearlabel(nextcaselabel)
		getexprlist()
		if gettoken() != T_COLON {
			scanerror(T_SEMICOLON, "Colon expected after CASE expression")
			return
		}
		addoplabel(OP_CASEJUMP, nextcaselabel)
		setlabel(&label1)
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
		clearlabel(&label1)
		addoplabel(OP_JUMP, &label1)
		setlabel(defaultlabel)
		addop(OP_POP)
		setlabel(&label1)
		getstatement(contlabel, breaklabel, nextcaselabel, defaultlabel)
		return
	case T_ELSE:
		scanerror(T_SEMICOLON, "ELSE without preceding IF")
		return
	case T_SHOW:
		getshowstatement()
	case T_PRINT:
		printeol = true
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
				fallthrough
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
	case T_QUIT:
		switch gettoken() {
		case T_STRING:
			addopone(OP_QUIT, tokenstring())
		default:
			addopone(OP_QUIT, -1)
			rescantoken()
		}
	case T_ABORT:
		switch gettoken() {
		case T_STRING:
			addopone(OP_ABORT, tokenstring())
		default:
			addopone(OP_ABORT, -1)
			rescantoken()
		}
	case T_SYMBOL:
		if nextchar() == ':' {
			definelabel(tokensymbol())
			if gettoken() == T_RIGHTBRACE {
				rescantoken()
				return
			}
			rescantoken()
			getstatement(contlabel, breaklabel, nil, nil)
			return
		}
		reread()
		fallthrough
	default:
		rescantoken()
		typ = getexprlist()
		if contlabel != nil || breaklabel != nil || curfunc.fName[0] != '*' {
			addop(OP_POP)
			break
		}
		addop(OP_SAVE)
		if isassign(typ) || len(curfunc.fName) > 1 {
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
			continue
		default:
			scanerror(T_NULL, "Semicolon expected")
			return
		}
	}
}

// getobjdeclaration: Read in an object declaration.
// This is of the following form:
//
//	OBJ type [ '{' id [ ',' id ] ... '}' ]  [ objlist ].
//
// The OBJ keyword has already been read.  Symtype is SYM_UNDEFINED if this
// is an OBJ statement, otherwise this is part of a declaration which will
// define new symbols with the specified type.
func getobjdeclaration(symtype int) {
	var index int
	var i int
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
	count := 0
	var indices []int
	oldmode := tokenmode(TM_DEFAULT)
	for {
		switch gettoken() {
		case T_SYMBOL:
			index = addelement(tokensymbol())
			for i = 0; i < count; i++ {
				if indices[i] == index {
					scanerror(T_SEMICOLON, "Duplicate element name \"%s\"", tokensymbol())
					tokenmode(oldmode)
					return
				}
			}
			indices = append(indices, index)
			count++
			if gettoken() == T_COMMA {
				continue
			}
			rescantoken()
			if gettoken() != T_RIGHTBRACE {
				scanerror(T_SEMICOLON, "Bad object type definition")
				tokenmode(oldmode)
				return
			}
			fallthrough
		case T_RIGHTBRACE:
			tokenmode(oldmode)
			if defineobject(name, indices, count) != 0 {
				scanerror(T_NULL, "Object type \"%s\" is already defined", name)
				return
			}
			getobjvars(name, symtype)
			return
		case T_NEWLINE:
			continue
		default:
			scanerror(T_SEMICOLON, "Bad object type definition")
			tokenmode(oldmode)
			return
		}
	}
}

func getoneobj(index int, symtype int) {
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

// getobjvars: Routine to assign a specified object-type value to each of a set of
// variables in a "global", "local" or "static" declaration, or, if
// symtype is SYM_UNDEFINED, to create one object value of the specified
// type.
//
// given:
//
//	name            object name
//	symtype         declaration type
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

func getmatdeclaration(symtype int) {
	for {
		switch gettoken() {
		case T_SYMBOL:
			rescantoken()
			getonematrix(symtype)
			addop(OP_POP)
			continue
		case T_COMMA:
			continue
		default:
			rescantoken()
			return
		}
	}
}

func getonematrix(symtype int) {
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
	dim := 1
	if gettoken() == T_RIGHTBRACKET {
		if gettoken() == T_ASSIGN {
			clearopt()
			patchpc := len(curfunc.fOpcodes) + 1
			addopone(OP_NUMBER, -1)
			clearopt()
			addop(OP_ZERO)
			addopone(OP_MATCREATE, dim)
			addop(OP_ZERO)
			addop(OP_INITFILL)
			count := 0
			count = getinitlist()
			index := addqconstant(itoq(count))
			if index < 0 {
				mathError("Cannot allocate constant")
			}
			curfunc.fOpcodes[patchpc] = index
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

func creatematrix() {
	dim := 0
	for {
		if gettoken() == T_RIGHTBRACKET {
			addopone(OP_MATCREATE, dim)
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
		if preInc(&dim) > MAXDIM {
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

// getinitlist: Get an optional initialization list for a matrix or object definition.
// Returns the number of elements that are in the list, or -1 on parse error.
//
//	initlist = { assignment [ , assignment ] ... }.
func getinitlist() int {
	var index int
	oldmode := tokenmode(TM_DEFAULT)
	if gettoken() != T_LEFTBRACE {
		scanerror(T_SEMICOLON, "Missing left brace for initialization list")
		tokenmode(oldmode)
		return -1
	}
	for index = 0; ; index++ {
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

// getcondition: Get a condition.
// condition = '(' assignment ')'.
func getcondition() {
	if gettoken() != T_LEFTPAREN {
		scanerror(T_SEMICOLON, "Missing left parenthesis for condition")
		return
	}
	getexprlist()
	if gettoken() != T_RIGHTPAREN {
		scanerror(T_SEMICOLON, "Missing right parenthesis for condition")
		return
	}
}

// getexprlist: Get an expression list consisting of one or more expressions,
// separated by commas.  The value of the list is that of the final expression.
// This is the top level routine for parsing expressions.
// Returns flags describing the type of the last assignment or expression found.
// exprlist = assignment [ ',' assignment ] ...
func getexprlist() int {
	typ := getopassignment()
	for gettoken() == T_COMMA {
		addop(OP_POP)
		typ = getopassignment()
	}
	rescantoken()
	return typ
}

// getopassignment: Get an op-assignment or possibly just an assignment or expression.
// Returns flags describing the type of assignment or expression found.
// assignment = lvalue '=' assignment
//
//	| lvalue '+=' assignment
//	| lvalue '-=' assignment
//	| lvalue '*=' assignment
//	| lvalue '/=' assignment
//	| lvalue '%=' assignment
//	| lvalue '//=' assignment
//	| lvalue '&=' assignment
//	| lvalue '|=' assignment
//	| lvalue '<<=' assignment
//	| lvalue '>>=' assignment
//	| lvalue '^=' assignment
//	| lvalue '**=' assignment
//	| orcond.
func getopassignment() int {
	var op int
	typ := getassignment()
	switch gettoken() {
	case T_PLUSEQUALS:
		op = OP_ADD
	case T_MINUSEQUALS:
		op = OP_SUB
	case T_MULTEQUALS:
		op = OP_MUL
	case T_DIVEQUALS:
		op = OP_DIV
	case T_SLASHSLASHEQUALS:
		op = OP_QUO
	case T_MODEQUALS:
		op = OP_MOD
	case T_ANDEQUALS:
		op = OP_AND
	case T_OREQUALS:
		op = OP_OR
	case T_LSHIFTEQUALS:
		op = OP_LEFTSHIFT
	case T_RSHIFTEQUALS:
		op = OP_RIGHTSHIFT
	case T_POWEREQUALS:
		op = OP_POWER
	case T_HASHEQUALS:
		op = OP_HASHOP
	case T_TILDEEQUALS:
		op = OP_XOR
	case T_BACKSLASHEQUALS:
		op = OP_SETMINUS
	default:
		rescantoken()
		return typ
	}
	if isrvalue(typ) {
		scanerror(T_NULL, "Illegal assignment")
		getopassignment()
		return EXPR_RVALUE | EXPR_ASSIGN
	}
	writeindexop()
	for {
		addop(OP_DUPLICATE)
		if gettoken() == T_LEFTBRACE {
			rescantoken()
			addop(OP_DUPVALUE)
			getinitlist()
			for gettoken() == T_ASSIGN {
				getinitlist()
			}
			rescantoken()
		} else {
			rescantoken()
			getassignment()
		}
		addop(op)
		addop(OP_ASSIGN)
		switch gettoken() {
		case T_PLUSEQUALS:
			op = OP_ADD
		case T_MINUSEQUALS:
			op = OP_SUB
		case T_MULTEQUALS:
			op = OP_MUL
		case T_DIVEQUALS:
			op = OP_DIV
		case T_SLASHSLASHEQUALS:
			op = OP_QUO
		case T_MODEQUALS:
			op = OP_MOD
		case T_ANDEQUALS:
			op = OP_AND
		case T_OREQUALS:
			op = OP_OR
		case T_LSHIFTEQUALS:
			op = OP_LEFTSHIFT
		case T_RSHIFTEQUALS:
			op = OP_RIGHTSHIFT
		case T_POWEREQUALS:
			op = OP_POWER
		case T_HASHEQUALS:
			op = OP_HASHOP
		case T_TILDEEQUALS:
			op = OP_XOR
		case T_BACKSLASHEQUALS:
			op = OP_SETMINUS
		default:
			rescantoken()
			return EXPR_ASSIGN
		}
	}
}

// getassignment: Get an assignment (lvalue = ...) or possibly just an expression
func getassignment() int {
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
		getinitlist()
		for gettoken() == T_ASSIGN {
			getinitlist()
		}
		rescantoken()
		return EXPR_ASSIGN
	}
	rescantoken()
	getassignment()
	addop(OP_ASSIGN)
	return EXPR_ASSIGN
}

// getaltcond: Get a possible conditional result expression (question mark).
// Flags are returned indicating the type of expression found.
// altcond = orcond [ '?' orcond ':' altcond ].
func getaltcond() int {
	var donelab Label
	var altlab Label
	typ := getorcond()
	if gettoken() != T_QUESTIONMARK {
		rescantoken()
		return typ
	}
	clearlabel(&donelab)
	clearlabel(&altlab)
	addoplabel(OP_JUMPZ, &altlab)
	typ = getaltcond()
	if gettoken() != T_COLON {
		scanerror(T_SEMICOLON, "Missing colon for conditional expression")
		return EXPR_RVALUE
	}
	addoplabel(OP_JUMP, &donelab)
	setlabel(&altlab)
	typ |= getaltcond()
	setlabel(&donelab)
	return typ
}

// getorcond: Get a possible conditional or expression.
// Flags are returned indicating the type of expression found.
// orcond = andcond [ '||' andcond ] ...
func getorcond() int {
	var donelab Label
	clearlabel(&donelab)
	typ := getandcond()
	for gettoken() == T_OROR {
		addoplabel(OP_CONDORJUMP, &donelab)
		typ |= getandcond()
	}
	rescantoken()
	if donelab.lChain >= 0 {
		setlabel(&donelab)
	}
	return typ
}

// getandcond: Get a possible conditional and expression.
// Flags are returned indicating the type of expression found.
// andcond = relation [ '&&' relation ] ...
func getandcond() int {
	var donelab Label
	clearlabel(&donelab)
	typ := getrelation()
	for gettoken() == T_ANDAND {
		addoplabel(OP_CONDANDJUMP, &donelab)
		typ |= getrelation()
	}
	rescantoken()
	if donelab.lChain >= 0 {
		setlabel(&donelab)
	}
	return typ
}

// getrelation: Get a possible relation (equality or inequality), or just an expression.
// Flags are returned indicating the type of relation found.
// relation = sum '==' sum
//
//	| sum '!=' sum
//	| sum '<=' sum
//	| sum '>=' sum
//	| sum '<' sum
//	| sum '>' sum
//	| sum.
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

// getsum: Get an expression made up of sums of products.
// Flags indicating the type of expression found are returned.
// sum = product [ {'+' | '-'} product ] ...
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

// getproduct: Get the product of arithmetic or expressions.
// Flags indicating the type of expression found are returned.
// product = orexpr [ {'*' | '/' | '//' | '%'} orexpr ] ...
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

// getorexpr: Get an expression made up of arithmetic or operators.
// Flags indicating the type of expression found are returned.
// orexpr = andexpr [ '|' andexpr ] ...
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

// getandexpr: Get an expression made up of arithmetic and operators.
// Flags indicating the type of expression found are returned.
// andexpr = shiftexpr [ '&' shiftexpr ] ...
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

// getshiftexpr: Get a shift or power expression.
// Flags indicating the type of expression found are returned.
// shift = '+' shift
//
//	| '-' shift
//	| '/' shift
//	| '\' shift
//	| '~' shift
//	| '#' shift
//	| reference '^' shiftexpr
//	| reference '<<' shiftexpr
//	| reference '>>' shiftexpr
//	| reference.
func getshiftexpr() int {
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

// getreference: set an address or dereference indicator
// address = '&' term
// dereference = '*' term
func getreference() int {
	var typ int
	switch gettoken() {
	case T_ANDAND:
		scanerror(T_NULL, "&& used as prefix operator")
		fallthrough
	case T_AND:
		getreference()
		addop(OP_PTR)
		typ = EXPR_RVALUE
	case T_MULT:
		getreference()
		addop(OP_DEREF)
		typ = 0
	case T_POWER:
		getreference()
		addop(OP_DEREF)
		addop(OP_DEREF)
		typ = 0
	default:
		rescantoken()
		typ = getincdecexpr()
	}
	return typ
}

// getincdecexpr: get an increment or decrement expression
// ++expr, --expr, expr++, expr--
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
		for {
			tok = gettoken()
			switch tok {
			case T_PLUSPLUS:
				addop(OP_PREINC)
				continue
			case T_MINUSMINUS:
				addop(OP_PREDEC)
				continue
			default:
				addop(OP_POP)
			}
			break
		}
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

// getterm: Get a single term.
// Flags indicating the type of value found are returned.
// term = lvalue
//
//	| lvalue '[' assignment ']'
//	| lvalue '++'
//	| lvalue '--'
//	| real_number
//	| imaginary_number
//	| '.'
//	| string
//	| '(' assignment ')'
//	| function [ '(' [assignment  [',' assignment] ] ')' ]
//	| '!' term
func getterm() int {
	var oldmode int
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
		typ = 0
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
		oldmode = tokenmode(TM_DEFAULT)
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
		typ = 0
	case T_POWER:
		getterm()
		addop(OP_DEREF)
		addop(OP_DEREF)
		typ = 0
	case T_GLOBAL:
		if gettoken() != T_SYMBOL {
			scanerror(T_NULL, "No identifier after global specifier")
			break
		}
		rescantoken()
		typ = getidexpr(true, T_GLOBAL)
	case T_LOCAL:
		if gettoken() != T_SYMBOL {
			scanerror(T_NULL, "No identifier after local specifier")
			break
		}
		rescantoken()
		typ = getidexpr(true, T_LOCAL)
	case T_STATIC:
		if gettoken() != T_SYMBOL {
			scanerror(T_NULL, "No identifier after static specifier")
			break
		}
		rescantoken()
		typ = getidexpr(true, T_STATIC)
	case T_LEFTBRACKET:
		scanerror(T_NULL, "Left bracket with no preceding lvalue")
	case T_PERIOD:
		scanerror(T_NULL, "Period with no preceding lvalue")
	default:
		if iskeyword(typ) {
			scanerror(T_NULL, "Expression contains reserved keyword")
			break
		}
		rescantoken()
		scanerror(T_COMMA, "Missing expression")
	}
	if typ == 0 {
		for {
			switch gettoken() {
			case T_LEFTBRACKET:
				rescantoken()
				getmatargs()
				typ = 0
			case T_PERIOD:
				getelement()
				typ = 0
			case T_LEFTPAREN:
				scanerror(T_NULL, "Function calls not allowed as expressions")
				fallthrough
			default:
				rescantoken()
				return typ
			}
		}
	}
	return typ
}

// getidexpr: Read in an identifier expressions.
// This is a symbol name followed by parenthesis, or by square brackets or
// element references.  The symbol can be a global or a local variable name.
// Returns the type of expression found.
func getidexpr(okmat bool, autodef int) int {
	var name string
	var oldmode int
	typ := 0
	if !getid(&name) {
		return typ
	}
	switch gettoken() {
	case T_LEFTPAREN:
		oldmode = tokenmode(TM_DEFAULT)
		getcallargs(name)
		tokenmode(oldmode)
		typ = 0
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
				return typ
			}
			getmatargs()
			typ = 0
		case T_ARROW:
			addop(OP_DEREF)
			fallthrough
		case T_PERIOD:
			getelement()
			typ = 0
		case T_LEFTPAREN:
			scanerror(T_NULL, "Function calls not allowed as expressions")
			fallthrough
		default:
			rescantoken()
			return typ
		}
	}
}

// getsymvalue: return the VALUE of a symbol
//
// given:
//
//	name    symbol name
//	v_p     pointer to value return
//
// returns:
//
//	symbol type found:
//
//	        SYM_UNDEFINED   no such symbol
//	        SYM_GLOBAL      global symbol found
//
// NOTE: This is a special hack to allow some special code in getfilename()
//
//	to get the value of a symbol.  It should NOT be used in the
//	general op code generation / calc code parsing case.
func getsymvalue(name string, vP *Value) int {
	if name == "" || vP == nil {
		return SYM_UNDEFINED
	}
	gRet := findglobal(name)
	if gRet != nil {
		*vP = gRet.gValue
		return SYM_GLOBAL
	}
	return SYM_UNDEFINED
}

// getfilename: Read in a filename for a read or write command.
// Both quoted and unquoted filenames are handled here.
// The name must be terminated by an end of line or semicolon.
// Returns true if the filename was successfully parsed.
//
// given:
//
//	name            filename to read
//	namelen         length of filename buffer including NUL byte
//	once            non-NULL => set to true of -once read
func getfilename(name *string, once *bool) int {
	var s *String
	var symstr string
	var val Value
	var i int
	tokenmode(TM_NEWLINES | TM_ALLSYMS)
	for i = 2; i > 0; i-- {
		switch gettoken() {
		case T_STRING:
			s = findstring(tokenstring())
			*name = s.text()
		case T_SYMBOL:
			symstr = tokensymbol()
			if symstr[0] == '$' {
				symstr = symstr[1:]
				if getsymvalue(symstr, &val) != 0 {
					if val.vType == V_STR {
						symstr = val.vStr().text()
						if symstr == "" {
							mathError("string value pointer is NULL!!")
						}
					} else {
						mathError("a filename variable must be a string")
					}
				} else {
					mathError("no such global variable")
				}
			}
			*name = symstr
		case T_NEWLINE:
			rescantoken()
			return 1
		default:
			rescantoken()
			return -1
		}
		if i == 2 && once != nil {
			*once = *name == "-once"
			if *once {
				continue
			}
		}
		break
	}
	return 0
}

// stringindex: Useful routine to return the index of one string within another one
// which has the format:  "str1\000str2\000str3\000...strn\0\0".  Index starts
// at one for the first string.  Returns zero if the string being checked
// is not contained in the formatted string.
//
// Be sure to use \000 instead of \0.  ANSI-C compilers interpret "foo\0foo..."
// as "foo\017oo...".
//
// given:
//
//	format          string formatted into substrings
//	test            string to be found in formatted string
func stringindex(format string, test string) int {
	for i, f := range strings.Split(strings.TrimRight(format, "\x00"), "\x00") {
		if f == test {
			return i + 1
		}
	}
	return 0
}

// getshowstatement: Read the show command to display useful information
func getshowstatement() {
	var name string
	var arg int
	switch gettoken() {
	case T_SYMBOL:
		name = tokensymbol()
		if len(name) > 4 {
			name = name[:4]
		}
		arg = stringindex("buil\000real\000func\000objf\000conf\000objt\000file\000size\000erro\000cust\000bloc\000cons\000glob\000stat\000numb\000redc\000stri\000lite\000opco\000", name)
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

// getmatargs: Read in a set of matrix index arguments, surrounded with square brackets.
// This also handles double square brackets for 'fast indexing'.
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
	dim := 0
	if gettoken() == T_RIGHTBRACKET {
		addoptwo(OP_INDEXADDR, dim, b2i(false))
		return
	}
	rescantoken()
	for {
		dim++
		getopassignment()
		switch gettoken() {
		case T_RIGHTBRACKET:
			addoptwo(OP_INDEXADDR, dim, b2i(false))
			return
		case T_COMMA:
		default:
			rescantoken()
			scanerror(T_NULL, "Missing right bracket in array reference")
			return
		}
	}
}

// getelement: Get an element of an object reference.
// The leading period which introduces the element has already been read.
func getelement() {
	var name string
	if !getid(&name) {
		return
	}
	index := findelement(name)
	if index < 0 {
		scanerror(T_NULL, "Element \"%s\" is undefined", name)
		return
	}
	addopone(OP_ELEMADDR, index)
}

// getid: Read in a single symbol name and copy its value into the given buffer.
// Returns true if a valid symbol id was found.
func getid(buf *string) bool {
	typ := gettoken()
	if iskeyword(typ) {
		scanerror(T_NULL, "Reserved keyword used as symbol name")
		*buf = ""
		return false
	}
	if typ != T_SYMBOL {
		rescantoken()
		scanerror(T_NULL, "Symbol name expected")
		*buf = ""
		return false
	}
	*buf = tokensymbol()
	return true
}

// definesymbol: Define a symbol name to be of the specified symbol type.  The scope
// of a static variable with the same name is terminated if symtype is
// global or if symtype is static and the old variable is at the same
// level.  Warnings are issued when a global or local variable is
// redeclared and when in the same body the variable will be accessible only
// ^ with the appropriate specifier.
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
		if symtype == SYM_GLOBAL && conf.dupvarWarn {
			warning("both local and global \"%s\" defined", name)
			break
		}
		if conf.dupvarWarn {
			warning("both local and static \"%s\" defined", name)
		}
	case SYM_PARAM:
		if symtype == SYM_LOCAL && conf.dupvarWarn {
			warning("both local and parameter \"%s\" defined", name)
			break
		}
		if symtype == SYM_GLOBAL && conf.dupvarWarn {
			warning("both global and parameter \"%s\" defined", name)
			break
		}
		if conf.dupvarWarn {
			warning("both static and parameter \"%s\" defined", name)
		}
	}
	if symtype == SYM_LOCAL {
		addlocal(name)
	} else {
		addglobal(name, symtype == SYM_STATIC)
	}
}

// usesymbol: Check a symbol name to see if it is known and generate code to reference it.
// The symbol can be either a parameter name, a local name, or a global name.
// If autodef is true, we automatically define the name as a global symbol
// if it is not yet known.
//
// given:
//
//	name            symbol name to be checked
//	autodef         1 => define if symbol is not known
//	                T_GLOBAL => get global, define if necessary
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

// getcallargs: Get arguments for a function call.
// The name and beginning parenthesis has already been seen.
// callargs = [ [ '&' ] assignment  [',' [ '&' ] assignment] ] ')'.
//
// given:
//
//	name            name of function
func getcallargs(name string) {
	op := OP_CALL
	index := getbuiltinfunc(name)
	if index < 0 {
		op = OP_USERCALL
		index = adduserfunc(name)
	}
	if gettoken() == T_RIGHTPAREN {
		if op == OP_CALL {
			builtincheck(index, 0)
		}
		addopfunction(op, index, 0)
		return
	}
	rescantoken()
	argcount := 0
	for {
		argcount++
		if gettoken() == T_RIGHTPAREN {
			addop(OP_UNDEF)
			if op == OP_CALL {
				builtincheck(index, argcount)
			}
			addopfunction(op, index, argcount)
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
		}
		if !addrflag && op != OP_CALL {
			addop(OP_GETVALUE)
		}
		if name == "quomod" && argcount > 2 {
			writeindexop()
		}
		switch gettoken() {
		case T_RIGHTPAREN:
			if op == OP_CALL {
				builtincheck(index, argcount)
			}
			addopfunction(op, index, argcount)
			return
		case T_COMMA:
		default:
			scanerror(T_SEMICOLON, "Missing right parenthesis in function call")
			return
		}
	}
}

// doChangedir: Change the current directory.  If no directory is given, assume home.
func doChangedir() {
	var p string
	tokenmode(TM_NEWLINES | TM_ALLSYMS)
	var s *String
	s = nil
	switch gettoken() {
	case T_STRING:
		s = findstring(tokenstring())
		p = s.text()
	case T_SYMBOL:
		p = tokensymbol()
	default:
		p = home
	}
	if p == "" {
		eprintf("Cannot determine HOME directory\n")
	}
	if err := os.Chdir(p); err != nil {
		eprintf("%s: %s\n", p, strerror(errnoOf(err)))
	}
}

func isrvalue(x int) bool  { return x&EXPR_RVALUE != 0 }
func isassign(x int) bool  { return x&EXPR_ASSIGN != 0 }
func islvalue(x int) bool  { return x&EXPR_RVALUE == 0 }
func iskeyword(n int) bool { return n > 100 }

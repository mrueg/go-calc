package calc

import (
	"fmt"
	"strings"
)

// curtoken is the token read last.
var curtoken struct {
	typ      int
	sym      string
	strindex int
	numindex int
}

var (
	rescan   bool // whether to reread the current token
	newlines bool // whether newlines are returned as tokens
	allsyms  bool // whether everything is a symbol
)

var keywords = map[string]int{
	"if":       T_IF,
	"else":     T_ELSE,
	"for":      T_FOR,
	"while":    T_WHILE,
	"do":       T_DO,
	"continue": T_CONTINUE,
	"break":    T_BREAK,
	"goto":     T_GOTO,
	"return":   T_RETURN,
	"local":    T_LOCAL,
	"global":   T_GLOBAL,
	"static":   T_STATIC,
	"switch":   T_SWITCH,
	"case":     T_CASE,
	"default":  T_DEFAULT,
	"quit":     T_QUIT,
	"exit":     T_QUIT,
	"define":   T_DEFINE,
	"read":     T_READ,
	"show":     T_SHOW,
	"help":     T_HELP,
	"man":      T_HELP,
	"write":    T_WRITE,
	"mat":      T_MAT,
	"obj":      T_OBJ,
	"print":    T_PRINT,
	"cd":       T_CD,
	"undefine": T_UNDEFINE,
	"abort":    T_ABORT,
}

func issymbol(ch int) bool  { return isletterc(ch) || isdigitc(ch) || ch == '_' }
func isletterc(ch int) bool { return ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' }
func isdigitc(ch int) bool  { return ch >= '0' && ch <= '9' }
func isoctal(ch int) bool   { return ch >= '0' && ch <= '7' }

// inittokens initializes the tokenizer.
func inittokens() {
	newlines = false
	allsyms = false
	rescan = false
	setprompt(conf.prompt1)
}

// tokenmode sets the TM_ flags and returns the previous ones.
func tokenmode(flag int) int {
	oldflag := TM_DEFAULT
	if newlines {
		oldflag |= TM_NEWLINES
	}
	if allsyms {
		oldflag |= TM_ALLSYMS
	}
	newlines = flag&TM_NEWLINES != 0
	allsyms = flag&TM_ALLSYMS != 0
	if newlines {
		setprompt(conf.prompt1)
	} else {
		setprompt(conf.prompt2)
	}
	return oldflag
}

// follow returns typ if the next character is ch.  Otherwise it returns
// other and leaves the character to be read again.
func follow(ch, typ, other int) int {
	if nextchar() == ch {
		return typ
	}
	reread()
	return other
}

// gettoken returns the type of the next token.
func gettoken() int {
	if rescan {
		rescan = false
		return curtoken.typ
	}
	curtoken.sym = ""
	curtoken.strindex = 0
	curtoken.numindex = 0
	typ := T_NULL
	for typ == T_NULL {
		ch := nextchar()
		if allsyms && ch != EOF && strings.IndexByte(" ;\"'\n", byte(ch)) < 0 {
			reread()
			typ = eatsymbol()
			break
		}
		switch ch {
		case ' ', '\a', '\b', '\f', '\r', '\t', '\v', 0:
		case '\n':
			if newlines {
				typ = T_NEWLINE
			}
		case EOF:
			typ = T_EOF
		case '{':
			typ = T_LEFTBRACE
		case '}':
			typ = T_RIGHTBRACE
		case '(':
			typ = T_LEFTPAREN
		case ')':
			typ = T_RIGHTPAREN
		case '[':
			typ = T_LEFTBRACKET
		case ']':
			typ = T_RIGHTBRACKET
		case ';':
			typ = T_SEMICOLON
		case ':':
			typ = T_COLON
		case ',':
			typ = T_COMMA
		case '?':
			typ = T_QUESTIONMARK
		case '@':
			typ = T_AT
		case '`':
			typ = T_BACKQUOTE
		case '$':
			typ = T_DOLLAR
		case '"', '\'':
			typ = T_STRING
			eatstring(ch)
		case '^':
			typ = follow('=', T_POWEREQUALS, T_POWER)
		case '=':
			typ = follow('=', T_EQ, T_ASSIGN)
		case '+':
			typ = follow('+', T_PLUSPLUS, T_NULL)
			if typ == T_NULL {
				typ = follow('=', T_PLUSEQUALS, T_PLUS)
			}
		case '-':
			switch nextchar() {
			case '-':
				typ = T_MINUSMINUS
			case '=':
				typ = T_MINUSEQUALS
			case '>':
				typ = T_ARROW
			default:
				typ = T_MINUS
				reread()
			}
		case '*':
			switch nextchar() {
			case '=':
				typ = T_MULTEQUALS
			case '*':
				typ = follow('=', T_POWEREQUALS, T_POWER)
			default:
				typ = T_MULT
				reread()
			}
		case '/':
			switch nextchar() {
			case '/':
				typ = follow('=', T_SLASHSLASHEQUALS, T_SLASHSLASH)
			case '=':
				typ = T_DIVEQUALS
			case '*':
				eatcomment()
			default:
				typ = T_DIV
				reread()
			}
		case '%':
			typ = follow('=', T_MODEQUALS, T_MOD)
		case '<':
			switch nextchar() {
			case '=':
				typ = T_LE
			case '<':
				typ = follow('=', T_LSHIFTEQUALS, T_LEFTSHIFT)
			default:
				typ = T_LT
				reread()
			}
		case '>':
			switch nextchar() {
			case '=':
				typ = T_GE
			case '>':
				typ = follow('=', T_RSHIFTEQUALS, T_RIGHTSHIFT)
			default:
				typ = T_GT
				reread()
			}
		case '&':
			switch nextchar() {
			case '&':
				typ = T_ANDAND
			case '=':
				typ = T_ANDEQUALS
			default:
				typ = T_AND
				reread()
			}
		case '|':
			switch nextchar() {
			case '|':
				typ = T_OROR
			case '=':
				typ = T_OREQUALS
			default:
				typ = T_OR
				reread()
			}
		case '!':
			typ = follow('=', T_NE, T_NOT)
		case '#':
			switch nextchar() {
			case '=':
				typ = T_HASHEQUALS
			case '!', '#':
				eatline()
			case '\n':
				reread()
			default:
				typ = T_HASH
				reread()
			}
		case '~':
			typ = follow('=', T_TILDEEQUALS, T_TILDE)
		case '\\':
			switch nextchar() {
			case '\n':
				setprompt(conf.prompt2)
			case '=':
				typ = T_BACKSLASHEQUALS
			default:
				typ = T_BACKSLASH
				reread()
			}
		default:
			switch {
			case isletterc(ch) || ch == '_':
				reread()
				typ = eatsymbol()
			case isdigitc(ch) || ch == '.':
				reread()
				typ = eatnumber()
			default:
				scanerror(T_NULL, "Unknown token character '%s'", []byte{byte(ch)})
			}
		}
	}
	curtoken.typ = typ
	return typ
}

// eatcomment skips the rest of a comment.
func eatcomment() {
	setprompt(conf.prompt2)
	for {
		ch := nextchar()
		if ch == '*' {
			ch = nextchar()
			if ch == '/' {
				break
			}
			reread()
		}
		if ch == EOF || ch == 0 {
			scanerror(T_NULL, "Unterminated comment")
			reread()
			break
		}
	}
	setprompt(conf.prompt1)
}

// eatline skips the rest of the line.
func eatline() {
	ch := nextchar()
	for ch != '\n' && ch != EOF && ch != 0 {
		ch = nextchar()
	}
	reread()
}

// eatstring reads the rest of a string constant.  Adjacent string constants
// are joined.
func eatstring(quote int) {
	var str []byte
loop:
	for {
		ch := nextchar()
		switch ch {
		case '\n':
			if !newlines {
				break
			}
			fallthrough
		case EOF:
			reread()
			scanerror(T_NULL, "Unterminated string constant")
			break loop
		case '\\':
			ch = nextchar()
			if isoctal(ch) {
				ch = eatdigits(ch-'0', 8) & 0xff
				break
			}
			switch ch {
			case 'n':
				ch = '\n'
			case 'r':
				ch = '\r'
			case 't':
				ch = '\t'
			case 'b':
				ch = '\b'
			case 'f':
				ch = '\f'
			case 'v':
				ch = '\v'
			case 'a':
				ch = '\a'
			case 'e':
				ch = 27
			case '\n':
				setprompt(conf.prompt2)
				continue
			case EOF:
				reread()
				continue
			case 'x':
				ch = eatdigits(0, 16)
			}
		case '"', '\'':
			if ch != quote {
				break
			}
			for {
				ch = nextchar()
				if ch != ' ' && ch != '\t' && (ch != '\n' || newlines) {
					break
				}
			}
			if ch == '"' || ch == '\'' {
				quote = ch
				continue
			}
			reread()
			break loop
		}
		str = append(str, byte(ch))
	}
	curtoken.strindex = addstring(string(str))
}

// eatdigits reads up to two more digits of the character code n, in base 8
// or 16, and returns the new code.
func eatdigits(n, base int) int {
	for range 2 {
		c := nextchar()
		if c == EOF || !isxdigit(byte(c)) || digitval(byte(c)) >= base {
			reread()
			break
		}
		n = base*n + digitval(byte(c))
	}
	return n
}

// digitval returns the value of a hexadecimal digit.
func digitval(c byte) int {
	switch {
	case c >= 'a':
		return int(c-'a') + 10
	case c >= 'A':
		return int(c-'A') + 10
	}
	return int(c - '0')
}

// eatsymbol reads a symbol, which may be a keyword.
func eatsymbol() int {
	var buf []byte
	for {
		ch := nextchar()
		if allsyms {
			if ch == ' ' || ch == ';' || ch == '\n' || ch == EOF {
				break
			}
		} else if !issymbol(ch) {
			break
		}
		buf = append(buf, byte(ch))
	}
	reread()
	if len(buf) > SYMBOLSIZE {
		buf = buf[:SYMBOLSIZE]
		scanerror(T_NULL, "Symbol too long")
	}
	sym := string(buf)
	if !allsyms {
		if t, ok := keywords[sym]; ok {
			return t
		}
	}
	curtoken.sym = sym
	return T_SYMBOL
}

// eatnumber reads a number constant.
func eatnumber() int {
	var buf []byte
	for {
		buf = append(buf, byte(nextchar()))
		if buf[0] == '.' && len(buf) > 1 && isalpha(buf[1]) {
			reread()
			return T_PERIOD
		}
		// While in the digits of a decimal number there is no need to
		// check everything again.
		if n := len(buf); n > 32 && isdigit(buf[n-1]) && isdigit(buf[n-2]) {
			continue
		}
		res := qparse(string(buf), QPF_IMAG)
		if res < 0 {
			reread()
			scanerror(T_NULL, "Badly formatted number")
			curtoken.numindex = addnumber("0")
			return T_NUMBER
		}
		if res != len(buf) {
			break
		}
	}
	reread()
	buf = buf[:len(buf)-1]
	if string(buf) == "." {
		return T_OLDVALUE
	}
	res := T_NUMBER
	if c := buf[len(buf)-1]; c == 'i' || c == 'I' {
		buf = buf[:len(buf)-1]
		res = T_IMAGINARY
	}
	curtoken.numindex = addnumber(string(buf))
	return res
}

func tokenstring() int    { return curtoken.strindex }
func tokennumber() int    { return curtoken.numindex }
func tokensymbol() string { return curtoken.sym }
func rescantoken()        { rescan = true }

// locate puts the name of the file being read and the line number in front
// of a message.
func locate(msg string) string {
	if name := inputname(); name != "" {
		msg = fmt.Sprintf("\"%s\", line %d: ", name, linenumber()) + msg
	}
	if len(msg) > MAXERROR-1 {
		msg = msg[:MAXERROR-1]
	}
	return msg
}

// scanerror reports a syntax error.  Then it skips tokens up to the given
// type, which must be T_NULL, T_COMMA or T_SEMICOLON.
func scanerror(skip int, format string, args ...any) {
	errorcount++
	calcErrMsg = locate(fmt.Sprintf(format, args...))
	stdout.flush()
	if calcPrintScanerrMsg {
		eprintf("%s\n\n", calcErrMsg)
	}
	if !cFlag && stoponerror == 0 || stoponerror > 0 {
		panic(jumpMain{60})
	}
	if conf.maxscancount > 0 && errorcount > conf.maxscancount {
		eprintf("Too many scan errors, compilation aborted.\n")
		panic(jumpMain{61})
	}
	if skip == T_NULL {
		return
	}
	rescan = true
	for {
		switch gettoken() {
		case T_NEWLINE, T_SEMICOLON, T_LEFTBRACE, T_RIGHTBRACE, T_EOF:
			rescan = true
			return
		case T_COMMA:
			if skip == T_COMMA {
				rescan = true
				return
			}
		}
	}
}

// warning reports questionable input.
func warning(format string, args ...any) {
	calcWarnMsg = locate(fmt.Sprintf(format, args...))
	if calcPrintScanwarnMsg {
		eprintf("Warning: %s\n", calcWarnMsg)
	}
}

package calc

// Config is the set of parameters that can be queried and changed with the
// config builtin.
type Config struct {
	outmode       int
	outmode2      int
	outdigits     int
	epsilon       *Number
	epsilonprec   int
	traceflags    int
	maxprint      int
	mul2          int
	sq2           int
	pow2          int
	redc2         int
	tildeOk       bool
	tildeSpace    bool
	fractionSpace bool
	complexSpace  bool
	tabOk         bool
	quomod        int
	quo           int
	mod           int
	sqrt          int
	appr          int
	cfappr        int
	cfsim         int
	outround      int
	round         int
	triground     int
	leadzero      bool
	fullzero      bool
	maxscancount  int
	prompt1       string
	prompt2       string
	blkmaxprint   int
	blkverbose    bool
	blkbase       int
	blkfmt        int
	calcDebug     int
	resourceDebug int
	userDebug     int
	verboseQuit   bool
	ctrlD         int
	program       string
	baseName      string
	windows       bool
	cygwin        bool
	compileCustom bool
	allowCustom   *bool
	version       string
	baseb         int
	redeclWarn    bool
	dupvarWarn    bool
}

var configs = []NameType{
	{"all", CONFIG_ALL},
	{"mode", CONFIG_MODE},
	{"mode2", CONFIG_MODE2},
	{"display", CONFIG_DISPLAY},
	{"epsilon", CONFIG_EPSILON},
	{"trace", CONFIG_TRACE},
	{"maxprint", CONFIG_MAXPRINT},
	{"mul2", CONFIG_MUL2},
	{"sq2", CONFIG_SQ2},
	{"pow2", CONFIG_POW2},
	{"redc2", CONFIG_REDC2},
	{"tilde", CONFIG_TILDE},
	{"tilde_space", CONFIG_TILDE_SPACE},
	{"fraction_space", CONFIG_FRACTION_SPACE},
	{"complex_space", CONFIG_COMPLEX_SPACE},
	{"tab", CONFIG_TAB},
	{"quomod", CONFIG_QUOMOD},
	{"quo", CONFIG_QUO},
	{"mod", CONFIG_MOD},
	{"sqrt", CONFIG_SQRT},
	{"appr", CONFIG_APPR},
	{"cfappr", CONFIG_CFAPPR},
	{"cfsim", CONFIG_CFSIM},
	{"outround", CONFIG_OUTROUND},
	{"round", CONFIG_ROUND},
	{"triground", CONFIG_TRIGROUND},
	{"leadzero", CONFIG_LEADZERO},
	{"fullzero", CONFIG_FULLZERO},
	{"maxscan", CONFIG_MAXSCAN},
	{"maxerr", CONFIG_MAXSCAN},
	{"prompt", CONFIG_PROMPT},
	{"more", CONFIG_MORE},
	{"blkmaxprint", CONFIG_BLKMAXPRINT},
	{"blkverbose", CONFIG_BLKVERBOSE},
	{"blkbase", CONFIG_BLKBASE},
	{"blkfmt", CONFIG_BLKFMT},
	{"resource_debug", CONFIG_RESOURCE_DEBUG},
	{"lib_debug", CONFIG_RESOURCE_DEBUG},
	{"calc_debug", CONFIG_CALC_DEBUG},
	{"user_debug", CONFIG_USER_DEBUG},
	{"verbose_quit", CONFIG_VERBOSE_QUIT},
	{"ctrl_d", CONFIG_CTRL_D},
	{"ctrl-d", CONFIG_CTRL_D},
	{"program", CONFIG_PROGRAM},
	{"basename", CONFIG_BASENAME},
	{"windows", CONFIG_WINDOWS},
	{"cygwin", CONFIG_CYGWIN},
	{"compile_custom", CONFIG_COMPILE_CUSTOM},
	{"allow_custom", CONFIG_ALLOW_CUSTOM},
	{"version", CONFIG_VERSION},
	{"baseb", CONFIG_BASEB},
	{"redecl_warn", CONFIG_REDECL_WARN},
	{"dupvar_warn", CONFIG_DUPVAR_WARN},
	{"hz", CONFIG_HZ},
}

var modes = []NameType{
	{"fraction", MODE_FRAC},
	{"frac", MODE_FRAC},
	{"integer", MODE_INT},
	{"int", MODE_INT},
	{"real", MODE_REAL},
	{"float", MODE_REAL},
	{"default", MODE_INITIAL},
	{"scientific", MODE_EXP},
	{"sci", MODE_EXP},
	{"exp", MODE_EXP},
	{"engineering", MODE_ENG},
	{"eng", MODE_ENG},
	{"hexadecimal", MODE_HEX},
	{"hex", MODE_HEX},
	{"octal", MODE_OCTAL},
	{"oct", MODE_OCTAL},
	{"binary", MODE_BINARY},
	{"bin", MODE_BINARY},
	{"float-auto", MODE_REAL_AUTO},
	{"off", MODE2_OFF},
}

var blkBase = []NameType{
	{"hexadecimal", BLK_BASE_HEX},
	{"hex", BLK_BASE_HEX},
	{"default", BLK_BASE_HEX},
	{"octal", BLK_BASE_OCT},
	{"oct", BLK_BASE_OCT},
	{"character", BLK_BASE_CHAR},
	{"char", BLK_BASE_CHAR},
	{"binary", BLK_BASE_BINARY},
	{"bin", BLK_BASE_BINARY},
	{"raw", BLK_BASE_RAW},
	{"none", BLK_BASE_RAW},
}

var blkFmt = []NameType{
	{"lines", BLK_FMT_LINE},
	{"line", BLK_FMT_LINE},
	{"strings", BLK_FMT_STRING},
	{"string", BLK_FMT_STRING},
	{"str", BLK_FMT_STRING},
	{"od_style", BLK_FMT_OD_STYLE},
	{"odstyle", BLK_FMT_OD_STYLE},
	{"od", BLK_FMT_OD_STYLE},
	{"hd_style", BLK_FMT_HD_STYLE},
	{"hdstyle", BLK_FMT_HD_STYLE},
	{"hd", BLK_FMT_HD_STYLE},
	{"default", BLK_FMT_HD_STYLE},
}

var ctrlD = []NameType{
	{"virgin_eof", CTRL_D_VIRGIN_EOF},
	{"virgineof", CTRL_D_VIRGIN_EOF},
	{"virgin", CTRL_D_VIRGIN_EOF},
	{"default", CTRL_D_VIRGIN_EOF},
	{"never_eof", CTRL_D_NEVER_EOF},
	{"nevereof", CTRL_D_NEVER_EOF},
	{"never", CTRL_D_NEVER_EOF},
	{"empty_eof", CTRL_D_EMPTY_EOF},
	{"emptyeof", CTRL_D_EMPTY_EOF},
	{"empty", CTRL_D_EMPTY_EOF},
}

var truth = []NameType{
	{"t", 1},
	{"on", 1},
	{"yes", 1},
	{"y", 1},
	{"set", 1},
	{"1", 1},
	{"f", 0},
	{"off", 0},
	{"no", 0},
	{"n", 0},
	{"unset", 0},
	{"0", 0},
}

// conf is the configuration in force.
var conf = &Config{}

var (
	oldstd = stdConfig(false)
	newstd = stdConfig(true)
)

// stdConfig returns one of the two standard configurations.
func stdConfig(isnew bool) Config {
	c := Config{
		outmode: MODE_INITIAL, outmode2: MODE2_INITIAL, outdigits: DISPLAY_DEFAULT,
		epsilonprec: EPSILONPREC_DEFAULT, maxprint: MAXPRINT_DEFAULT,
		mul2: MUL_ALG2, sq2: SQ_ALG2, pow2: POW_ALG2, redc2: REDC_ALG2,
		tildeOk: true, tabOk: true, quo: 2, sqrt: 24, appr: 24, cfsim: 8,
		outround: 2, round: 24, triground: 24, maxscancount: MAXSCANCOUNT,
		prompt1: PROMPT1, prompt2: PROMPT2, blkmaxprint: BLK_DEF_MAXPRINT,
		blkbase: BLK_BASE_HEX, blkfmt: BLK_FMT_HD_STYLE, resourceDebug: 3,
		ctrlD: CTRL_D_VIRGIN_EOF, compileCustom: true, allowCustom: &allowCustom,
		baseb: baseb, redeclWarn: true, dupvarWarn: true,
	}
	if isnew {
		c.outround = 24
		c.leadzero = true
		c.prompt1 = "; "
		c.prompt2 = ";; "
	}
	return c
}

// configtype returns the code of a configuration parameter or -1.
func configtype(name string) int { return lookupLong(configs, name) }

// lookupLong returns the code for a name in a table or -1.
func lookupLong(set []NameType, name string) int {
	for _, e := range set {
		if e.name == name {
			return e.typ
		}
	}
	return -1
}

// lookupName returns the first name for a code in a table or "".
func lookupName(set []NameType, val int) string {
	for _, e := range set {
		if e.typ == val {
			return e.name
		}
	}
	return ""
}

// getlen: Check whether VALUE at vp is a LEN (32-bit signed integer) and if so,
// copy that integer to lp.
//
// Return: 1 ==> not an integer, 2 ==> int > 2^31, 0 ==> OK, -1 ==> error
func getlen(vp *Value, lp *int) int {
	if vp.vType != V_NUM || !qisint(vp.vNum()) {
		return 1
	}
	if zge31b(vp.vNum().num) {
		return 2
	}
	*lp = ztoi(vp.vNum().num)
	if (*lp) < 0 {
		return -1
	}
	return 0
}

// setconfig: Set the specified configuration type to the specified value.
// An error is generated if the type number or value is illegal.
func setconfig(typ int, vp *Value) {
	var q *Number
	var newconf *Config
	var temp int
	var p string
	ln := 0
	switch typ {
	case CONFIG_ALL:
		newconf = nil
		if vp.vType == V_STR {
			if vp.vStr().text() == "oldstd" {
				newconf = &oldstd
			} else if vp.vStr().text() == "newstd" {
				newconf = &newstd
			} else {
				mathError("CONFIG alias not oldstd or newstd")
			}
		} else if vp.vType != V_CONFIG {
			mathError("non-CONFIG for all")
		} else {
			newconf = vp.vConfig()
		}
		conf = configCopy(newconf)
	case CONFIG_TRACE:
		if vp.vType != V_NUM {
			mathError("Non-numeric for trace")
		}
		q = vp.vNum()
		temp = qtoi(q)
		if qisfrac(q) || !zistiny(q.num) || uint64(temp) > TRACE_MAX {
			mathError("Bad trace value")
		}
		conf.traceflags = temp
	case CONFIG_DISPLAY:
		if getlen(vp, &ln) != 0 {
			mathError("Bad value for display")
		}
		mathSetdigits(ln)
	case CONFIG_MODE:
		if vp.vType != V_STR {
			mathError("Non-string for mode")
		}
		temp = lookupLong(modes, vp.vStr().text())
		if temp < 0 {
			mathError("Unknown mode \"%s\"", vp.vStr().text())
		}
		mathSetmode(temp)
	case CONFIG_MODE2:
		if vp.vType != V_STR {
			mathError("Non-string for mode")
		}
		temp = lookupLong(modes, vp.vStr().text())
		if temp < 0 {
			mathError("Unknown mode \"%s\"", vp.vStr().text())
		}
		mathSetmode2(temp)
	case CONFIG_EPSILON:
		if vp.vType != V_NUM {
			mathError("Non-numeric for epsilon")
		}
		setepsilon(vp.vNum())
	case CONFIG_MAXPRINT:
		if getlen(vp, &ln) != 0 {
			mathError("Bad value for maxprint")
		}
		conf.maxprint = ln
	case CONFIG_MUL2:
		if getlen(vp, &ln) != 0 || ln < 0 || ln == 1 {
			mathError("Bad value for mul2")
		}
		if ln == 0 {
			ln = MUL_ALG2
		}
		conf.mul2 = ln
	case CONFIG_SQ2:
		if getlen(vp, &ln) != 0 || ln < 0 || ln == 1 {
			mathError("Bad value for sq2")
		}
		if ln == 0 {
			ln = SQ_ALG2
		}
		conf.sq2 = ln
	case CONFIG_POW2:
		if getlen(vp, &ln) != 0 || ln < 0 || ln == 1 {
			mathError("Bad value for pow2")
		}
		if ln == 0 {
			ln = POW_ALG2
		}
		conf.pow2 = ln
	case CONFIG_REDC2:
		if getlen(vp, &ln) != 0 || ln < 0 || ln == 1 {
			mathError("Bad value for redc2")
		}
		if ln == 0 {
			ln = REDC_ALG2
		}
		conf.redc2 = ln
	case CONFIG_TILDE:
		if vp.vType == V_NUM {
			q = vp.vNum()
			conf.tildeOk = !qiszero(q)
		} else if vp.vType == V_STR {
			temp = lookupLong(truth, vp.vStr().text())
			if temp < 0 {
				mathError("Illegal truth value for tilde")
			}
			conf.tildeOk = temp != 0
		}
	case CONFIG_TILDE_SPACE:
		if vp.vType == V_NUM {
			q = vp.vNum()
			conf.tildeSpace = !qiszero(q)
		} else if vp.vType == V_STR {
			temp = lookupLong(truth, vp.vStr().text())
			if temp < 0 {
				mathError("Illegal truth value for tilde_space")
			}
			conf.tildeSpace = temp != 0
		}
	case CONFIG_FRACTION_SPACE:
		if vp.vType == V_NUM {
			q = vp.vNum()
			conf.fractionSpace = !qiszero(q)
		} else if vp.vType == V_STR {
			temp = lookupLong(truth, vp.vStr().text())
			if temp < 0 {
				mathError("Illegal truth value for fraction_space")
			}
			conf.fractionSpace = temp != 0
		}
	case CONFIG_COMPLEX_SPACE:
		if vp.vType == V_NUM {
			q = vp.vNum()
			conf.complexSpace = !qiszero(q)
		} else if vp.vType == V_STR {
			temp = lookupLong(truth, vp.vStr().text())
			if temp < 0 {
				mathError("Illegal truth value for complex_space")
			}
			conf.complexSpace = temp != 0
		}
	case CONFIG_TAB:
		if vp.vType == V_NUM {
			q = vp.vNum()
			conf.tabOk = !qiszero(q)
		} else if vp.vType == V_STR {
			temp = lookupLong(truth, vp.vStr().text())
			if temp < 0 {
				mathError("Illegal truth value for tab")
			}
			conf.tabOk = temp != 0
		}
	case CONFIG_QUOMOD:
		if getlen(vp, &ln) != 0 {
			mathError("Illegal value for quomod")
		}
		conf.quomod = ln
	case CONFIG_QUO:
		if getlen(vp, &ln) != 0 {
			mathError("Illegal value for quo")
		}
		conf.quo = ln
	case CONFIG_MOD:
		if getlen(vp, &ln) != 0 {
			mathError("Illegal value for mod")
		}
		conf.mod = ln
	case CONFIG_SQRT:
		if getlen(vp, &ln) != 0 {
			mathError("Illegal value for sqrt")
		}
		conf.sqrt = ln
	case CONFIG_APPR:
		if getlen(vp, &ln) != 0 {
			mathError("Illegal value for appr")
		}
		conf.appr = ln
	case CONFIG_CFAPPR:
		if getlen(vp, &ln) != 0 {
			mathError("Illegal value for cfappr")
		}
		conf.cfappr = ln
	case CONFIG_CFSIM:
		if getlen(vp, &ln) != 0 {
			mathError("Illegal value for cfsim")
		}
		conf.cfsim = ln
	case CONFIG_OUTROUND:
		if getlen(vp, &ln) != 0 {
			mathError("Illegal value for outround")
		}
		conf.outround = ln
	case CONFIG_ROUND:
		if getlen(vp, &ln) != 0 {
			mathError("Illegal value for round")
		}
		conf.round = ln
	case CONFIG_TRIGROUND:
		if getlen(vp, &ln) != 0 {
			mathError("Illegal value for triground")
		}
		conf.triground = ln
	case CONFIG_LEADZERO:
		if vp.vType == V_NUM {
			q = vp.vNum()
			conf.leadzero = !qiszero(q)
		} else if vp.vType == V_STR {
			temp = lookupLong(truth, vp.vStr().text())
			if temp < 0 {
				mathError("Illegal truth value for leadzero")
			}
			conf.leadzero = temp != 0
		}
	case CONFIG_FULLZERO:
		if vp.vType == V_NUM {
			q = vp.vNum()
			conf.fullzero = !qiszero(q)
		} else if vp.vType == V_STR {
			temp = lookupLong(truth, vp.vStr().text())
			if temp < 0 {
				mathError("Illegal truth value for fullzero")
			}
			conf.fullzero = temp != 0
		}
	case CONFIG_MAXSCAN:
		if vp.vType != V_NUM {
			mathError("Non-numeric for maxscancount")
		}
		q = vp.vNum()
		temp = qtoi(q)
		if qisfrac(q) || qisneg(q) || !zistiny(q.num) {
			temp = -1
		}
		if temp < 0 {
			mathError("Maxscan value is out of range")
		}
		conf.maxscancount = temp
	case CONFIG_PROMPT:
		if vp.vType != V_STR {
			mathError("Non-string for prompt")
		}
		p = vp.vStr().text()
		conf.prompt1 = p
	case CONFIG_MORE:
		if vp.vType != V_STR {
			mathError("Non-string for more prompt")
		}
		p = vp.vStr().text()
		conf.prompt2 = p
	case CONFIG_BLKMAXPRINT:
		if vp.vType != V_NUM {
			mathError("Non-numeric for blkmaxprint")
		}
		q = vp.vNum()
		temp = qtoi(q)
		if qisfrac(q) || qisneg(q) || !zistiny(q.num) {
			temp = -1
		}
		if temp < 0 {
			mathError("Blkmaxprint value is out of range")
		}
		conf.blkmaxprint = temp
	case CONFIG_BLKVERBOSE:
		if vp.vType == V_NUM {
			q = vp.vNum()
			conf.blkverbose = !qiszero(q)
		} else if vp.vType == V_STR {
			temp = lookupLong(truth, vp.vStr().text())
			if temp < 0 {
				mathError("Illegal truth value for blkverbose")
			}
			conf.blkverbose = temp != 0
		}
	case CONFIG_BLKBASE:
		if vp.vType != V_STR {
			mathError("Non-string for blkbase")
		}
		temp = lookupLong(blkBase, vp.vStr().text())
		if temp < 0 {
			mathError("Unknown mode \"%s\" for blkbase", vp.vStr().text())
		}
		conf.blkbase = temp
	case CONFIG_BLKFMT:
		if vp.vType != V_STR {
			mathError("Non-string for blkfmt")
		}
		temp = lookupLong(blkFmt, vp.vStr().text())
		if temp < 0 {
			mathError("Unknown mode \"%s\" for blkfmt", vp.vStr().text())
		}
		conf.blkfmt = temp
	case CONFIG_CALC_DEBUG:
		if vp.vType != V_NUM {
			mathError("Non numeric for calc_debug")
		}
		q = vp.vNum()
		temp = qtoi(q)
		if qisfrac(q) || !zistiny(q.num) {
			mathError("Illegal calc_debug parameter value")
		}
		conf.calcDebug = temp
	case CONFIG_RESOURCE_DEBUG:
		if vp.vType != V_NUM {
			mathError("Non numeric for resource_debug")
		}
		q = vp.vNum()
		temp = qtoi(q)
		if qisfrac(q) || !zistiny(q.num) {
			mathError("Illegal resource_debug parameter value")
		}
		conf.resourceDebug = temp
	case CONFIG_USER_DEBUG:
		if vp.vType != V_NUM {
			mathError("Non numeric for user_debug")
		}
		q = vp.vNum()
		temp = qtoi(q)
		if qisfrac(q) || !zistiny(q.num) {
			mathError("Illegal user_debug parameter value")
		}
		conf.userDebug = temp
	case CONFIG_VERBOSE_QUIT:
		if vp.vType == V_NUM {
			q = vp.vNum()
			conf.verboseQuit = !qiszero(q)
		} else if vp.vType == V_STR {
			temp = lookupLong(truth, vp.vStr().text())
			if temp < 0 {
				mathError("Illegal truth value for verbose_quit")
			}
			conf.verboseQuit = temp != 0
		}
	case CONFIG_CTRL_D:
		if vp.vType != V_STR {
			mathError("Non-string for ctrl_d")
		}
		temp = lookupLong(ctrlD, vp.vStr().text())
		if temp < 0 {
			mathError("Unknown mode \"%s\" for ctrl_d", vp.vStr().text())
		}
		conf.ctrlD = temp
	case CONFIG_PROGRAM:
		mathError("The program config parameter is read-only")
	case CONFIG_BASENAME:
		mathError("The basename config parameter is read-only")
	case CONFIG_WINDOWS:
		mathError("The windows config parameter is read-only")
	case CONFIG_CYGWIN:
		mathError("The cygwin config parameter is read-only")
	case CONFIG_COMPILE_CUSTOM:
		mathError("The custom config parameter is read-only")
	case CONFIG_ALLOW_CUSTOM:
		mathError("The allow_custom config parameter is read-only")
	case CONFIG_VERSION:
		mathError("The version config parameter is read-only")
	case CONFIG_BASEB:
		mathError("The baseb config parameter is read-only")
	case CONFIG_REDECL_WARN:
		if vp.vType == V_NUM {
			q = vp.vNum()
			conf.redeclWarn = !qiszero(q)
		} else if vp.vType == V_STR {
			temp = lookupLong(truth, vp.vStr().text())
			if temp < 0 {
				mathError("Illegal truth value for redecl_warn")
			}
			conf.redeclWarn = temp != 0
		}
	case CONFIG_DUPVAR_WARN:
		if vp.vType == V_NUM {
			q = vp.vNum()
			conf.dupvarWarn = !qiszero(q)
		} else if vp.vType == V_STR {
			temp = lookupLong(truth, vp.vStr().text())
			if temp < 0 {
				mathError("Illegal truth value for dupvar_warn")
			}
			conf.dupvarWarn = temp != 0
		}
	case CONFIG_HZ:
		mathError("The clock tick rate config parameter is read-only")
	default:
		mathError("Setting illegal config parameter")
	}
}

// configCopy returns a copy of a configuration.
func configCopy(src *Config) *Config {
	if src == nil || src.epsilon == nil {
		mathError("bad CONFIG value")
	}
	dest := *src
	return &dest
}

// configValue: return a CONFIG element as a value
//
// given:
//
//	cfg             CONFIG from which an element will be returned
//	type            the type of CONFIG element to print
//	ret             where to return the value
//
// returns:
//
//	ret points to the VALUE returned
func configValue(cfg *Config, typ int, vp *Value) {
	var p string
	i := 0
	if cfg == nil || cfg.epsilon == nil {
		mathError("bad CONFIG value")
	}
	vp.vType = V_NUM
	vp.vSubtype = V_NOSUBTYPE
	switch typ {
	case CONFIG_ALL:
		vp.vType = V_CONFIG
		vp.setConfig(configCopy(conf))
		return
	case CONFIG_TRACE:
		i = cfg.traceflags
	case CONFIG_DISPLAY:
		i = cfg.outdigits
	case CONFIG_MODE:
		vp.vType = V_STR
		p = lookupName(modes, cfg.outmode)
		if p == "" {
			mathError("invalid output mode: %d", cfg.outmode)
		}
		vp.setStr(makenewstring(p))
		return
	case CONFIG_MODE2:
		vp.vType = V_STR
		p = lookupName(modes, cfg.outmode2)
		if p == "" {
			mathError("invalid secondary output mode: %d", cfg.outmode2)
		}
		vp.setStr(makenewstring(p))
		return
	case CONFIG_EPSILON:
		vp.setNum(cfg.epsilon)
		return
	case CONFIG_MAXPRINT:
		i = cfg.maxprint
	case CONFIG_MUL2:
		i = cfg.mul2
	case CONFIG_SQ2:
		i = cfg.sq2
	case CONFIG_POW2:
		i = cfg.pow2
	case CONFIG_REDC2:
		i = cfg.redc2
	case CONFIG_TILDE:
		i = b2i(cfg.tildeOk)
	case CONFIG_TILDE_SPACE:
		i = b2i(cfg.tildeSpace)
	case CONFIG_FRACTION_SPACE:
		i = b2i(cfg.fractionSpace)
	case CONFIG_COMPLEX_SPACE:
		i = b2i(cfg.complexSpace)
	case CONFIG_TAB:
		i = b2i(cfg.tabOk)
	case CONFIG_QUOMOD:
		i = cfg.quomod
	case CONFIG_QUO:
		i = cfg.quo
	case CONFIG_MOD:
		i = cfg.mod
	case CONFIG_SQRT:
		i = cfg.sqrt
	case CONFIG_APPR:
		i = cfg.appr
	case CONFIG_CFAPPR:
		i = cfg.cfappr
	case CONFIG_CFSIM:
		i = cfg.cfsim
	case CONFIG_OUTROUND:
		i = cfg.outround
	case CONFIG_ROUND:
		i = cfg.round
	case CONFIG_TRIGROUND:
		i = cfg.triground
	case CONFIG_LEADZERO:
		i = b2i(cfg.leadzero)
	case CONFIG_FULLZERO:
		i = b2i(cfg.fullzero)
	case CONFIG_MAXSCAN:
		i = cfg.maxscancount
	case CONFIG_PROMPT:
		vp.vType = V_STR
		vp.setStr(makenewstring(cfg.prompt1))
		return
	case CONFIG_MORE:
		vp.vType = V_STR
		vp.setStr(makenewstring(cfg.prompt2))
		return
	case CONFIG_BLKMAXPRINT:
		i = cfg.blkmaxprint
	case CONFIG_BLKVERBOSE:
		i = b2i(cfg.blkverbose)
	case CONFIG_BLKBASE:
		vp.vType = V_STR
		p = lookupName(blkBase, cfg.blkbase)
		if p == "" {
			mathError("invalid block base: %d", cfg.blkbase)
		}
		vp.setStr(makenewstring(p))
		return
	case CONFIG_BLKFMT:
		vp.vType = V_STR
		p = lookupName(blkFmt, cfg.blkfmt)
		if p == "" {
			mathError("invalid block format: %d", cfg.blkfmt)
		}
		vp.setStr(makenewstring(p))
		return
	case CONFIG_CALC_DEBUG:
		i = cfg.calcDebug
	case CONFIG_RESOURCE_DEBUG:
		i = cfg.resourceDebug
	case CONFIG_USER_DEBUG:
		i = cfg.userDebug
	case CONFIG_VERBOSE_QUIT:
		i = b2i(cfg.verboseQuit)
	case CONFIG_CTRL_D:
		vp.vType = V_STR
		p = lookupName(ctrlD, cfg.ctrlD)
		if p == "" {
			mathError("invalid Control-D: %d", cfg.ctrlD)
		}
		vp.setStr(makenewstring(p))
		return
	case CONFIG_PROGRAM:
		vp.vType = V_STR
		vp.setStr(makenewstring(cfg.program))
		return
	case CONFIG_BASENAME:
		vp.vType = V_STR
		vp.setStr(makenewstring(cfg.baseName))
		return
	case CONFIG_WINDOWS:
		i = b2i(cfg.windows)
	case CONFIG_CYGWIN:
		i = b2i(cfg.cygwin)
	case CONFIG_COMPILE_CUSTOM:
		i = b2i(cfg.compileCustom)
	case CONFIG_ALLOW_CUSTOM:
		i = b2i(allowCustom)
	case CONFIG_VERSION:
		vp.vType = V_STR
		vp.setStr(makenewstring(cfg.version))
		return
	case CONFIG_BASEB:
		i = 32
	case CONFIG_REDECL_WARN:
		i = b2i(cfg.redeclWarn)
	case CONFIG_DUPVAR_WARN:
		i = b2i(cfg.dupvarWarn)
	case CONFIG_HZ:
		i = CALC_HZ
	default:
		mathError("Getting illegal CONFIG element")
	}
	vp.setNum(itoq(i))
	return
}

// configCmp: compare two CONFIG states
//
// given:
//
//	cfg1 - 1st CONFIG to compare
//	cfg2 - 2nd CONFIG to compare
//
// return:
//
//	true if configurations differ
func configCmp(cfg1 *Config, cfg2 *Config) bool {
	if cfg1 == nil || cfg1.epsilon == nil {
		mathError("CONFIG #1 value is invalid")
	}
	if cfg2 == nil || cfg2.epsilon == nil {
		mathError("CONFIG #2 value is invalid")
	}
	return cfg1.traceflags != cfg2.traceflags || cfg1.outdigits != cfg2.outdigits || cfg1.outmode != cfg2.outmode || cfg1.outmode2 != cfg2.outmode2 || qcmp(cfg1.epsilon, cfg2.epsilon) || cfg1.epsilonprec != cfg2.epsilonprec || cfg1.maxprint != cfg2.maxprint || cfg1.mul2 != cfg2.mul2 || cfg1.sq2 != cfg2.sq2 || cfg1.pow2 != cfg2.pow2 || cfg1.redc2 != cfg2.redc2 || cfg1.tildeOk != cfg2.tildeOk || cfg1.tabOk != cfg2.tabOk || cfg1.quomod != cfg2.quomod || cfg1.quo != cfg2.quo || cfg1.mod != cfg2.mod || cfg1.sqrt != cfg2.sqrt || cfg1.appr != cfg2.appr || cfg1.cfappr != cfg2.cfappr || cfg1.cfsim != cfg2.cfsim || cfg1.outround != cfg2.outround || cfg1.round != cfg2.round || cfg1.triground != cfg2.triground || cfg1.leadzero != cfg2.leadzero || cfg1.fullzero != cfg2.fullzero || cfg1.maxscancount != cfg2.maxscancount || cfg1.prompt1 != cfg2.prompt1 || cfg1.prompt2 != cfg2.prompt2 || cfg1.blkmaxprint != cfg2.blkmaxprint || cfg1.blkverbose != cfg2.blkverbose || cfg1.blkbase != cfg2.blkbase || cfg1.blkfmt != cfg2.blkfmt || cfg1.calcDebug != cfg2.calcDebug || cfg1.resourceDebug != cfg2.resourceDebug || cfg1.userDebug != cfg2.userDebug || cfg1.verboseQuit != cfg2.verboseQuit || cfg1.ctrlD != cfg2.ctrlD || (cfg1.program == "" && cfg2.program != "") || (cfg1.program != "" && cfg2.program == "") || (cfg1.program != "" && cfg2.program != "" && cfg1.program != cfg2.program) || (cfg1.baseName == "" && cfg2.baseName != "") || (cfg1.baseName != "" && cfg2.baseName == "") || (cfg1.baseName != "" && cfg2.baseName != "" && cfg1.baseName != cfg2.baseName) || cfg1.windows != cfg2.windows || cfg1.cygwin != cfg2.cygwin || cfg1.compileCustom != cfg2.compileCustom || (cfg1.allowCustom == nil && cfg2.allowCustom != nil) || (cfg1.allowCustom != nil && cfg2.allowCustom == nil) || (cfg1.allowCustom != nil && cfg2.allowCustom != nil && (*cfg1.allowCustom) != (*cfg2.allowCustom)) || (cfg1.version == "" && cfg2.version != "") || (cfg1.version != "" && cfg2.version == "") || (cfg1.version != "" && cfg2.version != "" && cfg1.version != cfg2.version) || cfg1.baseb != cfg2.baseb
}

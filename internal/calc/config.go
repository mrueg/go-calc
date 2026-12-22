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

// setTruth sets *b from a number (nonzero is true) or a truth string such
// as "yes" or "off", for config(name).  Other types leave *b unchanged.
func setTruth(vp *Value, b *bool, name string) {
	switch vp.vType {
	case V_NUM:
		*b = !qiszero(vp.vNum())
	case V_STR:
		t := lookupLong(truth, vp.vStr().text())
		if t < 0 {
			mathError("Illegal truth value for %s", name)
		}
		*b = t != 0
	}
}

// setLen sets *n from a non-negative 31-bit integer, for config(name).
func setLen(vp *Value, n *int, name string) {
	ln, ok := getlen(vp)
	if !ok {
		mathError("Illegal value for %s", name)
	}
	*n = ln
}

// setAlg2 sets the size *n from which on a faster algorithm is used, for
// config(name).  Zero stands for the default size def.
func setAlg2(vp *Value, n *int, def int, name string) {
	ln, ok := getlen(vp)
	if !ok || ln == 1 {
		mathError("Bad value for %s", name)
	}
	if ln == 0 {
		ln = def
	}
	*n = ln
}

// setDebug sets the debug flags *n, for config(name).
func setDebug(vp *Value, n *int, name string) {
	if vp.vType != V_NUM {
		mathError("Non numeric for %s", name)
	}
	q := vp.vNum()
	if qisfrac(q) || !zistiny(q.num) {
		mathError("Illegal %s parameter value", name)
	}
	*n = qtoi(q)
}

// setCount sets *n from a small non-negative integer.
func setCount(vp *Value, n *int, name, title string) {
	if vp.vType != V_NUM {
		mathError("Non-numeric for %s", name)
	}
	q := vp.vNum()
	if qisfrac(q) || qisneg(q) || !zistiny(q.num) {
		mathError("%s value is out of range", title)
	}
	*n = qtoi(q)
}

// setNamed sets *n to the code that a table has for a string, for
// config(name).
func setNamed(vp *Value, n *int, set []NameType, name string) {
	if vp.vType != V_STR {
		mathError("Non-string for %s", name)
	}
	str := vp.vStr().text()
	code := lookupLong(set, str)
	if code < 0 {
		mathError("Unknown mode \"%s\" for %s", str, name)
	}
	*n = code
}

// outputMode returns the output mode with the name in vp.
func outputMode(vp *Value) int {
	if vp.vType != V_STR {
		mathError("Non-string for mode")
	}
	name := vp.vStr().text()
	mode := lookupLong(modes, name)
	if mode < 0 {
		mathError("Unknown mode \"%s\"", name)
	}
	return mode
}

// getlen returns the value of vp if that is an integer from 0 to 2^31-1.
func getlen(vp *Value) (int, bool) {
	if vp.vType != V_NUM {
		return 0, false
	}
	q := vp.vNum()
	if !qisint(q) || qisneg(q) || zge31b(q.num) {
		return 0, false
	}
	return ztoi(q.num), true
}

// setconfig sets a configuration parameter.  It is an error if the type or
// the value is not valid.
func setconfig(typ int, vp *Value) {
	switch typ {
	case CONFIG_ALL:
		switch vp.vType {
		case V_CONFIG:
			conf = configCopy(vp.vConfig())
		case V_STR:
			switch vp.vStr().text() {
			case "oldstd":
				conf = configCopy(&oldstd)
			case "newstd":
				conf = configCopy(&newstd)
			default:
				mathError("CONFIG alias not oldstd or newstd")
			}
		default:
			mathError("non-CONFIG for all")
		}
	case CONFIG_TRACE:
		if vp.vType != V_NUM {
			mathError("Non-numeric for trace")
		}
		q := vp.vNum()
		temp := qtoi(q)
		if qisfrac(q) || !zistiny(q.num) || uint64(temp) > TRACE_MAX {
			mathError("Bad trace value")
		}
		conf.traceflags = temp
	case CONFIG_DISPLAY:
		ln, ok := getlen(vp)
		if !ok {
			mathError("Bad value for display")
		}
		mathSetdigits(ln)
	case CONFIG_MODE:
		mathSetmode(outputMode(vp))
	case CONFIG_MODE2:
		mathSetmode2(outputMode(vp))
	case CONFIG_EPSILON:
		if vp.vType != V_NUM {
			mathError("Non-numeric for epsilon")
		}
		setepsilon(vp.vNum())
	case CONFIG_MAXPRINT:
		ln, ok := getlen(vp)
		if !ok {
			mathError("Bad value for maxprint")
		}
		conf.maxprint = ln
	case CONFIG_MUL2:
		setAlg2(vp, &conf.mul2, MUL_ALG2, "mul2")
	case CONFIG_SQ2:
		setAlg2(vp, &conf.sq2, SQ_ALG2, "sq2")
	case CONFIG_POW2:
		setAlg2(vp, &conf.pow2, POW_ALG2, "pow2")
	case CONFIG_REDC2:
		setAlg2(vp, &conf.redc2, REDC_ALG2, "redc2")
	case CONFIG_TILDE:
		setTruth(vp, &conf.tildeOk, "tilde")
	case CONFIG_TILDE_SPACE:
		setTruth(vp, &conf.tildeSpace, "tilde_space")
	case CONFIG_FRACTION_SPACE:
		setTruth(vp, &conf.fractionSpace, "fraction_space")
	case CONFIG_COMPLEX_SPACE:
		setTruth(vp, &conf.complexSpace, "complex_space")
	case CONFIG_TAB:
		setTruth(vp, &conf.tabOk, "tab")
	case CONFIG_QUOMOD:
		setLen(vp, &conf.quomod, "quomod")
	case CONFIG_QUO:
		setLen(vp, &conf.quo, "quo")
	case CONFIG_MOD:
		setLen(vp, &conf.mod, "mod")
	case CONFIG_SQRT:
		setLen(vp, &conf.sqrt, "sqrt")
	case CONFIG_APPR:
		setLen(vp, &conf.appr, "appr")
	case CONFIG_CFAPPR:
		setLen(vp, &conf.cfappr, "cfappr")
	case CONFIG_CFSIM:
		setLen(vp, &conf.cfsim, "cfsim")
	case CONFIG_OUTROUND:
		setLen(vp, &conf.outround, "outround")
	case CONFIG_ROUND:
		setLen(vp, &conf.round, "round")
	case CONFIG_TRIGROUND:
		setLen(vp, &conf.triground, "triground")
	case CONFIG_LEADZERO:
		setTruth(vp, &conf.leadzero, "leadzero")
	case CONFIG_FULLZERO:
		setTruth(vp, &conf.fullzero, "fullzero")
	case CONFIG_MAXSCAN:
		setCount(vp, &conf.maxscancount, "maxscancount", "Maxscan")
	case CONFIG_PROMPT:
		if vp.vType != V_STR {
			mathError("Non-string for prompt")
		}
		conf.prompt1 = vp.vStr().text()
	case CONFIG_MORE:
		if vp.vType != V_STR {
			mathError("Non-string for more prompt")
		}
		conf.prompt2 = vp.vStr().text()
	case CONFIG_BLKMAXPRINT:
		setCount(vp, &conf.blkmaxprint, "blkmaxprint", "Blkmaxprint")
		conf.blkmaxprint = int(int32(conf.blkmaxprint)) // an int in C
	case CONFIG_BLKVERBOSE:
		setTruth(vp, &conf.blkverbose, "blkverbose")
	case CONFIG_BLKBASE:
		setNamed(vp, &conf.blkbase, blkBase, "blkbase")
	case CONFIG_BLKFMT:
		setNamed(vp, &conf.blkfmt, blkFmt, "blkfmt")
	case CONFIG_CALC_DEBUG:
		setDebug(vp, &conf.calcDebug, "calc_debug")
	case CONFIG_RESOURCE_DEBUG:
		setDebug(vp, &conf.resourceDebug, "resource_debug")
	case CONFIG_USER_DEBUG:
		setDebug(vp, &conf.userDebug, "user_debug")
	case CONFIG_VERBOSE_QUIT:
		setTruth(vp, &conf.verboseQuit, "verbose_quit")
	case CONFIG_CTRL_D:
		setNamed(vp, &conf.ctrlD, ctrlD, "ctrl_d")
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
		setTruth(vp, &conf.redeclWarn, "redecl_warn")
	case CONFIG_DUPVAR_WARN:
		setTruth(vp, &conf.dupvarWarn, "dupvar_warn")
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

// nameValue returns the first name that a table has for a code as a string
// value.  If there is none, what describes the invalid code.
func nameValue(set []NameType, code int, what string) Value {
	name := lookupName(set, code)
	if name == "" {
		mathError("%s: %d", what, code)
	}
	return strValue(makenewstring(name))
}

// configValue sets *vp to a parameter of a configuration.
func configValue(cfg *Config, typ int, vp *Value) {
	if cfg == nil || cfg.epsilon == nil {
		mathError("bad CONFIG value")
	}
	i := 0
	switch typ {
	case CONFIG_ALL:
		*vp = Value{vType: V_CONFIG}
		vp.setConfig(configCopy(conf))
		return
	case CONFIG_TRACE:
		i = cfg.traceflags
	case CONFIG_DISPLAY:
		i = cfg.outdigits
	case CONFIG_MODE:
		*vp = nameValue(modes, cfg.outmode, "invalid output mode")
		return
	case CONFIG_MODE2:
		*vp = nameValue(modes, cfg.outmode2, "invalid secondary output mode")
		return
	case CONFIG_EPSILON:
		*vp = numValue(cfg.epsilon)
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
		*vp = strValue(makenewstring(cfg.prompt1))
		return
	case CONFIG_MORE:
		*vp = strValue(makenewstring(cfg.prompt2))
		return
	case CONFIG_BLKMAXPRINT:
		i = cfg.blkmaxprint
	case CONFIG_BLKVERBOSE:
		i = b2i(cfg.blkverbose)
	case CONFIG_BLKBASE:
		*vp = nameValue(blkBase, cfg.blkbase, "invalid block base")
		return
	case CONFIG_BLKFMT:
		*vp = nameValue(blkFmt, cfg.blkfmt, "invalid block format")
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
		*vp = nameValue(ctrlD, cfg.ctrlD, "invalid Control-D")
		return
	case CONFIG_PROGRAM:
		*vp = strValue(makenewstring(cfg.program))
		return
	case CONFIG_BASENAME:
		*vp = strValue(makenewstring(cfg.baseName))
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
		*vp = strValue(makenewstring(cfg.version))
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
	*vp = numValue(itoq(i))
}

// configCmp reports whether two configurations differ.
func configCmp(cfg1 *Config, cfg2 *Config) bool {
	if cfg1 == nil || cfg1.epsilon == nil {
		mathError("CONFIG #1 value is invalid")
	}
	if cfg2 == nil || cfg2.epsilon == nil {
		mathError("CONFIG #2 value is invalid")
	}
	if qcmp(cfg1.epsilon, cfg2.epsilon) {
		return true
	}
	// These are equal, or are not compared, as in C.
	c := *cfg2
	c.epsilon = cfg1.epsilon
	c.tildeSpace = cfg1.tildeSpace
	c.fractionSpace = cfg1.fractionSpace
	c.complexSpace = cfg1.complexSpace
	c.redeclWarn = cfg1.redeclWarn
	c.dupvarWarn = cfg1.dupvarWarn
	return c != *cfg1
}

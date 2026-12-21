package calc

import (
	"os"
	"os/user"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
)

// Run states of the calculator.
const (
	RUN_ZERO = iota
	RUN_BEGIN
	RUN_RCFILES
	RUN_PRE_CMD_ARGS
	RUN_CMD_ARGS
	RUN_PRE_TOP_LEVEL
	RUN_TOP_LEVEL
	RUN_EXIT
	RUN_EXIT_WITH_ERROR
)

const (
	CALC_TITLE        = "C-style arbitrary precision calculator"
	calcVersion       = "2.17.0.2"
	DEFAULTSHELL      = "sh"
	DEFAULTCALCPAGER  = "less"
	ERRMAX            = 20
	CALC_HZ           = 0
	defaultSharedir   = "/usr/share/calc"
	defaultCalcpath   = ".:./cal:~/.cal:" + defaultSharedir + ":" + defaultSharedir + "/custom"
	defaultCalcrc     = "./.calcinit:~/.calcrc:" + defaultSharedir + "/startup"
	defaultHelpdir    = defaultSharedir + "/help"
	defaultCustomhelp = defaultSharedir + "/custhelp"
)

// Options and state of the calculator as a whole.
var (
	useOldStd      bool
	abortlevel     atomic.Int32
	inputwait      atomic.Bool
	program        = "calc"
	baseName       = "calc"
	runState       = RUN_ZERO
	scriptName     string
	allowRead      = true
	allowWrite     = true
	allowExec      = true
	allowCustom    = false
	pFlag          bool
	qFlag          bool
	uFlag          bool
	dFlag          bool
	cFlag          bool
	iFlag          bool
	calcpath       string
	calcrc         string
	calcbindings   string
	home           string
	pager          string
	shell          string
	calcHistory    string
	calcHelpdir    string
	calcCustomhelp string
	stdinTty       bool
	havecommands   bool
	stoponerror    int
	abortNow       bool
	calcErrMsg     string
	calcWarnMsg    string

	calcPrintScanerrMsg  = true
	calcPrintScanwarnMsg = true

	argvValue                                    []string // arguments after the commands, from argv()
	noEnv                                        bool
	errmax                                       = ERRMAX
	calcDebugArg, resourceDebugArg, userDebugArg string

	initDone, initialized bool
)

func version() string { return calcVersion }

// libcalcCallMeFirst sets up the configuration from the options.
func libcalcCallMeFirst() {
	if initDone {
		return
	}
	if i := strings.LastIndexByte(program, '/'); i >= 0 {
		baseName = program[i+1:]
	} else {
		baseName = program
	}
	eps := str2q(EPSILON_DEFAULT)
	for _, c := range []*Config{&oldstd, &newstd} {
		c.epsilon = eps
		c.epsilonprec = qprecision(eps)
		c.program = program
		c.baseName = baseName
		c.version = version()
	}
	if useOldStd {
		conf = configCopy(&oldstd)
	} else {
		conf = configCopy(&newstd)
	}
	if dFlag {
		conf.resourceDebug = 0
		conf.tildeOk = false
		conf.tildeSpace = false
	}
	if pFlag {
		conf.tabOk = false
	}
	if calcDebugArg != "" {
		conf.calcDebug = strtol(calcDebugArg)
	}
	if resourceDebugArg != "" {
		conf.resourceDebug = strtol(resourceDebugArg)
	}
	if userDebugArg != "" {
		conf.userDebug = strtol(userDebugArg)
	}
	initialize()
	setRunState(RUN_BEGIN)
	initDone = true
}

// strtol converts the leading number of a string like strtol(s, NULL, 0).
func strtol(s string) int {
	s = strings.TrimSpace(s)
	end := 0
	for end < len(s) && (isxdigit(s[end]) || end < 2 && strings.IndexByte("+-xX", s[end]) >= 0) {
		end++
	}
	for ; end > 0; end-- {
		if n, err := strconv.ParseInt(s[:end], 0, 64); err == nil {
			return int(n)
		}
	}
	return 0
}

func initialize() {
	if initialized {
		return
	}
	initenv()
	fileInit()
	resetinput()
	inittokens()
	initglobals()
	initfunctions()
	initconstants()
	initstack()
	mathCleardiversions()
	mathSetfp(stdout)
	mathSetmode(MODE_INITIAL)
	mathSetdigits(DISPLAY_DEFAULT)
	conf.maxprint = MAXPRINT_DEFAULT
	initialized = true
}

// reinitialize prepares for reading from the terminal again after an error.
func reinitialize() {
	abortlevel.Store(0)
	mathAbort.Store(false)
	inputwait.Store(false)
	mathCleardiversions()
	mathSetfp(stdout)
	resetscopes()
	resetinput()
	inittokens()
	openterminal()
}

func getenv(name string) string {
	if noEnv {
		return ""
	}
	return os.Getenv(name)
}

// xdgBase returns an XDG base directory if it is set, absolute and
// accessible.
func xdgBase(env string, mode uint32) string {
	base := getenv(env)
	if base == "" || base[0] != '/' || syscall.Access(base, mode) != nil {
		return ""
	}
	return base
}

const (
	X_OK = 1
	W_OK = 2
)

// initenv sets the paths and programs from the environment.
func initenv() {
	if c := getenv("CALCPATH"); c != "" {
		calcpath = c
	} else if d, c := xdgBase("XDG_DATA_HOME", X_OK), xdgBase("XDG_CONFIG_HOME", X_OK); d != "" && c != "" {
		calcpath = ".:./cal:" + d + "/calc:" + c + "/calc:" + defaultSharedir + ":" + defaultSharedir + "/custom"
	} else {
		calcpath = defaultCalcpath
	}
	if c := getenv("CALCRC"); c != "" {
		calcrc = c
	} else if c := xdgBase("XDG_CONFIG_HOME", X_OK); c != "" {
		calcrc = "./.calcinit:" + c + "/calc/calcrc:" + defaultSharedir + "/startup"
	} else {
		calcrc = defaultCalcrc
	}
	if len(calcrc) > MAX_CALCRC {
		mathError("The $CALCRC variable is longer than %d chars", MAX_CALCRC)
	}
	calcbindings = getenv("CALCBINDINGS")
	if calcbindings == "" {
		calcbindings = DEFAULTCALCBINDINGS
	}
	home = getenv("HOME")
	if home == "" {
		home = "."
		if u, err := user.Current(); err == nil && u.HomeDir != "" {
			home = u.HomeDir
		}
	}
	pager = getenv("PAGER")
	if pager == "" {
		pager = DEFAULTCALCPAGER
	}
	shell = getenv("SHELL")
	if shell == "" {
		shell = DEFAULTSHELL
	}
	calcHistory = getenv("CALCHISTFILE")
	if calcHistory == "" {
		if _, err := os.Stat(home + "/.calc_history"); err == nil {
			calcHistory = home + "/.calc_history"
		} else if c := xdgBase("XDG_STATE_HOME", X_OK|W_OK); c != "" {
			calcHistory = c + "/calc/history"
		}
	}
	calcHelpdir = getenv("CALCHELP")
	if calcHelpdir == "" {
		calcHelpdir = defaultHelpdir
	}
	calcCustomhelp = getenv("CALCCUSTOMHELP")
	if calcCustomhelp == "" {
		calcCustomhelp = defaultCustomhelp
	}
}

// libcalcCallMeLast cleans up before exiting.
func libcalcCallMeLast() {
	if !initDone {
		return
	}
	// C's exit() writes out the buffers of all open files.
	flushall()
	stdout.flush()
	histTerm()
	initDone = false
}

func runStateName(state int) string {
	names := []string{"ZERO", "BEGIN", "RCFILES", "PRE_CMD_ARGS", "CMD_ARGS",
		"PRE_TOP_LEVEL", "TOP_LEVEL", "EXIT", "EXIT_WITH_ERROR"}
	if state >= 0 && state < len(names) {
		return names[state]
	}
	return "RUN_invalid"
}

func setRunState(state int) {
	if conf.calcDebug&CALCDBG_RUNSTATE != 0 {
		printf("main: run_state from %s to %s\n", runStateName(runState), runStateName(state))
	}
	runState = state
}

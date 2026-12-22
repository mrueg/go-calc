package calc

import (
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"golang.org/x/sys/unix"
	"golang.org/x/term"
)

const usage = "usage: %s [-c] [-C] [-d] [-e] [-h] [-i] [-m mode]\n" +
	"\t[-D calc_debug[:resource_debug[:user_debug]]]\n" +
	"\t[-O] [-p] [-q] [-s] [-u] [-v] [--] [calc_cmd ...]\n" +
	"usage: %s ... -f filename\n" +
	"1st cscript line: #/path/to/calc ... -s -f\n"

// cmdbuf holds the commands given on the command line.
var cmdbuf string

// exitCode is the panic value used to leave calc with an exit status.
type exitCode int

// Main runs the calculator with the given command line and returns the exit
// status.
func Main(args []string) (status int) {
	defer func() {
		if r := recover(); r != nil {
			switch r := r.(type) {
			case exitCode:
				status = int(r)
			case jumpMain:
				status = r.code
			default:
				panic(r)
			}
			libcalcCallMeLast()
		}
	}()
	program = args[0]
	scriptName = args[0]
	cmds, wantDefhelp := parseArgs(args)
	havecommands = cmds != ""
	stdinClosed := false
	if havecommands {
		cmds += "\n"
		cmdbuf = cmds
		if !pFlag {
			if f, err := openRaw(os.DevNull, os.O_RDONLY); err == nil {
				reopenStdin(f)
			}
			stdinClosed = true
		}
	}
	if uFlag {
		if !stdinClosed {
			stdin.unbuf = true
		}
		stdout.unbuf = true
	}
	signal.Ignore(syscall.SIGPIPE)
	libcalcCallMeFirst()
	stdinTty = !stdinClosed && term.IsTerminal(int(os.Stdin.Fd()))
	if stdinTty || term.IsTerminal(int(os.Stdout.Fd())) {
		stdout.linebuf = true
	}
	if conf.calcDebug&CALCDBG_TTY != 0 {
		printf("main: stdin_tty is %d\n", b2i(stdinTty))
	}
	if wantDefhelp {
		givehelp(DEFAULTCALCHELP)
		libcalcCallMeLast()
		return 0
	}
	if !havecommands && stdinTty {
		if !dFlag {
			printf("%s (version %s)\n", CALC_TITLE, version())
			printf("Calc is open software. For license details type:  help copyright\n")
			printf("[%s]\n\n", "Type \"exit\" to exit, or \"help\" for help.")
		}
		histInit()
	}
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt)
	go intint(sig)
	for {
		if code, done := protect(func() int { return mainLoop(cmds) }); done {
			return code
		}
	}
}

// protect runs f and reports whether it returned normally.  A jump to the
// main loop makes it return false.
func protect(f func() int) (code int, done bool) {
	defer func() {
		if r := recover(); r != nil {
			if _, ok := r.(jumpMain); !ok {
				panic(r)
			}
		}
	}()
	return f(), true
}

// mainLoop runs the startup files, the commands from the command line and
// the commands from standard input.  It is started again after an error,
// continuing according to runState.
func mainLoop(cmds string) int {
	if runState == RUN_BEGIN {
		if !qFlag && allowRead {
			setRunState(RUN_RCFILES)
			runrcfiles()
		}
		setRunState(RUN_PRE_CMD_ARGS)
	}
	for runState == RUN_RCFILES {
		eprintf("Error in rcfiles\n")
		if cFlag && stoponerror == 0 || stoponerror < 0 {
			getcommands(false)
			if inputlevel() == 0 {
				closeinput()
				runrcfiles()
				setRunState(RUN_PRE_CMD_ARGS)
			} else {
				closeinput()
			}
		} else if havecommands && !iFlag || !stdinTty {
			setRunState(RUN_EXIT_WITH_ERROR)
		} else {
			setRunState(RUN_PRE_CMD_ARGS)
		}
	}
	if runState == RUN_PRE_CMD_ARGS {
		if havecommands {
			setRunState(RUN_CMD_ARGS)
			openstring(cmds)
			getcommands(false)
			closeinput()
		}
		setRunState(RUN_PRE_TOP_LEVEL)
	}
	for runState == RUN_CMD_ARGS {
		eprintf("Error in commands\n")
		if cFlag && stoponerror == 0 || stoponerror < 0 {
			getcommands(false)
			if inputlevel() == 0 {
				setRunState(RUN_PRE_TOP_LEVEL)
			}
			closeinput()
		} else {
			closeinput()
			if !stdinTty || !iFlag || pFlag {
				setRunState(RUN_EXIT_WITH_ERROR)
			} else {
				setRunState(RUN_PRE_TOP_LEVEL)
			}
		}
	}
	if runState == RUN_PRE_TOP_LEVEL {
		if stdinTty && (havecommands && !iFlag || pFlag) {
			setRunState(RUN_EXIT)
		} else {
			if stdinTty {
				reinitialize()
			} else {
				resetinput()
				openterminal()
			}
			setRunState(RUN_TOP_LEVEL)
			getcommands(true)
		}
		if pFlag || !iFlag && havecommands {
			setRunState(RUN_EXIT)
		}
	}
	for runState == RUN_TOP_LEVEL {
		if conf.calcDebug&CALCDBG_RUNSTATE != 0 {
			printf("main: run_state = TOP_LEVEL\n")
		}
		if cFlag && stoponerror == 0 || stoponerror < 0 {
			getcommands(true)
			if !inputisterminal() {
				closeinput()
				continue
			}
			if !pFlag && iFlag && !stdinTty {
				closeinput()
				if !reopenTty() {
					break
				}
				reinitialize()
			}
		} else if stdinTty {
			reinitialize()
			getcommands(true)
		} else if inputisterminal() && !pFlag && (!havecommands || iFlag) {
			closeinput()
			if !reopenTty() {
				break
			}
			reinitialize()
		} else {
			setRunState(RUN_EXIT_WITH_ERROR)
		}
	}
	if conf.calcDebug&CALCDBG_RUNSTATE != 0 {
		printf("main: run_state = %s\n", runStateName(runState))
	}
	libcalcCallMeLast()
	if runState == RUN_EXIT_WITH_ERROR || runState == RUN_ZERO {
		return 1
	}
	return 0
}

// reopenTty makes the terminal the standard input.
func reopenTty() bool {
	f, err := openRaw("/dev/tty", os.O_RDONLY)
	if err != nil {
		eprintf("Unable to associate stdin with /dev/tty")
		setRunState(RUN_EXIT_WITH_ERROR)
		return false
	}
	reopenStdin(f)
	stdinTty = true
	if conf.calcDebug&CALCDBG_TTY != 0 {
		printf("main: stdin_tty is %d\n", b2i(stdinTty))
	}
	return true
}

// intint handles interrupts.  Repeated interrupts stop a calculation at
// increasingly coarse points.
func intint(sig chan os.Signal) {
	for range sig {
		if inputwait.Load() || systemRunning.Load() {
			// The line editor reports the interrupt character itself,
			// and an interrupt during system is for the command only.
			continue
		}
		level := abortlevel.Load() + 1
		if level >= ABORT_NOW {
			// Exit even if the calculation is blocked writing to stdout.
			if stdout.wmu.TryLock() {
				_ = stdout.flushLocked()
				stdout.wmu.Unlock()
			}
			fmt.Fprintf(os.Stderr, "\nABORT\n\n")
			histTerm()
			os.Exit(1)
		}
		// Report before the calculation can see the new level.
		printf("\n[Abort level %d]\n", level)
		stdout.flush()
		if level >= ABORT_MATH {
			mathAbort.Store(true)
		}
		abortlevel.Store(level)
	}
}

// die reports a bad command line and leaves calc with an exit status.
func die(code int, format string, args ...any) {
	eprintf(format, args...)
	panic(exitCode(code))
}

// parseArgs handles the command line options.  It returns the commands to
// run and whether the default help is wanted.
func parseArgs(argv []string) (string, bool) {
	var cmds []string
	wantDefhelp := false
	index := 1
	maxindex := len(argv)
	done := false
	cp := ""
	// nextcp moves to the next argument word, which may be in the
	// next element of argv.
	nextcp := func(haveendstr bool) bool {
		if haveendstr {
			index++
			if index >= len(argv) {
				return true
			}
			cp = argv[index]
			return false
		}
		if cp != "" {
			cp = cp[1:]
		}
		for {
			if cp == "" {
				index++
				if index >= len(argv) {
					return true
				}
				cp = argv[index]
			}
			cp = strings.TrimLeft(cp, " ")
			if cp != "" {
				return false
			}
		}
	}
	// debugNum reads the number of a -D argument.
	debugNum := func(code int, what string) string {
		if !isdigit(at(cp, 0)) {
			die(code, "-D %sexpects integer\n", what)
		}
		end := 1
		for isdigit(at(cp, end)) {
			end++
		}
		n := cp[:end]
		cp = cp[end:]
		return n
	}
	for index < maxindex && !done {
		cp = argv[index]
		if cp == "" {
			index++
			continue
		}
		for {
			havearg := false
			if cp[0] != '-' {
				done = true
				break
			}
			cp = cp[1:]
			if at(cp, 0) == '-' {
				cp = strings.TrimLeft(cp[1:], " ")
				done = true
				break
			}
		opts:
			for {
				c := at(cp, 0)
				if c == 0 || c == ' ' {
					break
				}
				switch c {
				case 'C':
					allowCustom = true
				case 'e':
					noEnv = true
				case 'h':
					wantDefhelp = true
				case 'i':
					iFlag = true
				case 'm':
					cp = strings.TrimLeft(cp[1:], " \t")
					if cp == "" {
						index++
						if index >= len(argv) {
							die(2, "-m expects argument")
						}
						cp = argv[index]
					}
					if c := at(cp, 0); c < '0' || c > '7' {
						die(3, "%s: unknown -m arg\n", program)
					}
					m := cp[0] - '0'
					allowRead, allowWrite, allowExec = m&4 != 0, m&2 != 0, m&1 != 0
					cp = cp[1:]
					if c := at(cp, 0); c != ' ' && c != 0 {
						die(4, "??? m-arg")
					}
					havearg = true
				case 'n':
				case 'O':
					useOldStd = true
				case 'p':
					pFlag = true
				case 'q':
					qFlag = true
				case 'u':
					uFlag = true
				case 'c':
					cFlag = true
				case 'd':
					dFlag = true
				case 'v':
					fmt.Printf("%s w/custom functions (version %s)\n", CALC_TITLE, version())
					panic(exitCode(0))
				case 'D':
					if nextcp(false) {
						die(5, "-D expects argument\n")
					}
					havearg = true
					if cp[0] != ':' {
						calcDebugArg = debugNum(6, "")
						if c := at(cp, 0); c != 0 && c != ' ' && c != ':' {
							die(7, "Bad syntax im -D arg\n")
						}
						if at(cp, 0) != ':' {
							if nextcp(false) || cp[0] != ':' {
								break opts
							}
						}
					}
					if nextcp(false) {
						die(8, "-D : expects argument\n")
					}
					if cp[0] != ':' {
						resourceDebugArg = debugNum(9, ": ")
						if c := at(cp, 0); c != 0 && c != ' ' && c != ':' {
							die(10, "Bad syntax im -D : arg\n")
						}
						if at(cp, 0) != ':' {
							if nextcp(false) || cp[0] != ':' {
								break opts
							}
						}
					}
					if nextcp(false) {
						die(11, "-D : : expects argument\n")
					}
					userDebugArg = debugNum(12, ":: ")
					if c := at(cp, 0); c != 0 && c != ' ' {
						die(13, "Bad syntax in -D : : arg\n")
					}
				case 'f':
					haveendstr := len(cp) == 1
					if nextcp(haveendstr) {
						die(14, "-f expects filename\n")
					}
					if at(cp, 0) == ';' {
						die(15, "-f expects filename\n")
					}
					havearg = true
					cmd := "read "
					// C compares the terminating NUL too, so only the
					// word "-once" by itself is the option.
					if cp == "-once" {
						cp = cp[5:]
						haveendstr = cp == ""
						cmd += "-once "
						if nextcp(haveendstr) {
							die(16, "-f -once expects filename\n")
						}
					}
					scriptName = cp
					if haveendstr {
						if cp == "" {
							die(18, "Null filename!\n")
						}
						cmd += "'" + cp + "'"
						cp = ""
					} else {
						end := strings.IndexAny(cp, "; ")
						if end < 0 {
							end = len(cp)
						}
						cmd += cp[:end]
						cp = cp[end:]
					}
					cp = strings.TrimPrefix(cp, ";")
					cmds = append(cmds, cmd+";")
					maxindex = index + 1
				case 's':
					maxindex = index + 1
				default:
					eprintf("Illegal option -%c\n", c)
					die(21, usage, program, program)
				}
				if havearg {
					break
				}
				cp = cp[1:]
			}
			cp = strings.TrimLeft(cp, " ")
			if cp == "" {
				index++
				break
			}
		}
	}
	for index < maxindex {
		cmds = append(cmds, cp)
		index++
		if index < maxindex {
			cp = argv[index]
		}
	}
	// As in C, a space separates a word from the command text before it
	// only if there is any: empty words add nothing.
	s := ""
	for _, c := range cmds {
		if s != "" {
			s += " "
		}
		s += c
	}
	if len(s) > MAXCMD {
		die(22, "%s: commands too long\n", program)
	}
	argvValue = argv[maxindex:]
	return s, wantDefhelp
}

// reopenStdin makes f the standard input, on descriptor 0, like freopen(3)
// on stdin: the stdin File stays the same, so files(0) follows it.
func reopenStdin(f *os.File) {
	if unix.Dup2(int(f.Fd()), 0) == nil {
		_ = f.Close()
		f = os.Stdin
	}
	stdin.reopen(f)
}

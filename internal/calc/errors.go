package calc

import (
	"fmt"
	"os"
)

// jumpMain is the panic value that abandons all work and returns control to
// the main loop, like a longjmp to calc_scanerr_jmpbuf in C calc.
type jumpMain struct{ code int }

// mathError reports a fatal error in a calculation and abandons it.  It
// never returns.
func mathError(format string, args ...any) {
	calcErrMsg = fmt.Sprintf(format, args...)
	if len(calcErrMsg) > MAXERROR {
		calcErrMsg = calcErrMsg[:MAXERROR]
	}
	stdout.flush()
	fmt.Fprintf(os.Stderr, "%s\n\n", calcErrMsg)
	if conf.calcDebug&CALCDBG_RUNSTATE != 0 {
		printf("math_error: longjmp calc_scanerr_jmpbuf\n")
	}
	panic(jumpMain{40})
}

// calcInterrupt reports an interrupt and abandons the work in progress.
func calcInterrupt(format string, args ...any) {
	stdout.flush()
	if funcname != "" && funcname[0] != '*' {
		fmt.Fprintf(os.Stderr, "\"%s\": ", funcname)
	}
	if funcline != 0 && ((funcname != "" && funcname[0] != '*') || !inputisterminal()) {
		fmt.Fprintf(os.Stderr, "line %d: ", funcline)
	}
	calcErrMsg = fmt.Sprintf(format, args...)
	if len(calcErrMsg) > MAXERROR {
		calcErrMsg = calcErrMsg[:MAXERROR]
	}
	fmt.Fprintf(os.Stderr, "%s\n\n", calcErrMsg)
	funcname = ""
	panic(jumpMain{22})
}

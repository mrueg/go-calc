package calc

import (
	"errors"
	"io"
	"os"
	"strings"

	"golang.org/x/term"
)

// The terminal line editor.  It provides cursor movement, editing and
// history with the usual emacs-style keys, but not the configurable key
// bindings of C calc.

const histMax = 1000 // number of lines kept in the history file

var (
	histTerminal *term.Terminal
	histLines    []string

	// histInited tells whether histInit has run, and so whether the
	// history file was read and is to be written back.
	histInited bool

	// histCanedit is set while the terminal is in calc's mode.
	histCanedit bool

	// histPendingInterrupt is set if the interrupt character came after
	// other input that ttyReader returned.
	histPendingInterrupt bool
)

// errInterrupt is returned by ttyReader when the interrupt character is
// typed.
var errInterrupt = errors.New("interrupt")

// ttyReader reads the terminal and reports the interrupt character as
// errInterrupt.  Input typed after it is discarded, as the terminal driver
// does for an interrupt.
type ttyReader struct{ r io.Reader }

func (t ttyReader) Read(p []byte) (int, error) {
	// An interrupt that came after other input in the last read is
	// reported now, without waiting for more input.
	if histPendingInterrupt {
		histPendingInterrupt = false
		return 0, errInterrupt
	}
	n, err := t.r.Read(p)
	for i, c := range p[:n] {
		if c == 3 {
			if i > 0 {
				histPendingInterrupt = true
				return i, nil
			}
			return 0, errInterrupt
		}
	}
	return n, err
}

// histInit prepares the line editor and reads the history file.  Like C
// calc, it keeps the terminal without echo and line buffering for the whole
// session; interrupts still raise a signal while a calculation runs.
func histInit() {
	if histInited {
		return
	}
	histInited = true
	if term.IsTerminal(0) && calcTty(0) {
		histCanedit = true
	}
	if calcHistory == "" {
		return
	}
	f, err := openRaw(calcHistory, os.O_RDONLY)
	if err != nil {
		return
	}
	defer func() { _ = f.Close() }()
	data, _ := io.ReadAll(f)
	for line := range strings.Lines(string(data)) {
		if line = strings.TrimRight(line, "\r\n"); line != "" {
			histLines = append(histLines, line)
		}
	}
}

// histGetline reads a line from the terminal.  It returns the line with its
// newline, or "" at end of file.
func histGetline(prompt string) string {
	// As in C, the history is set up when it is first used, which is
	// later than at startup when calc switches to the terminal (-i).
	if !histInited {
		histInit()
	}
	stdout.flush()
	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		return plainGetline(prompt)
	}
	state, err := term.MakeRaw(fd)
	if err != nil {
		return plainGetline(prompt)
	}
	defer func() { _ = term.Restore(fd, state) }()
	histPendingInterrupt = false
	for {
		if histTerminal == nil {
			histTerminal = term.NewTerminal(struct {
				io.Reader
				io.Writer
			}{ttyReader{os.Stdin}, os.Stdout}, "")
			for _, l := range histLines {
				histTerminal.History.Add(l)
			}
		}
		histTerminal.SetPrompt(prompt)
		line, err := histTerminal.ReadLine()
		switch {
		case err == nil:
			return line + "\n"
		case err == errInterrupt:
			// Start over with an empty line, and abort like an
			// interrupt at the prompt does in C calc.
			histTerminal = nil
			_ = term.Restore(fd, state)
			calcInterrupt("\nABORT")
		case err == io.EOF && conf.ctrlD == CTRL_D_NEVER_EOF:
			// The editor keeps the ^D it stopped at; a new one
			// starts over with the empty line.
			histTerminal = nil
		default:
			// ^D on an empty line, or the terminal is gone: quit as
			// C's quit_calc does.
			histTerminal = nil
			_ = term.Restore(fd, state)
			histTerm()
			printf("\n")
			panic(exitCode(0))
		}
	}
}

// plainGetline reads a line from standard input without editing.
func plainGetline(prompt string) string {
	if prompt != "" {
		_, _ = os.Stdout.WriteString(prompt)
	}
	var b strings.Builder
	for {
		c := stdin.getc()
		if c == EOF {
			return b.String()
		}
		b.WriteByte(byte(c))
		if c == '\n' {
			return b.String()
		}
	}
}

// histSaveline remembers a line in the history.
func histSaveline(line string) {
	line = strings.TrimRight(line, "\n")
	if line == "" {
		return
	}
	if n := len(histLines); n > 0 && histLines[n-1] == line {
		return
	}
	histLines = append(histLines, line)
}

// histTerm restores the terminal and writes the history file.
func histTerm() {
	if histCanedit {
		origTty(0)
		histCanedit = false
	}
	if !histInited {
		return
	}
	histInited = false
	if calcHistory == "" || len(histLines) == 0 || !stdinTty {
		return
	}
	lines := histLines[max(0, len(histLines)-histMax):]
	if i := strings.LastIndexByte(calcHistory, '/'); i > 0 {
		_ = os.MkdirAll(calcHistory[:i], 0o700)
	}
	_ = os.WriteFile(calcHistory, []byte(strings.Join(lines, "\n")+"\n"), 0o600)
}

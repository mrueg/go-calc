package calc

import (
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"slices"
	"strings"
	"sync/atomic"
	"syscall"
)

const (
	MAXDEPTH  = 255 // maximum depth of nested input
	IS_READ   = 1   // reading normally
	IS_REREAD = 2   // the last character is to be read again
)

// input is a source of input: a file, a string or the terminal.
type input struct {
	state  int
	char   int    // last character read
	line   int    // line number
	str    []byte // remaining characters of a string
	isStr  bool
	ttystr []byte // remaining characters of a terminal line
	fp     *File
	name   string
}

// readEntry is a file that was read, for "read -once".
type readEntry struct {
	name, path string
	dev, ino   uint64
}

var (
	readset  []readEntry
	prompt   string
	noprompt bool
	inputs   []*input
	cip      *input // current input, nil if there is none
)

func isAbsoluteName(name string) bool {
	return strings.HasPrefix(name, "/") || strings.HasPrefix(name, "~") ||
		name == "." || name == ".." || strings.HasPrefix(name, "./") || strings.HasPrefix(name, "../")
}

// opensearchfile opens a file to read commands from, trying the directories
// of pathlist and adding extension where needed.  It returns 0 on success, 1
// if the file was read before and rdOnce is set, and a negative number on
// failure.
func opensearchfile(name, pathlist, extension string, rdOnce bool) int {
	if isAbsoluteName(name) {
		pathlist = ""
	}
	if strings.HasSuffix(name, extension) {
		extension = ""
	}
	var path string
	i := -1
	for dir := range strings.SplitSeq(pathlist, ":") {
		path = name
		if dir != "" {
			path = dir + "/" + name
		}
		i = openfile(path)
		if i < 0 && extension != "" {
			path += extension
			i = openfile(path)
		}
		if i >= 0 {
			break
		}
	}
	if i < 0 {
		return i
	}
	// stat handles the files embedded in the binary, which have no file
	// descriptor.
	st, err := cip.fp.stat()
	if err != nil {
		closeinput()
		return -4
	}
	if rdOnce && isinoderead(&st) >= 0 {
		closeinput()
		return 1
	}
	addreadset(name, path, &st)
	return 0
}

// fPathopen opens a file for a mode, trying the directories of pathlist.
// It also returns the name of the file opened.
func fPathopen(name, mode, pathlist string) (*File, string) {
	if isAbsoluteName(name) {
		pathlist = ""
	}
	for dir := range strings.SplitSeq(pathlist, ":") {
		path := name
		if dir != "" {
			path = dir + "/" + name
		}
		if fp := fOpen(path, mode); fp != nil {
			if path[0] == '~' {
				path = homeexpand(path)
			}
			return fp, path
		}
	}
	return nil, ""
}

// homeexpand replaces a leading ~ or ~user, "" if that fails.
func homeexpand(name string) string {
	if !strings.HasPrefix(name, "~") {
		return ""
	}
	rest := name[1:]
	username, after, found := strings.Cut(rest, "/")
	if username == "" {
		return home + rest
	}
	u, err := user.Lookup(username)
	if err != nil {
		return ""
	}
	if !found {
		return u.HomeDir
	}
	return u.HomeDir + "/" + after
}

// fOpen opens a file, honoring the -m restrictions.
func fOpen(name, mode string) *File {
	deny := ""
	switch {
	case !allowRead && !allowWrite:
		deny = "open for read or write disallowed by -m\n"
	case !allowRead && strings.Contains(mode, "r"):
		deny = "open for read disallowed by -m\n"
	case !allowWrite && strings.ContainsAny(mode, "wa+"):
		deny = "open for write disallowed by -m\n"
	}
	if deny != "" {
		if runState > RUN_BEGIN {
			eprintf("open of %s mode %s - %s\n", name, mode, deny)
		}
		return nil
	}
	if strings.HasPrefix(name, "~") {
		name = homeexpand(name)
		if name == "" {
			return nil
		}
	}
	fp, err := fopen(name, mode)
	if err != nil {
		return nil
	}
	return fp
}

// pushinput makes ip the current input.  It returns -2 if there are too many.
func pushinput(ip *input) int {
	if len(inputs) >= MAXDEPTH {
		return -2
	}
	ip.state = IS_READ
	ip.line = 1
	inputs = append(inputs, ip)
	cip = ip
	return 0
}

// openfile starts reading commands from a file.
func openfile(name string) int {
	if len(inputs) >= MAXDEPTH {
		return -2
	}
	fp := fOpen(name, "r")
	if fp == nil {
		return -1
	}
	return pushinput(&input{fp: fp, name: name})
}

// openstring starts reading commands from a string.
func openstring(str string) int {
	return pushinput(&input{str: []byte(str), isStr: true})
}

// openterminal starts reading commands from the terminal.
func openterminal() int { return pushinput(&input{}) }

// closeinput returns to the previous input.
func closeinput() {
	if len(inputs) == 0 {
		return
	}
	if cip.fp != nil {
		cip.fp.close()
	}
	inputs = inputs[:len(inputs)-1]
	cip = nil
	if len(inputs) > 0 {
		cip = inputs[len(inputs)-1]
	}
}

// resetinput closes all inputs.
func resetinput() {
	for len(inputs) > 0 {
		closeinput()
	}
	noprompt = false
}

// setprompt sets the prompt for the next line of terminal input.
func setprompt(str string) {
	prompt = str
	noprompt = false
}

// nextchar returns the next input character.
func nextchar() int {
	if cip == nil {
		return EOF
	}
	if cip.state == IS_REREAD {
		cip.state = IS_READ
		if cip.char == '\n' {
			cip.line++
		}
		return cip.char
	}
	var ch int
	switch {
	case cip.isStr:
		ch = EOF
		if len(cip.str) > 0 {
			ch = int(cip.str[0])
			cip.str = cip.str[1:]
		}
	case cip.fp != nil:
		ch = cip.fp.getc()
	case !stdinTty:
		ch = stdin.getc()
	default:
		ch = ttychar()
	}
	if cip == nil {
		return ch
	}
	cip.char = ch
	if ch == '\n' {
		cip.line++
	}
	return ch
}

// nextline returns the rest of the current line, and false at end of file.
func nextline() (string, bool) {
	var b []byte
	for {
		noprompt = true
		ch := nextchar()
		noprompt = false
		switch ch {
		case EOF:
			return "", false
		case 0:
			continue
		case '\n':
			return string(b), true
		}
		b = append(b, byte(ch))
	}
}

// ttychar returns the next character typed at the terminal.  Lines that
// start with ! are run by the shell.
func ttychar() int {
	if len(cip.ttystr) > 0 {
		ch := int(cip.ttystr[0])
		cip.ttystr = cip.ttystr[1:]
		return ch
	}
	p := prompt
	if noprompt {
		p = ""
	}
	abortlevel.Store(0)
	inputwait.Store(true)
	line := histGetline(p)
	inputwait.Store(false)
	if line == "" {
		return EOF
	}
	if line[0] == '!' {
		cmd := strings.TrimSuffix(line[1:], "\n")
		if cmd == "" {
			cmd = shell
		}
		if allowExec {
			if conf.calcDebug&CALCDBG_SYSTEM != 0 {
				printf("%s\n", cmd)
			}
			stdout.flush()
			if err := system(cmd); err < 0 {
				eprintf("error in cmd: %s\n", cmd)
			}
		} else {
			eprintf("execution disallowed by -m flag\n")
		}
		return '\n'
	}
	histSaveline(line)
	cip.ttystr = []byte(line[1:])
	return int(line[0])
}

// systemRunning is set while system runs a command.
var systemRunning atomic.Bool

// system runs a command with the shell, like C's system(3).  Meanwhile calc
// itself ignores interrupts.
func system(cmd string) int {
	systemRunning.Store(true)
	defer systemRunning.Store(false)
	c := exec.Command("/bin/sh", "-c", cmd)
	c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
	err := c.Run()
	if c.ProcessState == nil {
		return -1
	}
	if err != nil {
		if st, ok := c.ProcessState.Sys().(syscall.WaitStatus); ok {
			return int(st)
		}
	}
	return 0
}

// inputisterminal reports whether input comes from the terminal.
func inputisterminal() bool { return cip == nil || !cip.isStr && cip.fp == nil }

// inputlevel returns the number of inputs that wait for the current one.
func inputlevel() int { return len(inputs) - 1 }

// inputname returns the name of the file being read, "" if there is none.
func inputname() string {
	if cip == nil {
		return ""
	}
	return cip.name
}

// linenumber returns the number of the line being read.
func linenumber() int {
	if cip != nil {
		return cip.line
	}
	return 1
}

// reread arranges for the last character to be read again.
func reread() {
	if cip == nil || cip.state == IS_REREAD {
		return
	}
	cip.state = IS_REREAD
	if cip.char == '\n' {
		cip.line--
	}
}

// runrcfiles reads the startup files.  It removes each one from calcrc
// first, so that a call after an error goes on with the next file.
func runrcfiles() {
	for calcrc != "" {
		var p string
		p, calcrc, _ = strings.Cut(calcrc, ":")
		if p == "" {
			continue
		}
		if openfile(p) < 0 {
			if cFlag && !dFlag {
				eprintf("Unable to open rcfile \"%s\"\n", p)
			}
			continue
		}
		getcommands(false)
		closeinput()
	}
}

// isinoderead returns the position of a file in readset, or -1.
func isinoderead(st *syscall.Stat_t) int {
	dev, ino := devIno(st)
	return slices.IndexFunc(readset, func(r readEntry) bool { return r.dev == dev && r.ino == ino })
}

// addreadset remembers a file that was read.
func addreadset(name, path string, st *syscall.Stat_t) {
	dev, ino := devIno(st)
	e := readEntry{name, path, dev, ino}
	if i := isinoderead(st); i >= 0 {
		readset[i] = e
		return
	}
	readset = append(readset, e)
}

// eprintf prints to standard error, after what was printed before.
func eprintf(format string, args ...any) {
	stdout.flush()
	fmt.Fprintf(os.Stderr, format, args...)
}

func printf(format string, args ...any) { stdout.puts(fmt.Sprintf(format, args...)) }
func putchar(c int)                     { stdout.putc(byte(c)) }

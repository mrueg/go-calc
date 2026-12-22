package calc_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// The expected outputs in testdata were produced by the C version of calc
// 2.17.0.2.  The tests run a calc binary built from this module, as calc
// keeps its state in package variables and is meant to run once a process.

var calcBin string

// runTimeout limits the time of a single run of calc.
const runTimeout = 2 * time.Minute

func TestMain(m *testing.M) {
	// calc lists the descriptors it inherits, as the C version does.  The
	// test may itself have inherited some (CI runners leave theirs open),
	// so they are kept from calc to make its file numbers predictable.
	for fd := 3; fd < 256; fd++ {
		syscall.CloseOnExec(fd)
	}
	dir, err := os.MkdirTemp("", "calc-test")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	calcBin = filepath.Join(dir, "calc")
	build := exec.Command("go", "build", "-o", calcBin, "github.com/mrueg/go-calc/cmd/calc")
	build.Stderr = os.Stderr
	if err := build.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "building calc:", err)
		_ = os.RemoveAll(dir)
		os.Exit(1)
	}
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

// runCalc runs calc in dir.  calc uses its default search paths and the
// files embedded in the binary, not those of a calc installed on the
// system, and gets a home directory of its own.
func runCalc(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, _ := runCalcInput(t, dir, nil, args...)
	return out
}

// calcEnv returns the environment for calc: that of the test without calc's
// own variables, with home as the home directory and GOCALC_EMBEDDED set.
func calcEnv(home string) []string {
	var env []string
	for _, e := range os.Environ() {
		name, _, _ := strings.Cut(e, "=")
		if strings.HasPrefix(name, "CALC") || name == "HOME" || name == "GOCALC_EMBEDDED" {
			continue
		}
		env = append(env, e)
	}
	return append(env, "HOME="+home, "CALCRC=", "CALCHISTFILE=", "GOCALC_EMBEDDED=1")
}

// TestRegress runs calc's own regression suite, cal/regress.cal.
func TestRegress(t *testing.T) {
	if testing.Short() {
		t.Skip("regression suite skipped in short mode")
	}
	want, err := os.ReadFile("testdata/regress.out")
	if err != nil {
		t.Fatal(err)
	}
	got := runCalc(t, t.TempDir(), "-q", "read regress")
	if got == string(want) {
		return
	}
	g, w := strings.Split(got, "\n"), strings.Split(string(want), "\n")
	for i := 0; i < len(g) || i < len(w); i++ {
		var gl, wl string
		if i < len(g) {
			gl = g[i]
		}
		if i < len(w) {
			wl = w[i]
		}
		if gl != wl {
			t.Fatalf("output differs at line %d:\n got: %q\nwant: %q", i+1, gl, wl)
		}
	}
}

// TestCases compares single commands with the output of C calc.
func TestCases(t *testing.T) {
	data, err := os.ReadFile("testdata/cases.txt")
	if err != nil {
		t.Fatal(err)
	}
	cases := strings.Split(string(data), "### ")[1:]
	dir := t.TempDir()
	for _, c := range cases {
		expr, want, _ := strings.Cut(c, "\n")
		t.Run(expr, func(t *testing.T) {
			t.Parallel()
			if got := runCalc(t, dir, "-q", "-C", expr); got != want {
				t.Errorf("calc %q:\n got: %q\nwant: %q", expr, got, want)
			}
		})
	}
}

// runCalcInput runs calc like runCalc, with input on its standard input if
// it is not nil, and returns its output and exit code.
func runCalcInput(t *testing.T, dir string, input io.Reader, args ...string) (string, int) {
	t.Helper()
	// Much longer than any test takes, so that a hang is reported.
	ctx, cancel := context.WithTimeout(t.Context(), runTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, calcBin, args...)
	cmd.Dir = dir
	cmd.Env = calcEnv(t.TempDir())
	cmd.Stdin = input
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	err := cmd.Run()
	if ctx.Err() != nil {
		t.Fatalf("calc %q did not finish within %v", args, runTimeout)
	}
	if ee, ok := errors.AsType[*exec.ExitError](err); ok {
		return out.String(), ee.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}
	return out.String(), 0
}

// TestCommandLine checks option handling.  The expected output and exit
// codes are those of the C version.
func TestCommandLine(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want string
		code int
	}{
		{[]string{"-m", ""}, calcBin + ": unknown -m arg\n", 3},
		{[]string{"-m", "9"}, calcBin + ": unknown -m arg\n", 3},
		{[]string{"-f", ""}, "Null filename!\n", 18},
		{[]string{"-f"}, "-f expects filename\n", 14},
		{[]string{"-f", "-once "}, "Cannot open \"-once \"\n\nError in commands\n", 1},
		{[]string{"-q", "--", "", "1+1"}, "\t2\n", 0},
		{[]string{"-q", "--", "1", "", "+2"}, "\t3\n", 0},
	} {
		got, code := runCalcInput(t, t.TempDir(), nil, tc.args...)
		if got != tc.want || code != tc.code {
			t.Errorf("calc %q: got %q, exit %d; want %q, exit %d", tc.args, got, code, tc.want, tc.code)
		}
	}
}

// TestUnflushedFiles checks that output to files that are not closed is
// written at exit, as by C's exit().
func TestUnflushedFiles(t *testing.T) {
	dir := t.TempDir()
	runCalc(t, dir, "-q", `f=fopen("a.txt","w"); fputs(f,"data\n")`)
	runCalc(t, dir, "-q", `f=fopen("b.txt","w"); fputs(f,"more\n"); quit`)
	for name, want := range map[string]string{"a.txt": "data\n", "b.txt": "more\n"} {
		got, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil || string(got) != want {
			t.Errorf("%s: got %q, %v; want %q", name, got, err, want)
		}
	}
}

// TestUnbufferedInput checks that with -u calc reads no more of its input
// than it uses, so that a command it runs gets the rest.
func TestUnbufferedInput(t *testing.T) {
	got, _ := runCalcInput(t, t.TempDir(), strings.NewReader("system(\"head -c 6\")\nhello\n7*6\n"), "-u", "-q")
	if want := "hello\n\t0\n\t42\n"; !strings.HasPrefix(got, want) {
		t.Errorf("got %q, want it to start with %q", got, want)
	}
}

// TestEmbeddedRead checks that the cal library is read from the files
// embedded in the binary, and that read -once reads such a file only once.
func TestEmbeddedRead(t *testing.T) {
	got := runCalc(t, t.TempDir(), "-q", "-C", "read -once pfe; read -once pfe; 1+1")
	if n := strings.Count(got, "pfe_cal_test() defined\n"); n != 1 || !strings.HasSuffix(got, "\t2\n") {
		t.Errorf("got %q, want pfe.cal read once and then 2", got)
	}
}

// TestDescriptors checks that files get the descriptor numbers they get in
// C, also when calc reads its commands from the command line.
func TestDescriptors(t *testing.T) {
	got := runCalc(t, t.TempDir(), "-q", `a=fopen("a","w+"); b=fopen("b","w+"); show files`)
	for _, want := range []string{`FILE 3 "a" (w+, pos 0) fileno: 3`, `FILE 4 "b" (w+, pos 0) fileno: 4`} {
		if !strings.Contains(got, want) {
			t.Errorf("got %q, want it to contain %q", got, want)
		}
	}
}

// TestPfeArguments checks that bad arguments to the pfe custom functions
// raise calc errors.
func TestPfeArguments(t *testing.T) {
	for expr, want := range map[string]string{
		`custom("read",0,-1)`:                               "read: argument 2 (count) must not be negative\n",
		`l=list(5000); custom("select",&l,null(),null(),0)`: "select: descriptor 5000 is out of range for select\n",
		`r=list(); custom("poll",list(list()),&r,0)`:        "poll: argument 1 (list of list(fd[, event1[, ...eventN]])) element 0 must not be empty\n",
		`custom("wait4", 5)`:                                "wait4: argument 2 (status) is required\n",
	} {
		if got := runCalc(t, t.TempDir(), "-q", "-C", expr); !strings.HasPrefix(got, want) {
			t.Errorf("calc %q: got %q, want it to start with %q", expr, got, want)
		}
	}
}

// TestInheritedDescriptors checks that descriptors from the parent are
// listed as files, as the C version lists them.
func TestInheritedDescriptors(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "in")
	if err := os.WriteFile(in, []byte("hello\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r, err := os.Open(in)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = r.Close() }()
	w, err := os.OpenFile(filepath.Join(dir, "out"), os.O_WRONLY|os.O_CREATE, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = w.Close() }()
	cmd := exec.Command(calcBin, "-q", `files(3); fgets(files(3)); files(4); fputs(files(4),"x\n"); fopen("in","r")`)
	cmd.Dir = dir
	cmd.Env = calcEnv(t.TempDir())
	cmd.ExtraFiles = []*os.File{r, w}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	want := "\tFILE 3 \"descriptor[3]\" (r, pos 0) fileno: 3 \n\t\"hello\n\"\n\tFILE 4 \"descriptor[4]\" (w, pos 0) fileno: 4 \n\tFILE 5 \"in\" (r, pos 0) fileno: 5 \n"
	if string(out) != want {
		t.Errorf("got %q, want %q", out, want)
	}
	if got, _ := os.ReadFile(filepath.Join(dir, "out")); string(got) != "x\n" {
		t.Errorf("descriptor 4 got %q, want %q", got, "x\n")
	}
}

// TestPrintfWidth checks that a printf width too large to fit in memory is
// an error.  The C version hangs.
func TestPrintfWidth(t *testing.T) {
	got := runCalc(t, t.TempDir(), "-q", `strprintf("%99999999999999999999d", 3)`)
	if want := "printf width or precision is too large\n"; !strings.HasPrefix(got, want) {
		t.Errorf("got %q, want it to start with %q", got, want)
	}
}

// TestResults checks results that were wrong, or made calc panic, in earlier
// versions of this port.  Unless noted, the output is that of C calc.
func TestResults(t *testing.T) {
	dir := t.TempDir()
	for _, tc := range []struct{ name, expr, want string }{
		// Printing or computing must not change numbers that are shared.
		{"complex print aliasing", `x=-3-2i; y=im(x); print x; print y`, "-3-2i\n-2\n"},
		{"complex sqrt aliasing", `print sqrt((3+4i)^2,1,32)`, "3+4i\n"},

		// The C code of qcmp compares only the low word of the
		// denominators here; this port gives the right answer.
		{"integer and fraction", `b=2^64+1; print 1==1/b, 1/(1/b)`, "0 18446744073709551617\n"},

		{"jacobi modulo 1", `print jacobi(3,1)`, "0\n"},
		{"rcout", `print rcout(-2^32*7,33)`, "7\n"},
		{"large shift", `print (3<<268435424)%1000003`, "914164\n"},
		{"exponential mode", `config("mode","exp"),; config("mode2","frac"),; print 1/200`, "5e-3 /* 1/200 */\n"},
		{"poly of nested list", `print poly(list(list(3,2)))`, "3\n"}, // C crashes
		{"poly of one number", `print poly(3)`, "3\n"},

		{"octet comparison", `s="abc"; t="xyz"; print s[0]<t[0], s[0]>t[0]`, "1 0\n"},
		{"octet pointer out of range", `s="abc"; p=&s[1]; q=p-5; print *q`, "0\n"},
		{"lowbit of odd octet", `s="abc"; s[0]=1; print lowbit(s[0])`, "0\n"}, // C hangs
		{"segment out of range", `print "[":segment("abc",-1,100):"]"`, "[]\n"},
		{"strcasecmp of high characters", `print strcasecmp("\377","\376")`, "-1\n"},
		{"sizeof file", `print sizeof(files(0))`, "8\n"},

		{"strerror truncates", `print strerror(2^32+2)`, "No such file or directory\n"},
		{"errsym truncates", `print errsym(2^32+2)`, "E_2\n"},

		{"too many indices", `mat a[2,2]; print a[0,0,0,0,0]`, "Non-matrix argument for matindex\n"},
		{"stack overflow", "define f(n,a,b,c,d,e,g,h) {return f(n+1);}\nf(1)", "Evaluation stack depth exceeded\n"},
		{"empty block name", `a=blk("")`, "Block name allocation failed\n"},
		{"empty function name", `l=list(1); modify(l,"")`, "Cannot save function name\n"},
		{"pzasusb8 without arguments", `custom("pzasusb8")`, "Non-real argument for pzasusb8\n"}, // undefined in C
		{"rand message", `randbit(1/2)`, "rand bit count must be an integer\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := runCalc(t, dir, "-q", "-C", tc.expr)
			if strings.Contains(got, "panic:") || !strings.Contains(got, tc.want) {
				t.Errorf("calc %q:\n got: %.300q\nwant: %q", tc.expr, got, tc.want)
			}
		})
	}
}

// TestGetenv checks that an environment variable that is set but empty is
// not taken for a missing one.
func TestGetenv(t *testing.T) {
	t.Setenv("GOCALC_TEST_EMPTY", "")
	got := runCalc(t, t.TempDir(), "-q", `print isnull(getenv("GOCALC_TEST_EMPTY")), isnull(getenv("GOCALC_TEST_UNSET"))`)
	if want := "0 1\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

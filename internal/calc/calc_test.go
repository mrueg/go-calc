package calc_test

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// The expected outputs in testdata were produced by the C version of calc
// 2.17.0.2.  The tests run a calc binary built from this module, as calc
// keeps its state in package variables and is meant to run once a process.

var calcBin string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "calc-test")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	calcBin = filepath.Join(dir, "calc")
	build := exec.Command(filepath.Join(runtime.GOROOT(), "bin", "go"), "build", "-o", calcBin, "github.com/mrueg/go-calc/cmd/calc")
	build.Stderr = os.Stderr
	if err := build.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "building calc:", err)
		os.RemoveAll(dir)
		os.Exit(1)
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

// runCalc runs calc in dir with the bundled cal library in its search path.
func runCalc(t *testing.T, dir string, args ...string) string {
	t.Helper()
	share, err := filepath.Abs("share")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(calcBin, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "CALCPATH=.:"+share, "CALCRC=", "CALCHISTFILE=", "CALCHELP="+filepath.Join(share, "help"), "CALCCUSTOMHELP="+filepath.Join(share, "custhelp"))
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	if err := cmd.Run(); err != nil {
		if _, ok := err.(*exec.ExitError); !ok {
			t.Fatal(err)
		}
	}
	return out.String()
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

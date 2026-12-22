# go-calc

A port to Go of [calc](https://github.com/lcn2/calc), the C-style arbitrary
precision calculator by David I. Bell, Landon Curt Noll and others.

It follows calc 2.17.0.2: the same language, builtin functions, output
formats, command line options, error codes and messages. The calc resource
library (`cal/*.cal`), the help files and the custom functions are included.

## Install

Prebuilt binaries for Linux, macOS and FreeBSD (amd64 and arm64) are
attached to the [releases](https://github.com/mrueg/go-calc/releases).
Building needs Go 1.27 or later:

    go install github.com/mrueg/go-calc/cmd/calc@latest

calc runs on 64-bit Unix systems; Windows and 32-bit systems are not
supported.

The binary is self-contained: the `cal` library and the help files are
embedded, and are used when they are not found below `/usr/share/calc`.
Set `GOCALC_EMBEDDED=1` to use the embedded files even when another calc
is installed there; the tests do this.

## Usage

    $ calc 'pi()'
            3.14159265358979323846
    $ calc
    C-style arbitrary precision calculator (version 2.17.0.2)
    Calc is open software. For license details type:  help copyright
    [Type "exit" to exit, or "help" for help.]

    ; define f(n) = n < 2 ? 1 : n * f(n-1)
    f(n) defined
    ; f(30)
            265252859812191058636308480000000
    ; help

See `help` inside calc, or the [upstream documentation](https://github.com/lcn2/calc),
for the language and the builtin functions.

## How it was ported

The C sources were translated function by function and then corrected by
hand. The functions and constants keep their C names (snake case names turned
into camel case), so that the two can be compared; the code inside them is
ordinary Go. Arbitrary precision integers use `math/big`
in place of calc's own `ZVALUE` arithmetic; the higher layers (rationals,
complex numbers, transcendental functions, the compiler and the opcode
interpreter) follow the C code. Memory is managed by the garbage collector
instead of reference counts.

## Testing

    go test ./...

runs calc's own regression suite (`cal/regress.cal`) and a set of single
commands, and compares the output byte for byte with the output of the C
version, which is kept in `internal/calc/testdata`.

The code is checked with [golangci-lint](https://golangci-lint.run/)
(configuration in `.golangci.yml`):

    golangci-lint run ./...

CI runs the tests and the linter for every push and pull request, and builds
the release binaries with [GoReleaser](https://goreleaser.com/). Pushing a
tag `v*` publishes a release.

## Differences from C calc

- Numbers are compared exactly: in C calc 2.17.0.2 `1 == 1/(2^64+1)` is true,
  because an integer and a fraction are compared by the low word of their
  denominators only.
- There are no reference counts. `show strings`, `show literals` and
  `show constants` list the strings and constants of the program rather than
  every live object with its count, `show numbers` lists nothing, and the
  link counts that the `trace` configuration can print are always 1. A
  pointer to a number (`&*x`) becomes null when the number is released with
  `free()`, as in C, but not when it is released otherwise.
- The command line editor is the one from `golang.org/x/term`: emacs-style
  editing and history, without calc's configurable key bindings
  (`CALCBINDINGS` is accepted but ignored).
- After an interrupt at the prompt, C calc blocks further interrupts for the
  rest of the session; here they keep working.
- The custom function `fork` is not available, because a Go program cannot
  keep running in a forked child; `pfe` starts its child with fork and exec in
  one step. Descriptors returned by the custom function `pipe` can have
  different numbers than in C.
- `show sizes` and `custom("sysinfo")` report the sizes and limits of the C
  implementation on 64-bit Linux.

## License

calc is distributed under the GNU Lesser General Public License version 2.1,
and so is this port; see [COPYING](COPYING) and [COPYING-LGPL](COPYING-LGPL).
The files under `internal/calc/share` are copied from calc.

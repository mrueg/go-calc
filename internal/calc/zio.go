package calc

import (
	"fmt"
	"math/big"
	"strings"
)

// iostate remembers the output settings in force before a diversion.
type iostate struct {
	outer                        *iostate
	outdigits, outmode, outmode2 int
	outfp                        *File
	outbuf                       []byte
	diverted                     bool
}

var (
	oldiostates *iostate
	outfp       = stdout
	outbuf      []byte
	diverted    bool // output goes to outbuf instead of outfp
)

// mathChr outputs a character to the current stream or diversion.
func mathChr(ch int) {
	if diverted {
		outbuf = append(outbuf, byte(ch))
		return
	}
	_ = outfp.putc(byte(ch))
}

// mathStr outputs a string to the current stream or diversion.
func mathStr(str string) {
	if diverted {
		outbuf = append(outbuf, str...)
		return
	}
	_ = outfp.puts(str)
}

// mathFill outputs a string padded with spaces to |width| columns, at the
// front if width is positive and at the end if it is negative.
func mathFill(str string, width int) {
	if width > 0 {
		mathPad(width - len(str))
		mathStr(str)
	} else {
		mathStr(str)
		mathPad(-width - len(str))
	}
}

// spaces is written in pieces by mathPad, so that padding allocates nothing.
const spaces = "                                                                "

// mathPad outputs n spaces, if n is positive.
func mathPad(n int) {
	for ; n > len(spaces); n -= len(spaces) {
		mathStr(spaces)
	}
	if n > 0 {
		mathStr(spaces[:n])
	}
}

// mathFmt outputs a formatted string to the current stream or diversion.
func mathFmt(format string, args ...any) { mathStr(fmt.Sprintf(format, args...)) }

func mathFlush() {
	if !diverted {
		_ = outfp.flush()
	}
}

// mathDivertio diverts further output into a string that is returned by the
// matching mathGetdivertedio.  Diversions can be nested.
func mathDivertio() {
	oldiostates = &iostate{
		outer: oldiostates, outdigits: conf.outdigits, outmode: conf.outmode,
		outmode2: conf.outmode2, outfp: outfp, outbuf: outbuf, diverted: diverted,
	}
	outbuf = nil
	diverted = true
}

// mathGetdivertedio ends a diversion and returns the output collected by it.
func mathGetdivertedio() string {
	sp := oldiostates
	if sp == nil {
		mathError("No diverted state to restore")
	}
	s := string(outbuf)
	oldiostates = sp.outer
	conf.outdigits = sp.outdigits
	conf.outmode = sp.outmode
	conf.outmode2 = sp.outmode2
	outfp = sp.outfp
	outbuf = sp.outbuf
	diverted = sp.diverted
	return s
}

func mathCleardiversions() {
	for oldiostates != nil {
		mathGetdivertedio()
	}
}

// mathSetfp selects the output stream.  Selecting stdout while a diversion is
// active resumes the diversion.
func mathSetfp(newfp *File) {
	outfp = newfp
	diverted = oldiostates != nil && newfp == stdout
}

func mathSetmode(newmode int) int {
	if newmode <= MODE_DEFAULT || newmode > MODE_MAX {
		mathError("Setting illegal output mode")
	}
	oldmode := conf.outmode
	conf.outmode = newmode
	return oldmode
}

func mathSetmode2(newmode int) int {
	if newmode != MODE2_OFF && (newmode <= MODE_DEFAULT || newmode > MODE_MAX) {
		mathError("Setting illegal secondary output mode")
	}
	oldmode := conf.outmode2
	conf.outmode2 = newmode
	return oldmode
}

func mathSetdigits(newdigits int) int {
	if newdigits < 0 {
		mathError("Setting illegal number of digits")
	}
	olddigits := conf.outdigits
	conf.outdigits = newdigits
	return olddigits
}

// zprintbase prints z in a power of two base with the given prefix; values
// up to maxDigit are printed as a plain decimal digit.
func zprintbase(z zvalue, width, base int, prefix string, maxDigit int64) {
	s := ""
	if zisneg(z) {
		s = "-"
	}
	a := zabs(z)
	if a.IsInt64() && a.Int64() <= maxDigit {
		s += a.String()
	} else {
		s += prefix + a.Text(base)
	}
	if width != 0 {
		mathFill(s, width)
	} else {
		mathStr(s)
	}
}

func zprintx(z zvalue, width int) { zprintbase(z, width, 16, "0x", 9) }
func zprintb(z zvalue, width int) { zprintbase(z, width, 2, "0b", 1) }
func zprinto(z zvalue, width int) { zprintbase(z, width, 8, "0", 7) }

// zprintval prints z / 10^decimals with that many decimal places,
// right-adjusted in a field of the given width.
func zprintval(z zvalue, decimals, width int) {
	checkAbort()
	decimals = max(decimals, 0)
	width = max(width, 0)
	digits := zabs(z).String()
	var b strings.Builder
	lead := width - b2i(zisneg(z)) - b2i(decimals > 0)
	if decimals < len(digits) {
		lead -= len(digits)
	} else {
		lead -= decimals + b2i(conf.leadzero)
	}
	for ; lead > 0; lead-- {
		b.WriteByte(' ')
	}
	if zisneg(z) {
		b.WriteByte('-')
	}
	point := len(digits) - decimals
	switch {
	case decimals == 0:
		b.WriteString(digits)
	case point > 0:
		b.WriteString(digits[:point])
		b.WriteByte('.')
		b.WriteString(digits[point:])
	default:
		if conf.leadzero {
			b.WriteByte('0')
		}
		b.WriteByte('.')
		b.WriteString(strings.Repeat("0", -point))
		b.WriteString(digits)
	}
	mathStr(b.String())
}

// str2z reads an integer in decimal, hex (0x), binary (0b) or octal (0).
// Periods are skipped and any other character stops the scan.
func str2z(s string) zvalue {
	neg := false
	if at(s, 0) == '+' {
		s = s[1:]
	} else if at(s, 0) == '-' {
		neg = true
		s = s[1:]
	}
	base := 10
	if at(s, 0) == '0' {
		s = s[1:]
		switch c := at(s, 0); {
		case c >= '0' && c <= '7':
			base = 8
		case c == 'x' || c == 'X':
			base = 16
			s = s[1:]
		case c == 'b' || c == 'B':
			base = 2
			s = s[1:]
		}
	}
	digits := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '.' {
			continue
		}
		if !isxdigit(c) || (base == 10 && !isdigit(c)) {
			break
		}
		digits = append(digits, c)
	}
	if len(digits) == 0 {
		return zero
	}
	z, ok := new(big.Int).SetString(string(digits), base)
	if !ok {
		// digits beyond the base are taken at face value
		z = new(big.Int)
		b := big.NewInt(int64(base))
		for _, c := range digits {
			d, _ := new(big.Int).SetString(string(c), 16)
			z.Mul(z, b).Add(z, d)
		}
	}
	if neg {
		z.Neg(z)
	}
	return z
}

// fitzprint prints an integer of the given number of digits, replacing the
// middle by "..." if more than show columns are needed.
func fitzprint(z zvalue, digits, show int) {
	if digits <= show {
		zprintval(z, 0, 0)
		return
	}
	show /= 2
	var t zvalue
	zquo(z, ztenpow(digits-show), &t, 1)
	zprintval(t, 0, 0)
	mathStr("...")
	zmod(z, ztenpow(show), &t, 0)
	for i := zdigits(t); i < show; i++ {
		mathStr("0")
	}
	zprintval(t, 0, 0)
}

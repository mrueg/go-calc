package calc

import (
	"cmp"
	"strconv"
	"strings"
)

// printTilde flags the number that follows as an approximation, if so
// configured.
func printTilde() {
	if conf.tildeOk {
		mathChr('~')
		if conf.tildeSpace {
			mathChr(' ')
		}
	}
}

func printSlash() {
	if conf.fractionSpace {
		mathStr(" / ")
	} else {
		mathChr('/')
	}
}

// qprintnum prints a number in the specified output mode, MODE_DEFAULT being
// the configured ones.  Approximate output is flagged with a leading tilde.
func qprintnum(q *Number, outmode int, outdigits int) {
	outmode2 := MODE2_OFF
	if outmode == MODE_DEFAULT {
		outmode = conf.outmode
		outmode2 = conf.outmode2
	}
	switch outmode {
	case MODE_INT:
		if qisfrac(q) {
			printTilde()
		}
		qprintfd(q, 0)
	case MODE_REAL:
		prec := qdecplaces(q)
		inexact := prec < 0 || prec > outdigits
		if inexact {
			printTilde()
		}
		if conf.fullzero || inexact {
			prec = outdigits
		}
		qprintff(q, 0, prec)
	case MODE_FRAC:
		qprintfr(q, 0, false)
	case MODE_EXP, MODE_ENG:
		if qiszero(q) {
			mathChr('0')
			return
		}
		exp := qilog10(q)
		if exp == 0 {
			qprintnum(q, MODE_REAL, outdigits)
			return
		}
		if outmode == MODE_ENG {
			// Round down to a multiple of 3.
			exp -= (exp%3 + 3) % 3
		}
		qprintnum(qmul(q, qtenpow(-exp)), MODE_REAL, outdigits)
		if exp != 0 {
			mathFmt("e%d", exp)
		}
	case MODE_REAL_AUTO:
		digits := cmp.Or(conf.outdigits, 1)
		if exp := qilog10(q); exp < digits && exp >= -digits {
			qprintnum(q, MODE_REAL, digits-1-exp)
		} else {
			qprintnum(q, MODE_EXP, digits-1)
		}
	case MODE_HEX:
		qprintfx(q, 0)
	case MODE_OCTAL:
		qprintfo(q, 0)
	case MODE_BINARY:
		qprintfb(q, 0)
	default:
		mathError("Bad mode for print")
	}
	if outmode2 != MODE2_OFF {
		mathStr(" /* ")
		qprintnum(q, outmode2, outdigits)
		mathStr(" */")
	}
}

// qprintff prints a number in floating point representation.
func qprintff(q *Number, width, precision int) {
	z := q.num
	if precision > 0 {
		z = zmul(z, ztenpow(precision))
	}
	if qisfrac(q) {
		zquo(z, q.den, &z, conf.outround)
	}
	if qisneg(q) && ziszero(z) {
		mathChr('-')
	}
	zprintval(z, precision, width)
}

// qprintfr prints a number in rational representation, such as 397/37.  The
// denominator of an integer is printed only if force is set.
func qprintfr(q *Number, width int, force bool) {
	zprintval(q.num, 0, width)
	if force || qisfrac(q) {
		printSlash()
		zprintval(q.den, 0, width)
	}
}

// qprintfd prints a number as an integer, rounding a fraction as configured.
func qprintfd(q *Number, width int) {
	z := q.num
	if qisfrac(q) {
		zquo(q.num, q.den, &z, conf.outround)
	}
	zprintval(z, 0, width)
}

func qprintfbase(q *Number, width int, zprint func(zvalue, int)) {
	zprint(q.num, width)
	if qisfrac(q) {
		printSlash()
		zprint(q.den, 0)
	}
}

func qprintfx(q *Number, width int) { qprintfbase(q, width, zprintx) }
func qprintfo(q *Number, width int) { qprintfbase(q, width, zprinto) }
func qprintfb(q *Number, width int) { qprintfbase(q, width, zprintb) }

// fitprint prints the number of digits of a number and then the number
// itself, fitted into the specified number of columns by replacing the
// middle of a long numerator or denominator by "...".
func fitprint(q *Number, width int) {
	width = max(width, 8)
	numdigits := zdigits(q.num)
	k := len(strconv.Itoa(numdigits)) + 1
	if qisint(q) {
		mathFmt("(%d)%s", numdigits, strings.Repeat(" ", max(16-k, 2)))
		fitzprint(q.num, numdigits, width-k)
		return
	}
	dendigits := zdigits(q.den)
	k += len(strconv.Itoa(dendigits)) + 1
	mathFmt("(%d/%d)%s", numdigits, dendigits, strings.Repeat(" ", max(16-k, 2)))
	width -= k
	digits := numdigits + dendigits
	if digits <= width {
		qprintfr(q, 0, false)
		return
	}
	width1 := max(width*numdigits/digits, 8)
	width2 := width - width1
	if width2 < 8 {
		width2 = 8
		width1 = width - width2
	}
	fitzprint(q.num, numdigits, width1)
	printSlash()
	fitzprint(q.den, dendigits, width2)
}

package calc

// qprintnum: Print a number in the specified output mode.
// If MODE_DEFAULT is given, then the default output mode is used.
// Any approximate output is flagged with a leading tilde.
// Integers are always printed as themselves.
func qprintnum(q *Number, outmode int, outdigits int) {
	var tmpval Number
	var prec int
	var exp int
	outmode2 := MODE2_OFF
	if outmode == MODE_DEFAULT {
		outmode = conf.outmode
		outmode2 = conf.outmode2
	}
	switch outmode {
	case MODE_INT:
		if conf.tildeOk && qisfrac(q) {
			mathChr('~')
			if conf.tildeSpace && qisfrac(q) {
				mathChr(' ')
			}
		}
		qprintfd(q, 0)
	case MODE_REAL:
		prec = qdecplaces(q)
		if prec < 0 || prec > outdigits {
			if conf.tildeOk {
				mathChr('~')
				if conf.tildeSpace {
					mathChr(' ')
				}
			}
		}
		if conf.fullzero || prec < 0 || prec > outdigits {
			prec = outdigits
		}
		qprintff(q, 0, prec)
	case MODE_FRAC:
		qprintfr(q, 0, false)
	case MODE_EXP:
		if qiszero(q) {
			mathChr('0')
			return
		}
		tmpval = *q
		tmpval.num = zabs(tmpval.num)
		exp = qilog10(&tmpval)
		if exp == 0 {
			qprintnum(q, MODE_REAL, outdigits)
			return
		}
		tmpval.num = one
		tmpval.den = one
		if exp > 0 {
			tmpval.den = ztenpow(exp)
		} else {
			tmpval.num = ztenpow(-exp)
		}
		q = qmul(q, &tmpval)
		qprintnum(q, MODE_REAL, outdigits)
		mathFmt("e%d", exp)
	case MODE_ENG:
		if qiszero(q) {
			mathChr('0')
			return
		}
		tmpval = *q
		tmpval.num = zabs(tmpval.num)
		exp = qilog10(&tmpval)
		if exp == 0 {
			qprintnum(q, MODE_REAL, outdigits)
			return
		}
		tmpval.num = one
		tmpval.den = one
		if exp > 0 {
			exp -= exp % 3
			tmpval.den = ztenpow(exp)
		} else {
			remainder := exp % 3
			if remainder != 0 {
				exp -= remainder + 3
			}
			tmpval.num = ztenpow(-exp)
		}
		q = qmul(q, &tmpval)
		qprintnum(q, MODE_REAL, outdigits)
		if exp != 0 {
			mathFmt("e%d", exp)
		}
	case MODE_REAL_AUTO:
		P := tern(conf.outdigits != 0, conf.outdigits, 1)
		tmpval = *q
		tmpval.num = zabs(tmpval.num)
		exp = qilog10(&tmpval)
		if P > exp && exp >= -P {
			qprintnum(q, MODE_REAL, (P-1)-exp)
		} else {
			qprintnum(q, MODE_EXP, P-1)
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

func qprintfe(q *Number, width int, precision int) {
	var q2 Number
	var num zvalue
	var tenpow zvalue
	var tmp zvalue
	if qiszero(q) {
		mathStr("0.0")
		return
	}
	num = q.num
	zden := q.den
	num = zabs(num)
	exponent := zdigits(num) - zdigits(zden)
	if exponent > 0 {
		tenpow = ztenpow(exponent)
		tmp = zmul(zden, tenpow)
		zden = tmp
	}
	if exponent < 0 {
		tenpow = ztenpow(-exponent)
		tmp = zmul(num, tenpow)
		num = tmp
	}
	if zrel(num, zden) < 0 {
		tmp = zmuli(num, 10)
		num = tmp
		exponent--
	}
	q2.num = num
	q2.den = zden
	q2.num = zsetsign(q2.num, zisneg(q.num))
	qprintff(&q2, 0, precision)
	if exponent != 0 {
		mathFmt("e%d", exponent)
	}
}

// qprintfr: Print a number in rational representation.
// Example: 397/37
func qprintfr(q *Number, width int, force bool) {
	zprintval(q.num, 0, width)
	if force || qisfrac(q) {
		if conf.fractionSpace {
			mathChr(' ')
		}
		mathChr('/')
		if conf.fractionSpace {
			mathChr(' ')
		}
		zprintval(q.den, 0, width)
	}
}

// qprintfd: Print a number as an integer (truncating fractional part).
// Example: 958421
func qprintfd(q *Number, width int) {
	var z zvalue
	if qisfrac(q) {
		zquo(q.num, q.den, &z, conf.outround)
		zprintval(z, 0, width)
	} else {
		zprintval(q.num, 0, width)
	}
}

// fitprint: Print an integer which is guaranteed to fit in the specified number
// of columns, using embedded '...' characters if numerator and/or
// denominator is too large.
func fitprint(q *Number, width int) {
	if width < 8 {
		width = 8
	}
	numdigits := zdigits(q.num)
	n := numdigits
	k := 0
	for {
		k++
		if !(n != 0) {
			break
		}
		n /= 10
	}
	if qisint(q) {
		width -= k
		k = 16 - k
		if k < 2 {
			k = 2
		}
		mathFmt("(%d)", numdigits)
		for postDec(&k) > 0 {
			mathChr(' ')
		}
		fitzprint(q.num, numdigits, width)
		return
	}
	dendigits := zdigits(q.den)
	mathFmt("(%d/%d)", numdigits, dendigits)
	digits := numdigits + dendigits
	n = dendigits
	for {
		k++
		if !(n != 0) {
			break
		}
		n /= 10
	}
	width -= k
	k = 16 - k
	if k < 2 {
		k = 2
	}
	for postDec(&k) > 0 {
		mathChr(' ')
	}
	if digits <= width {
		qprintfr(q, 0, false)
		return
	}
	width1 := (width * numdigits) / digits
	if width1 < 8 {
		width1 = 8
	}
	width2 := width - width1
	if width2 < 8 {
		width2 = 8
		width1 = width - width2
	}
	fitzprint(q.num, numdigits, width1)
	if conf.fractionSpace {
		mathChr(' ')
	}
	mathChr('/')
	if conf.fractionSpace {
		mathChr(' ')
	}
	fitzprint(q.den, dendigits, width2)
}

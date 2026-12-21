package calc

import "math/big"

var (
	qzero      = &Number{zero, one}
	qone       = &Number{one, one}
	qtwo       = &Number{two, one}
	qten       = &Number{ten, one}
	qnegone    = &Number{negOn, one}
	qonehalf   = &Number{one, two}
	qneghalf   = &Number{negOn, two}
	qonesqbase = &Number{one, new(big.Int).Lsh(one, 64)}
)

// qalloc returns a new number with value 1 that may be modified by its owner
// until it is published.
func qalloc() *Number { return &Number{one, one} }

func qzint(z zvalue) *Number { return &Number{z, one} }

func itoq(i int) *Number {
	switch i {
	case 0:
		return qzero
	case 1:
		return qone
	case 2:
		return qtwo
	case 10:
		return qten
	case -1:
		return qnegone
	}
	return qzint(itoz(i))
}

func utoq(i uint64) *Number {
	if i <= 10 {
		return itoq(int(i))
	}
	return qzint(utoz(i))
}

func stoq(i int) *Number { return itoq(i) }

func qisint(q *Number) bool        { return q.den == one || q.den.BitLen() == 1 }
func qisfrac(q *Number) bool       { return !qisint(q) }
func qiszero(q *Number) bool       { return ziszero(q.num) }
func qisneg(q *Number) bool        { return zisneg(q.num) }
func qispos(q *Number) bool        { return zispos(q.num) }
func qisunit(q *Number) bool       { return zisunit(q.num) && qisint(q) }
func qisone(q *Number) bool        { return zisone(q.num) && qisint(q) }
func qisnegone(q *Number) bool     { return zisnegone(q.num) && qisint(q) }
func qistwo(q *Number) bool        { return zistwo(q.num) && qisint(q) }
func qiseven(q *Number) bool       { return qisint(q) && ziseven(q.num) }
func qisodd(q *Number) bool        { return qisint(q) && zisodd(q.num) }
func qistiny(q *Number) bool       { return zistiny(q.num) }
func qhighbit(q *Number) int       { return zhighbit(q.num) }
func qlowbit(q *Number) int        { return zlowbit(q.num) }
func qisreciprocal(q *Number) bool { return zisunit(q.num) && !ziszero(q.den) }
func qdivcount(q1, q2 *Number) int { return zdivcount(q1.num, q2.num) }

// qaddi adds a small integer to a number.
func qaddi(q *Number, n int) *Number { return qqadd(q, itoq(n)) }

// qreli compares a number to a small integer.
func qreli(q *Number, n int) int { return qrel(q, itoq(n)) }

// qcmpi reports whether a number differs from a small integer.
func qcmpi(q *Number, n int) bool { return qcmp(q, itoq(n)) }

// str2q converts a string in rational, decimal, exponential, hex, binary or
// octal notation to a number.
func str2q(s string) *Number {
	decimals, exp := 0, 0
	negexp, hex := false, false
	t := 0
	if at(s, t) == '+' || at(s, t) == '-' {
		t++
	}
	if at(s, t) == '0' && (at(s, t+1) == 'x' || at(s, t+1) == 'X') {
		hex = true
		t += 2
	}
	for isdigit(at(s, t)) || (hex && isxdigit(at(s, t))) {
		t++
	}
	den := one
	if at(s, t) == '/' {
		den = str2z(s[t+1:])
	} else if c := at(s, t); c == '.' || c == 'e' || c == 'E' {
		if c == '.' {
			t++
			for isdigit(at(s, t)) {
				t++
				decimals++
			}
		}
		if at(s, t) == 'e' || at(s, t) == 'E' {
			t++
			if at(s, t) == '+' {
				t++
			} else if at(s, t) == '-' {
				negexp = true
				t++
			}
			for isdigit(at(s, t)) {
				exp = exp*10 + int(s[t]-'0')
				t++
				if exp > MAXLONG/10 {
					mathError("Exponent too large")
				}
			}
		}
		den = ztenpow(decimals)
	}
	num := str2z(s)
	if ziszero(num) {
		return qzero
	}
	if exp != 0 {
		if p := ztenpow(exp); negexp {
			den = zmul(den, p)
		} else {
			num = zmul(num, p)
		}
	}
	if !zisunit(num) && !zisunit(den) {
		num, den = zreduce(num, den)
	}
	return &Number{num, den}
}

// qparse returns the number of characters at the start of s which form a
// legal number, or -1 if the format is definitely illegal.  The flags say
// whether a fraction or an imaginary suffix may follow.
func qparse(s string, flags int) int {
	p := 0
	skip := func(ok func(byte) bool) {
		for ok(at(s, p)) {
			p++
		}
	}
	finish := func() int {
		if (at(s, p) == 'i' || at(s, p) == 'I') && flags&QPF_IMAG != 0 {
			p++
		}
		c := at(s, p)
		if c == '.' || (c == '/' && flags&QPF_SLASH != 0) || isdigit(c) || isletter(c) {
			return -1
		}
		return p
	}
	sign := func() bool { return at(s, p) == '+' || at(s, p) == '-' }
	if sign() {
		p++
	}
	if sign() {
		return -1
	}
	if at(s, p) == '0' {
		switch c := at(s, p+1); {
		case c == 'x' || c == 'X':
			p += 2
			skip(isxdigit)
			return finish()
		case c == 'b' || c == 'B':
			p += 2
			skip(func(c byte) bool { return c == '0' || c == '1' })
			return finish()
		case isdigit(c):
			skip(func(c byte) bool { return c >= '0' && c <= '7' })
			return finish()
		}
	}
	skip(isdigit)
	if at(s, p) == '/' && flags&QPF_SLASH != 0 {
		p++
		skip(isdigit)
		return finish()
	}
	if at(s, p) == '.' {
		p++
		skip(isdigit)
	}
	if at(s, p) == 'e' || at(s, p) == 'E' {
		p++
		if sign() {
			p++
		}
		if sign() {
			return -1
		}
		skip(isdigit)
	}
	return finish()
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

func qprintfbase(q *Number, width int, zprint func(zvalue, int)) {
	zprint(q.num, width)
	if qisfrac(q) {
		printSlash()
		zprint(q.den, 0)
	}
}

func printSlash() {
	if conf.fractionSpace {
		mathStr(" / ")
	} else {
		mathChr('/')
	}
}

func qprintfx(q *Number, width int) { qprintfbase(q, width, zprintx) }
func qprintfo(q *Number, width int) { qprintfbase(q, width, zprinto) }
func qprintfb(q *Number, width int) { qprintfbase(q, width, zprintb) }

// Tables of the Bernoulli numbers B(2), B(4), ... and Euler numbers E(2),
// E(4), ... computed so far.
var bernTable, eulerTable []*Number

// qbern returns the Bernoulli number with index z, or nil if z is too large.
func qbern(z zvalue) *Number {
	if zisone(z) {
		return qneghalf
	}
	if zisodd(z) || zisneg(z) {
		return qzero
	}
	if zge31b(z) {
		return nil
	}
	n := ztoi(z)
	if n == 0 {
		return qone
	}
	m := n>>1 - 1
	for k := len(bernTable); k <= m; k++ {
		nn, dd := 2*k+3, 1
		c := qinv(itoq(nn))
		s := qsub(qonehalf, c)
		for i := 0; i < k; i++ {
			for j := 0; j < 2; j++ {
				c = qdivi(qmuli(c, nn), dd)
				nn--
				dd++
			}
			s = qsub(s, qmul(c, bernTable[i]))
		}
		bernTable = append(bernTable, s)
	}
	return bernTable[m]
}

func qfreebern() { bernTable = nil }

// qeuler returns the Euler number with index z, or nil if z is too large.
func qeuler(z zvalue) *Number {
	if ziszero(z) {
		return qone
	}
	if zisodd(z) || zisneg(z) {
		return qzero
	}
	if zge31b(z) {
		return nil
	}
	m := ztoi(z)>>1 - 1
	for k := len(eulerTable); k <= m; k++ {
		nn, dd := 2*k+2, 1
		c, s := qone, qnegone
		for i := 0; i < k; i++ {
			for j := 0; j < 2; j++ {
				c = qdivi(qmuli(c, nn), dd)
				nn--
				dd++
			}
			s = qsub(s, qmul(c, eulerTable[i]))
		}
		eulerTable = append(eulerTable, s)
	}
	return eulerTable[m]
}

func qfreeeuler() { eulerTable = nil }

// Complex is a complex number; like Number it is immutable once published.
type Complex struct {
	real, imag *Number
}

var (
	czero   = &Complex{qzero, qzero}
	cone    = &Complex{qone, qzero}
	conei   = &Complex{qzero, qone}
	cnegone = &Complex{qnegone, qzero}
	cten    = &Complex{qten, qzero}
	ctwo    = &Complex{qtwo, qzero}
)

func comalloc() *Complex { return &Complex{qzero, qzero} }

func cisreal(c *Complex) bool   { return qiszero(c.imag) }
func cisimag(c *Complex) bool   { return qiszero(c.real) && !cisreal(c) }
func ciszero(c *Complex) bool   { return cisreal(c) && qiszero(c.real) }
func cisone(c *Complex) bool    { return cisreal(c) && qisone(c.real) }
func cisnegone(c *Complex) bool { return cisreal(c) && qisnegone(c.real) }
func cisrunit(c *Complex) bool  { return cisreal(c) && qisunit(c.real) }
func cisiunit(c *Complex) bool  { return qiszero(c.real) && qisunit(c.imag) }
func cisunit(c *Complex) bool   { return cisrunit(c) || cisiunit(c) }
func cistwo(c *Complex) bool    { return cisreal(c) && qistwo(c.real) }
func cisint(c *Complex) bool    { return qisint(c.real) && qisint(c.imag) }
func ciseven(c *Complex) bool   { return qiseven(c.real) && qiseven(c.imag) }
func cisodd(c *Complex) bool    { return qisodd(c.real) || qisodd(c.imag) }

// Caches of recently used constants and the epsilon they were computed for.
var (
	qlge                      = &Number{itoz(36744), itoz(25469)} // approximation of log2(e)
	ln10, ln10Epsilon         *Number
	ln2, ln2Epsilon           *Number
	lnN, lnNEpsilon           *Number
	cln10, cln2               *Complex
	cln10Epsilon, cln2Epsilon *Number
)

func qcopy(q *Number) *Number { return q }

// Flags for qparse.
const (
	QPF_SLASH = 0x1 // allow a slash for fractions
	QPF_IMAG  = 0x2 // allow a trailing i for imaginary numbers
)

// Cached values of pi and pi/180 and pi/200 for the epsilons they were
// computed with.
const (
	LAST_PI_EPSILON = iota
	LAST_PI_VALUE
	LAST_PI_DIV_180_EPSILON
	LAST_PI_DIV_180_VALUE
	LAST_PI_DIV_200_EPSILON
	LAST_PI_DIV_200_VALUE
	PI_CACHE_LEN
)

var pivalue [PI_CACHE_LEN]*Number

var (
	qtendivnine  = &Number{itoz(10), itoz(9)}
	qninedivten  = &Number{itoz(9), itoz(10)}
	qtwentyfour  = itoq(24)
	qthreesixty  = itoq(360)
	qfourhundred = itoq(400)
)

// freedNumbers holds numbers released with the free() builtin.  C calc
// keeps reference counts, so a number pointer (&*x) to a freed number
// reads as null there; this approximates that for numbers that are not
// constants of the program.
var freedNumbers = map[*Number]struct{}{}

func markFreed(q *Number) {
	if q == nil {
		return
	}
	for _, c := range consttable {
		if c == q {
			return
		}
	}
	switch q {
	case qzero, qone, qtwo, qten, qnegone, qonehalf, qneghalf:
		return
	}
	freedNumbers[q] = struct{}{}
}

func isFreed(q *Number) bool {
	_, ok := freedNumbers[q]
	return ok
}

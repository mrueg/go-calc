package calc

// qsincos: Evaluate and store in specified locations the sin and cos of a given
// number to accuracy corresponding to a specified number of binary digits.
func qsincos(q *Number, bitnum int, vs **Number, vc **Number) {
	var t int
	var X zvalue
	var ztmp1 zvalue
	var ztmp2 zvalue
	qtmp1 := qqabs(q)
	h := qilog2(qtmp1)
	k := bitnum + h + 1
	if k < 0 {
		(*vs) = qzero
		(*vc) = qone
		return
	}
	s := k
	if k != 0 {
		for {
			t = s
			s = (s + (k / s)) / 2
			if !(t > s) {
				break
			}
		}
	}
	s++
	if s < -h {
		s = -h
	}
	n := h + s
	m := bitnum + n
	for s > 0 {
		s >>= 1
		m++
	}
	qtmp1 = qscale(q, m-n)
	zquo(qtmp1.num, qtmp1.den, &X, conf.triground)
	if ziszero(X) {
		(*vs) = qzero
		(*vc) = qone
		return
	}
	cossum := zbitvalue(m)
	sinsum := zcopy(X)
	mul := zcopy(X)
	d := 1
	for {
		X = zsetsign(X, !zisneg(X))
		ztmp1 = zmul(X, mul)
		ztmp2 = zshift(ztmp1, -m)
		zdivi(ztmp2, preInc(&d), &X)
		if ziszero(X) {
			break
		}
		ztmp1 = zadd(cossum, X)
		cossum = ztmp1
		ztmp1 = zmul(X, mul)
		ztmp2 = zshift(ztmp1, -m)
		zdivi(ztmp2, preInc(&d), &X)
		if ziszero(X) {
			break
		}
		ztmp1 = zadd(sinsum, X)
		sinsum = ztmp1
	}
	for postDec(&n) > 0 {
		ztmp1 = zsquare(cossum)
		ztmp2 = zsquare(sinsum)
		ztmp3 := zsub(ztmp1, ztmp2)
		ztmp1 = zmul(cossum, sinsum)
		cossum = zshift(ztmp3, -m)
		sinsum = zshift(ztmp1, 1-m)
	}
	h = zlowbit(cossum)
	qtmp1 = qalloc()
	if m > h {
		qtmp1.num = zshift(cossum, -h)
		qtmp1.den = zbitvalue(m - h)
	} else {
		qtmp1.num = zshift(cossum, -m)
	}
	(*vc) = qtmp1
	h = zlowbit(sinsum)
	qtmp2 := qalloc()
	if m > h {
		qtmp2.num = zshift(sinsum, -h)
		qtmp2.den = zbitvalue(m - h)
	} else {
		qtmp2.num = zshift(sinsum, -m)
	}
	(*vs) = qtmp2
	return
}

// qcos: Calculate the cosine of a number to a near multiple of epsilon.
// This calls qsincos() and discards the value of sin.
func qcos(q *Number, epsilon *Number) *Number {
	var sin *Number
	var cos *Number
	if qiszero(epsilon) {
		mathError("Zero epsilon value for cosine")
	}
	if qiszero(q) {
		return qone
	}
	n := -qilog2(epsilon)
	if n < 0 {
		return qzero
	}
	qsincos(q, n+2, &sin, &cos)
	res := qmappr(cos, epsilon, conf.triground)
	return res
}

// qsin: This calls qsincos() and discards the value of cos.
func qsin(q *Number, epsilon *Number) *Number {
	var sin *Number
	var cos *Number
	if qiszero(epsilon) {
		mathError("Zero epsilon value for sine")
	}
	n := -qilog2(epsilon)
	if qiszero(q) || n < 0 {
		return qzero
	}
	qsincos(q, n+2, &sin, &cos)
	res := qmappr(sin, epsilon, conf.triground)
	return res
}

// qtan: Calculate the tangent function.
func qtan(q *Number, epsilon *Number) *Number {
	var sin *Number
	var cos *Number
	if qiszero(epsilon) {
		mathError("Zero epsilon value for tangent")
	}
	if qiszero(q) {
		return q
	}
	n := qilog2(epsilon)
	var k int
	if n > 0 {
		k = 4 + (n / 2)
	} else {
		k = 4
	}
	for {
		qsincos(q, (2*k)-n, &sin, &cos)
		if qiszero(cos) {
			k = (2 * k) - n + 4
			continue
		}
		m := -qilog2(cos)
		if m < k {
			break
		}
		k = m + 1
	}
	tan := qqdiv(sin, cos)
	res := qmappr(tan, epsilon, conf.triground)
	return res
}

// qcot: Calculate the cotangent function.
func qcot(q *Number, epsilon *Number) *Number {
	var sin *Number
	var cos *Number
	if qiszero(epsilon) {
		mathError("Zero epsilon value for cotangent")
	}
	if qiszero(q) {
		mathError("Zero argument for cotangent")
	}
	k := -qilog2(q)
	n := qilog2(epsilon)
	if k < 0 {
		if n > 0 {
			k = n / 2
		} else {
			k = 0
		}
	}
	k += 4
	for {
		qsincos(q, (2*k)-n, &sin, &cos)
		if qiszero(sin) {
			k = (2 * k) - n + 4
			continue
		}
		m := -qilog2(sin)
		if m < k {
			break
		}
		k = m + 1
	}
	cot := qqdiv(cos, sin)
	res := qmappr(cot, epsilon, conf.triground)
	return res
}

// qsec: Calculate the secant function.
func qsec(q *Number, epsilon *Number) *Number {
	var sin *Number
	var cos *Number
	if qiszero(epsilon) {
		mathError("Zero epsilon value for secant")
	}
	if qiszero(q) {
		return qone
	}
	n := qilog2(epsilon)
	var k int
	if n > 0 {
		k = 4 + (n / 2)
	} else {
		k = 4
	}
	for {
		qsincos(q, (2*k)-n, &sin, &cos)
		if qiszero(cos) {
			k = (2 * k) - n + 4
			continue
		}
		m := -qilog2(cos)
		if m < k {
			break
		}
		k = m + 1
	}
	sec := qinv(cos)
	res := qmappr(sec, epsilon, conf.triground)
	return res
}

// qcsc: Calculate the cosecant function.
func qcsc(q *Number, epsilon *Number) *Number {
	var sin *Number
	var cos *Number
	if qiszero(epsilon) {
		mathError("Zero epsilon value for cosecant")
	}
	if qiszero(q) {
		mathError("Zero argument for cosecant")
	}
	k := -qilog2(q)
	n := qilog2(epsilon)
	if k < 0 {
		if n > 0 {
			k = n / 2
		} else {
			k = 0
		}
	}
	k += 4
	for {
		qsincos(q, (2*k)-n, &sin, &cos)
		if qiszero(sin) {
			k = (2 * k) - n + 4
			continue
		}
		m := -qilog2(sin)
		if m < k {
			break
		}
		k = m + 1
	}
	csc := qinv(sin)
	res := qmappr(csc, epsilon, conf.triground)
	return res
}

// qasin: Calculate the arcsine function.
// The result is in the range -pi/2 to pi/2.
func qasin(q *Number, epsilon *Number) *Number {
	var qtmp1 *Number
	var qtmp2 *Number
	var epsilon1 *Number
	if qiszero(epsilon) {
		mathError("Zero epsilon value for asin")
	}
	if qiszero(q) {
		return qzero
	}
	ztmp := q.num
	neg := zisneg(ztmp)
	ztmp = zabs(ztmp)
	r := zrel(ztmp, q.den)
	if r > 0 {
		return nil
	}
	if r == 0 {
		epsilon1 = qscale(epsilon, 1)
		qtmp2 = qpi(epsilon1)
		qtmp1 = qscale(qtmp2, -1)
	} else {
		epsilon1 = qscale(epsilon, -2)
		qtmp1 = qalloc()
		qtmp1.num = zsquare(q.num)
		ztmp = zsquare(q.den)
		qtmp1.den = zsub(ztmp, qtmp1.num)
		qtmp2 = qsqrt(qtmp1, epsilon1, conf.triground)
		qtmp1 = qatan(qtmp2, epsilon)
	}
	if neg {
		qtmp2 = qneg(qtmp1)
		return qtmp2
	}
	return qtmp1
}

// qacos: Calculate the acos function.
// The result is in the range 0 to pi.
func qacos(q *Number, epsilon *Number) *Number {
	if qiszero(epsilon) {
		mathError("Zero epsilon value for acos")
	}
	if qisone(q) {
		return qzero
	}
	if qisnegone(q) {
		return qpi(epsilon)
	}
	z := q.num
	z = zabs(z)
	if zrel(z, q.den) > 0 {
		return nil
	}
	epsilon1 := qscale(epsilon, -3)
	q1 := qalloc()
	q1.num = zsub(q.den, q.num)
	q1.den = zadd(q.den, q.num)
	q2 := qsqrt(q1, epsilon1, conf.triground)
	epsilon1 = qscale(epsilon, -1)
	q1 = qatan(q2, epsilon1)
	q2 = qscale(q1, 1)
	return q2
}

// qatan: Calculate the arctangent function to the nearest or next to nearest
// multiple of epsilon.  Algorithm uses
//
//	atan(x) = 2 * atan(x/(1 + sqrt(1+x^2)))
//
// to reduce x to a small value and then
//
//	atan(x) = x - x^3/3 + ...
func qatan(q *Number, epsilon *Number) *Number {
	var X zvalue
	var term zvalue
	var ztmp1 zvalue
	var sign bool
	if qiszero(epsilon) {
		mathError("Zero epsilon value for arctangent")
	}
	if qiszero(q) {
		return qzero
	}
	m := 12 - qilog2(epsilon)
	if m < 8 {
		m = 8
	}
	qtmp := qscale(q, m)
	zquo(qtmp.num, qtmp.den, &X, conf.triground)
	D := zbitvalue(m)
	DD := zsquare(D)
	i := 4
	for postDec(&i) > 0 && !ziszero(X) {
		ztmp1 = zsquare(X)
		ztmp2 := zadd(ztmp1, DD)
		zsqrt(ztmp2, &ztmp1, conf.triground)
		ztmp2 = zadd(ztmp1, D)
		ztmp1 = zshift(X, m)
		zquo(ztmp1, ztmp2, &X, conf.triground)
	}
	if ziszero(X) {
		return qzero
	}
	sum := zcopy(X)
	ztmp1 = zsquare(X)
	mul := zshift(ztmp1, -m)
	var d uint64
	d = 3
	sign = !zisneg(X)
	for {
		if d > BASE {
			mathError("Too many terms required for atan")
		}
		ztmp1 = zmul(X, mul)
		X = zshift(ztmp1, -m)
		zdivi(X, int(d), &term)
		if ziszero(term) {
			break
		}
		term = zsetsign(term, sign)
		ztmp1 = zadd(sum, term)
		sum = ztmp1
		sign = !sign
		d += 2
	}
	qtmp = qalloc()
	k := zlowbit(sum)
	if k != 0 {
		qtmp.num = zshift(sum, -k)
	} else {
		qtmp.num = sum
	}
	qtmp.den = zbitvalue((m - 4) - k)
	res := qmappr(qtmp, epsilon, conf.triground)
	return res
}

// qasec: Inverse secant function
func qasec(q *Number, epsilon *Number) *Number {
	tmp := qinv(q)
	res := qacos(tmp, epsilon)
	return res
}

// qacsc: Inverse cosecant function
func qacsc(q *Number, epsilon *Number) *Number {
	tmp := qinv(q)
	res := qasin(tmp, epsilon)
	return res
}

// qacot: Inverse cotangent function
func qacot(q *Number, epsilon *Number) *Number {
	var tmp1 *Number
	var tmp2 *Number
	var epsilon1 *Number
	if qiszero(epsilon) {
		mathError("Zero epsilon for acot")
	}
	if qiszero(q) {
		epsilon1 = qscale(epsilon, 1)
		tmp1 = qpi(epsilon1)
		tmp2 = qscale(tmp1, -1)
		return tmp2
	}
	tmp1 = qinv(q)
	if !qisneg(q) {
		tmp2 = qatan(tmp1, epsilon)
		return tmp2
	}
	epsilon1 = qscale(epsilon, -2)
	tmp2 = qatan(tmp1, epsilon1)
	tmp1 = qpi(epsilon1)
	tmp3 := qqadd(tmp1, tmp2)
	tmp1 = qmappr(tmp3, epsilon, conf.triground)
	return tmp1
}

// qatan2: Calculate the angle which is determined by the point (x,y).
// This is the same as atan(y/x) for positive x, but is continuous
// except for y = 0, x <= 0.  By convention, y is the first argument.
// For all x, y, -pi < atan2 <= pi.  For example, qatan2(1, -1) = 3/4 * pi.
func qatan2(qy *Number, qx *Number, epsilon *Number) *Number {
	var tmp1 *Number
	var tmp2 *Number
	if qiszero(epsilon) {
		mathError("Zero epsilon value for atan2")
	}
	if qiszero(qy) && qiszero(qx) {
		return qzero
	}
	if qiszero(qy) && qisneg(qx) {
		return qpi(epsilon)
	}
	if !qisneg(qx) && !qiszero(qx) {
		if qiszero(qy) {
			return qzero
		}
		tmp1 = qqdiv(qy, qx)
		tmp2 = qatan(tmp1, epsilon)
		return tmp2
	}
	epsilon2 := qscale(epsilon, -4)
	tmp1 = qqdiv(qx, qy)
	tmp2 = qsquare(tmp1)
	tmp3 := qqadd(tmp2, qone)
	tmp2 = qsqrt(tmp3, epsilon2, 24|(b2i(zisneg(qy.num))*64))
	tmp3 = qsub(tmp2, tmp1)
	epsilon2 = qscale(epsilon, -1)
	tmp1 = qatan(tmp3, epsilon2)
	tmp2 = qscale(tmp1, 1)
	return tmp2
}

// qpi: Calculate the value of pi to within the required epsilon.
// This uses the following formula which only needs integer calculations
// except for the final operation:
//
//	pi = 1 / SUMOF(comb(2 * N, N) ^ 3 * (42 * N + 5) / 2 ^ (12 * N + 4)),
//
// where the summation runs from N=0.  This formula gives about 6 bits of
// accuracy per term.  Since the denominator for each term is a power of two,
// we can simply use shifts to sum the terms.  The combinatorial numbers
// in the formula are calculated recursively using the formula:
//
//	comb(2*(N+1), N+1) = 2 * comb(2 * N, N) * (2 * N + 1) / N.
func qpi(epsilon *Number) *Number {
	var tmp1 zvalue
	var qtmp Number
	var t int
	if qiszero(epsilon) {
		mathError("zero epsilon value for pi")
	}
	if pivalue[LAST_PI_EPSILON] != nil && pivalue[LAST_PI_VALUE] != nil && epsilon == pivalue[LAST_PI_EPSILON] {
		return pivalue[LAST_PI_VALUE]
	}
	bits := -qilog2(epsilon) + 4
	if bits < 4 {
		bits = 4
	}
	var comb zvalue
	comb = one
	sum := itoz(5)
	N := 0
	shift := 4
	for {
		t = 1 + (preInc(&N) & 0x1)
		zdivi(comb, N/(3-t), &tmp1)
		comb = zmuli(tmp1, t*(2*N-1))
		tmp1 = zsquare(comb)
		tmp2 := zmul(comb, tmp1)
		tmp1 = zmuli(tmp2, (42*N)+5)
		tmp2 = zshift(sum, 12)
		sum = zadd(tmp1, tmp2)
		t = zhighbit(tmp1)
		shift += 12
		if !((shift - t) < bits) {
			break
		}
	}
	qtmp.num = one
	qtmp.den = sum
	t1 := qscale(&qtmp, shift)
	r := qmappr(t1, epsilon, conf.triground)
	pivalue[LAST_PI_EPSILON] = epsilon
	pivalue[LAST_PI_VALUE] = r
	return r
}

// qpidiv180: calculate pi / 180
//
// This function returns pi/180 as used to covert between radians and degrees.
func qpidiv180(epsilon *Number) *Number {
	if qiszero(epsilon) {
		mathError("zero epsilon value for qpidiv180")
	}
	if pivalue[LAST_PI_DIV_180_EPSILON] != nil && pivalue[LAST_PI_DIV_180_VALUE] != nil && epsilon == pivalue[LAST_PI_DIV_180_EPSILON] {
		return pivalue[LAST_PI_DIV_180_VALUE]
	}
	pi := qpi(epsilon)
	pidiv180 := qdivi(pi, 180)
	pivalue[LAST_PI_DIV_180_EPSILON] = epsilon
	pivalue[LAST_PI_DIV_180_VALUE] = pidiv180
	return pidiv180
}

// qpidiv200: calculate pi / 200
//
// This function returns pi/200 as used to covert between radians and gradians.
func qpidiv200(epsilon *Number) *Number {
	if qiszero(epsilon) {
		mathError("zero epsilon value for qpidiv200")
	}
	if pivalue[LAST_PI_DIV_200_EPSILON] != nil && pivalue[LAST_PI_DIV_200_VALUE] != nil && epsilon == pivalue[LAST_PI_DIV_200_EPSILON] {
		return pivalue[LAST_PI_DIV_200_VALUE]
	}
	pi := qpi(epsilon)
	pidiv200 := qdivi(pi, 200)
	pivalue[LAST_PI_DIV_200_EPSILON] = epsilon
	pivalue[LAST_PI_DIV_200_VALUE] = pidiv200
	return pidiv200
}

// qexp: Calculate the exponential function to the nearest or next to nearest
// multiple of the positive number epsilon.
func qexp(q *Number, epsilon *Number) *Number {
	if qiszero(epsilon) {
		mathError("Zero epsilon value for exp")
	}
	if qiszero(q) {
		return qone
	}
	tmp1 := qmul(q, qlge)
	m := qtoi(tmp1)
	if m > (1 << 30) {
		return nil
	}
	n := qilog2(epsilon)
	if m < n {
		return qzero
	}
	tmp1 = qqabs(q)
	tmp2 := qexprel(tmp1, (m-n)+1)
	if tmp2 == nil {
		return nil
	}
	if qisneg(q) {
		tmp1 = qinv(tmp2)
		tmp2 = tmp1
	}
	tmp1 = qmappr(tmp2, epsilon, conf.triground)
	return tmp1
}

// qexprel: Calculate the exponential function with relative error corresponding
// to a specified number of significant bits
// Requires *q >= 0, bitnum >= 0.
// This returns NULL if more than 2^30 working bits would be required.
func qexprel(q *Number, bitnum int) *Number {
	var t int
	var X zvalue
	var ztmp1 zvalue
	h := qilog2(q)
	k := bitnum + h + 1
	if k < 0 {
		return qone
	}
	s := k
	if k != 0 {
		for {
			t = s
			s = (s + (k / s)) / 2
			if !(t > s) {
				break
			}
		}
	}
	s++
	if s < -h {
		s = -h
	}
	n := h + s
	m := bitnum + n
	if m > (1 << 30) {
		return nil
	}
	for s > 0 {
		s >>= 1
		m++
	}
	qtmp1 := qscale(q, m-n)
	zquo(qtmp1.num, qtmp1.den, &X, conf.triground)
	if ziszero(X) {
		return qone
	}
	sum := zbitvalue(m)
	term := zcopy(X)
	d := 1
	for {
		ztmp1 = zadd(sum, term)
		sum = ztmp1
		ztmp1 = zmul(term, X)
		ztmp2 := zshift(ztmp1, -m)
		zdivi(ztmp2, preInc(&d), &term)
		if !(!ziszero(term)) {
			break
		}
	}
	k = 0
	B := zbitvalue((2 * m) + 1)
	for postDec(&n) > 0 {
		k *= 2
		ztmp1 = zsquare(sum)
		if zrel(ztmp1, B) >= 0 {
			sum = zshift(ztmp1, -m-1)
			k++
		} else {
			sum = zshift(ztmp1, -m)
		}
	}
	h = zlowbit(sum)
	qtmp1 = qalloc()
	if m > (h + k) {
		qtmp1.num = zshift(sum, -h)
		qtmp1.den = zbitvalue((m - h) - k)
	} else {
		qtmp1.num = zshift(sum, k-m)
	}
	return qtmp1
}

// qln: Calculate the natural logarithm of a number accurate to the specified
// positive epsilon.
func qln(q *Number, epsilon *Number) *Number {
	var term zvalue
	var X zvalue
	var qtmp *Number
	if qiszero(q) {
		mathError("ln of 0")
	}
	if qiszero(epsilon) {
		mathError("Zero epsilon value for ln")
	}
	if qisunit(q) {
		return qzero
	}
	q = qqabs(q)
	neg := zrel(q.num, q.den) < 0
	if neg {
		qtmp = qinv(q)
		q = qtmp
	}
	k := qilog2(q)
	m := -qilog2(epsilon)
	if m < 0 {
		m = 0
	}
	h := k
	for h > 0 {
		h /= 2
		m++
	}
	m += 18
	qtmp = qscale(q, m-k)
	zquo(qtmp.num, qtmp.den, &X, conf.triground)
	D := zbitvalue(m)
	ztmp := zbitvalue(m - 8)
	B := zadd(D, ztmp)
	n := 1
	for k > 0 || zrel(X, B) > 0 {
		n++
		ztmp = zshift(X, m+(k&1))
		zsqrt(ztmp, &X, conf.triground)
		k /= 2
	}
	pow := zsub(X, D)
	mul := zadd(X, D)
	ztmp = zshift(pow, m)
	zquo(ztmp, mul, &pow, conf.triground)
	sum := zcopy(pow)
	ztmp = zsquare(pow)
	mul = zshift(ztmp, -m)
	d := 1
	for {
		ztmp = zmul(pow, mul)
		pow = zshift(ztmp, -m)
		d += 2
		zdivi(pow, d, &term)
		if ziszero(term) {
			break
		}
		ztmp = zadd(sum, term)
		sum = ztmp
	}
	qtmp = qalloc()
	k = zlowbit(sum)
	sum = zsetsign(sum, neg)
	if (k + n) >= m {
		qtmp.num = zshift(sum, n-m)
	} else {
		if k != 0 {
			qtmp.num = zshift(sum, -k)
		} else {
			qtmp.num = sum
		}
		qtmp.den = zbitvalue((m - k) - n)
	}
	res := qmappr(qtmp, epsilon, conf.triground)
	return res
}

// qlog: Calculate the base 10 logarithm
//
//	log(q) = ln(q) / ln(10)
func qlog(q *Number, epsilon *Number) *Number {
	var is10Power bool
	needNewLn10 := b2i(true)
	if qiszero(q) {
		mathError("log of 0")
	}
	if qiszero(epsilon) {
		mathError("Zero epsilon value for log")
	}
	if qisint(q) && qispos(q) && !zge8192b(q.num) && ziseven(q.num) {
		ilog10 := zlog10(q.num, &is10Power)
		if is10Power {
			return itoq(ilog10)
		}
	}
	lnQ := qln(q, epsilon)
	if qiszero(lnQ) {
		return lnQ
	}
	if ln10Epsilon == nil {
		ln10Epsilon = qcopy(epsilon)
	} else if qcmp(ln10Epsilon, epsilon) {
		ln10Epsilon = qcopy(epsilon)
	} else if ln10 != nil {
		needNewLn10 = b2i(false)
	}
	if needNewLn10 != 0 {
		ln10 = qln(qten, ln10Epsilon)
	}
	ret := qqdiv(lnQ, ln10)
	return ret
}

// qlog2: Calculate the base 2 logarithm
//
//	log(q) = ln(q) / ln(2)
func qlog2(q *Number, epsilon *Number) *Number {
	needNewLn2 := b2i(true)
	if qiszero(q) {
		mathError("log2 of 0")
	}
	if qiszero(epsilon) {
		mathError("Zero epsilon value for log2")
	}
	ret := qalloc()
	if qispowerof2(q, &ret) {
		return ret
	}
	lnQ := qln(q, epsilon)
	if qiszero(lnQ) {
		return lnQ
	}
	if ln2Epsilon == nil {
		ln2Epsilon = qcopy(epsilon)
	} else if qcmp(ln2Epsilon, epsilon) {
		ln2Epsilon = qcopy(epsilon)
	} else if ln2 != nil {
		needNewLn2 = b2i(false)
	}
	if needNewLn2 != 0 {
		ln2 = qln(qtwo, ln2Epsilon)
	}
	ret = qqdiv(lnQ, ln2)
	return ret
}

// qlogn: Calculate the base n logarithm
//
//	logn(q, n) = ln(q) / ln(n)
func qlogn(q *Number, n *Number, epsilon *Number) *Number {
	needNewLnN := b2i(true)
	if qiszero(q) {
		mathError("log base n of 0")
	}
	if qiszero(epsilon) {
		mathError("Zero epsilon value for logn")
	}
	if qiszero(n) {
		mathError("invalid logarithm base of 0 for logn")
	}
	if qisone(n) {
		mathError("invalid logarithm base of 1 for logn")
	}
	ret := qalloc()
	if qispowerof2(q, &ret) {
		return ret
	}
	lnQ := qln(q, epsilon)
	if qiszero(lnQ) {
		return lnQ
	}
	if lnNEpsilon == nil {
		lnNEpsilon = qcopy(epsilon)
	} else if qcmp(lnNEpsilon, epsilon) {
		lnNEpsilon = qcopy(epsilon)
	} else if lnN != nil {
		needNewLnN = b2i(false)
	}
	if needNewLnN != 0 {
		lnN = qln(qtwo, lnNEpsilon)
	}
	ret = qqdiv(lnQ, lnN)
	return ret
}

// qpower: Calculate the result of raising one number to the power of another.
// The result is calculated to the nearest or next to nearest multiple of
// epsilon.
func qpower(q1 *Number, q2 *Number, epsilon *Number) *Number {
	var tmp1 *Number
	var tmp2 *Number
	var q1tmp *Number
	var q2tmp *Number
	if qiszero(epsilon) {
		mathError("Zero epsilon for power")
	}
	if qiszero(q1) && qisneg(q2) {
		mathError("Negative power of zero")
	}
	if qiszero(q2) || qisone(q1) {
		return qone
	}
	if qiszero(q1) {
		return qzero
	}
	if qisneg(q1) {
		mathError("Negative base for qpower")
	}
	if qisone(q2) {
		return qmappr(q1, epsilon, conf.triground)
	}
	if zrel(q1.num, q1.den) < 0 {
		q1tmp = qinv(q1)
		q2tmp = qneg(q2)
	} else {
		q1tmp = q1
		q2tmp = q2
	}
	if qisone(q2tmp) {
		q2tmp = qmappr(q1tmp, epsilon, conf.triground)
		return q2tmp
	}
	m := qilog2(q1tmp)
	n := qilog2(epsilon)
	if qisneg(q2tmp) {
		if m > 0 {
			tmp1 = itoq(m)
			tmp2 = qmul(tmp1, q2tmp)
			m = qtoi(tmp2)
		} else {
			tmp1 = qdec(q1tmp)
			tmp2 = qqdiv(tmp1, q1tmp)
			tmp1 = qmul(tmp2, q2tmp)
			tmp2 = qmul(tmp1, qlge)
			m = qtoi(tmp2)
		}
	} else {
		if m > 0 {
			tmp1 = itoq(m + 1)
			tmp2 = qmul(tmp1, q2tmp)
			m = qtoi(tmp2)
		} else {
			tmp1 = qdec(q1tmp)
			tmp2 = qmul(tmp1, q2tmp)
			tmp1 = qmul(tmp2, qlge)
			m = qtoi(tmp1)
		}
	}
	if m > (1 << 30) {
		return nil
	}
	m += 1
	if m < n {
		return qzero
	}
	tmp1 = qqdiv(epsilon, q2tmp)
	tmp2 = qscale(tmp1, -m-4)
	epsilon2 := qqabs(tmp2)
	tmp1 = qln(q1tmp, epsilon2)
	tmp2 = qmul(tmp1, q2tmp)
	if qisneg(tmp2) {
		tmp1 = qneg(tmp2)
		tmp2 = qexprel(tmp1, (m-n)+3)
		if tmp2 == nil {
			return nil
		}
		tmp1 = qinv(tmp2)
	} else {
		tmp1 = qexprel(tmp2, (m-n)+3)
		if tmp1 == nil {
			return nil
		}
	}
	tmp2 = qmappr(tmp1, epsilon, conf.triground)
	return tmp2
}

// qroot: Calculate the K-th root of a number to within the specified accuracy.
func qroot(q1 *Number, q2 *Number, epsilon *Number) *Number {
	if qiszero(epsilon) {
		mathError("Zero epsilon for root")
	}
	if qisneg(q2) || qiszero(q2) || qisfrac(q2) {
		mathError("Taking bad root of number")
	}
	if qiszero(q1) || qisone(q1) || qisone(q2) {
		return q1
	}
	if qistwo(q2) {
		return qsqrt(q1, epsilon, conf.triground)
	}
	neg := b2i(qisneg(q1))
	if neg != 0 {
		if ziseven(q2.num) {
			mathError("Taking even root of negative number")
		}
		q1 = qqabs(q1)
	}
	tmp2 := qinv(q2)
	tmp1 := qpower(q1, tmp2, epsilon)
	if tmp1 == nil {
		return nil
	}
	if neg != 0 {
		tmp2 = qneg(tmp1)
		tmp1 = tmp2
	}
	return tmp1
}

// qcosh: Calculate the hyperbolic cosine function to the nearest or next to
// nearest multiple of epsilon.
// This is calculated using cosh(x) = (exp(x) + 1/exp(x))/2;
func qcosh(q *Number, epsilon *Number) *Number {
	epsilon1 := qscale(epsilon, -2)
	tmp1 := qqabs(q)
	tmp2 := qexp(tmp1, epsilon1)
	if tmp2 == nil {
		return nil
	}
	tmp1 = qinv(tmp2)
	tmp3 := qqadd(tmp1, tmp2)
	tmp1 = qscale(tmp3, -1)
	tmp2 = qmappr(tmp1, epsilon, conf.triground)
	return tmp2
}

// qsinh: Calculate the hyperbolic sine to the nearest or next to nearest
// multiple of epsilon.
// This is calculated using sinh(x) = (exp(x) - 1/exp(x))/2.
func qsinh(q *Number, epsilon *Number) *Number {
	if qiszero(q) {
		return qzero
	}
	epsilon1 := qscale(epsilon, -3)
	tmp1 := qqabs(q)
	tmp2 := qexp(tmp1, epsilon1)
	if tmp2 == nil {
		return nil
	}
	tmp1 = qinv(tmp2)
	var tmp3 *Number
	if qispos(q) {
		tmp3 = qsub(tmp2, tmp1)
	} else {
		tmp3 = qsub(tmp1, tmp2)
	}
	tmp1 = qscale(tmp3, -1)
	tmp2 = qmappr(tmp1, epsilon, conf.triground)
	return tmp2
}

// qtanh: Calculate the hyperbolic tangent to the nearest or next to nearest
// multiple of epsilon.
// This is calculated using the formulae:
//
//	tanh(x) = 1 or -1 for very large abs(x)
//	tanh(x) = (+ or -)(1 - 2 * exp(2 * x))  for large abx(x)
//	tanh(x) = (exp(2*x) - 1)/(exp(2*x) + 1) otherwise
func qtanh(q *Number, epsilon *Number) *Number {
	n := qilog2(epsilon)
	if n > 0 || qiszero(q) {
		return qzero
	}
	n = -n
	tmp1 := qqabs(q)
	tmp2 := qmul(tmp1, qlge)
	m := qtoi(tmp2)
	if m > (1 + (n / 2)) {
		if zisneg(q.num) {
			return qnegone
		}
		return qone
	}
	tmp2 = qscale(tmp1, 1)
	tmp1 = qexprel(tmp2, 2+n)
	if m > (1 + (n / 4)) {
		tmp2 = qqdiv(qtwo, tmp1)
		tmp1 = qsub(qone, tmp2)
	} else {
		tmp2 = qdec(tmp1)
		tmp3 := qinc(tmp1)
		tmp1 = qqdiv(tmp2, tmp3)
	}
	tmp2 = qmappr(tmp1, epsilon, conf.triground)
	if qisneg(q) {
		tmp1 = qneg(tmp2)
		return tmp1
	}
	return tmp2
}

// qcoth: Hyperbolic cotangent.
// Calculated using coth(x) = 1 + 2/(exp(2*x) - 1)
func qcoth(q *Number, epsilon *Number) *Number {
	if qiszero(epsilon) {
		mathError("Zero epsilon value for coth")
	}
	if qiszero(q) {
		mathError("Zero argument for coth")
	}
	tmp1 := qscale(q, 1)
	tmp2 := qqabs(tmp1)
	k := qilog2(tmp2)
	n := qilog2(epsilon)
	if k > 0 {
		tmp1 = qmul(qlge, tmp2)
		k = qtoi(tmp1)
	} else {
		k = 2 * k
	}
	k = (4 - k) - n
	if k < 4 {
		k = 4
	}
	tmp1 = qexprel(tmp2, k)
	tmp2 = qdec(tmp1)
	if qiszero(tmp2) {
		mathError("This should not happen ????")
	}
	tmp1 = qinv(tmp2)
	tmp2 = qscale(tmp1, 1)
	tmp1 = qinc(tmp2)
	if qisneg(q) {
		tmp2 = qneg(tmp1)
		tmp1 = tmp2
	}
	res := qmappr(tmp1, epsilon, conf.triground)
	return res
}

func qsech(q *Number, epsilon *Number) *Number {
	var tmp2 *Number
	if qiszero(epsilon) {
		mathError("Zero epsilon value for sech")
	}
	if qiszero(q) {
		return qone
	}
	tmp1 := qqabs(q)
	k := 0
	if zrel(tmp1.num, tmp1.den) >= 0 {
		tmp2 = qmul(qlge, tmp1)
		k = qtoi(tmp2)
	}
	n := qilog2(epsilon)
	if (k + n) > 1 {
		return qzero
	}
	tmp2 = qexprel(tmp1, (4-k)-n)
	tmp1 = qinv(tmp2)
	tmp3 := qqadd(tmp1, tmp2)
	tmp1 = qinv(tmp3)
	tmp2 = qscale(tmp1, 1)
	res := qmappr(tmp2, epsilon, conf.triground)
	return res
}

func qcsch(q *Number, epsilon *Number) *Number {
	var tmp2 *Number
	var tmp3 *Number
	var k int
	if qiszero(epsilon) {
		mathError("Zero epsilon value for csch")
	}
	if qiszero(q) {
		mathError("Zero argument for csch")
	}
	n := qilog2(epsilon)
	tmp1 := qqabs(q)
	if zrel(tmp1.num, tmp1.den) >= 0 {
		tmp2 = qmul(qlge, tmp1)
		k = qtoi(tmp2)
	} else {
		k = 2 * qilog2(tmp1)
	}
	if (k + n) >= 1 {
		return qzero
	}
	tmp2 = qexprel(tmp1, (4-k)-n)
	tmp1 = qinv(tmp2)
	if qisneg(q) {
		tmp3 = qsub(tmp1, tmp2)
	} else {
		tmp3 = qsub(tmp2, tmp1)
	}
	tmp1 = qinv(tmp3)
	tmp2 = qscale(tmp1, 1)
	res := qmappr(tmp2, epsilon, conf.triground)
	return res
}

// qacosh: Compute the hyperbolic arccosine within the specified accuracy.
// This is calculated using the formula:
//
//	acosh(x) = ln(x + sqrt(x^2 - 1)).
func qacosh(q *Number, epsilon *Number) *Number {
	if qiszero(epsilon) {
		mathError("Zero epsilon value for acosh")
	}
	if qisone(q) {
		return qzero
	}
	if zrel(q.num, q.den) < 0 {
		return nil
	}
	n := qilog2(epsilon)
	epsilon1 := qbitvalue(n - 3)
	tmp1 := qsquare(q)
	tmp2 := qdec(tmp1)
	tmp1 = qsqrt(tmp2, epsilon1, conf.triground)
	tmp2 = qqadd(tmp1, q)
	tmp1 = qln(tmp2, epsilon1)
	tmp2 = qmappr(tmp1, epsilon, conf.triground)
	return tmp2
}

// qasinh: Compute the hyperbolic arcsine within the specified accuracy.
// This is calculated using the formula:
//
//	asinh(x) = ln(x + sqrt(x^2 + 1)).
func qasinh(q *Number, epsilon *Number) *Number {
	if qiszero(epsilon) {
		mathError("Zero epsilon value for asinh")
	}
	if qiszero(q) {
		return qzero
	}
	neg := qisneg(q)
	q = qqabs(q)
	n := qilog2(epsilon)
	epsilon1 := qbitvalue(n - 3)
	tmp1 := qsquare(q)
	tmp2 := qinc(tmp1)
	tmp1 = qsqrt(tmp2, epsilon1, conf.triground)
	tmp2 = qqadd(tmp1, q)
	tmp1 = qln(tmp2, epsilon1)
	tmp2 = qmappr(tmp1, epsilon, conf.triground)
	if neg {
		tmp1 = qneg(tmp2)
		return tmp1
	}
	return tmp2
}

// qatanh: Compute the hyperbolic arctangent within the specified accuracy.
// This is calculated using the formula:
//
//	atanh(x) = ln((1 + x) / (1 - x)) / 2.
func qatanh(q *Number, epsilon *Number) *Number {
	if qiszero(epsilon) {
		mathError("Zero epsilon value for atanh")
	}
	if qiszero(q) {
		return qzero
	}
	z := q.num
	z = zabs(z)
	if zrel(z, q.den) >= 0 {
		return nil
	}
	tmp1 := qinc(q)
	tmp2 := qsub(qone, q)
	tmp3 := qqdiv(tmp1, tmp2)
	epsilon1 := qscale(epsilon, 1)
	tmp1 = qln(tmp3, epsilon1)
	tmp2 = qscale(tmp1, -1)
	return tmp2
}

// qasech: Inverse hyperbolic secant function
func qasech(q *Number, epsilon *Number) *Number {
	tmp := qinv(q)
	res := qacosh(tmp, epsilon)
	return res
}

// qacsch: Inverse hyperbolic cosecant function
func qacsch(q *Number, epsilon *Number) *Number {
	tmp := qinv(q)
	res := qasinh(tmp, epsilon)
	return res
}

// qacoth: Inverse hyperbolic cotangent function
func qacoth(q *Number, epsilon *Number) *Number {
	tmp := qinv(q)
	res := qatanh(tmp, epsilon)
	return res
}

// qversin: versed trigonometric sine
//
// This uses the formula:
//
//	versin(x) = 1 - cos(x)
//
// given:
//
//	q           real value to pass to the trig function
//	epsilon     error tolerance / precision for trig calculation
//
// returns:
//
//	real value result of trig function on q with error epsilon
func qversin(q *Number, epsilon *Number) *Number {
	qtmp := qcos(q, epsilon)
	res := qsub(qone, qtmp)
	return res
}

// qaversinOrNULL: return NULL or non-complex inverse versed trigonometric sine
//
// This uses the formula:
//
//	aversin(x) = acos(1 - x)
//
// given:
//
//	q           real value to pass to the trig function
//	epsilon     error tolerance / precision for trig calculation
//
// returns:
//
//	!= NULL ==> real value result of trig function on q with error epsilon,
//	NULL    ==> trig function value cannot be expressed as a NUMBER
//
// NOTE: If this function returns NULL, consider calling the equivalent
//
//	COMPLEX function from comfunc.c.  See the help file for the
//	related builtin for details.
func qaversinOrNULL(q *Number, epsilon *Number) *Number {
	qtmp := qsub(qone, q)
	res := qacos(qtmp, epsilon)
	if res == nil {
		return nil
	}
	return res
}

// qaversin: non-complex inverse versed trigonometric sine
//
// This uses the formula:
//
//	aversin(x) = acos(1 - x)
//
// given:
//
//	q           real value to pass to the trig function
//	epsilon     error tolerance / precision for trig calculation
//
// returns:
//
//	real value result of trig function on q with error epsilon
func qaversin(q *Number, epsilon *Number) *Number {
	res := qaversinOrNULL(q, epsilon)
	if res == nil {
		mathError("cannot compute inverse cosine for aversin")
	}
	return res
}

// qcoversin: coversed trigonometric sine
//
// This uses the formula:
//
//	coversin((x) = 1 - sin(x)
//
// given:
//
//	q           real value to pass to the trig function
//	epsilon     error tolerance / precision for trig calculation
//
// returns:
//
//	real value result of trig function on q with error epsilon
func qcoversin(q *Number, epsilon *Number) *Number {
	qtmp := qsin(q, epsilon)
	res := qsub(qone, qtmp)
	return res
}

// qacoversinOrNULL: return NULL or non-complex inverse coversed trigonometric sine
//
// This uses the formula:
//
//	acoversin(x) = asin(1 - x)
//
// given:
//
//	q           real value to pass to the trig function
//	epsilon     error tolerance / precision for trig calculation
//
// returns:
//
//	real value result of trig function on q with error epsilon
//
// returns:
//
//	!= NULL ==> real value result of trig function on q with error epsilon,
//	NULL    ==> trig function value cannot be expressed as a NUMBER
//
// NOTE: If this function returns NULL, consider calling the equivalent
//
//	COMPLEX function from comfunc.c.  See the help file for the
//	related builtin for details.
func qacoversinOrNULL(q *Number, epsilon *Number) *Number {
	qtmp := qsub(qone, q)
	res := qasin(qtmp, epsilon)
	if res == nil {
		return nil
	}
	return res
}

// qacoversin: non-complex inverse coversed trigonometric sine
//
// This uses the formula:
//
//	acoversin(x) = asin(1 - x)
//
// given:
//
//	q           real value to pass to the trig function
//	epsilon     error tolerance / precision for trig calculation
//
// returns:
//
//	real value result of trig function on q with error epsilon
func qacoversin(q *Number, epsilon *Number) *Number {
	res := qacoversinOrNULL(q, epsilon)
	if res == nil {
		mathError("cannot compute inverse sine for acoversin")
	}
	return res
}

// qvercos: versed trigonometric cosine
//
// This uses the formula:
//
//	vercos(x) = 1 + cos(x)
//
// given:
//
//	q           real value to pass to the trig function
//	epsilon     error tolerance / precision for trig calculation
//
// returns:
//
//	real value result of trig function on q with error epsilon
func qvercos(q *Number, epsilon *Number) *Number {
	qtmp := qcos(q, epsilon)
	res := qqadd(qone, qtmp)
	return res
}

// qavercosOrNULL: return NULL or non-complex inverse versed trigonometric cosine
//
// This uses the formula:
//
//	avercos(x) = acos(x - 1)
//
// given:
//
//	q           real value to pass to the trig function
//	epsilon     error tolerance / precision for trig calculation
//
// returns:
//
//	!= NULL ==> real value result of trig function on q with error epsilon,
//	NULL    ==> trig function value cannot be expressed as a NUMBER
//
// NOTE: If this function returns NULL, consider calling the equivalent
//
//	COMPLEX function from comfunc.c.  See the help file for the
//	related builtin for details.
func qavercosOrNULL(q *Number, epsilon *Number) *Number {
	qtmp := qsub(q, qone)
	res := qacos(qtmp, epsilon)
	if res == nil {
		return nil
	}
	return res
}

// qavercos: non-complex inverse versed trigonometric cosine
//
// This uses the formula:
//
//	avercos(x) = acos(x - 1)
//
// given:
//
//	q           real value to pass to the trig function
//	epsilon     error tolerance / precision for trig calculation
//
// returns:
//
//	real value result of trig function on q with error epsilon
func qavercos(q *Number, epsilon *Number) *Number {
	res := qavercosOrNULL(q, epsilon)
	if res == nil {
		mathError("cannot compute inverse cosine for avercos")
	}
	return res
}

// qcovercos: coversed trigonometric cosine
//
// This uses the formula:
//
//	covercos((x) = 1 + sin(x)
//
// given:
//
//	q           real value to pass to the trig function
//	epsilon     error tolerance / precision for trig calculation
//
// returns:
//
//	real value result of trig function on q with error epsilon
func qcovercos(q *Number, epsilon *Number) *Number {
	qtmp := qsin(q, epsilon)
	res := qqadd(qone, qtmp)
	return res
}

// qacovercosOrNULL: return NULL or non-complex inverse coversed trigonometric cosine
//
// This uses the formula:
//
//	acovercos(x) = asin(x - 1)
//
// given:
//
//	q           real value to pass to the trig function
//	epsilon     error tolerance / precision for trig calculation
//
// returns:
//
//	real value result of trig function on q with error epsilon
//
// returns:
//
//	!= NULL ==> real value result of trig function on q with error epsilon,
//	NULL    ==> trig function value cannot be expressed as a NUMBER
//
// NOTE: If this function returns NULL, consider calling the equivalent
//
//	COMPLEX function from comfunc.c.  See the help file for the
//	related builtin for details.
func qacovercosOrNULL(q *Number, epsilon *Number) *Number {
	qtmp := qsub(qone, q)
	res := qasin(qtmp, epsilon)
	if res == nil {
		return nil
	}
	return res
}

// qacovercos: non-complex inverse coversed trigonometric cosine
//
// This uses the formula:
//
//	acovercos(x) = asin(x - 1)
//
// given:
//
//	q           real value to pass to the trig function
//	epsilon     error tolerance / precision for trig calculation
//
// returns:
//
//	real value result of trig function on q with error epsilon
func qacovercos(q *Number, epsilon *Number) *Number {
	res := qacovercosOrNULL(q, epsilon)
	if res == nil {
		mathError("cannot compute inverse sine for acovercos")
	}
	return res
}

// qhaversin: half versed trigonometric sine
//
// This uses the formula:
//
//	haversin(x) = versin(x) / 2
//
// given:
//
//	q           real value to pass to the trig function
//	epsilon     error tolerance / precision for trig calculation
//
// returns:
//
//	real value result of trig function on q with error epsilon
func qhaversin(q *Number, epsilon *Number) *Number {
	qtmp := qversin(q, epsilon)
	res := qdivi(qtmp, 2)
	return res
}

// qahaversinOrNULL: return NULL or non-complex inverse half versed trigonometric sine
//
// This uses the formula:
//
//	ahaversin(x) = acos(1 - 2*x)
//
// given:
//
//	q           real value to pass to the trig function
//	epsilon     error tolerance / precision for trig calculation
//
// returns:
//
//	!= NULL ==> real value result of trig function on q with error epsilon,
//	NULL    ==> trig function value cannot be expressed as a NUMBER
//
// NOTE: If this function returns NULL, consider calling the equivalent
//
//	COMPLEX function from comfunc.c.  See the help file for the
//	related builtin for details.
func qahaversinOrNULL(q *Number, epsilon *Number) *Number {
	x2 := qmuli(q, 2)
	qtmp := qsub(qone, x2)
	res := qacos(qtmp, epsilon)
	if res == nil {
		return nil
	}
	return res
}

// qahaversin: non-complex inverse half versed trigonometric sine
//
// This uses the formula:
//
//	ahaversin(x) = acos(1 - 2*x)
//
// given:
//
//	q           real value to pass to the trig function
//	epsilon     error tolerance / precision for trig calculation
//
// returns:
//
//	real value result of trig function on q with error epsilon
func qahaversin(q *Number, epsilon *Number) *Number {
	res := qahaversinOrNULL(q, epsilon)
	if res == nil {
		mathError("cannot compute inverse cosine for ahaversin")
	}
	return res
}

// qhacoversin: coversed trigonometric sine
//
// This uses the formula:
//
//	hacoversin((x) = coversin(x) / 2
//
// given:
//
//	q           real value to pass to the trig function
//	epsilon     error tolerance / precision for trig calculation
//
// returns:
//
//	real value result of trig function on q with error epsilon
func qhacoversin(q *Number, epsilon *Number) *Number {
	qtmp := qcoversin(q, epsilon)
	res := qdivi(qtmp, 2)
	return res
}

// qahacoversinOrNULL: return NULL or non-complex inverse coversed trigonometric sine
//
// This uses the formula:
//
//	ahacoversin(x) = asin(1 - 2*x)
//
// given:
//
//	q           real value to pass to the trig function
//	epsilon     error tolerance / precision for trig calculation
//
// returns:
//
//	real value result of trig function on q with error epsilon
//
// returns:
//
//	!= NULL ==> real value result of trig function on q with error epsilon,
//	NULL    ==> trig function value cannot be expressed as a NUMBER
//
// NOTE: If this function returns NULL, consider calling the equivalent
//
//	COMPLEX function from comfunc.c.  See the help file for the
//	related builtin for details.
func qahacoversinOrNULL(q *Number, epsilon *Number) *Number {
	qtmp := qsub(qone, q)
	res := qasin(qtmp, epsilon)
	if res == nil {
		return nil
	}
	return res
}

// qahacoversin: non-complex inverse coversed trigonometric sine
//
// This uses the formula:
//
//	ahacoversin(x) = asin(1 - 2*x)
//
// given:
//
//	q           real value to pass to the trig function
//	epsilon     error tolerance / precision for trig calculation
//
// returns:
//
//	real value result of trig function on q with error epsilon
func qahacoversin(q *Number, epsilon *Number) *Number {
	res := qahacoversinOrNULL(q, epsilon)
	if res == nil {
		mathError("cannot compute inverse sine for ahacoversin")
	}
	return res
}

// qhavercos: half versed trigonometric cosine
//
// This uses the formula:
//
//	havercos(x) = vercos(x) / 2
//
// given:
//
//	q           real value to pass to the trig function
//	epsilon     error tolerance / precision for trig calculation
//
// returns:
//
//	real value result of trig function on q with error epsilon
func qhavercos(q *Number, epsilon *Number) *Number {
	qtmp := qvercos(q, epsilon)
	res := qdivi(qtmp, 2)
	return res
}

// qahavercosOrNULL: return NULL or non-complex inverse half versed trigonometric cosine
//
// This uses the formula:
//
//	ahavercos(x) = acos(1 - 2*x)
//
// given:
//
//	q           real value to pass to the trig function
//	epsilon     error tolerance / precision for trig calculation
//
// returns:
//
//	!= NULL ==> real value result of trig function on q with error epsilon,
//	NULL    ==> trig function value cannot be expressed as a NUMBER
//
// NOTE: If this function returns NULL, consider calling the equivalent
//
//	COMPLEX function from comfunc.c.  See the help file for the
//	related builtin for details.
func qahavercosOrNULL(q *Number, epsilon *Number) *Number {
	x2 := qmuli(q, 2)
	qtmp := qsub(qone, x2)
	res := qacos(qtmp, epsilon)
	if res == nil {
		return nil
	}
	return res
}

// qahavercos: non-complex inverse half versed trigonometric cosine
//
// This uses the formula:
//
//	ahavercos(x) = acos(1 - 2*x)
//
// given:
//
//	q           real value to pass to the trig function
//	epsilon     error tolerance / precision for trig calculation
//
// returns:
//
//	real value result of trig function on q with error epsilon
func qahavercos(q *Number, epsilon *Number) *Number {
	res := qahaversinOrNULL(q, epsilon)
	if res == nil {
		mathError("cannot compute inverse cocosine for ahavercos")
	}
	return res
}

// qhacovercos: half coversed trigonometric cosine
//
// This uses the formula:
//
//	hacovercos((x) = covercos(x) / 2
//
// given:
//
//	q           real value to pass to the trig function
//	epsilon     error tolerance / precision for trig calculation
//
// returns:
//
//	real value result of trig function on q with error epsilon
func qhacovercos(q *Number, epsilon *Number) *Number {
	qtmp := qcovercos(q, epsilon)
	res := qdivi(qtmp, 2)
	return res
}

// qahacovercosOrNULL: return NULL or non-complex inverse half coversed trigonometric cosine
//
// This uses the formula:
//
//	ahacovercos(x) = acos(2*x - 1)
//
// given:
//
//	q           real value to pass to the trig function
//	epsilon     error tolerance / precision for trig calculation
//
// returns:
//
//	real value result of trig function on q with error epsilon
//
// returns:
//
//	!= NULL ==> real value result of trig function on q with error epsilon,
//	NULL    ==> trig function value cannot be expressed as a NUMBER
//
// NOTE: If this function returns NULL, consider calling the equivalent
//
//	COMPLEX function from comfunc.c.  See the help file for the
//	related builtin for details.
func qahacovercosOrNULL(q *Number, epsilon *Number) *Number {
	qtmp := qsub(qone, q)
	res := qacos(qtmp, epsilon)
	if res == nil {
		return nil
	}
	return res
}

// qahacovercos: non-complex inverse half coversed trigonometric cosine
//
// This uses the formula:
//
//	ahacovercos(x) = acos(2*x - 1)
//
// given:
//
//	q           real value to pass to the trig function
//	epsilon     error tolerance / precision for trig calculation
//
// returns:
//
//	real value result of trig function on q with error epsilon
func qahacovercos(q *Number, epsilon *Number) *Number {
	res := qahacoversinOrNULL(q, epsilon)
	if res == nil {
		mathError("cannot compute inverse cosine for ahacovercos")
	}
	return res
}

// qexsec: exterior trigonometric secant
//
// This uses the formula:
//
//	exsec(x) = sec(x) - 1
//
// given:
//
//	q           real value to pass to the trig function
//	epsilon     error tolerance / precision for trig calculation
//
// returns:
//
//	real value result of trig function on q with error epsilon
func qexsec(q *Number, epsilon *Number) *Number {
	qtmp := qsec(q, epsilon)
	res := qsub(qtmp, qone)
	return res
}

// qaexsecOrNULL: return NULL or non-complex inverse versed trigonometric sine
//
// This uses the formula:
//
//	aexsec(x) = asec(x + 1)
//
// given:
//
//	q           real value to pass to the trig function
//	epsilon     error tolerance / precision for trig calculation
//
// returns:
//
//	!= NULL ==> real value result of trig function on q with error epsilon,
//	NULL    ==> trig function value cannot be expressed as a NUMBER
//
// NOTE: If this function returns NULL, consider calling the equivalent
//
//	COMPLEX function from comfunc.c.  See the help file for the
//	related builtin for details.
func qaexsecOrNULL(q *Number, epsilon *Number) *Number {
	qtmp := qaddi(q, 1)
	res := qasec(qtmp, epsilon)
	if res == nil {
		return nil
	}
	return res
}

// qaexsec: non-complex inverse versed trigonometric sine
//
// This uses the formula:
//
//	aexsec(x) = asec(x + 1)
//
// given:
//
//	q           real value to pass to the trig function
//	epsilon     error tolerance / precision for trig calculation
//
// returns:
//
//	real value result of trig function on q with error epsilon
func qaexsec(q *Number, epsilon *Number) *Number {
	res := qaexsecOrNULL(q, epsilon)
	if res == nil {
		mathError("cannot compute inverse cosine for aexsec")
	}
	return res
}

// qexcsc: coversed trigonometric sine
//
// This uses the formula:
//
//	excsc(x) = csc(x) - 1
//
// given:
//
//	q           real value to pass to the trig function
//	epsilon     error tolerance / precision for trig calculation
//
// returns:
//
//	real value result of trig function on q with error epsilon
func qexcsc(q *Number, epsilon *Number) *Number {
	qtmp := qcsc(q, epsilon)
	res := qsub(qtmp, qone)
	return res
}

// qaexcscOrNULL: return NULL or non-complex inverse coversed trigonometric sine
//
// This uses the formula:
//
//	aexcsc(x) = acsc(x + 1)
//
// given:
//
//	q           real value to pass to the trig function
//	epsilon     error tolerance / precision for trig calculation
//
// returns:
//
//	real value result of trig function on q with error epsilon
//
// returns:
//
//	!= NULL ==> real value result of trig function on q with error epsilon,
//	NULL    ==> trig function value cannot be expressed as a NUMBER
//
// NOTE: If this function returns NULL, consider calling the equivalent
//
//	COMPLEX function from comfunc.c.  See the help file for the
//	related builtin for details.
func qaexcscOrNULL(q *Number, epsilon *Number) *Number {
	qtmp := qaddi(q, 1)
	res := qacsc(qtmp, epsilon)
	if res == nil {
		return nil
	}
	return res
}

// qaexcsc: non-complex inverse coversed trigonometric sine
//
// This uses the formula:
//
//	aexcsc(x) = acsc(x + 1)
//
// given:
//
//	q           real value to pass to the trig function
//	epsilon     error tolerance / precision for trig calculation
//
// returns:
//
//	real value result of trig function on q with error epsilon
func qaexcsc(q *Number, epsilon *Number) *Number {
	res := qaexcscOrNULL(q, epsilon)
	if res == nil {
		mathError("cannot compute inverse sine for aexcsc")
	}
	return res
}

// qcrd: trigonometric chord of a unit circle
//
// This uses the formula:
//
//	crd(x) = 2 * sin(x / 2)
//
// given:
//
//	q           real value to pass to the trig function
//	epsilon     error tolerance / precision for trig calculation
//
// returns:
//
//	real value result of trig function on q with error epsilon
func qcrd(q *Number, epsilon *Number) *Number {
	qdiv2 := qdivi(q, 2)
	qtmp := qsin(qdiv2, epsilon)
	res := qmuli(qtmp, 2)
	return res
}

// qacrdOrNULL: return NULL or non-complex inverse trigonometric chord of a unit circle
//
// This uses the formula:
//
//	acrd(x) = 2 * asin(x / 2)
//
// given:
//
//	q           real value to pass to the trig function
//	epsilon     error tolerance / precision for trig calculation
//
// returns:
//
//	real value result of trig function on q with error epsilon
//
// returns:
//
//	!= NULL ==> real value result of trig function on q with error epsilon,
//	NULL    ==> trig function value cannot be expressed as a NUMBER
//
// NOTE: If this function returns NULL, consider calling the equivalent
//
//	COMPLEX function from comfunc.c.  See the help file for the
//	related builtin for details.
func qacrdOrNULL(q *Number, epsilon *Number) *Number {
	qdiv2 := qdivi(q, 2)
	qtmp := qasin(qdiv2, epsilon)
	if qtmp == nil {
		return nil
	}
	res := qmuli(qtmp, 2)
	return res
}

// qacrd: non-complex inverse trigonometric chord of a unit circle
//
// This uses the formula:
//
//	acrd(x) = 2 * asin(x / 2)
//
// given:
//
//	q           real value to pass to the trig function
//	epsilon     error tolerance / precision for trig calculation
//
// returns:
//
//	real value result of trig function on q with error epsilon
func qacrd(q *Number, epsilon *Number) *Number {
	res := qacrdOrNULL(q, epsilon)
	if res == nil {
		mathError("cannot compute inverse sine for acrd")
	}
	return res
}

// qcas: trigonometric chord of a unit circle
//
// This uses the formula:
//
//	cas(x) = cos(x) + sin(x)
//
// given:
//
//	q           real value to pass to the trig function
//	epsilon     error tolerance / precision for trig calculation
//
// returns:
//
//	real value result of trig function on q with error epsilon
func qcas(q *Number, epsilon *Number) *Number {
	var sin *Number
	var cos *Number
	if qiszero(epsilon) {
		mathError("Zero epsilon value for cosine")
	}
	if qiszero(q) {
		return qone
	}
	n := -qilog2(epsilon)
	if n < 0 {
		return qzero
	}
	qsincos(q, n+2, &sin, &cos)
	tcos := qmappr(cos, epsilon, conf.triground)
	tsin := qmappr(sin, epsilon, conf.triground)
	res := qqadd(tcos, tsin)
	return res
}

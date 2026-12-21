package calc

// cPowi: Compute the result of raising a complex number to an integer power.
//
// given:
//
//	c               complex number to be raised
//	q               power to raise it to
func cPowi(c *Complex, q *Number) *Complex {
	var tmp *Complex
	var res *Complex
	if qisfrac(q) {
		mathError("Raising number to non-integral power")
	}
	if zge31b(q.num) {
		mathError("Raising number to very large power")
	}
	power := ztolong(q.num)
	if ciszero(c) && power == 0 {
		mathError("Raising zero to zeroth power")
	}
	sign := 1
	if qisneg(q) {
		sign = -1
	}
	if power <= 4 {
		switch power * sign {
		case 0:
			return cone
		case 1:
			return c
		case -1:
			return cInv(c)
		case 2:
			return cSquare(c)
		case -2:
			tmp = cSquare(c)
			res = cInv(tmp)
			return res
		case 3:
			tmp = cSquare(c)
			res = cMul(c, tmp)
			return res
		case 4:
			tmp = cSquare(c)
			res = cSquare(tmp)
			return res
		}
	}
	var bit uint64
	bit = TOPFULL
	for (bit & uint64(power)) == 0 {
		bit >>= 1
	}
	bit >>= 1
	res = cSquare(c)
	if bit&uint64(power) != 0 {
		tmp = cMul(res, c)
		res = tmp
	}
	bit >>= 1
	for bit != 0 {
		tmp = cSquare(res)
		res = tmp
		if bit&uint64(power) != 0 {
			tmp = cMul(res, c)
			res = tmp
		}
		bit >>= 1
	}
	if sign < 0 {
		tmp = cInv(res)
		res = tmp
	}
	return res
}

// cSqrt: Calculate the square root of a complex number to specified accuracy.
// Type of rounding of each component specified by R as for qsqrt().
func cSqrt(c *Complex, epsilon *Number, R int) *Complex {
	var r *Complex
	var u *Number
	var v *Number
	var qtemp Number
	var cc zvalue
	var mul1 zvalue
	var mul2 zvalue
	var s1 int
	var s2 int
	var s3 int
	var up2 int
	if ciszero(c) {
		return c
	}
	if cisreal(c) {
		r = comalloc()
		if !qisneg(c.real) {
			r.real = qsqrt(c.real, epsilon, R)
			return r
		}
		ntmp := qneg(c.real)
		r.imag = qsqrt(ntmp, epsilon, R)
		return r
	}
	up2 = 0
	up1 := up2
	sign := b2i((R & 64) != 0)
	imsign := b2i(zisneg(c.imag.num))
	es := qsquare(epsilon)
	aes := qqdiv(c.real, es)
	bes := qqdiv(c.imag, es)
	g := zgcd(aes.den, bes.den)
	tmp1 := zequo(bes.den, g)
	a := zmul(aes.num, tmp1)
	tmp2 := zmul(aes.den, tmp1)
	d := zshift(tmp2, 1)
	tmp1 = zequo(aes.den, g)
	b := zmul(bes.num, tmp1)
	tmp1 = zsquare(a)
	tmp2 = zsquare(b)
	tmp3 := zadd(tmp1, tmp2)
	if R&16 != 0 {
		tmp1 = zshift(tmp3, 4)
		aa := zshift(a, 2)
		s1 = zsqrt(tmp1, &cc, 16)
		tmp1 = zadd(cc, aa)
		if s1 == 0 && R&32 != 0 {
			tmp2 = zmul(tmp1, d)
			s2 = zsqrt(tmp2, &tmp3, 16)
			if s2 == 0 {
				aes = qalloc()
				tmp1 = zshift(d, 1)
				aes.num, aes.den = zreduce(tmp3, tmp1)
				r = comalloc()
				qtemp = *aes
				qtemp.num = zsetsign(qtemp.num, sign != 0)
				r.real = qmul(&qtemp, epsilon)
				bes = qscale(r.real, 1)
				qtemp = *bes
				qtemp.num = zsetsign(qtemp.num, sign^imsign != 0)
				r.imag = qqdiv(c.imag, &qtemp)
				return r
			}
			s3 = zquo(tmp3, d, &tmp1, b2i(s2 < 0))
		} else {
			s2 = zquo(tmp1, d, &tmp3, b2i(tern(s1 != 0, s1 < 0, 16 != 0)))
			s3 = zsqrt(tmp3, &tmp1, b2i(tern(s1 != 0 || s2 != 0, s1 < 0 || s2 < 0, 16 != 0)))
		}
		mul1 = zshift(tmp1, -1)
		if zword(tmp1, 0)&1 != 0 {
			up1 = s1 + s2 + s3
		} else {
			up1 = -1
		}
		tmp1 = zsub(cc, aa)
		s2 = zquo(tmp1, d, &tmp2, b2i(tern(s1 != 0, s1 < 0, 16 != 0)))
		s3 = zsqrt(tmp2, &tmp1, b2i(tern(s1 != 0 || s2 != 0, s1 < 0 || s2 < 0, 16 != 0)))
		mul2 = zshift(tmp1, -1)
		if zword(tmp1, 0)&1 != 0 {
			up2 = s1 + s2 + s3
		} else {
			up2 = -1
		}
	} else {
		s1 = zsqrt(tmp3, &cc, 0)
		tmp1 = zadd(cc, a)
		if s1 == 0 && R&32 != 0 {
			tmp2 = zmul(tmp1, d)
			s2 = zsqrt(tmp2, &tmp3, 0)
			if s2 == 0 {
				aes = qalloc()
				aes.num, aes.den = zreduce(tmp3, d)
				r = comalloc()
				qtemp = *aes
				qtemp.num = zsetsign(qtemp.num, sign != 0)
				r.real = qmul(&qtemp, epsilon)
				bes = qscale(r.real, 1)
				qtemp = *bes
				qtemp.num = zsetsign(qtemp.num, sign^imsign != 0)
				r.imag = qqdiv(c.imag, &qtemp)
				return r
			}
			s3 = zquo(tmp3, d, &mul1, 0)
		} else {
			s2 = zquo(tmp1, d, &tmp3, 0)
			s3 = zsqrt(tmp3, &mul1, 0)
		}
		if s1+s2+s3 != 0 {
			up1 = 0
		} else {
			up1 = -1
		}
		tmp1 = zsub(cc, a)
		s2 = zquo(tmp1, d, &tmp2, 0)
		s3 = zsqrt(tmp2, &mul2, 0)
		if s1+s2+s3 != 0 {
			up2 = 0
		} else {
			up2 = -1
		}
	}
	if up1 == 0 {
		if R&8 != 0 {
			up1 = (R ^ int(zword(mul1, 0))) & 1
		} else {
			up1 = (R ^ b2i(zisneg(epsilon.num)) ^ sign) & 1
		}
		if R&2 != 0 {
			up1 ^= b2i(zisneg(epsilon.num)) ^ sign
		}
		if R&4 != 0 {
			up1 ^= b2i(zisneg(epsilon.num))
		}
	}
	if up2 == 0 {
		if R&8 != 0 {
			up2 = (R ^ int(zword(mul2, 0))) & 1
		} else {
			up2 = (R ^ b2i(zisneg(epsilon.num)) ^ sign ^ imsign) & 1
		}
		if R&2 != 0 {
			up2 ^= b2i(zisneg(epsilon.num)) ^ imsign ^ sign
		}
		if R&4 != 0 {
			up2 ^= b2i(zisneg(epsilon.num))
		}
	}
	if up1 > 0 {
		tmp1 = zadd(mul1, one)
		mul1 = tmp1
	}
	if up2 > 0 {
		tmp2 = zadd(mul2, one)
		mul2 = tmp2
	}
	if ziszero(mul1) {
		u = qzero
	} else {
		mul1 = zsetsign(mul1, sign^b2i(zisneg(epsilon.num)) != 0)
		u = qalloc()
		tmp2, u.den = zreduce(mul1, epsilon.den)
		u.num = zmul(tmp2, epsilon.num)
	}
	if ziszero(mul2) {
		v = qzero
	} else {
		mul2 = zsetsign(mul2, imsign^sign^b2i(zisneg(epsilon.num)) != 0)
		v = qalloc()
		tmp2, v.den = zreduce(mul2, epsilon.den)
		v.num = zmul(tmp2, epsilon.num)
	}
	if qiszero(u) && qiszero(v) {
		return czero
	}
	r = comalloc()
	r.real = u
	r.imag = v
	return r
}

// cRoot: Take the Nth root of a complex number, where N is a positive integer.
// Each component of the result is within the specified error.
func cRoot(c *Complex, q *Number, epsilon *Number) *Complex {
	var r *Complex
	var tmp1 *Number
	if qisneg(q) || qiszero(q) || qisfrac(q) {
		mathError("Taking bad root of complex number")
	}
	if cisone(c) || qisone(q) {
		return c
	}
	if qistwo(q) {
		return cSqrt(c, epsilon, conf.triground)
	}
	if cisreal(c) && !qisneg(c.real) {
		tmp1 = qroot(c.real, q, epsilon)
		if tmp1 == nil {
			return nil
		}
		r = comalloc()
		r.real = tmp1
		return r
	}
	n := qilog2(epsilon)
	epsilon2 := qbitvalue(n - 4)
	tmp1 = qsquare(c.real)
	tmp2 := qsquare(c.imag)
	a2pb2 := qqadd(tmp1, tmp2)
	tmp1 = qscale(q, 1)
	root := qroot(a2pb2, tmp1, epsilon2)
	if root == nil {
		return nil
	}
	m := qilog2(root)
	if m < n {
		return czero
	}
	epsilon2 = qbitvalue((n - m) - 4)
	tmp1 = qatan2(c.imag, c.real, epsilon2)
	tmp2 = qqdiv(tmp1, q)
	r = cPolar(root, tmp2, epsilon)
	return r
}

// cExp: Calculate the complex exponential function to the desired accuracy.
// We use the formula:
//
//	exp(a + bi) = exp(a) * (cos(b) + i * sin(b)).
//
// IMPORTANT NOTE: This function will return NULL when
//
//	qexp(NUMBER *q, NUMBER *epsilon) returns NULL because
//	"Too-large re(argument) for exp" resulting
//	in an E_EXP_3 error.
func cExp(c *Complex, epsilon *Number) *Complex {
	var r *Complex
	var sin *Number
	var cos *Number
	var tmp1 *Number
	if !checkEpsilon(epsilon) {
		mathError("Invalid epsilon value for complex exp")
	}
	if cisreal(c) {
		tmp1 = qexp(c.real, epsilon)
		if tmp1 == nil {
			return nil
		}
		r = comalloc()
		r.real = qexp(c.real, epsilon)
		return r
	}
	n := qilog2(epsilon)
	epsilon1 := qbitvalue(n - 2)
	tmp1 = qexp(c.real, epsilon1)
	if tmp1 == nil {
		return nil
	}
	if qiszero(tmp1) {
		return czero
	}
	k := qilog2(tmp1) + 1
	if k < n {
		return czero
	}
	qsincos(c.imag, (k-n)+2, &sin, &cos)
	tmp2 := qmul(tmp1, cos)
	r = comalloc()
	r.real = qmappr(tmp2, epsilon, conf.triground)
	tmp2 = qmul(tmp1, sin)
	r.imag = qmappr(tmp2, epsilon, conf.triground)
	return r
}

// cLn: Calculate the natural logarithm of a complex number within the specified
// error.  We use the formula:
//
//	ln(a + bi) = ln(a^2 + b^2) / 2 + i * atan2(b, a).
func cLn(c *Complex, epsilon *Number) *Complex {
	if !checkEpsilon(epsilon) {
		mathError("Invalid epsilon value for complex ln")
	}
	if cisone(c) {
		return czero
	}
	r := comalloc()
	if cisreal(c) && !qisneg(c.real) {
		r.real = qln(c.real, epsilon)
		return r
	}
	tmp1 := qsquare(c.real)
	tmp2 := qsquare(c.imag)
	a2b2 := qqadd(tmp1, tmp2)
	epsilon1 := qscale(epsilon, 1)
	tmp1 = qln(a2b2, epsilon1)
	r.real = qscale(tmp1, -1)
	r.imag = qatan2(c.imag, c.real, epsilon)
	return r
}

// cLog: Calculate base 10 logarithm by:
//
//	log(c) = ln(c) / ln(10)
func cLog(c *Complex, epsilon *Number) *Complex {
	needNewCln10 := b2i(true)
	lnC := cLn(c, epsilon)
	if ciszero(lnC) {
		return lnC
	}
	if cln10Epsilon == nil {
		cln10Epsilon = qcopy(epsilon)
	} else if qcmp(cln10Epsilon, epsilon) {
		cln10Epsilon = qcopy(epsilon)
	} else if cln10 != nil {
		needNewCln10 = b2i(false)
	}
	if needNewCln10 != 0 {
		cln10 = cLn(cten, cln10Epsilon)
	}
	ret := cDiv(lnC, cln10)
	return ret
}

// cLog2: Calculate base 2 logarithm by:
//
//	log(c) = ln(c) / ln(2)
func cLog2(c *Complex, epsilon *Number) *Complex {
	needNewCln2 := b2i(true)
	lnC := cLn(c, epsilon)
	if ciszero(lnC) {
		return lnC
	}
	if cln2Epsilon == nil {
		cln2Epsilon = qcopy(epsilon)
	} else if qcmp(cln2Epsilon, epsilon) {
		cln2Epsilon = qcopy(epsilon)
	} else if cln2 != nil {
		needNewCln2 = b2i(false)
	}
	if needNewCln2 != 0 {
		cln2 = cLn(ctwo, cln2Epsilon)
	}
	ret := cDiv(lnC, cln2)
	return ret
}

// cCos: Calculate the complex cosine within the specified accuracy.
// This uses the formula:
//
//	cos(x) = (exp(1i * x) + exp(-1i * x))/2;
//
// IMPORTANT NOTE: This function will return NULL when
//
//	c_exp(COMPLEX *c, NUMBER *epsilon) return NULL because
//	qexp(NUMBER *q, NUMBER *epsilon) returns NULL because
//	"Too-large re(argument) for exp" resulting
//	in an E_COS_3 error.
func cCos(c *Complex, epsilon *Number) *Complex {
	if !checkEpsilon(epsilon) {
		mathError("Invalid epsilon value for complex cos")
	}
	n := qilog2(epsilon)
	ctmp1 := comalloc()
	neg := qisneg(c.imag)
	if neg {
		ctmp1.real = qneg(c.imag)
	} else {
		ctmp1.real = c.imag
	}
	if neg {
		ctmp1.imag = c.real
	} else {
		ctmp1.imag = qneg(c.real)
	}
	epsilon1 := qbitvalue(n - 2)
	ctmp2 := cExp(ctmp1, epsilon1)
	if ctmp2 == nil {
		return nil
	}
	if ciszero(ctmp2) {
		return czero
	}
	ctmp1 = cInv(ctmp2)
	ctmp3 := cAdd(ctmp2, ctmp1)
	ctmp1 = cScale(ctmp3, -1)
	r := comalloc()
	r.real = qmappr(ctmp1.real, epsilon, conf.triground)
	r.imag = qmappr(ctmp1.imag, epsilon, conf.triground)
	return r
}

// cSin: Calculate the complex sine within the specified accuracy.
// This uses the formula:
//
//	sin(x) = (exp(1i * x) - exp(-i1*x))/(2i).
//
// IMPORTANT NOTE: This function will return NULL when
//
//	c_exp(COMPLEX *c, NUMBER *epsilon) return NULL because
//	qexp(NUMBER *q, NUMBER *epsilon) returns NULL because
//	"Too-large re(argument) for exp" resulting
//	in an E_SIN_3 error.
func cSin(c *Complex, epsilon *Number) *Complex {
	if !checkEpsilon(epsilon) {
		mathError("Invalid epsilon value for complex sin")
	}
	if ciszero(c) {
		return czero
	}
	n := qilog2(epsilon)
	ctmp1 := comalloc()
	neg := qisneg(c.imag)
	if neg {
		ctmp1.real = qneg(c.imag)
	} else {
		ctmp1.real = c.imag
	}
	if neg {
		ctmp1.imag = c.real
	} else {
		ctmp1.imag = qneg(c.real)
	}
	epsilon1 := qbitvalue(n - 2)
	ctmp2 := cExp(ctmp1, epsilon1)
	if ctmp2 == nil {
		return nil
	}
	if ciszero(ctmp2) {
		return czero
	}
	ctmp1 = cInv(ctmp2)
	ctmp3 := cSub(ctmp2, ctmp1)
	ctmp1 = cScale(ctmp3, -1)
	r := comalloc()
	var qtmp *Number
	if neg {
		qtmp = ctmp1.imag
	} else {
		qtmp = qneg(ctmp1.imag)
	}
	r.real = qmappr(qtmp, epsilon, conf.triground)
	if neg {
		qtmp = qneg(ctmp1.real)
	} else {
		qtmp = ctmp1.real
	}
	r.imag = qmappr(qtmp, epsilon, conf.triground)
	return r
}

// cCosh: IMPORTANT NOTE: This function will return NULL when
//
//	c_exp(COMPLEX *c, NUMBER *epsilon) return NULL because
//	qexp(NUMBER *q, NUMBER *epsilon) returns NULL because
//	"Too-large re(argument) for exp" resulting
//	in an E_COSH_3 or E_TANH_4 or E_COTH_3 or E_SECH_3 error.
func cCosh(c *Complex, epsilon *Number) *Complex {
	tmp1 := cExp(c, epsilon)
	if tmp1 == nil {
		return nil
	}
	tmp2 := cNeg(c)
	tmp3 := cExp(tmp2, epsilon)
	if tmp3 == nil {
		return nil
	}
	tmp2 = cAdd(tmp1, tmp3)
	tmp1 = cScale(tmp2, -1)
	return tmp1
}

// cSinh: IMPORTANT NOTE: This function will return NULL when
//
//	c_exp(COMPLEX *c, NUMBER *epsilon) return NULL because
//	qexp(NUMBER *q, NUMBER *epsilon) returns NULL because
//	"Too-large re(argument) for exp" resulting
//	in an E_SINH_3 or E_TANH_3 or E_COTH_4 or E_CSCH_3 error.
func cSinh(c *Complex, epsilon *Number) *Complex {
	tmp1 := cExp(c, epsilon)
	if tmp1 == nil {
		return nil
	}
	tmp2 := cNeg(c)
	tmp3 := cExp(tmp2, epsilon)
	if tmp3 == nil {
		return nil
	}
	tmp2 = cSub(tmp1, tmp3)
	tmp1 = cScale(tmp2, -1)
	return tmp1
}

func cAsin(c *Complex, epsilon *Number) *Complex {
	tmp1 := cMul(conei, c)
	tmp2 := cAsinh(tmp1, epsilon)
	tmp1 = cDiv(tmp2, conei)
	return tmp1
}

func cAcos(c *Complex, epsilon *Number) *Complex {
	tmp1 := cSquare(c)
	tmp2 := cSub(cone, tmp1)
	tmp1 = cSqrt(tmp2, epsilon, conf.triground)
	tmp2 = cMul(conei, tmp1)
	tmp1 = cAdd(c, tmp2)
	tmp2 = cLn(tmp1, epsilon)
	tmp1 = cDiv(tmp2, conei)
	return tmp1
}

func cAsinh(c *Complex, epsilon *Number) *Complex {
	neg := qisneg(c.real)
	var tmp1 *Complex
	if neg {
		tmp1 = cNeg(c)
	} else {
		tmp1 = c
	}
	tmp2 := cSquare(tmp1)
	tmp3 := cAdd(cone, tmp2)
	tmp2 = cSqrt(tmp3, epsilon, conf.triground)
	tmp3 = cAdd(tmp2, tmp1)
	tmp1 = cLn(tmp3, epsilon)
	if neg {
		tmp2 = cNeg(tmp1)
		return tmp2
	}
	return tmp1
}

func cAcosh(c *Complex, epsilon *Number) *Complex {
	tmp1 := cSquare(c)
	tmp2 := cSub(tmp1, cone)
	tmp1 = cSqrt(tmp2, epsilon, conf.triground)
	tmp2 = cAdd(c, tmp1)
	tmp1 = cLn(tmp2, epsilon)
	return tmp1
}

// cTan: complex trigonometric tangent
//
// This uses the formula:
//
//	tan(x) = sin(x) / cos(x)
//
// given:
//
//	c           argument to the trigonometric function
//	epsilon     precision of the trigonometric calculation
//
// returns:
//
//	!= NULL ==> allocated pointer to COMPLEX result
//	NULL ==> invalid trigonometric argument
//
// NOTE: When the trigonometric result is returned as non-NULL result,
//
//	the value may be a real value.  The caller may wish to:
//
//	       COMPLEX *c;     (* return result of this function *)
//	       NUMBER *q;      (* COMPLEX result when c is a real number *)
//
//	       if (c == NULL) {
//	               math_error("... some error message");
//	               not_reached();
//	       }
//	       if (cisreal(c)) {
//	               q = c_to_q(c, ok_to_free);
//	       }
func cTan(c *Complex, epsilon *Number) *Complex {
	if c == nil {
		return nil
	}
	if !checkEpsilon(epsilon) {
		return nil
	}
	denom := cCos(c, epsilon)
	if denom == nil || ciszero(denom) {
		return nil
	}
	numer := cSin(c, epsilon)
	if numer == nil {
		return nil
	}
	if ciszero(numer) {
		return czero
	}
	res := cDiv(numer, denom)
	return res
}

func cAtan(c *Complex, epsilon *Number) *Complex {
	if qiszero(c.real) && qisunit(c.imag) {
		return nil
	}
	tmp1 := cSub(conei, c)
	tmp2 := cAdd(conei, c)
	tmp3 := cDiv(tmp1, tmp2)
	tmp1 = cLn(tmp3, epsilon)
	tmp2 = cScale(tmp1, -1)
	tmp1 = cDiv(tmp2, conei)
	return tmp1
}

// cCot: complex trigonometric cotangent
//
// This uses the formula:
//
//	cot(x) = cos(x) / sin(x)
//
// given:
//
//	c           argument to the trigonometric function
//	epsilon     precision of the trigonometric calculation
//
// returns:
//
//	!= NULL ==> allocated pointer to COMPLEX result
//	NULL ==> invalid trigonometric argument
//
// NOTE: When the trigonometric result is returned as non-NULL result,
//
//	the value may be a real value.  The caller may wish to:
//
//	       COMPLEX *c;     (* return result of this function *)
//	       NUMBER *q;      (* COMPLEX result when c is a real number *)
//
//	       if (c == NULL) {
//	               math_error("... some error message");
//	               not_reached();
//	       }
//	       if (cisreal(c)) {
//	               q = c_to_q(c, ok_to_free);
//	       }
func cCot(c *Complex, epsilon *Number) *Complex {
	if c == nil {
		return nil
	}
	if !checkEpsilon(epsilon) {
		return nil
	}
	denom := cSin(c, epsilon)
	if denom == nil || ciszero(denom) {
		return nil
	}
	numer := cCos(c, epsilon)
	if numer == nil {
		return nil
	}
	if ciszero(numer) {
		return czero
	}
	res := cDiv(numer, denom)
	return res
}

func cAcot(c *Complex, epsilon *Number) *Complex {
	if qiszero(c.real) && qisunit(c.imag) {
		return nil
	}
	tmp1 := cAdd(c, conei)
	tmp2 := cSub(c, conei)
	tmp3 := cDiv(tmp1, tmp2)
	tmp1 = cLn(tmp3, epsilon)
	tmp2 = cScale(tmp1, -1)
	tmp1 = cDiv(tmp2, conei)
	return tmp1
}

// cSec: complex trigonometric tangent
//
// This uses the formula:
//
//	sec(x) = 1 / cos(x)
//
// given:
//
//	c           argument to the trigonometric function
//	epsilon     precision of the trigonometric calculation
//
// returns:
//
//	!= NULL ==> allocated pointer to COMPLEX result
//	NULL ==> invalid trigonometric argument
//
// NOTE: When the trigonometric result is returned as non-NULL result,
//
//	the value may be a real value.  The caller may wish to:
//
//	       COMPLEX *c;     (* return result of this function *)
//	       NUMBER *q;      (* COMPLEX result when c is a real number *)
//
//	       if (c == NULL) {
//	               math_error("... some error message");
//	               not_reached();
//	       }
//	       if (cisreal(c)) {
//	               q = c_to_q(c, ok_to_free);
//	       }
func cSec(c *Complex, epsilon *Number) *Complex {
	if c == nil {
		return nil
	}
	if !checkEpsilon(epsilon) {
		return nil
	}
	denom := cCos(c, epsilon)
	if denom == nil || ciszero(denom) {
		return nil
	}
	res := cDiv(cone, denom)
	return res
}

func cAsec(c *Complex, epsilon *Number) *Complex {
	tmp1 := cInv(c)
	tmp2 := cAcos(tmp1, epsilon)
	return tmp2
}

// cCsc: c_sec - complex trigonometric cosecant
//
// This uses the formula:
//
//	csc(x) = 1 / sin(x)
//
// given:
//
//	c           argument to the trigonometric function
//	epsilon     precision of the trigonometric calculation
//
// returns:
//
//	!= NULL ==> allocated pointer to COMPLEX result
//	NULL ==> invalid trigonometric argument
//
// NOTE: When the trigonometric result is returned as non-NULL result,
//
//	the value may be a real value.  The caller may wish to:
//
//	       COMPLEX *c;     (* return result of this function *)
//	       NUMBER *q;      (* COMPLEX result when c is a real number *)
//
//	       if (c == NULL) {
//	               math_error("... some error message");
//	               not_reached();
//	       }
//	       if (cisreal(c)) {
//	               q = c_to_q(c, ok_to_free);
//	       }
func cCsc(c *Complex, epsilon *Number) *Complex {
	if c == nil {
		return nil
	}
	if !checkEpsilon(epsilon) {
		return nil
	}
	denom := cSin(c, epsilon)
	if denom == nil || ciszero(denom) {
		return nil
	}
	res := cDiv(cone, denom)
	return res
}

func cAcsc(c *Complex, epsilon *Number) *Complex {
	tmp1 := cInv(c)
	tmp2 := cAsin(tmp1, epsilon)
	return tmp2
}

func cAtanh(c *Complex, epsilon *Number) *Complex {
	if qiszero(c.imag) && qisunit(c.real) {
		return nil
	}
	tmp1 := cAdd(cone, c)
	tmp2 := cSub(cone, c)
	tmp3 := cDiv(tmp1, tmp2)
	tmp1 = cLn(tmp3, epsilon)
	tmp2 = cScale(tmp1, -1)
	return tmp2
}

func cAcoth(c *Complex, epsilon *Number) *Complex {
	if qiszero(c.imag) && qisunit(c.real) {
		return nil
	}
	tmp1 := cAdd(c, cone)
	tmp2 := cSub(c, cone)
	tmp3 := cDiv(tmp1, tmp2)
	tmp1 = cLn(tmp3, epsilon)
	tmp2 = cScale(tmp1, -1)
	return tmp2
}

func cAsech(c *Complex, epsilon *Number) *Complex {
	tmp1 := cInv(c)
	tmp2 := cAcosh(tmp1, epsilon)
	return tmp2
}

func cAcsch(c *Complex, epsilon *Number) *Complex {
	tmp1 := cInv(c)
	tmp2 := cAsinh(tmp1, epsilon)
	return tmp2
}

// cGd: IMPORTANT NOTE: This function will return NULL when
//
//	c_exp(COMPLEX *c, NUMBER *epsilon) return NULL because
//	qexp(NUMBER *q, NUMBER *epsilon) returns NULL because
//	"Too-large re(argument) for exp" resulting
//	in an E_GD_3 error.
func cGd(c *Complex, epsilon *Number) *Complex {
	var tmp1 *Complex
	var q1 *Number
	var q2 *Number
	var sin *Number
	var cos *Number
	var n1 int
	var neg bool
	if cisreal(c) {
		q1 = qscale(c.real, -1)
		eps := qscale(epsilon, -1)
		q2 = qtanh(q1, eps)
		q1 = qatan(q2, eps)
		tmp1 = comalloc()
		tmp1.real = qscale(q1, 1)
		return tmp1
	}
	if qiszero(c.real) {
		n := -qilog2(epsilon)
		qsincos(c.imag, n+8, &sin, &cos)
		if qiszero(cos) {
			return nil
		}
		n1 = -qilog2(cos)
		if n1 > n {
			return nil
		}
		neg = qisneg(sin)
		if neg {
			q1 = qsub(qone, sin)
		} else {
			q1 = qqadd(qone, sin)
		}
		if n1 > 8 {
			qsincos(c.imag, n+n1, &sin, &cos)
			if neg {
				q1 = qsub(qone, sin)
			} else {
				q1 = qqadd(qone, sin)
			}
		}
		q2 = qqdiv(q1, cos)
		q1 = qln(q2, epsilon)
		if neg {
			q2 = qneg(q1)
			q1 = q2
		}
		tmp1 = comalloc()
		tmp1.imag = q1
		if qisneg(cos) {
			q1 = qpi(epsilon)
			if qisneg(c.imag) {
				q2 = qneg(q1)
				q1 = q2
			}
			tmp1.real = q1
		}
		return tmp1
	}
	neg = qisneg(c.real)
	if neg {
		tmp1 = cNeg(c)
	} else {
		tmp1 = c
	}
	tmp2 := cExp(tmp1, epsilon)
	if tmp2 == nil {
		return nil
	}
	tmp1 = cMul(conei, tmp2)
	tmp3 := cAdd(conei, tmp2)
	tmp2 = cAdd(tmp1, cone)
	if ciszero(tmp2) || ciszero(tmp3) {
		return nil
	}
	tmp1 = cDiv(tmp2, tmp3)
	tmp2 = cLn(tmp1, epsilon)
	tmp1 = cDiv(tmp2, conei)
	if neg {
		tmp2 = cNeg(tmp1)
		return tmp2
	}
	return tmp1
}

func cAgd(c *Complex, epsilon *Number) *Complex {
	tmp1 := cMul(conei, c)
	tmp2 := cGd(tmp1, epsilon)
	if tmp2 == nil {
		return nil
	}
	tmp1 = cDiv(tmp2, conei)
	return tmp1
}

// cPolar: Convert a number from polar coordinates to normal complex number form
// within the specified accuracy.  This produces the value:
//
//	q1 * cos(q2) + q1 * sin(q2) * i.
func cPolar(q1 *Number, q2 *Number, epsilon *Number) *Complex {
	var cos *Number
	var sin *Number
	if !checkEpsilon(epsilon) {
		mathError("Invalid epsilon value for complex polar")
	}
	if qiszero(q1) {
		return czero
	}
	m := qilog2(q1) + 1
	n := qilog2(epsilon)
	if m < n {
		return czero
	}
	r := comalloc()
	if qiszero(q2) {
		r.real = q1
		return r
	}
	qsincos(q2, (m-n)+2, &sin, &cos)
	tmp := qmul(q1, cos)
	r.real = qmappr(tmp, epsilon, conf.triground)
	tmp = qmul(q1, sin)
	r.imag = qmappr(tmp, epsilon, conf.triground)
	return r
}

// cPower: Raise one complex number to the power of another one to within the
// specified error.
//
// IMPORTANT NOTE: This function will return NULL when
//
//	c_exp(COMPLEX *c, NUMBER *epsilon) return NULL because
//	qexp(NUMBER *q, NUMBER *epsilon) returns NULL because
//	"Too-large re(argument) for exp" resulting
//	in an E_POWER_4 error.
//
// This function also returns NULL when epsilon is invalid,
// or if we are given a non-positive real exponent of zero for complex power.
func cPower(c1 *Complex, c2 *Complex, epsilon *Number) *Complex {
	var m2 int
	var qtmp1 *Number
	var qtmp2 *Number
	var epsilon1 *Number
	var tmp *Number
	if !checkEpsilon(epsilon) {
		return nil
	}
	if ciszero(c1) {
		if cisreal(c2) && qisneg(c2.real) {
			return nil
		}
		return czero
	}
	n := qilog2(epsilon)
	m2 = -1000000
	m1 := m2
	k1Num := qzero
	k2Num := qzero
	if !qiszero(c2.real) {
		qtmp1 = qsquare(c1.real)
		qtmp2 = qsquare(c1.imag)
		a2b2 := qqadd(qtmp1, qtmp2)
		m1 = qilog2(c2.real)
		epsilon1 = qbitvalue(-m1 - 1)
		qtmp1 = qln(a2b2, epsilon1)
		qtmp2 = qmul(qtmp1, c2.real)
		qtmp1 = qmul(qtmp2, qlge)
		k1Num = qint(qtmp1)
		if qisneg(qtmp1) && qisfrac(qtmp1) {
			tmp = qdec(k1Num)
			k1Num = tmp
		}
	}
	if !qiszero(c2.imag) {
		m2 = qilog2(c2.imag)
		epsilon1 = qbitvalue(-m2 - 1)
		qtmp1 = qatan2(c1.imag, c1.real, epsilon1)
		qtmp2 = qmul(qtmp1, c2.imag)
		qtmp1 = qscale(qtmp2, -1)
		qtmp2 = qmul(qtmp1, qlge)
		k2Num = qint(qtmp2)
		if qisneg(qtmp2) && qisfrac(qtmp2) {
			tmp = qdec(k2Num)
			k2Num = tmp
		}
	}
	var m int
	if m2 > m1 {
		m = m2
	} else {
		m = m1
	}
	tmp = qsub(k1Num, k2Num)
	kNum := qinc(tmp)
	nNum := itoq(n)
	if qrel(kNum, nNum) < 0 {
		return czero
	}
	tmp = itoq(1 << 30)
	if qrel(kNum, tmp) > 0 {
		return nil
	}
	tmp = qsub(nNum, kNum)
	mNum := itoq(m)
	tmp2 := qsub(tmp, mNum)
	twoNum := itoq(2)
	ep1PowerOf2 := qsub(tmp2, twoNum)
	epsilon1 = qqbitvalue(*ep1PowerOf2)
	if epsilon1 == nil {
		return nil
	}
	ctmp1 := cLn(c1, epsilon1)
	ctmp2 := cMul(ctmp1, c2)
	ctmp1 = cExp(ctmp2, epsilon)
	return ctmp1
}

// comprint: Print a complex number in the current output mode.
func comprint(c *Complex) {
	if conf.outmode == MODE_FRAC {
		cprintfr(c)
		return
	}
	if !qiszero(c.real) || qiszero(c.imag) {
		qprintnum(c.real, MODE_DEFAULT, conf.outdigits)
	}
	qtmp := c.imag
	if qiszero(qtmp) {
		return
	}
	if conf.complexSpace {
		mathChr(' ')
	}
	if !qiszero(c.real) && !qisneg(qtmp) {
		mathChr('+')
	}
	if qisneg(qtmp) {
		mathChr('-')
		qtmp.num = zabs(qtmp.num)
	}
	if conf.complexSpace {
		mathChr(' ')
	}
	qprintnum(qtmp, MODE_DEFAULT, conf.outdigits)
	mathChr('i')
}

// cprintfr: Print a complex number in rational representation.
// Example:  2/3-4i/5
func cprintfr(c *Complex) {
	r := c.real
	i := c.imag
	if !qiszero(r) || qiszero(i) {
		qprintfr(r, 0, false)
	}
	if qiszero(i) {
		return
	}
	if !qiszero(r) && !qisneg(i) {
		mathChr('+')
	}
	zprintval(i.num, 0, 0)
	mathChr('i')
	if qisfrac(i) {
		if conf.fractionSpace {
			mathChr(' ')
		}
		mathChr('/')
		if conf.fractionSpace {
			mathChr(' ')
		}
		zprintval(i.den, 0, 0)
	}
}

func cIlog(c *Complex, base zvalue) *Number {
	qr := qilog(c.real, base)
	qi := qilog(c.imag, base)
	if qr == nil {
		if qi == nil {
			return nil
		}
		return qi
	}
	if qi == nil {
		return qr
	}
	if qrel(qr, qi) >= 0 {
		return qr
	}
	return qi
}

// cVersin: COMPLEX valued versed trigonometric sine
//
// This uses the formula:
//
//	versin(x) = 1 - cos(x)
//
// given:
//
//	c           complex value to pass to the trig function
//	epsilon     error tolerance / precision for trig calculation
//
// returns:
//
//	complex value result of trig function on q with error epsilon
func cVersin(c *Complex, epsilon *Number) *Complex {
	ctmp := cCos(c, epsilon)
	if ctmp == nil {
		mathError("Failed to compute complex cosine for complex versin")
	}
	r := cSub(cone, ctmp)
	return r
}

// cAversin: COMPLEX valued inverse versed trigonometric sine
//
// This uses the formula:
//
//	aversin(x) = acos(1 - x)
//
// given:
//
//	c           complex value to pass to the trig function
//	epsilon     error tolerance / precision for trig calculation
//
// returns:
//
//	complex value result of trig function on q with error epsilon
func cAversin(c *Complex, epsilon *Number) *Complex {
	ctmp := cSub(cone, c)
	r := cAcos(ctmp, epsilon)
	return r
}

// cCoversin: COMPLEX valued coversed trigonometric sine
//
// This uses the formula:
//
//	coversin(x) = 1 - cos(x)
//
// given:
//
//	c           complex value to pass to the trig function
//	epsilon     error tolerance / precision for trig calculation
//
// returns:
//
//	complex value result of trig function on q with error epsilon
func cCoversin(c *Complex, epsilon *Number) *Complex {
	ctmp := cSin(c, epsilon)
	if ctmp == nil {
		mathError("Failed to compute complex sine for complex coversin")
	}
	r := cSub(cone, ctmp)
	return r
}

// cAcoversin: COMPLEX valued inverse coversed trigonometric sine
//
// This uses the formula:
//
//	acoversin(x) = asin(1 - x)
//
// given:
//
//	c           complex value to pass to the trig function
//	epsilon     error tolerance / precision for trig calculation
//
// returns:
//
//	complex value result of trig function on q with error epsilon
func cAcoversin(c *Complex, epsilon *Number) *Complex {
	ctmp := cSub(cone, c)
	r := cAsin(ctmp, epsilon)
	return r
}

// cVercos: COMPLEX valued versed trigonometric cosine
//
// This uses the formula:
//
//	vercos(x) = 1 + cos(x)
//
// given:
//
//	c           complex value to pass to the trig function
//	epsilon     error tolerance / precision for trig calculation
//
// returns:
//
//	complex value result of trig function on q with error epsilon
func cVercos(c *Complex, epsilon *Number) *Complex {
	ctmp := cCos(c, epsilon)
	if ctmp == nil {
		mathError("Failed to compute complex cosine for complex vercos")
	}
	r := cAdd(cone, ctmp)
	return r
}

// cAvercos: COMPLEX valued inverse versed trigonometric cosine
//
// This uses the formula:
//
//	avercos(x) = acos(x - 1)
//
// given:
//
//	c           complex value to pass to the trig function
//	epsilon     error tolerance / precision for trig calculation
//
// returns:
//
//	complex value result of trig function on q with error epsilon
func cAvercos(c *Complex, epsilon *Number) *Complex {
	ctmp := cSub(c, cone)
	r := cAcos(ctmp, epsilon)
	return r
}

// cCovercos: COMPLEX valued coversed trigonometric cosine
//
// This uses the formula:
//
//	covercos(x) = 1 + sin(x)
//
// given:
//
//	c           complex value to pass to the trig function
//	epsilon     error tolerance / precision for trig calculation
//
// returns:
//
//	complex value result of trig function on q with error epsilon
func cCovercos(c *Complex, epsilon *Number) *Complex {
	ctmp := cSin(c, epsilon)
	if ctmp == nil {
		mathError("Failed to compute complex sine for complex covercos")
	}
	r := cAdd(cone, ctmp)
	return r
}

// cAcovercos: COMPLEX valued inverse coversed trigonometric cosine
//
// This uses the formula:
//
//	acovercos(x) = asin(x - 1)
//
// given:
//
//	c           complex value to pass to the trig function
//	epsilon     error tolerance / precision for trig calculation
//
// returns:
//
//	complex value result of trig function on q with error epsilon
func cAcovercos(c *Complex, epsilon *Number) *Complex {
	ctmp := cSub(c, cone)
	r := cAsin(ctmp, epsilon)
	return r
}

// cHaversin: COMPLEX valued half versed trigonometric sine
//
// This uses the formula:
//
//	haversin(x) = versin(x) / 2
//
// given:
//
//	c           complex value to pass to the trig function
//	epsilon     error tolerance / precision for trig calculation
//
// returns:
//
//	complex value result of trig function on q with error epsilon
func cHaversin(c *Complex, epsilon *Number) *Complex {
	ctmp := cVersin(c, epsilon)
	if ctmp == nil {
		mathError("Failed to compute complex versed sine for complex haversin")
	}
	r := cDivq(ctmp, qtwo)
	return r
}

// cAhaversin: COMPLEX valued inverse half versed trigonometric sine
//
// This uses the formula:
//
//	ahaversin(x) = acos(1 - 2*x)
//
// given:
//
//	c           complex value to pass to the trig function
//	epsilon     error tolerance / precision for trig calculation
//
// returns:
//
//	complex value result of trig function on q with error epsilon
func cAhaversin(c *Complex, epsilon *Number) *Complex {
	x2 := cMulq(c, qtwo)
	ctmp := cSub(cone, x2)
	r := cAcos(ctmp, epsilon)
	return r
}

// cHacoversin: COMPLEX valued half coversed trigonometric sine
//
// This uses the formula:
//
//	hacoversin(x) = coversin(x) / 2
//
// given:
//
//	c           complex value to pass to the trig function
//	epsilon     error tolerance / precision for trig calculation
//
// returns:
//
//	complex value result of trig function on q with error epsilon
func cHacoversin(c *Complex, epsilon *Number) *Complex {
	ctmp := cCoversin(c, epsilon)
	if ctmp == nil {
		mathError("Failed to compute complex coversed sine for complex hacoversin")
	}
	r := cDivq(ctmp, qtwo)
	return r
}

// cAhacoversin: COMPLEX valued inverse half coversed trigonometric sine
//
// This uses the formula:
//
//	ahacoversin(x) = asin(1 - 2*x)
//
// given:
//
//	c           complex value to pass to the trig function
//	epsilon     error tolerance / precision for trig calculation
//
// returns:
//
//	complex value result of trig function on q with error epsilon
func cAhacoversin(c *Complex, epsilon *Number) *Complex {
	x2 := cMulq(c, qtwo)
	ctmp := cSub(cone, x2)
	r := cAsin(ctmp, epsilon)
	return r
}

// cHavercos: COMPLEX valued half coversed trigonometric sine
//
// This uses the formula:
//
//	havercos(x) = vercos(x) / 2
//
// given:
//
//	c           complex value to pass to the trig function
//	epsilon     error tolerance / precision for trig calculation
//
// returns:
//
//	complex value result of trig function on q with error epsilon
func cHavercos(c *Complex, epsilon *Number) *Complex {
	ctmp := cVercos(c, epsilon)
	if ctmp == nil {
		mathError("Failed to compute complex versed cosine for complex havercos")
	}
	r := cDivq(ctmp, qtwo)
	return r
}

// cAhavercos: COMPLEX valued inverse half coversed trigonometric sine
//
// This uses the formula:
//
//	ahavercos(x) = acos(2*x - 1)
//
// given:
//
//	c           complex value to pass to the trig function
//	epsilon     error tolerance / precision for trig calculation
//
// returns:
//
//	complex value result of trig function on q with error epsilon
func cAhavercos(c *Complex, epsilon *Number) *Complex {
	x2 := cMulq(c, qtwo)
	ctmp := cSub(cone, x2)
	r := cAcos(ctmp, epsilon)
	return r
}

// cHacovercos: COMPLEX valued half coversed trigonometric cosine
//
// This uses the formula:
//
//	hacovercos(x) = covercos(x) / 2
//
// given:
//
//	c           complex value to pass to the trig function
//	epsilon     error tolerance / precision for trig calculation
//
// returns:
//
//	complex value result of trig function on q with error epsilon
func cHacovercos(c *Complex, epsilon *Number) *Complex {
	ctmp := cCovercos(c, epsilon)
	if ctmp == nil {
		mathError("Failed to compute complex coversed cosine for complex hacovercos")
	}
	r := cDivq(ctmp, qtwo)
	return r
}

// cAhacovercos: COMPLEX valued inverse half coversed trigonometric cosine
//
// This uses the formula:
//
//	ahacovercos(x) = asin(2*x - 1)
//
// given:
//
//	c           complex value to pass to the trig function
//	epsilon     error tolerance / precision for trig calculation
//
// returns:
//
//	complex value result of trig function on q with error epsilon
func cAhacovercos(c *Complex, epsilon *Number) *Complex {
	x2 := cMulq(c, qtwo)
	ctmp := cSub(cone, x2)
	r := cAsin(ctmp, epsilon)
	return r
}

// cExsec: COMPLEX valued exterior trigonometric secant
//
// This uses the formula:
//
//	exsec(x) = sec(x) - 1
//
// given:
//
//	c           complex value to pass to the trig function
//	epsilon     error tolerance / precision for trig calculation
//
// returns:
//
//	complex value result of trig function on q with error epsilon
func cExsec(c *Complex, epsilon *Number) *Complex {
	ctmp := cSec(c, epsilon)
	if ctmp == nil {
		mathError("Failed to compute complex cosine for complex exsec")
	}
	r := cSub(ctmp, cone)
	return r
}

// cAexsec: COMPLEX valued inverse exterior trigonometric secant
//
// This uses the formula:
//
//	aexsec(x) = asec(x + 1)
//
// given:
//
//	c           complex value to pass to the trig function
//	epsilon     error tolerance / precision for trig calculation
//
// returns:
//
//	complex value result of trig function on q with error epsilon
func cAexsec(c *Complex, epsilon *Number) *Complex {
	ctmp := cAddq(c, qone)
	r := cAsec(ctmp, epsilon)
	return r
}

// cExcsc: COMPLEX valued exterior trigonometric cosecant
//
// This uses the formula:
//
//	excsc(x) = csc(x) - 1
//
// given:
//
//	c           complex value to pass to the trig function
//	epsilon     error tolerance / precision for trig calculation
//
// returns:
//
//	complex value result of trig function on q with error epsilon
func cExcsc(c *Complex, epsilon *Number) *Complex {
	ctmp := cCsc(c, epsilon)
	if ctmp == nil {
		mathError("Failed to compute complex sine for complex excsc")
	}
	r := cSub(ctmp, cone)
	return r
}

// cAexcsc: COMPLEX valued inverse exterior trigonometric cosecant
//
// This uses the formula:
//
//	aexcsc(x) = acsc(x + 1)
//
// given:
//
//	c           complex value to pass to the trig function
//	epsilon     error tolerance / precision for trig calculation
//
// returns:
//
//	complex value result of trig function on q with error epsilon
func cAexcsc(c *Complex, epsilon *Number) *Complex {
	ctmp := cAddq(c, qone)
	r := cAcsc(ctmp, epsilon)
	return r
}

// cCrd: COMPLEX valued trigonometric chord of a unit circle
//
// This uses the formula:
//
//	crd(x) = 2 * sin(x / 2)
//
// given:
//
//	c           complex value to pass to the trig function
//	epsilon     error tolerance / precision for trig calculation
//
// returns:
//
//	complex value result of trig function on q with error epsilon
func cCrd(c *Complex, epsilon *Number) *Complex {
	cdiv2 := cDivq(c, qtwo)
	ctmp := cSin(cdiv2, epsilon)
	if ctmp == nil {
		mathError("Failed to compute complex sine for complex crd")
	}
	r := cMulq(ctmp, qtwo)
	return r
}

// cAcrd: COMPLEX valued inverse trigonometric chord of a unit circle
//
// This uses the formula:
//
//	acrd(x) = 2 * asin(x / 2)
//
// given:
//
//	c           complex value to pass to the trig function
//	epsilon     error tolerance / precision for trig calculation
//
// returns:
//
//	complex value result of trig function on q with error epsilon
func cAcrd(c *Complex, epsilon *Number) *Complex {
	cdiv2 := cDivq(c, qtwo)
	ctmp := cAsin(cdiv2, epsilon)
	r := cMulq(ctmp, qtwo)
	return r
}

// cCas: COMPLEX valued cosine plus sine
//
// This uses the formula:
//
//	cas(x) = cos(x) + sin(x)
//
// given:
//
//	c           complex value to pass to the trig function
//	epsilon     error tolerance / precision for trig calculation
//
// returns:
//
//	complex value result of trig function on q with error epsilon
func cCas(c *Complex, epsilon *Number) *Complex {
	csin := cSin(c, epsilon)
	if csin == nil {
		mathError("Failed to compute complex sine for complex cas")
	}
	ccos := cCos(c, epsilon)
	if ccos == nil {
		mathError("Failed to compute complex cosine for complex cas")
	}
	r := cAdd(csin, ccos)
	return r
}

// cCis: COMPLEX valued Euler's formula
//
// This uses the formula:
//
//	cis(x) = cos(x) + 1i*sin(x)
//	cis(x) = exp(1i * x)
//
// given:
//
//	c           complex value to pass to the trig function
//	epsilon     error tolerance / precision for trig calculation
//
// returns:
//
//	complex value result of trig function on q with error epsilon
func cCis(c *Complex, epsilon *Number) *Complex {
	ctmp := cMul(c, conei)
	r := cExp(ctmp, epsilon)
	if r == nil {
		mathError("Failed to compute complex exp for complex cis")
	}
	return r
}

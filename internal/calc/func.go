package calc

import (
	"os"
	"strings"
	"syscall"
	"time"
)

var (
	newerrorstr StringHead
	nexterrnum  = E__USERDEF
)

// verifyEps: verify that the eps argument is a valid error value
//
// The eps argument, when given to a builtin function, overrides
// the global epsilon value.  As such, the numeric value of eps must be:
//
//	0 < eps < 1
//
// given:
//
//	veps    a eps VALUE passed to a builtin function
//
// returns:
//
//	true    veps is a non-NULL pointer to a VALUE, and
//	        VALUE type is V_NUM,
//	        eps value is 0 < eps < 1
//	false   otherwise
func verifyEps(veps *Value) bool {
	if veps == nil {
		return false
	}
	if veps.vType != V_NUM {
		return false
	}
	eps := veps.vNum()
	if !checkEpsilon(eps) {
		return false
	}
	return true
}

// nameNewerrorstr: obtain the name string for a user-described error code
//
// given:
//
//	errnum  errnum code to convert
//
// returns:
//
//	!= NULL ==> non-empty name string for a user-described error
//	== NULL ==> errnum is not valid, or name string is empty, or name string not found
func nameNewerrorstr(errnum int) string {
	if !isValidErrnum(errnum) {
		return ""
	}
	if errnum < E__USERDEF || errnum > E__USERMAX {
		return ""
	}
	if errnum >= nexterrnum {
		return ""
	}
	cp := namestr(&newerrorstr, errnum-E__USERDEF)
	if cp == "" {
		return ""
	}
	return cp
}

func fEval(vp *Value) Value {
	var newfunc *Func
	if vp.vType != V_STR {
		return errorValue(E_EVAL_2)
	}
	var str string
	str = vp.vStr().text()
	num := uint64(len(vp.vStr().sStr))
	_ = num
	switch openstring(str) {
	case -2:
		return errorValue(E_EVAL_3)
	case -1:
		return errorValue(E_EVAL_4)
	}
	oldfunc := curfunc
	enterfilescope()
	tempStoponerror := stoponerror
	stoponerror = -1
	if evaluate(true) {
		stoponerror = tempStoponerror
		closeinput()
		exitfilescope()
		sp--
		newfunc = curfunc
		curfunc = oldfunc
		result := newfunc.fSavedvalue
		newfunc.fSavedvalue.vType = V_NULL
		newfunc.fSavedvalue.vSubtype = V_NOSUBTYPE
		return result
	}
	stoponerror = tempStoponerror
	closeinput()
	exitfilescope()
	newfunc = curfunc
	curfunc = oldfunc
	freevalue(&newfunc.fSavedvalue)
	newfunc.fSavedvalue.vType = V_NULL
	newfunc.fSavedvalue.vSubtype = V_NOSUBTYPE
	return errorValue(E_EVAL)
}

func fPrompt(vp *Value) Value {
	var result Value
	result.vType = V_STR
	result.vSubtype = V_NOSUBTYPE
	openterminal()
	printvalue(vp, PRINT_SHORT)
	mathFlush()
	cp, ok := nextline()
	closeinput()
	if !ok {
		result.vType = V_NULL
		return result
	}
	if cp == "" {
		result.setStr(nullstring)
		return result
	}
	result.setStr(makestring(cp))
	return result
}

func fDisplay(count int, vals []*Value) Value {
	var res Value
	res.vType = V_NUM
	res.vSubtype = V_NOSUBTYPE
	oldvalue := conf.outdigits
	if count > 0 {
		if vals[0].vType != V_NUM || qisfrac(vals[0].vNum()) || qisneg(vals[0].vNum()) || zge31b(vals[0].vNum().num) {
			eprintf("Out-of-range arg for display ignored\n")
		} else {
			conf.outdigits = qtoi(vals[0].vNum())
		}
	}
	res.setNum(itoq(oldvalue))
	return res
}

func fNull(count int, vals []*Value) Value {
	var res Value
	res.vType = V_NULL
	res.vSubtype = V_NOSUBTYPE
	return res
}

func fStr(vp *Value) Value {
	var result Value
	var cp string
	result.vType = V_STR
	result.vSubtype = V_NOSUBTYPE
	switch vp.vType {
	case V_STR:
		result.setStr(makenewstring(vp.vStr().text()))
	case V_NULL:
		result.setStr(nullstring)
	case V_OCTET:
		result.setStr(charstring(int(vp.vOctet().get())))
	case V_NUM:
		mathDivertio()
		qprintnum(vp.vNum(), MODE_DEFAULT, conf.outdigits)
		cp = mathGetdivertedio()
		result.setStr(makestring(cp))
	case V_COM:
		mathDivertio()
		comprint(vp.vCom())
		cp = mathGetdivertedio()
		result.setStr(makestring(cp))
	default:
		return errorValue(E_STR)
	}
	return result
}

func fEstr(vp *Value) Value {
	var result Value
	result.vType = V_STR
	result.vSubtype = V_NOSUBTYPE
	mathDivertio()
	printestr(vp)
	cp := mathGetdivertedio()
	result.setStr(makestring(cp))
	return result
}

func fName(vp *Value) Value {
	var result Value
	var cp string
	var name string
	result.vType = V_STR
	result.vSubtype = V_NOSUBTYPE
	switch vp.vType {
	case V_NBLOCK:
		result.vType = V_STR
		result.setStr(makenewstring(vp.vNblock().name))
		return result
	case V_FILE:
		name = findfname(vp.vFile())
		if name == "" {
			result.vType = V_NULL
			return result
		}
		mathDivertio()
		mathStr(name)
		cp = mathGetdivertedio()
	default:
		result.vType = V_NULL
		return result
	}
	result.setStr(makestring(cp))
	return result
}

func fPoly(count int, vals []*Value) Value {
	var result Value
	var tmp Value
	result.vSubtype = V_NOSUBTYPE
	tmp.vSubtype = V_NOSUBTYPE
	if vals[0].vType == V_LIST {
		clist := vals[0].vList()
		lp := listalloc()
		for preDec(&count) > 0 {
			if skipNext(&vals).vType == V_LIST {
				insertitems(lp, vals[0].vList())
			} else {
				insertlistlast(lp, vals[0])
			}
		}
		if !evalpoly(clist, lp.lFirst, &result) {
			result.vType = V_NUM
			result.setNum(qzero)
		}
		return result
	}
	x := vals[preDec(&count)]
	copyvalue(takeNext(&vals), &result)
	for preDec(&count) > 0 {
		mulvalue(&result, x, &tmp)
		freevalue(&result)
		addvalue(takeNext(&vals), &tmp, &result)
		freevalue(&tmp)
	}
	return result
}

func fMne(val1 *Number, val2 *Number, val3 *Number) *Number {
	tmp := qsub(val1, val2)
	res := itoq(b2i(!qdivides(tmp, val3)))
	return res
}

func fIsrel(val1 *Number, val2 *Number) *Number {
	if qisfrac(val1) || qisfrac(val2) {
		mathError("Non-integer for isrel")
	}
	return itoq(b2i(zrelprime(val1.num, val2.num)))
}

func fIssquare(vp *Number) *Number {
	return itoq(b2i(qissquare(vp)))
}

func fIsprime(count int, vals []*Number) *Number {
	var err *Number
	if count == 2 {
		if qisfrac(vals[1]) {
			mathError("2nd isprime arg must be an integer")
		}
		err = vals[1]
	} else {
		err = nil
	}
	if qisfrac(vals[0]) {
		if err != nil {
			return err
		}
		mathError("non-integral arg for builtin function isprime")
	}
	switch zisprime(vals[0].num) {
	case 0:
		return qzero
	case 1:
		return qone
	}
	if err == nil {
		mathError("isprime argument is an odd value > 2^32")
	}
	return err
}

func fNprime(count int, vals []*Number) *Number {
	var err *Number
	if count == 2 {
		if qisfrac(vals[1]) {
			mathError("2nd nextprime arg must be an integer")
		}
		err = vals[1]
	} else {
		err = nil
	}
	if qisfrac(vals[0]) {
		if err != nil {
			return err
		}
		mathError("non-integral arg 1 for builtin function nextprime")
	}
	nxtPrime := znprime(vals[0].num)
	if nxtPrime > 1 {
		return utoq(nxtPrime)
	} else if nxtPrime == 0 {
		return utoq(4294967311)
	}
	if err == nil {
		mathError("nextprime arg 1 is >= 2^32")
	}
	return err
}

func fPprime(count int, vals []*Number) *Number {
	var err *Number
	if count == 2 {
		if qisfrac(vals[1]) {
			mathError("2nd prevprime arg must be an integer")
		}
		err = vals[1]
	} else {
		err = nil
	}
	if qisfrac(vals[0]) {
		if err != nil {
			return err
		}
		mathError("non-integral arg 1 for builtin function prevprime")
	}
	prevPrime := zpprime(vals[0].num)
	if prevPrime > 1 {
		return utoq(prevPrime)
	}
	if prevPrime == 0 {
		return qzero
	}
	if err == nil {
		if prevPrime == 0 {
			mathError("prevprime arg 1 is <= 2")
		} else {
			mathError("prevprime arg 1 is >= 2^32")
		}
	}
	return err
}

func fFactor(count int, vals []*Number) *Number {
	var err *Number
	var limit zvalue
	if count == 3 {
		if qisfrac(vals[2]) {
			mathError("3rd factor arg must be an integer")
		}
		err = vals[2]
	} else {
		err = nil
	}
	if count >= 2 {
		if qisfrac(vals[1]) {
			if err != nil {
				return err
			}
			mathError("non-integral arg 2 for builtin factor")
		}
		limit = vals[1].num
	} else {
		limit = utoz(0xffffffff)
	}
	if qisfrac(vals[0]) {
		if err != nil {
			return err
		}
		mathError("non-integral arg 1 for builtin pfactor")
	}
	n := vals[0].num
	factor := qalloc()
	res := zfactor(n, limit, &factor.num)
	if res < 0 {
		if err != nil {
			return err
		}
		mathError("limit >= 2^32 for builtin factor")
	} else if res == 0 {
		return factor
	}
	return factor
}

func fPix(count int, vals []*Number) *Number {
	var err *Number
	if count == 2 {
		if qisfrac(vals[1]) {
			mathError("2nd pix arg must be an integer")
		}
		err = vals[1]
	} else {
		err = nil
	}
	if qisfrac(vals[0]) {
		if err != nil {
			return err
		}
		mathError("non-integral arg 1 for builtin function pix")
	}
	value := zpix(vals[0].num)
	if value >= 0 {
		return utoq(uint64(value))
	}
	if err == nil {
		mathError("pix arg 1 is >= 2^32")
	}
	return err
}

func fPrevcand(count int, vals []*Number) *Number {
	var tmp zvalue
	var zcount *zvalue = nil
	var zmodulus zvalue
	zmodulus = one
	var zresidue zvalue
	zresidue = zero
	var zskip zvalue
	zskip = one
	switch count {
	case 5:
		if !qisint(vals[4]) {
			mathError("prevcand 5th arg must both be integer")
		}
		zmodulus = vals[4].num
		fallthrough
	case 4:
		if !qisint(vals[3]) {
			mathError("prevcand 4th arg must both be integer")
		}
		zresidue = vals[3].num
		fallthrough
	case 3:
		if !qisint(vals[2]) {
			mathError("prevcand skip arg (3rd) must be an integer or omitted")
		}
		zskip = vals[2].num
		fallthrough
	case 2:
		if !qisint(vals[1]) {
			mathError("prevcand count arg (2nd) must be an integer or omitted")
		}
		zcount = &vals[1].num
		fallthrough
	case 1:
		if !qisint(vals[0]) {
			mathError("prevcand search arg (1st) must be an integer")
		}
	default:
		mathError("invalid number of args passed to prevcand")
	}
	if zcount == nil {
		count = 1
	} else {
		if zge24b(*zcount) {
			mathError("prevcand count arg (2nd) must be < 2^24")
		}
		count = ztoi(*zcount)
	}
	if zprevcand(vals[0].num, count, zskip, zresidue, zmodulus, &tmp) {
		ans := qalloc()
		ans.num = tmp
		return ans
	}
	return qzero
}

func fNextcand(count int, vals []*Number) *Number {
	var tmp zvalue
	var zcount *zvalue = nil
	var zmodulus zvalue
	zmodulus = one
	var zresidue zvalue
	zresidue = zero
	var zskip zvalue
	zskip = one
	switch count {
	case 5:
		if !qisint(vals[4]) {
			mathError("nextcand 5th args must be integer")
		}
		zmodulus = vals[4].num
		fallthrough
	case 4:
		if !qisint(vals[3]) {
			mathError("nextcand 5th args must be integer")
		}
		zresidue = vals[3].num
		fallthrough
	case 3:
		if !qisint(vals[2]) {
			mathError("nextcand skip arg (3rd) must be an integer or omitted")
		}
		zskip = vals[2].num
		fallthrough
	case 2:
		if !qisint(vals[1]) {
			mathError("nextcand count arg (2nd) must be an integer or omitted")
		}
		zcount = &vals[1].num
		fallthrough
	case 1:
		if !qisint(vals[0]) {
			mathError("nextcand search arg (1st) must be an integer")
		}
	default:
		mathError("invalid number of args passed to nextcand")
	}
	if zcount == nil {
		count = 1
	} else {
		if zge24b(*zcount) {
			mathError("prevcand count arg (2nd) must be < 2^24")
		}
		count = ztoi(*zcount)
	}
	if znextcand(vals[0].num, count, zskip, zresidue, zmodulus, &tmp) {
		ans := qalloc()
		ans.num = tmp
		return ans
	}
	return qzero
}

func fSeed() *Number {
	return pseudoSeed()
}

func fRand(count int, vals []*Number) *Number {
	var ans *Number
	switch count {
	case 0:
		ans = qalloc()
		ans.num = zrand(64)
	case 1:
		if !qisint(vals[0]) {
			mathError("rand limit must be an integer")
		}
		if zislezero(vals[0].num) {
			mathError("rand limit must > 0")
		}
		ans = qalloc()
		ans.num = zrandrange(zero, vals[0].num)
	case 2:
		if !qisint(vals[0]) || !qisint(vals[1]) {
			mathError("rand range must be integers")
		}
		ans = qalloc()
		ans.num = zrandrange(vals[0].num, vals[1].num)
	default:
		mathError("invalid number of args passed to rand")
		return nil
	}
	return ans
}

func fRandbit(count int, vals []*Number) *Number {
	var ans *Number
	if count == 0 {
		ztmp := zrand(1)
		if ziszero(ztmp) {
			ans = qzero
		} else {
			ans = qone
		}
		return ans
	}
	if !qisint(vals[0]) {
		mathError("rand bit count must be an integer")
	}
	if zge31b(vals[0].num) {
		mathError("huge rand bit count")
	}
	ans = qalloc()
	cnt := ztolong(vals[0].num)
	if zisneg(vals[0].num) {
		zrandskip(cnt)
		ans.num = itoz(cnt)
	} else {
		ans.num = zrand(cnt)
	}
	return ans
}

func fSrand(count int, vals []*Value) Value {
	var result Value
	result.vType = V_RAND
	result.vSubtype = V_NOSUBTYPE
	switch count {
	case 0:
		result.setRand(zsrand(nil, nil))
	case 1:
		switch vals[0].vType {
		case V_NUM:
			if !qisint(vals[0].vNum()) {
				mathError("srand number seed must be an integer")
			}
			result.setRand(zsrand(&vals[0].vNum().num, nil))
		case V_RAND:
			result.setRand(zsetrand(vals[0].vRand()))
		case V_MAT:
			result.setRand(zsrand(nil, vals[0].vMat()))
		default:
			mathError("illegal type of arg passed to srand()")
		}
	default:
		mathError("bad arg count to srand()")
	}
	return result
}

func fRandom(count int, vals []*Number) *Number {
	var ans *Number
	switch count {
	case 0:
		ans = qalloc()
		ans.num = zrandom(64)
	case 1:
		if !qisint(vals[0]) {
			mathError("random limit must be an integer")
		}
		if zislezero(vals[0].num) {
			mathError("random limit must > 0")
		}
		ans = qalloc()
		ans.num = zrandomrange(zero, vals[0].num)
	case 2:
		if !qisint(vals[0]) || !qisint(vals[1]) {
			mathError("random range must be integers")
		}
		ans = qalloc()
		ans.num = zrandomrange(vals[0].num, vals[1].num)
	default:
		mathError("invalid number of args passed to random")
		return nil
	}
	return ans
}

func fRandombit(count int, vals []*Number) *Number {
	var ans *Number
	var ztmp zvalue
	if count == 0 {
		ztmp = zrandom(1)
		if ziszero(ztmp) {
			ans = qzero
		} else {
			ans = qone
		}
		return ans
	}
	if !qisint(vals[0]) {
		mathError("random bit count must be an integer")
	}
	if zge31b(vals[0].num) {
		mathError("huge random bit count")
	}
	ans = qalloc()
	cnt := ztolong(vals[0].num)
	if zisneg(vals[0].num) {
		zrandomskip(cnt)
		ans.num = itoz(cnt)
	} else {
		ans.num = zrandom(cnt)
	}
	return ans
}

func fSrandom(count int, vals []*Value) Value {
	var result Value
	result.vType = V_RANDOM
	result.vSubtype = V_NOSUBTYPE
	switch count {
	case 0:
		result.setRandom(zsetrandom(nil))
	case 1:
		switch vals[0].vType {
		case V_NUM:
			if !qisint(vals[0].vNum()) {
				mathError("srandom number seed must be an integer")
			}
			result.setRandom(zsrandom1(vals[0].vNum().num, true))
		case V_RANDOM:
			result.setRandom(zsetrandom(vals[0].vRandom()))
		default:
			mathError("illegal type of arg passed to srandom()")
		}
	case 2:
		if vals[0].vType != V_NUM || !qisint(vals[0].vNum()) {
			mathError("srandom seed must be an integer")
		}
		if vals[1].vType != V_NUM || !qisint(vals[1].vNum()) {
			mathError("srandom Blum modulus must be an integer")
		}
		result.setRandom(zsrandom2(vals[0].vNum().num, vals[1].vNum().num))
	case 4:
		if vals[0].vType != V_NUM || !qisint(vals[0].vNum()) {
			mathError("srandom seed must be an integer")
		}
		if vals[1].vType != V_NUM || !qisint(vals[1].vNum()) {
			mathError("srandom 2nd arg must be an integer")
		}
		if vals[2].vType != V_NUM || !qisint(vals[2].vNum()) {
			mathError("srandom 3rd arg must be an integer")
		}
		if vals[3].vType != V_NUM || !qisint(vals[3].vNum()) {
			mathError("srandom 4th arg must be an integer")
		}
		if zge24b(vals[3].vNum().num) {
			mathError("srandom trials count is excessive")
		}
		result.setRandom(zsrandom4(vals[0].vNum().num, vals[1].vNum().num, vals[2].vNum().num, ztoi(vals[3].vNum().num)))
	default:
		mathError("bad arg count to srandom()")
	}
	return result
}

func fPrimetest(count int, vals []*Number) *Number {
	switch count {
	case 1:
		return itoq(b2i(qprimetest(vals[0], qone, qone)))
	case 2:
		return itoq(b2i(qprimetest(vals[0], vals[1], qone)))
	default:
		return itoq(b2i(qprimetest(vals[0], vals[1], vals[2])))
	}
}

func fSetbit(count int, vals []*Value) Value {
	var result Value
	result.vType = V_NULL
	result.vSubtype = V_NOSUBTYPE
	var r bool
	if count == 3 {
		r = testvalue(vals[2])
	} else {
		r = true
	}
	if vals[1].vType != V_NUM || qisfrac(vals[1].vNum()) {
		return errorValue(E_SETBIT_1)
	}
	if zge31b(vals[1].vNum().num) {
		return errorValue(E_SETBIT_2)
	}
	if vals[0].vType != V_STR {
		return errorValue(E_SETBIT_3)
	}
	index := qtoi(vals[1].vNum())
	if stringsetbit(vals[0].vStr(), index, r) != 0 {
		return errorValue(E_SETBIT_2)
	}
	return result
}

func fDigit(count int, vals []*Value) Value {
	var res Value
	var base zvalue
	if vals[0].vType != V_NUM {
		return errorValue(E_DGT_1)
	}
	if vals[1].vType != V_NUM || qisfrac(vals[1].vNum()) {
		return errorValue(E_DGT_2)
	}
	if count == 3 {
		if vals[2].vType != V_NUM || qisfrac(vals[2].vNum()) {
			return errorValue(E_DGT_3)
		}
		base = vals[2].vNum().num
	} else {
		base = ten
	}
	res.vType = V_NUM
	res.vSubtype = V_NOSUBTYPE
	res.setNum(qdigit(vals[0].vNum(), vals[1].vNum().num, base))
	if res.vNum() == nil {
		return errorValue(E_DGT_3)
	}
	return res
}

func fDigits(count int, vals []*Value) Value {
	var base zvalue
	var res Value
	if vals[0].vType != V_NUM {
		return errorValue(E_DGTS_1)
	}
	if count > 1 {
		if vals[1].vType != V_NUM || qisfrac(vals[1].vNum()) || qiszero(vals[1].vNum()) || qisunit(vals[1].vNum()) {
			return errorValue(E_DGTS_2)
		}
		base = vals[1].vNum().num
	} else {
		base = ten
	}
	res.vType = V_NUM
	res.vSubtype = V_NOSUBTYPE
	res.setNum(itoq(qdigits(vals[0].vNum(), base)))
	return res
}

func fPlaces(count int, vals []*Value) Value {
	var places int
	var res Value
	if vals[0].vType != V_NUM {
		return errorValue(E_PLCS_1)
	}
	if count > 1 {
		if vals[1].vType != V_NUM || qisfrac(vals[1].vNum()) {
			return errorValue(E_PLCS_2)
		}
		places = qplaces(vals[0].vNum(), vals[1].vNum().num)
		if places == -2 {
			return errorValue(E_PLCS_2)
		}
	} else {
		places = qdecplaces(vals[0].vNum())
	}
	res.vType = V_NUM
	res.vSubtype = V_NOSUBTYPE
	res.setNum(itoq(places))
	return res
}

func fPopcnt(count int, vals []*Number) *Number {
	bitval := 1
	if count == 2 && qiszero(vals[1]) {
		bitval = 0
	}
	if qisint(vals[0]) {
		return itoq(zpopcnt(vals[0].num, bitval))
	} else {
		return itoq(zpopcnt(vals[0].num, bitval) + zpopcnt(vals[0].den, bitval))
	}
}

func fXor(count int, vals []*Value) Value {
	var q *Number
	var qtmp *Number
	var s *String
	var stmp *String
	var result Value
	var i int
	typ := vals[0].vType
	result.vType = typ
	result.vSubtype = vals[0].vSubtype
	for i = 1; i < count; i++ {
		if vals[i].vType != typ {
			return errorValue(E_XOR_1)
		}
	}
	switch typ {
	case V_NUM:
		q = vals[0].vNum()
		for i = 1; i < count; i++ {
			qtmp = qxor(q, vals[i].vNum())
			q = qtmp
		}
		result.setNum(q)
	case V_STR:
		s = vals[0].vStr()
		for i = 1; i < count; i++ {
			stmp = stringxor(s, vals[i].vStr())
			s = stmp
		}
		result.setStr(s)
	default:
		return errorValue(E_XOR_2)
	}
	return result
}

func minlistitems(lp *List) Value {
	var ep *ListElem
	var term Value
	var rel Value
	var minv Value
	minv.vType = V_NULL
	minv.vSubtype = V_NOSUBTYPE
	term.vType = V_NULL
	term.vSubtype = V_NOSUBTYPE
	for ep = lp.lFirst; ep != nil; ep = ep.eNext {
		vp := &ep.eValue
		switch vp.vType {
		case V_LIST:
			term = minlistitems(vp.vList())
		case V_OBJ:
			term = objcall(OBJ_MIN, vp, NULL_VALUE, NULL_VALUE)
		default:
			copyvalue(vp, &term)
		}
		if minv.vType == V_NULL {
			minv = term
			continue
		}
		if term.vType == V_NULL {
			continue
		}
		relvalue(&term, &minv, &rel)
		if rel.vType != V_NUM {
			freevalue(&term)
			freevalue(&minv)
			freevalue(&rel)
			return errorValue(E_LISTMIN)
		}
		if qisneg(rel.vNum()) {
			freevalue(&minv)
			minv = term
		} else {
			freevalue(&term)
		}
		freevalue(&rel)
	}
	return minv
}

func maxlistitems(lp *List) Value {
	var ep *ListElem
	var term Value
	var rel Value
	var maxv Value
	maxv.vType = V_NULL
	maxv.vSubtype = V_NOSUBTYPE
	term.vType = V_NULL
	term.vSubtype = V_NOSUBTYPE
	for ep = lp.lFirst; ep != nil; ep = ep.eNext {
		vp := &ep.eValue
		switch vp.vType {
		case V_LIST:
			term = maxlistitems(vp.vList())
		case V_OBJ:
			term = objcall(OBJ_MAX, vp, NULL_VALUE, NULL_VALUE)
		default:
			copyvalue(vp, &term)
		}
		if maxv.vType == V_NULL {
			maxv = term
			continue
		}
		if term.vType == V_NULL {
			continue
		}
		relvalue(&maxv, &term, &rel)
		if rel.vType != V_NUM {
			freevalue(&maxv)
			freevalue(&term)
			freevalue(&rel)
			return errorValue(E_LISTMAX)
		}
		if qisneg(rel.vNum()) {
			freevalue(&maxv)
			maxv = term
		} else {
			freevalue(&term)
		}
		freevalue(&rel)
	}
	return maxv
}

func fMin(count int, vals []*Value) Value {
	var minv Value
	var term Value
	var rel Value
	minv.vType = V_NULL
	minv.vSubtype = V_NOSUBTYPE
	term.vType = V_NULL
	term.vSubtype = V_NOSUBTYPE
	for postDec(&count) > 0 {
		vp := takeNext(&vals)
		switch vp.vType {
		case V_LIST:
			term = minlistitems(vp.vList())
		case V_OBJ:
			term = objcall(OBJ_MIN, vp, NULL_VALUE, NULL_VALUE)
		default:
			copyvalue(vp, &term)
		}
		if minv.vType == V_NULL {
			minv = term
			continue
		}
		if term.vType == V_NULL {
			continue
		}
		if term.vType < 0 {
			freevalue(&minv)
			return term
		}
		relvalue(&term, &minv, &rel)
		if rel.vType != V_NUM {
			freevalue(&minv)
			freevalue(&term)
			freevalue(&rel)
			return errorValue(E_MIN)
		}
		if qisneg(rel.vNum()) {
			freevalue(&minv)
			minv = term
		} else {
			freevalue(&term)
		}
		freevalue(&rel)
	}
	return minv
}

func fMax(count int, vals []*Value) Value {
	var maxv Value
	var term Value
	var rel Value
	maxv.vType = V_NULL
	maxv.vSubtype = V_NOSUBTYPE
	term.vType = V_NULL
	term.vSubtype = V_NOSUBTYPE
	for postDec(&count) > 0 {
		vp := takeNext(&vals)
		switch vp.vType {
		case V_LIST:
			term = maxlistitems(vp.vList())
		case V_OBJ:
			term = objcall(OBJ_MAX, vp, NULL_VALUE, NULL_VALUE)
		default:
			copyvalue(vp, &term)
		}
		if maxv.vType == V_NULL {
			maxv = term
			continue
		}
		if term.vType == V_NULL {
			continue
		}
		if term.vType < 0 {
			freevalue(&maxv)
			return term
		}
		relvalue(&maxv, &term, &rel)
		if rel.vType != V_NUM {
			freevalue(&maxv)
			freevalue(&term)
			freevalue(&rel)
			return errorValue(E_MAX)
		}
		if qisneg(rel.vNum()) {
			freevalue(&maxv)
			maxv = term
		} else {
			freevalue(&term)
		}
		freevalue(&rel)
	}
	return maxv
}

func fGcd(count int, vals []*Number) *Number {
	val := qqabs(vals[0])
	for preDec(&count) > 0 {
		tmp := qgcd(val, skipNext(&vals))
		val = tmp
	}
	return val
}

func fLcm(count int, vals []*Number) *Number {
	val := qqabs(vals[0])
	for preDec(&count) > 0 {
		tmp := qlcm(val, skipNext(&vals))
		val = tmp
		if qiszero(val) {
			break
		}
	}
	return val
}

func fHash(count int, vals []*Value) Value {
	var result Value
	result.vType = V_NUM
	result.vSubtype = V_NOSUBTYPE
	var hash uint32
	hash = QUICKHASH_BASIS
	for postDec(&count) > 0 {
		hash = hashvalue(takeNext(&vals), hash)
	}
	result.setNum(utoq(uint64(hash)))
	return result
}

func sumlistitems(lp *List) Value {
	var ep *ListElem
	var term Value
	var tmp Value
	var sum Value
	term.vType = V_NULL
	term.vSubtype = V_NOSUBTYPE
	tmp.vType = V_NULL
	tmp.vSubtype = V_NOSUBTYPE
	sum.vType = V_NULL
	sum.vSubtype = V_NOSUBTYPE
	for ep = lp.lFirst; ep != nil; ep = ep.eNext {
		vp := &ep.eValue
		switch vp.vType {
		case V_LIST:
			term = sumlistitems(vp.vList())
		case V_OBJ:
			term = objcall(OBJ_SUM, vp, NULL_VALUE, NULL_VALUE)
		default:
			addvalue(&sum, vp, &tmp)
			freevalue(&sum)
			if tmp.vType < 0 {
				return tmp
			}
			sum = tmp
			continue
		}
		addvalue(&sum, &term, &tmp)
		freevalue(&sum)
		freevalue(&term)
		sum = tmp
		if sum.vType < 0 {
			break
		}
	}
	return sum
}

func fSum(count int, vals []*Value) Value {
	var tmp Value
	var sum Value
	var term Value
	tmp.vType = V_NULL
	tmp.vSubtype = V_NOSUBTYPE
	sum.vType = V_NULL
	sum.vSubtype = V_NOSUBTYPE
	term.vType = V_NULL
	term.vSubtype = V_NOSUBTYPE
	for postDec(&count) > 0 {
		vp := takeNext(&vals)
		switch vp.vType {
		case V_LIST:
			term = sumlistitems(vp.vList())
		case V_OBJ:
			term = objcall(OBJ_SUM, vp, NULL_VALUE, NULL_VALUE)
		default:
			addvalue(&sum, vp, &tmp)
			freevalue(&sum)
			if tmp.vType < 0 {
				return tmp
			}
			sum = tmp
			continue
		}
		addvalue(&sum, &term, &tmp)
		freevalue(&term)
		freevalue(&sum)
		sum = tmp
		if sum.vType < 0 {
			break
		}
	}
	return sum
}

func fAvg(count int, vals []*Value) Value {
	var tmp Value
	var sum Value
	var div Value
	tmp.vType = V_NULL
	tmp.vSubtype = V_NOSUBTYPE
	sum.vType = V_NULL
	sum.vSubtype = V_NOSUBTYPE
	div.vType = V_NULL
	div.vSubtype = V_NOSUBTYPE
	n := 0
	for postDec(&count) > 0 {
		if vals[0].vType == V_LIST {
			addlistitems(vals[0].vList(), &sum)
			n += countlistitems(takeNext(&vals).vList())
		} else {
			addvalue(&sum, takeNext(&vals), &tmp)
			freevalue(&sum)
			sum = tmp
			n++
		}
		if sum.vType < 0 {
			return sum
		}
	}
	if n < 2 {
		return sum
	}
	div.setNum(itoq(n))
	div.vType = V_NUM
	div.vSubtype = V_NOSUBTYPE
	divvalue(&sum, &div, &tmp)
	freevalue(&sum)
	return tmp
}

func fFact(vp *Value) Value {
	var res Value
	res.vType = V_NUM
	res.vSubtype = V_NOSUBTYPE
	if vp.vType == V_OBJ {
		return objcall(OBJ_FACT, vp, NULL_VALUE, NULL_VALUE)
	}
	if vp.vType != V_NUM {
		mathError("Non-real argument for fact()")
	}
	res.setNum(qfact(vp.vNum()))
	return res
}

func fHmean(count int, vals []*Value) Value {
	var sum Value
	var tmp1 Value
	var tmp2 Value
	n := 0
	sum.vType = V_NULL
	sum.vSubtype = V_NOSUBTYPE
	tmp1.vType = V_NULL
	tmp1.vSubtype = V_NOSUBTYPE
	tmp2.vType = V_NULL
	tmp2.vSubtype = V_NOSUBTYPE
	for postDec(&count) > 0 {
		if vals[0].vType == V_LIST {
			addlistinv(vals[0].vList(), &sum)
			n += countlistitems(takeNext(&vals).vList())
		} else {
			invertvalue(takeNext(&vals), &tmp1)
			addvalue(&sum, &tmp1, &tmp2)
			freevalue(&tmp1)
			freevalue(&sum)
			sum = tmp2
			n++
		}
	}
	if n == 0 {
		return sum
	}
	tmp1.vType = V_NUM
	tmp1.vSubtype = V_NOSUBTYPE
	tmp1.setNum(itoq(n))
	divvalue(&tmp1, &sum, &tmp2)
	freevalue(&sum)
	return tmp2
}

func fHnrmod(val1 *Number, val2 *Number, val3 *Number, val4 *Number) *Number {
	if qisfrac(val1) {
		mathError("1st arg of hnrmod (v) must be an integer")
	}
	if qisfrac(val2) || qisneg(val2) || qiszero(val2) {
		mathError("2nd arg of hnrmod (h) must be an integer > 0")
	}
	if qisfrac(val3) || qisneg(val3) || qiszero(val3) {
		mathError("3rd arg of hnrmod (n) must be an integer > 0")
	}
	if qisfrac(val4) || !zisabsleone(val4.num) {
		mathError("4th arg of hnrmod (r) must be -1, 0 or 1")
	}
	answer := zhnrmod(val1.num, val2.num, val3.num, val4.num)
	res := qalloc()
	res.num = answer
	return res
}

func ssqlistitems(lp *List) Value {
	var ep *ListElem
	var term Value
	var tmp Value
	var sum Value
	term.vType = V_NULL
	term.vSubtype = V_NOSUBTYPE
	tmp.vType = V_NULL
	tmp.vSubtype = V_NOSUBTYPE
	sum.vType = V_NULL
	sum.vSubtype = V_NOSUBTYPE
	for ep = lp.lFirst; ep != nil; ep = ep.eNext {
		vp := &ep.eValue
		if vp.vType == V_LIST {
			term = ssqlistitems(vp.vList())
		} else {
			squarevalue(vp, &term)
		}
		addvalue(&sum, &term, &tmp)
		freevalue(&sum)
		freevalue(&term)
		sum = tmp
		if sum.vType < 0 {
			break
		}
	}
	return sum
}

func fSsq(count int, vals []*Value) Value {
	var tmp Value
	var sum Value
	var term Value
	tmp.vType = V_NULL
	tmp.vSubtype = V_NOSUBTYPE
	sum.vType = V_NULL
	sum.vSubtype = V_NOSUBTYPE
	term.vType = V_NULL
	term.vSubtype = V_NOSUBTYPE
	for postDec(&count) > 0 {
		vp := takeNext(&vals)
		if vp.vType == V_LIST {
			term = ssqlistitems(vp.vList())
		} else {
			squarevalue(vp, &term)
		}
		addvalue(&sum, &term, &tmp)
		freevalue(&term)
		freevalue(&sum)
		sum = tmp
		if sum.vType < 0 {
			break
		}
	}
	return sum
}

func fIsmult(val1 *Number, val2 *Number) *Number {
	return itoq(b2i(qdivides(val1, val2)))
}

func fMeq(val1 *Number, val2 *Number, val3 *Number) *Number {
	tmp := qsub(val1, val2)
	res := itoq(b2i(qdivides(tmp, val3)))
	return res
}

func fExp(count int, vals []*Value) Value {
	var result Value
	var q *Number
	var c *Complex
	result.vSubtype = V_NOSUBTYPE
	eps := conf.epsilon
	if count == 2 {
		if !verifyEps(vals[1]) {
			return errorValue(E_EXP_1)
		}
		eps = vals[1].vNum()
	}
	switch vals[0].vType {
	case V_NUM:
		q = qexp(vals[0].vNum(), eps)
		if q == nil {
			return errorValue(E_EXP_3)
		}
		result.setNum(q)
		result.vType = V_NUM
	case V_COM:
		c = cExp(vals[0].vCom(), eps)
		if c == nil {
			return errorValue(E_EXP_3)
		}
		result.setCom(c)
		result.vType = V_COM
		if cisreal(c) {
			result.setNum(cToQ(c, true))
			result.vType = V_NUM
		}
	default:
		return errorValue(E_EXP_2)
	}
	return result
}

func fLn(count int, vals []*Value) Value {
	var result Value
	var ctmp Complex
	var c *Complex
	result.vSubtype = V_NOSUBTYPE
	err := conf.epsilon
	if count == 2 {
		if !verifyEps(vals[1]) {
			return errorValue(E_LN_1)
		}
		err = vals[1].vNum()
	}
	switch vals[0].vType {
	case V_NUM:
		if qiszero(vals[0].vNum()) {
			return errorValue(E_LN_3)
		}
		if !qisneg(vals[0].vNum()) {
			result.setNum(qln(vals[0].vNum(), err))
			result.vType = V_NUM
			return result
		}
		ctmp.real = vals[0].vNum()
		ctmp.imag = qzero
		c = cLn(&ctmp, err)
	case V_COM:
		if ciszero(vals[0].vCom()) {
			return errorValue(E_LN_3)
		}
		c = cLn(vals[0].vCom(), err)
	default:
		return errorValue(E_LN_2)
	}
	result.vType = V_COM
	result.setCom(c)
	if cisreal(c) {
		result.setNum(cToQ(c, true))
		result.vType = V_NUM
	}
	return result
}

func fLog(count int, vals []*Value) Value {
	var result Value
	var ctmp Complex
	var c *Complex
	result.vSubtype = V_NOSUBTYPE
	err := conf.epsilon
	if count == 2 {
		if !verifyEps(vals[1]) {
			return errorValue(E_LOG_1)
		}
		err = vals[1].vNum()
	}
	switch vals[0].vType {
	case V_NUM:
		if qiszero(vals[0].vNum()) {
			return errorValue(E_LOG_5)
		}
		if !qisneg(vals[0].vNum()) {
			result.setNum(qlog(vals[0].vNum(), err))
			result.vType = V_NUM
			return result
		}
		ctmp.real = vals[0].vNum()
		ctmp.imag = qzero
		c = cLog(&ctmp, err)
	case V_COM:
		if ciszero(vals[0].vCom()) {
			return errorValue(E_LOG_5)
		}
		c = cLog(vals[0].vCom(), err)
	default:
		return errorValue(E_LOG_2)
	}
	if c == nil {
		return errorValue(E_LOG_3)
	}
	result.vType = V_COM
	result.setCom(c)
	if cisreal(c) {
		result.setNum(cToQ(c, true))
		result.vType = V_NUM
	}
	return result
}

func fLog2(count int, vals []*Value) Value {
	var result Value
	var ctmp Complex
	var c *Complex
	result.vSubtype = V_NOSUBTYPE
	err := conf.epsilon
	if count == 2 {
		if !verifyEps(vals[1]) {
			return errorValue(E_LOG2_1)
		}
		err = vals[1].vNum()
	}
	switch vals[0].vType {
	case V_NUM:
		if qiszero(vals[0].vNum()) {
			return errorValue(E_LOG2_4)
		}
		if !qisneg(vals[0].vNum()) && !qiszero(vals[0].vNum()) {
			result.setNum(qlog2(vals[0].vNum(), err))
			result.vType = V_NUM
			return result
		}
		ctmp.real = vals[0].vNum()
		ctmp.imag = qzero
		c = cLog2(&ctmp, err)
	case V_COM:
		if ciszero(vals[0].vCom()) {
			return errorValue(E_LOG2_4)
		}
		c = cLog2(vals[0].vCom(), err)
	default:
		return errorValue(E_LOG2_2)
	}
	if c == nil {
		return errorValue(E_LOG2_3)
	}
	result.vType = V_COM
	result.setCom(c)
	if cisreal(c) {
		result.setNum(cToQ(c, true))
		result.vType = V_NUM
	}
	return result
}

func fLogn(count int, vals []*Value) Value {
	var result Value
	var ctmp Complex
	var pCval *Complex
	var lnXC *Complex
	var lnNC *Complex
	lnOfXIsComplex := false
	lnOfNIsComplex := false
	result.vSubtype = V_NOSUBTYPE
	err := conf.epsilon
	if count == 3 {
		if !verifyEps(vals[2]) {
			return errorValue(E_LOGN_1)
		}
		err = vals[2].vNum()
	}
	lnXR := qalloc()
	lnNR := qalloc()
	if vals[0].vType == V_NUM && qispowerof2(vals[0].vNum(), &lnXR) {
		if vals[1].vType == V_NUM && qispowerof2(vals[1].vNum(), &lnNR) {
			if !qiszero(lnNR) {
				result.setNum(qqdiv(lnXR, lnNR))
				if result.vNum() == nil {
					return errorValue(E_LOGN_4)
				}
				result.vType = V_NUM
				return result
			} else {
				return errorValue(E_LOGN_4)
			}
		}
	}
	switch vals[0].vType {
	case V_NUM:
		if qiszero(vals[0].vNum()) {
			return errorValue(E_LOGN_6)
		}
		if qisneg(vals[0].vNum()) {
			ctmp.real = vals[0].vNum()
			ctmp.imag = qzero
			lnXC = cLn(&ctmp, err)
			if lnXC == nil {
				return errorValue(E_LOGN_3)
			}
			if cisreal(lnXC) {
				lnXR = cToQ(lnXC, true)
			} else {
				lnOfXIsComplex = true
			}
		} else {
			lnXC = nil
			lnXR = qln(vals[0].vNum(), err)
			if lnXR == nil {
				return errorValue(E_LOGN_3)
			}
		}
	case V_COM:
		if ciszero(vals[0].vCom()) {
			return errorValue(E_LOGN_6)
		}
		lnXC = cLn(vals[0].vCom(), err)
		if lnXC == nil {
			return errorValue(E_LOGN_3)
		}
		if cisreal(lnXC) {
			lnXR = cToQ(lnXC, true)
		} else {
			lnOfXIsComplex = true
		}
	default:
		return errorValue(E_LOGN_2)
	}
	switch vals[1].vType {
	case V_NUM:
		if qiszero(vals[1].vNum()) {
			if lnOfXIsComplex {
			}
			return errorValue(E_LOGN_4)
		}
		if qisneg(vals[1].vNum()) {
			ctmp.real = vals[1].vNum()
			ctmp.imag = qzero
			lnNC = cLn(&ctmp, err)
			if lnNC == nil {
				if lnOfXIsComplex {
				}
				return errorValue(E_LOGN_4)
			}
			if ciszero(lnNC) {
				if lnOfXIsComplex {
				}
				return errorValue(E_LOGN_4)
			}
			if cisreal(lnNC) {
				lnNR = cToQ(lnNC, true)
			} else {
				lnOfNIsComplex = true
			}
		} else {
			lnNR = qln(vals[1].vNum(), err)
			if lnNR == nil {
				if lnOfXIsComplex {
				}
				return errorValue(E_LOGN_4)
			}
			if qiszero(lnNR) {
				if lnOfXIsComplex {
				}
				return errorValue(E_LOGN_4)
			}
		}
	case V_COM:
		if ciszero(vals[1].vCom()) {
			if lnOfXIsComplex {
			}
			return errorValue(E_LOGN_4)
		}
		lnNC = cLn(vals[1].vCom(), err)
		if lnNC == nil {
			if lnOfXIsComplex {
			}
			return errorValue(E_LOGN_4)
		}
		if ciszero(lnNC) {
			if lnOfXIsComplex {
			}
			return errorValue(E_LOGN_4)
		}
		if cisreal(lnNC) {
			lnNR = cToQ(lnNC, true)
		} else {
			lnOfNIsComplex = true
		}
	default:
		if lnOfXIsComplex {
		}
		return errorValue(E_LOGN_5)
	}
	if lnOfXIsComplex {
		if lnOfNIsComplex {
			pCval = cDiv(lnXC, lnNC)
			if pCval == nil {
				return errorValue(E_LOGN_3)
			}
			if cisreal(pCval) {
				result.setNum(cToQ(pCval, true))
				result.vType = V_NUM
			} else {
				result.vType = V_COM
				result.setCom(pCval)
			}
		} else {
			pCval = cDivq(lnXC, lnNR)
			if pCval == nil {
				return errorValue(E_LOGN_3)
			}
			if cisreal(pCval) {
				result.setNum(cToQ(pCval, true))
				result.vType = V_NUM
			} else {
				result.vType = V_COM
				result.setCom(pCval)
			}
		}
	} else {
		if lnOfNIsComplex {
			ctmp.real = lnXR
			ctmp.imag = qzero
			pCval = cDiv(&ctmp, lnNC)
			if pCval == nil {
				return errorValue(E_LOGN_3)
			}
			if cisreal(pCval) {
				result.setNum(cToQ(pCval, true))
				result.vType = V_NUM
			} else {
				result.vType = V_COM
				result.setCom(pCval)
			}
		} else {
			result.setNum(qqdiv(lnXR, lnNR))
			if result.vNum() == nil {
				return errorValue(E_LOGN_3)
			}
			result.vType = V_NUM
		}
	}
	return result
}

func fCos(count int, vals []*Value) Value {
	var result Value
	var c *Complex
	result.vSubtype = V_NOSUBTYPE
	eps := conf.epsilon
	if count == 2 {
		if !verifyEps(vals[1]) {
			return errorValue(E_COS_1)
		}
		eps = vals[1].vNum()
	}
	switch vals[0].vType {
	case V_NUM:
		result.setNum(qcos(vals[0].vNum(), eps))
		result.vType = V_NUM
	case V_COM:
		c = cCos(vals[0].vCom(), eps)
		if c == nil {
			return errorValue(E_COS_3)
		}
		result.setCom(c)
		result.vType = V_COM
		if cisreal(c) {
			result.setNum(cToQ(c, true))
			result.vType = V_NUM
		}
	default:
		return errorValue(E_COS_2)
	}
	return result
}

// fD2r: convert degrees to radians
func fD2r(count int, vals []*Value) Value {
	var result Value
	var pidiv180 *Number
	result.vSubtype = V_NOSUBTYPE
	eps := conf.epsilon
	if count == 2 {
		if !verifyEps(vals[1]) {
			return errorValue(E_D2R_1)
		}
		eps = vals[1].vNum()
	}
	switch vals[0].vType {
	case V_NUM:
		pidiv180 = qpidiv180(eps)
		result.setNum(qmul(vals[0].vNum(), pidiv180))
		result.vType = V_NUM
	case V_COM:
		pidiv180 = qpidiv180(eps)
		result.setCom(cMulq(vals[0].vCom(), pidiv180))
		result.vType = V_COM
	default:
		return errorValue(E_D2R_2)
	}
	return result
}

// fR2d: convert radians to degrees
func fR2d(count int, vals []*Value) Value {
	var result Value
	var pidiv180 *Number
	result.vSubtype = V_NOSUBTYPE
	eps := conf.epsilon
	if count == 2 {
		if !verifyEps(vals[1]) {
			return errorValue(E_R2D_1)
		}
		eps = vals[1].vNum()
	}
	switch vals[0].vType {
	case V_NUM:
		pidiv180 = qpidiv180(eps)
		result.setNum(qqdiv(vals[0].vNum(), pidiv180))
		result.vType = V_NUM
	case V_COM:
		pidiv180 = qpidiv180(eps)
		result.setCom(cDivq(vals[0].vCom(), pidiv180))
		result.vType = V_COM
	default:
		return errorValue(E_R2D_2)
	}
	return result
}

// fG2r: f_d2r - convert gradians to radians
func fG2r(count int, vals []*Value) Value {
	var result Value
	var pidiv200 *Number
	result.vSubtype = V_NOSUBTYPE
	eps := conf.epsilon
	if count == 2 {
		if !verifyEps(vals[1]) {
			return errorValue(E_G2R_1)
		}
		eps = vals[1].vNum()
	}
	switch vals[0].vType {
	case V_NUM:
		pidiv200 = qpidiv200(eps)
		result.setNum(qmul(vals[0].vNum(), pidiv200))
		result.vType = V_NUM
	case V_COM:
		pidiv200 = qpidiv200(eps)
		result.setCom(cMulq(vals[0].vCom(), pidiv200))
		result.vType = V_COM
	default:
		return errorValue(E_G2R_2)
	}
	return result
}

// fR2g: convert radians to gradians
func fR2g(count int, vals []*Value) Value {
	var result Value
	var pidiv200 *Number
	result.vSubtype = V_NOSUBTYPE
	eps := conf.epsilon
	if count == 2 {
		if !verifyEps(vals[1]) {
			return errorValue(E_R2G_1)
		}
		eps = vals[1].vNum()
	}
	switch vals[0].vType {
	case V_NUM:
		pidiv200 = qpidiv200(eps)
		result.setNum(qqdiv(vals[0].vNum(), pidiv200))
		result.vType = V_NUM
	case V_COM:
		pidiv200 = qpidiv200(eps)
		result.setCom(cDivq(vals[0].vCom(), pidiv200))
		result.vType = V_COM
	default:
		return errorValue(E_R2G_2)
	}
	return result
}

func fD2g(count int, vals []*Value) Value {
	var result Value
	result.vSubtype = V_NOSUBTYPE
	switch vals[0].vType {
	case V_NUM:
		result.setNum(qmul(vals[0].vNum(), qtendivnine))
		result.vType = V_NUM
	case V_COM:
		result.setCom(cMulq(vals[0].vCom(), qtendivnine))
		result.vType = V_COM
	default:
		return errorValue(E_D2G_1)
	}
	return result
}

func fG2d(count int, vals []*Value) Value {
	var result Value
	result.vSubtype = V_NOSUBTYPE
	switch vals[0].vType {
	case V_NUM:
		result.setNum(qmul(vals[0].vNum(), qninedivten))
		result.vType = V_NUM
	case V_COM:
		result.setCom(cMulq(vals[0].vCom(), qninedivten))
		result.vType = V_COM
	default:
		return errorValue(E_G2D_1)
	}
	return result
}

func fSin(count int, vals []*Value) Value {
	var result Value
	var c *Complex
	result.vSubtype = V_NOSUBTYPE
	eps := conf.epsilon
	if count == 2 {
		if !verifyEps(vals[1]) {
			return errorValue(E_SIN_1)
		}
		eps = vals[1].vNum()
	}
	switch vals[0].vType {
	case V_NUM:
		result.setNum(qsin(vals[0].vNum(), eps))
		result.vType = V_NUM
	case V_COM:
		c = cSin(vals[0].vCom(), eps)
		if c == nil {
			return errorValue(E_SIN_3)
		}
		result.setCom(c)
		result.vType = V_COM
		if cisreal(c) {
			result.setNum(cToQ(c, true))
			result.vType = V_NUM
		}
	default:
		return errorValue(E_SIN_2)
	}
	return result
}

func fTan(count int, vals []*Value) Value {
	var result Value
	var c *Complex
	result.vSubtype = V_NOSUBTYPE
	err := conf.epsilon
	if count == 2 {
		if !verifyEps(vals[1]) {
			return errorValue(E_TAN_1)
		}
		err = vals[1].vNum()
	}
	switch vals[0].vType {
	case V_NUM:
		result.setNum(qtan(vals[0].vNum(), err))
		result.vType = V_NUM
	case V_COM:
		c = cTan(vals[0].vCom(), err)
		if c == nil {
			return errorValue(E_TAN_5)
		}
		result.setCom(c)
		result.vType = V_COM
		if cisreal(c) {
			result.setNum(cToQ(c, true))
			result.vType = V_NUM
		}
	default:
		return errorValue(E_TAN_2)
	}
	return result
}

func fCot(count int, vals []*Value) Value {
	var result Value
	var c *Complex
	result.vSubtype = V_NOSUBTYPE
	err := conf.epsilon
	if count == 2 {
		if !verifyEps(vals[1]) {
			return errorValue(E_COT_1)
		}
		err = vals[1].vNum()
	}
	switch vals[0].vType {
	case V_NUM:
		if qiszero(vals[0].vNum()) {
			return errorValue(E_COT_5)
		}
		result.setNum(qcot(vals[0].vNum(), err))
		result.vType = V_NUM
	case V_COM:
		if ciszero(vals[0].vCom()) {
			return errorValue(E_COT_5)
		}
		c = cCot(vals[0].vCom(), err)
		if c == nil {
			return errorValue(E_COT_6)
		}
		result.setCom(c)
		result.vType = V_COM
		if cisreal(c) {
			result.setNum(cToQ(c, true))
			result.vType = V_NUM
		}
	default:
		return errorValue(E_COT_2)
	}
	return result
}

func fSec(count int, vals []*Value) Value {
	var result Value
	var c *Complex
	result.vSubtype = V_NOSUBTYPE
	err := conf.epsilon
	if count == 2 {
		if !verifyEps(vals[1]) {
			return errorValue(E_SEC_1)
		}
		err = vals[1].vNum()
	}
	switch vals[0].vType {
	case V_NUM:
		result.setNum(qsec(vals[0].vNum(), err))
		result.vType = V_NUM
	case V_COM:
		c = cSec(vals[0].vCom(), err)
		if c == nil {
			return errorValue(E_SEC_5)
		}
		result.setCom(c)
		result.vType = V_COM
		if cisreal(c) {
			result.setNum(cToQ(c, true))
			result.vType = V_NUM
		}
	default:
		return errorValue(E_SEC_2)
	}
	return result
}

func fCsc(count int, vals []*Value) Value {
	var result Value
	var c *Complex
	result.vSubtype = V_NOSUBTYPE
	err := conf.epsilon
	if count == 2 {
		if !verifyEps(vals[1]) {
			return errorValue(E_CSC_1)
		}
		err = vals[1].vNum()
	}
	switch vals[0].vType {
	case V_NUM:
		if qiszero(vals[0].vNum()) {
			return errorValue(E_CSC_5)
		}
		result.setNum(qcsc(vals[0].vNum(), err))
		result.vType = V_NUM
	case V_COM:
		if ciszero(vals[0].vCom()) {
			return errorValue(E_CSC_5)
		}
		c = cCsc(vals[0].vCom(), err)
		if c == nil {
			return errorValue(E_CSC_6)
		}
		result.setCom(c)
		result.vType = V_COM
		if cisreal(c) {
			result.setNum(cToQ(c, true))
			result.vType = V_NUM
		}
	default:
		return errorValue(E_CSC_2)
	}
	return result
}

func fSinh(count int, vals []*Value) Value {
	var result Value
	var q *Number
	var c *Complex
	result.vSubtype = V_NOSUBTYPE
	eps := conf.epsilon
	if count == 2 {
		if !verifyEps(vals[1]) {
			return errorValue(E_SINH_1)
		}
		eps = vals[1].vNum()
	}
	switch vals[0].vType {
	case V_NUM:
		q = qsinh(vals[0].vNum(), eps)
		if q == nil {
			return errorValue(E_SINH_3)
		}
		result.setNum(q)
		result.vType = V_NUM
	case V_COM:
		c = cSinh(vals[0].vCom(), eps)
		if c == nil {
			return errorValue(E_SINH_3)
		}
		result.setCom(c)
		result.vType = V_COM
		if cisreal(c) {
			result.setNum(cToQ(c, true))
			result.vType = V_NUM
		}
	default:
		return errorValue(E_SINH_2)
	}
	return result
}

func fCosh(count int, vals []*Value) Value {
	var result Value
	var q *Number
	var c *Complex
	result.vSubtype = V_NOSUBTYPE
	eps := conf.epsilon
	if count == 2 {
		if !verifyEps(vals[1]) {
			return errorValue(E_COSH_1)
		}
		eps = vals[1].vNum()
	}
	switch vals[0].vType {
	case V_NUM:
		q = qcosh(vals[0].vNum(), eps)
		if q == nil {
			return errorValue(E_COSH_3)
		}
		result.setNum(q)
		result.vType = V_NUM
	case V_COM:
		c = cCosh(vals[0].vCom(), eps)
		if c == nil {
			return errorValue(E_COSH_3)
		}
		result.setCom(c)
		result.vType = V_COM
		if cisreal(c) {
			result.setNum(cToQ(c, true))
			result.vType = V_NUM
		}
	default:
		return errorValue(E_COSH_2)
	}
	return result
}

func fTanh(count int, vals []*Value) Value {
	var result Value
	var tmp1 Value
	var tmp2 Value
	result.vSubtype = V_NOSUBTYPE
	tmp1.vSubtype = V_NOSUBTYPE
	tmp2.vSubtype = V_NOSUBTYPE
	err := conf.epsilon
	if count == 2 {
		if !verifyEps(vals[1]) {
			return errorValue(E_TANH_1)
		}
		err = vals[1].vNum()
	}
	switch vals[0].vType {
	case V_NUM:
		result.setNum(qtanh(vals[0].vNum(), err))
		result.vType = V_NUM
	case V_COM:
		tmp1.vType = V_COM
		tmp1.setCom(cSinh(vals[0].vCom(), err))
		if tmp1.vCom() == nil {
			return errorValue(E_TANH_3)
		}
		tmp2.vType = V_COM
		tmp2.setCom(cCosh(vals[0].vCom(), err))
		if tmp2.vCom() == nil {
			return errorValue(E_TANH_4)
		}
		divvalue(&tmp1, &tmp2, &result)
	default:
		return errorValue(E_TANH_2)
	}
	return result
}

func fCoth(count int, vals []*Value) Value {
	var result Value
	var tmp1 Value
	var tmp2 Value
	result.vSubtype = V_NOSUBTYPE
	tmp1.vSubtype = V_NOSUBTYPE
	tmp2.vSubtype = V_NOSUBTYPE
	err := conf.epsilon
	if count == 2 {
		if !verifyEps(vals[1]) {
			return errorValue(E_COTH_1)
		}
		err = vals[1].vNum()
	}
	switch vals[0].vType {
	case V_NUM:
		if qiszero(vals[0].vNum()) {
			return errorValue(E_DIVBYZERO)
		}
		result.setNum(qcoth(vals[0].vNum(), err))
		result.vType = V_NUM
	case V_COM:
		tmp1.vType = V_COM
		tmp1.setCom(cCosh(vals[0].vCom(), err))
		if tmp1.vCom() == nil {
			return errorValue(E_COTH_3)
		}
		tmp2.vType = V_COM
		tmp2.setCom(cSinh(vals[0].vCom(), err))
		if tmp2.vCom() == nil {
			return errorValue(E_COTH_4)
		}
		divvalue(&tmp1, &tmp2, &result)
	default:
		return errorValue(E_COTH_2)
	}
	return result
}

func fSech(count int, vals []*Value) Value {
	var result Value
	var tmp Value
	result.vSubtype = V_NOSUBTYPE
	tmp.vSubtype = V_NOSUBTYPE
	err := conf.epsilon
	if count == 2 {
		if !verifyEps(vals[1]) {
			return errorValue(E_SECH_1)
		}
		err = vals[1].vNum()
	}
	switch vals[0].vType {
	case V_NUM:
		result.setNum(qsech(vals[0].vNum(), err))
		result.vType = V_NUM
	case V_COM:
		tmp.vType = V_COM
		tmp.setCom(cCosh(vals[0].vCom(), err))
		if tmp.vCom() == nil {
			return errorValue(E_SECH_3)
		}
		invertvalue(&tmp, &result)
	default:
		return errorValue(E_SECH_2)
	}
	return result
}

func fCsch(count int, vals []*Value) Value {
	var result Value
	var tmp Value
	result.vSubtype = V_NOSUBTYPE
	tmp.vSubtype = V_NOSUBTYPE
	err := conf.epsilon
	if count == 2 {
		if !verifyEps(vals[1]) {
			return errorValue(E_CSCH_1)
		}
		err = vals[1].vNum()
	}
	switch vals[0].vType {
	case V_NUM:
		if qiszero(vals[0].vNum()) {
			return errorValue(E_DIVBYZERO)
		}
		result.setNum(qcsch(vals[0].vNum(), err))
		result.vType = V_NUM
	case V_COM:
		tmp.vType = V_COM
		tmp.setCom(cSinh(vals[0].vCom(), err))
		if tmp.vCom() == nil {
			return errorValue(E_CSCH_3)
		}
		invertvalue(&tmp, &result)
	default:
		return errorValue(E_CSCH_2)
	}
	return result
}

func fAtan(count int, vals []*Value) Value {
	var result Value
	var tmp *Complex
	result.vSubtype = V_NOSUBTYPE
	err := conf.epsilon
	if count == 2 {
		if !verifyEps(vals[1]) {
			return errorValue(E_ATAN_1)
		}
		err = vals[1].vNum()
	}
	switch vals[0].vType {
	case V_NUM:
		result.setNum(qatan(vals[0].vNum(), err))
		result.vType = V_NUM
	case V_COM:
		tmp = cAtan(vals[0].vCom(), err)
		if tmp == nil {
			return errorValue(E_ATAN_3)
		}
		result.vType = V_COM
		result.setCom(tmp)
		if cisreal(tmp) {
			result.setNum(cToQ(tmp, true))
			result.vType = V_NUM
		}
	default:
		return errorValue(E_ATAN_2)
	}
	return result
}

func fAcot(count int, vals []*Value) Value {
	var result Value
	var tmp *Complex
	result.vSubtype = V_NOSUBTYPE
	err := conf.epsilon
	if count == 2 {
		if !verifyEps(vals[1]) {
			return errorValue(E_ACOT_1)
		}
		err = vals[1].vNum()
	}
	switch vals[0].vType {
	case V_NUM:
		result.setNum(qacot(vals[0].vNum(), err))
		result.vType = V_NUM
	case V_COM:
		tmp = cAcot(vals[0].vCom(), err)
		if tmp == nil {
			return errorValue(E_ACOT_3)
		}
		result.vType = V_COM
		result.setCom(tmp)
		if cisreal(tmp) {
			result.setNum(cToQ(tmp, true))
			result.vType = V_NUM
		}
	default:
		return errorValue(E_ACOT_2)
	}
	return result
}

func fAsin(count int, vals []*Value) Value {
	var result Value
	var tmp *Complex
	result.vSubtype = V_NOSUBTYPE
	err := conf.epsilon
	if count == 2 {
		if !verifyEps(vals[1]) {
			return errorValue(E_ASIN_1)
		}
		err = vals[1].vNum()
	}
	switch vals[0].vType {
	case V_NUM:
		result.setNum(qasin(vals[0].vNum(), err))
		result.vType = V_NUM
		if result.vNum() == nil {
			tmp = comalloc()
			tmp.real = vals[0].vNum()
			result.vType = V_COM
			result.setCom(cAsin(tmp, err))
		}
	case V_COM:
		result.setCom(cAsin(vals[0].vCom(), err))
		result.vType = V_COM
	default:
		return errorValue(E_ASIN_2)
	}
	if result.vCom() == nil {
		return errorValue(E_ASIN_3)
	}
	if result.vType == V_COM && cisreal(result.vCom()) {
		result.setNum(cToQ(result.vCom(), true))
		result.vType = V_NUM
	}
	return result
}

func fAcos(count int, vals []*Value) Value {
	var result Value
	var tmp *Complex
	result.vSubtype = V_NOSUBTYPE
	err := conf.epsilon
	if count == 2 {
		if !verifyEps(vals[1]) {
			return errorValue(E_ACOS_1)
		}
		err = vals[1].vNum()
	}
	switch vals[0].vType {
	case V_NUM:
		result.setNum(qacos(vals[0].vNum(), err))
		result.vType = V_NUM
		if result.vNum() == nil {
			tmp = comalloc()
			tmp.real = vals[0].vNum()
			result.vType = V_COM
			result.setCom(cAcos(tmp, err))
		}
	case V_COM:
		result.setCom(cAcos(vals[0].vCom(), err))
		result.vType = V_COM
	default:
		return errorValue(E_ACOS_2)
	}
	if result.vCom() == nil {
		return errorValue(E_ACOS_3)
	}
	if result.vType == V_COM && cisreal(result.vCom()) {
		result.setNum(cToQ(result.vCom(), true))
		result.vType = V_NUM
	}
	return result
}

func fAsec(count int, vals []*Value) Value {
	var result Value
	var tmp *Complex
	result.vSubtype = V_NOSUBTYPE
	err := conf.epsilon
	if count == 2 {
		if !verifyEps(vals[1]) {
			return errorValue(E_ASEC_1)
		}
		err = vals[1].vNum()
	}
	switch vals[0].vType {
	case V_NUM:
		if qiszero(vals[0].vNum()) {
			return errorValue(E_ASEC_3)
		}
		result.setNum(qasec(vals[0].vNum(), err))
		result.vType = V_NUM
		if result.vNum() == nil {
			tmp = comalloc()
			tmp.real = vals[0].vNum()
			result.setCom(cAsec(tmp, err))
			result.vType = V_COM
		}
	case V_COM:
		result.setCom(cAsec(vals[0].vCom(), err))
		result.vType = V_COM
	default:
		return errorValue(E_ASEC_2)
	}
	if result.vCom() == nil {
		return errorValue(E_ASEC_3)
	}
	if result.vType == V_COM {
		if cisreal(result.vCom()) {
			result.setNum(cToQ(result.vCom(), true))
			result.vType = V_NUM
		}
	}
	return result
}

func fAcsc(count int, vals []*Value) Value {
	var result Value
	var tmp *Complex
	result.vSubtype = V_NOSUBTYPE
	err := conf.epsilon
	if count == 2 {
		if !verifyEps(vals[1]) {
			return errorValue(E_ACSC_1)
		}
		err = vals[1].vNum()
	}
	switch vals[0].vType {
	case V_NUM:
		if qiszero(vals[0].vNum()) {
			return errorValue(E_ACSC_3)
		}
		result.setNum(qacsc(vals[0].vNum(), err))
		result.vType = V_NUM
		if result.vNum() == nil {
			tmp = comalloc()
			tmp.real = vals[0].vNum()
			result.setCom(cAcsc(tmp, err))
			result.vType = V_COM
		}
	case V_COM:
		result.setCom(cAcsc(vals[0].vCom(), err))
		result.vType = V_COM
	default:
		return errorValue(E_ACSC_2)
	}
	if result.vCom() == nil {
		return errorValue(E_ACSC_3)
	}
	if result.vType == V_COM {
		if cisreal(result.vCom()) {
			result.setNum(cToQ(result.vCom(), true))
			result.vType = V_NUM
		}
	}
	return result
}

func fAsinh(count int, vals []*Value) Value {
	var result Value
	var tmp *Complex
	result.vSubtype = V_NOSUBTYPE
	err := conf.epsilon
	if count == 2 {
		if !verifyEps(vals[1]) {
			return errorValue(E_ASINH_1)
		}
		err = vals[1].vNum()
	}
	switch vals[0].vType {
	case V_NUM:
		result.setNum(qasinh(vals[0].vNum(), err))
		result.vType = V_NUM
	case V_COM:
		tmp = cAsinh(vals[0].vCom(), err)
		if tmp == nil {
			return errorValue(E_ASINH_3)
		}
		result.vType = V_COM
		result.setCom(tmp)
		if cisreal(tmp) {
			result.setNum(cToQ(tmp, true))
			result.vType = V_NUM
		}
	default:
		return errorValue(E_ASINH_2)
	}
	return result
}

func fAcosh(count int, vals []*Value) Value {
	var result Value
	var tmp *Complex
	result.vSubtype = V_NOSUBTYPE
	err := conf.epsilon
	if count == 2 {
		if !verifyEps(vals[1]) {
			return errorValue(E_ACOSH_1)
		}
		err = vals[1].vNum()
	}
	switch vals[0].vType {
	case V_NUM:
		result.setNum(qacosh(vals[0].vNum(), err))
		result.vType = V_NUM
		if result.vNum() == nil {
			tmp = comalloc()
			tmp.real = vals[0].vNum()
			result.setCom(cAcosh(tmp, err))
			result.vType = V_COM
		}
	case V_COM:
		result.setCom(cAcosh(vals[0].vCom(), err))
		result.vType = V_COM
	default:
		return errorValue(E_ACOSH_2)
	}
	if result.vCom() == nil {
		return errorValue(E_ACOSH_3)
	}
	if result.vType == V_COM && cisreal(result.vCom()) {
		result.setNum(cToQ(result.vCom(), true))
		result.vType = V_NUM
	}
	return result
}

func fAtanh(count int, vals []*Value) Value {
	var result Value
	var tmp *Complex
	result.vSubtype = V_NOSUBTYPE
	err := conf.epsilon
	if count == 2 {
		if !verifyEps(vals[1]) {
			return errorValue(E_ATANH_1)
		}
		err = vals[1].vNum()
	}
	switch vals[0].vType {
	case V_NUM:
		result.setNum(qatanh(vals[0].vNum(), err))
		result.vType = V_NUM
		if result.vNum() == nil {
			tmp = comalloc()
			tmp.real = vals[0].vNum()
			result.setCom(cAtanh(tmp, err))
			result.vType = V_COM
		}
	case V_COM:
		result.setCom(cAtanh(vals[0].vCom(), err))
		result.vType = V_COM
	default:
		return errorValue(E_ATANH_2)
	}
	if result.vCom() == nil {
		return errorValue(E_ATANH_3)
	}
	if result.vType == V_COM {
		if cisreal(result.vCom()) {
			result.setNum(cToQ(result.vCom(), true))
			result.vType = V_NUM
		}
	}
	return result
}

func fAcoth(count int, vals []*Value) Value {
	var result Value
	var tmp *Complex
	result.vSubtype = V_NOSUBTYPE
	err := conf.epsilon
	if count == 2 {
		if !verifyEps(vals[1]) {
			return errorValue(E_ACOTH_1)
		}
		err = vals[1].vNum()
	}
	switch vals[0].vType {
	case V_NUM:
		result.setNum(qacoth(vals[0].vNum(), err))
		result.vType = V_NUM
		if result.vNum() == nil {
			tmp = comalloc()
			tmp.real = vals[0].vNum()
			result.setCom(cAcoth(tmp, err))
			result.vType = V_COM
		}
	case V_COM:
		result.setCom(cAcoth(vals[0].vCom(), err))
		result.vType = V_COM
	default:
		return errorValue(E_ACOTH_2)
	}
	if result.vCom() == nil {
		return errorValue(E_ACOTH_3)
	}
	if result.vType == V_COM {
		if cisreal(result.vCom()) {
			result.setNum(cToQ(result.vCom(), true))
			result.vType = V_NUM
		}
	}
	return result
}

func fAsech(count int, vals []*Value) Value {
	var result Value
	var tmp *Complex
	result.vSubtype = V_NOSUBTYPE
	err := conf.epsilon
	if count == 2 {
		if !verifyEps(vals[1]) {
			return errorValue(E_SECH_1)
		}
		err = vals[1].vNum()
	}
	switch vals[0].vType {
	case V_NUM:
		if qiszero(vals[0].vNum()) {
			return errorValue(E_ASECH_3)
		}
		result.setNum(qasech(vals[0].vNum(), err))
		result.vType = V_NUM
		if result.vNum() == nil {
			tmp = comalloc()
			tmp.real = vals[0].vNum()
			result.setCom(cAsech(tmp, err))
			result.vType = V_COM
		}
	case V_COM:
		result.setCom(cAsech(vals[0].vCom(), err))
		result.vType = V_COM
	default:
		return errorValue(E_ASECH_2)
	}
	if result.vCom() == nil {
		return errorValue(E_ASECH_3)
	}
	if result.vType == V_COM {
		if cisreal(result.vCom()) {
			result.setNum(cToQ(result.vCom(), true))
			result.vType = V_NUM
		}
	}
	return result
}

func fAcsch(count int, vals []*Value) Value {
	var result Value
	var tmp *Complex
	result.vSubtype = V_NOSUBTYPE
	err := conf.epsilon
	if count == 2 {
		if !verifyEps(vals[1]) {
			return errorValue(E_ACSCH_1)
		}
		err = vals[1].vNum()
	}
	switch vals[0].vType {
	case V_NUM:
		if qiszero(vals[0].vNum()) {
			return errorValue(E_ACSCH_3)
		}
		result.setNum(qacsch(vals[0].vNum(), err))
		result.vType = V_NUM
		if result.vNum() == nil {
			tmp = comalloc()
			tmp.real = vals[0].vNum()
			result.setCom(cAcsch(tmp, err))
			result.vType = V_COM
		}
	case V_COM:
		result.setCom(cAcsch(vals[0].vCom(), err))
		result.vType = V_COM
	default:
		return errorValue(E_ACSCH_2)
	}
	if result.vCom() == nil {
		return errorValue(E_ACSCH_3)
	}
	if result.vType == V_COM {
		if cisreal(result.vCom()) {
			result.setNum(cToQ(result.vCom(), true))
			result.vType = V_NUM
		}
	}
	return result
}

func fGd(count int, vals []*Value) Value {
	var result Value
	var tmp *Complex
	result.vSubtype = V_NOSUBTYPE
	eps := conf.epsilon
	if count == 2 {
		if !verifyEps(vals[1]) {
			return errorValue(E_GD_1)
		}
		eps = vals[1].vNum()
	}
	result.vType = V_COM
	switch vals[0].vType {
	case V_NUM:
		if qiszero(vals[0].vNum()) {
			result.vType = V_NUM
			result.setNum(qzero)
			return result
		}
		tmp = comalloc()
		tmp.real = vals[0].vNum()
		result.setCom(cGd(tmp, eps))
	case V_COM:
		result.setCom(cGd(vals[0].vCom(), eps))
	default:
		return errorValue(E_GD_2)
	}
	if result.vCom() == nil {
		return errorValue(E_GD_3)
	}
	if cisreal(result.vCom()) {
		result.setNum(cToQ(result.vCom(), true))
		result.vType = V_NUM
	}
	return result
}

func fAgd(count int, vals []*Value) Value {
	var result Value
	var tmp *Complex
	result.vSubtype = V_NOSUBTYPE
	eps := conf.epsilon
	if count == 2 {
		if vals[1].vType != V_NUM || qiszero(vals[1].vNum()) {
			return errorValue(E_AGD_1)
		}
		eps = vals[1].vNum()
	}
	result.vType = V_COM
	switch vals[0].vType {
	case V_NUM:
		if qiszero(vals[0].vNum()) {
			result.vType = V_NUM
			result.setNum(qzero)
			return result
		}
		tmp = comalloc()
		tmp.real = vals[0].vNum()
		result.setCom(cAgd(tmp, eps))
	case V_COM:
		result.setCom(cAgd(vals[0].vCom(), eps))
	default:
		return errorValue(E_AGD_2)
	}
	if result.vCom() == nil {
		return errorValue(E_AGD_3)
	}
	if cisreal(result.vCom()) {
		result.setNum(cToQ(result.vCom(), true))
		result.vType = V_NUM
	}
	return result
}

func fComb(v1 *Value, v2 *Value) Value {
	var result Value
	var tmp1 Value
	var tmp2 Value
	var div Value
	if v2.vType != V_NUM || qisfrac(v2.vNum()) {
		return errorValue(E_COMB_1)
	}
	result.vSubtype = V_NOSUBTYPE
	result.vType = V_NUM
	if qisneg(v2.vNum()) {
		result.setNum(qzero)
		return result
	}
	if qiszero(v2.vNum()) {
		result.setNum(qone)
		return result
	}
	if qisone(v2.vNum()) {
		copyvalue(v1, &result)
		return result
	}
	if v1.vType == V_NUM {
		result.setNum(qcomb(v1.vNum(), v2.vNum()))
		if result.vNum() == nil {
			return errorValue(E_COMB_2)
		}
		return result
	}
	if zge24b(v2.vNum().num) {
		return errorValue(E_COMB_2)
	}
	n := qtoi(v2.vNum())
	copyvalue(v1, &result)
	decvalue(v1, &tmp1)
	div.vType = V_NUM
	div.vSubtype = V_NOSUBTYPE
	div.setNum(qtwo)
	n--
	for {
		mulvalue(&result, &tmp1, &tmp2)
		freevalue(&result)
		divvalue(&tmp2, &div, &result)
		freevalue(&tmp2)
		if preDec(&n) == 0 || !testvalue(&result) || result.vType < 0 {
			freevalue(&tmp1)
			freevalue(&div)
			return result
		}
		decvalue(&tmp1, &tmp2)
		freevalue(&tmp1)
		tmp1 = tmp2
		incvalue(&div, &tmp2)
		freevalue(&div)
		div = tmp2
	}
}

func fBern(vp *Value) Value {
	var res Value
	if vp.vType != V_NUM || qisfrac(vp.vNum()) {
		return errorValue(E_BERN)
	}
	res.vSubtype = V_NOSUBTYPE
	res.vType = V_NUM
	res.setNum(qbern(vp.vNum().num))
	if res.vNum() == nil {
		return errorValue(E_BERN)
	}
	return res
}

func fFreebern() Value {
	var res Value
	qfreebern()
	res.vType = V_NULL
	res.vSubtype = V_NOSUBTYPE
	return res
}

func fEuler(vp *Value) Value {
	var res Value
	if vp.vType != V_NUM || qisfrac(vp.vNum()) {
		return errorValue(E_EULER)
	}
	res.vSubtype = V_NOSUBTYPE
	res.vType = V_NUM
	res.setNum(qeuler(vp.vNum().num))
	if res.vNum() == nil {
		return errorValue(E_EULER)
	}
	return res
}

func fFreeeuler() Value {
	var res Value
	qfreeeuler()
	res.vType = V_NULL
	res.vSubtype = V_NOSUBTYPE
	return res
}

func fCatalan(vp *Value) Value {
	var res Value
	if vp.vType != V_NUM || qisfrac(vp.vNum()) || zge31b(vp.vNum().num) {
		return errorValue(E_CTLN)
	}
	res.vType = V_NUM
	res.vSubtype = V_NOSUBTYPE
	res.setNum(qcatalan(vp.vNum()))
	if res.vNum() == nil {
		return errorValue(E_CTLN)
	}
	return res
}

func fArg(count int, vals []*Value) Value {
	var result Value
	var c *Complex
	result.vSubtype = V_NOSUBTYPE
	err := conf.epsilon
	if count == 2 {
		if vals[1].vType != V_NUM || qiszero(vals[1].vNum()) {
			return errorValue(E_ARG_1)
		}
		err = vals[1].vNum()
	}
	result.vType = V_NUM
	switch vals[0].vType {
	case V_NUM:
		if qisneg(vals[0].vNum()) {
			result.setNum(qpi(err))
		} else {
			result.setNum(qzero)
		}
	case V_COM:
		c = vals[0].vCom()
		if ciszero(c) {
			result.setNum(qzero)
		} else {
			result.setNum(qatan2(c.imag, c.real, err))
		}
	default:
		return errorValue(E_ARG_2)
	}
	return result
}

func fLegtoleg(val1 *Number, val2 *Number) *Number {
	return qlegtoleg(val1, val2, false)
}

func fTrunc(count int, vals []*Number) *Number {
	val := qzero
	if count == 2 {
		val = vals[1]
	}
	return qtrunc(vals[0], val)
}

func fBround(count int, vals []*Value) Value {
	var tmp1 Value
	var tmp2 Value
	var res Value
	res.vSubtype = V_NOSUBTYPE
	tmp1.vSubtype = V_NOSUBTYPE
	tmp2.vSubtype = V_NOSUBTYPE
	if count > 2 {
		tmp2 = *vals[2]
	} else {
		tmp2.vType = V_NULL
	}
	if count > 1 {
		tmp1 = *vals[1]
	} else {
		tmp1.vType = V_NULL
	}
	broundvalue(vals[0], &tmp1, &tmp2, &res)
	return res
}

func fAppr(count int, vals []*Value) Value {
	var tmp1 Value
	var tmp2 Value
	var res Value
	res.vSubtype = V_NOSUBTYPE
	tmp1.vSubtype = V_NOSUBTYPE
	tmp2.vSubtype = V_NOSUBTYPE
	if count > 2 {
		copyvalue(vals[2], &tmp2)
	} else {
		tmp2.vType = V_NULL
	}
	if count > 1 {
		copyvalue(vals[1], &tmp1)
	} else {
		tmp1.vType = V_NULL
	}
	apprvalue(vals[0], &tmp1, &tmp2, &res)
	freevalue(&tmp1)
	freevalue(&tmp2)
	return res
}

func fRound(count int, vals []*Value) Value {
	var tmp1 Value
	var tmp2 Value
	var res Value
	res.vSubtype = V_NOSUBTYPE
	tmp1.vSubtype = V_NOSUBTYPE
	tmp2.vSubtype = V_NOSUBTYPE
	if count > 2 {
		tmp2 = *vals[2]
	} else {
		tmp2.vType = V_NULL
	}
	if count > 1 {
		tmp1 = *vals[1]
	} else {
		tmp1.vType = V_NULL
	}
	roundvalue(vals[0], &tmp1, &tmp2, &res)
	return res
}

func fBtrunc(count int, vals []*Number) *Number {
	val := qzero
	if count == 2 {
		val = vals[1]
	}
	return qbtrunc(vals[0], val)
}

func fQuo(count int, vals []*Value) Value {
	var tmp Value
	var res Value
	res.vSubtype = V_NOSUBTYPE
	tmp.vSubtype = V_NOSUBTYPE
	if count > 2 {
		tmp = *vals[2]
	} else {
		tmp.vType = V_NULL
	}
	quovalue(vals[0], vals[1], &tmp, &res)
	return res
}

func fMod(count int, vals []*Value) Value {
	var tmp Value
	var res Value
	res.vSubtype = V_NOSUBTYPE
	tmp.vSubtype = V_NOSUBTYPE
	if count > 2 {
		tmp = *vals[2]
	} else {
		tmp.vType = V_NULL
	}
	modvalue(vals[0], vals[1], &tmp, &res)
	return res
}

func fQuomod(count int, vals []*Value) Value {
	var result Value
	var rnd int
	v1 := vals[0]
	v2 := vals[1]
	v3 := vals[2]
	v4 := vals[3]
	if v3.vType != V_ADDR || v4.vType != V_ADDR || v3.vAddr() == v4.vAddr() {
		return errorValue(E_QUOMOD_1)
	}
	if count == 5 {
		v5 := vals[4]
		if v5.vType == V_ADDR {
			v5 = v5.vAddr()
		}
		if v5.vType != V_NUM || qisfrac(v5.vNum()) || qisneg(v5.vNum()) || zge31b(v5.vNum().num) {
			return errorValue(E_QUOMOD_2)
		}
		rnd = qtoi(v5.vNum())
	} else {
		rnd = conf.quomod
	}
	if v1.vType == V_ADDR {
		v1 = v1.vAddr()
	}
	if v2.vType == V_ADDR {
		v2 = v2.vAddr()
	}
	v3 = v3.vAddr()
	v4 = v4.vAddr()
	if v1.vType != V_NUM || v2.vType != V_NUM || (v3.vType != V_NUM && v3.vType != V_NULL) || (v4.vType != V_NUM && v4.vType != V_NULL) {
		return errorValue(E_QUOMOD_2)
	}
	s3 := int(v3.vSubtype)
	s4 := int(v4.vSubtype)
	if (s3|s4)&V_NOASSIGNTO != 0 {
		return errorValue(E_QUOMOD_3)
	}
	freevalue(v3)
	freevalue(v4)
	v3.vType = V_NUM
	v4.vType = V_NUM
	v3.vSubtype = uint32(s3)
	v4.vSubtype = uint32(s4)
	var q3, q4 *Number
	res := qquomod(v1.vNum(), v2.vNum(), &q3, &q4, rnd)
	v3.setNum(q3)
	v4.setNum(q4)
	result.vType = V_NUM
	result.vSubtype = V_NOSUBTYPE
	result.setNum(tern(res, qone, qzero))
	return result
}

func fD2dms(count int, vals []*Value) Value {
	var result Value
	var rnd int
	v1 := vals[0]
	v2 := vals[1]
	v3 := vals[2]
	v4 := vals[3]
	if count == 5 {
		v5 := vals[4]
		if v5.vType == V_ADDR {
			v5 = v5.vAddr()
		}
		if v5.vType != V_NUM || qisfrac(v5.vNum()) || qisneg(v5.vNum()) || zge31b(v5.vNum().num) {
			return errorValue(E_D2DMS_4)
		}
		rnd = qtoi(v5.vNum())
	} else {
		rnd = conf.quomod
	}
	if v2.vType != V_ADDR || v3.vType != V_ADDR || v4.vType != V_ADDR {
		return errorValue(E_D2DMS_1)
	}
	if v1.vType == V_ADDR {
		v1 = v1.vAddr()
	}
	v2 = v2.vAddr()
	v3 = v3.vAddr()
	v4 = v4.vAddr()
	if v1.vType != V_NUM || (v2.vType != V_NUM && v2.vType != V_NULL) || (v3.vType != V_NUM && v3.vType != V_NULL) || (v4.vType != V_NUM && v4.vType != V_NULL) {
		return errorValue(E_D2DMS_2)
	}
	s2 := int(v2.vSubtype)
	s3 := int(v3.vSubtype)
	s4 := int(v4.vSubtype)
	if (s2|s3|s4)&V_NOASSIGNTO != 0 {
		return errorValue(E_D2DMS_3)
	}
	freevalue(v2)
	freevalue(v3)
	freevalue(v4)
	v2.vType = V_NUM
	v3.vType = V_NUM
	v4.vType = V_NUM
	v2.vSubtype = uint32(s2)
	v3.vSubtype = uint32(s3)
	v4.vSubtype = uint32(s4)
	result.vType = v1.vType
	result.vSubtype = v1.vSubtype
	result.setNum(qmod(v1.vNum(), qthreesixty, rnd))
	v2.setNum(qint(result.vNum()))
	tmp := qsub(result.vNum(), v2.vNum())
	tmpM := qmuli(tmp, 60)
	v3.setNum(qint(tmpM))
	tmp = qsub(tmpM, v3.vNum())
	v4.setNum(qmuli(tmp, 60))
	return result
}

func fD2dm(count int, vals []*Value) Value {
	var result Value
	var rnd int
	v1 := vals[0]
	v2 := vals[1]
	v3 := vals[2]
	if count == 4 {
		v4 := vals[3]
		if v4.vType == V_ADDR {
			v4 = v4.vAddr()
		}
		if v4.vType != V_NUM || qisfrac(v4.vNum()) || qisneg(v4.vNum()) || zge31b(v4.vNum().num) {
			return errorValue(E_D2DM_4)
		}
		rnd = qtoi(v4.vNum())
	} else {
		rnd = conf.quomod
	}
	if v2.vType != V_ADDR || v3.vType != V_ADDR {
		return errorValue(E_D2DM_1)
	}
	if v1.vType == V_ADDR {
		v1 = v1.vAddr()
	}
	v2 = v2.vAddr()
	v3 = v3.vAddr()
	if v1.vType != V_NUM || (v2.vType != V_NUM && v2.vType != V_NULL) || (v3.vType != V_NUM && v3.vType != V_NULL) {
		return errorValue(E_D2DM_2)
	}
	s2 := int(v2.vSubtype)
	s3 := int(v3.vSubtype)
	if (s2|s3)&V_NOASSIGNTO != 0 {
		return errorValue(E_D2DM_3)
	}
	freevalue(v2)
	freevalue(v3)
	v2.vType = V_NUM
	v3.vType = V_NUM
	v2.vSubtype = uint32(s2)
	v3.vSubtype = uint32(s3)
	result.vType = v1.vType
	result.vSubtype = v1.vSubtype
	result.setNum(qmod(v1.vNum(), qthreesixty, rnd))
	v2.setNum(qint(result.vNum()))
	tmp := qsub(result.vNum(), v2.vNum())
	v3.setNum(qmuli(tmp, 60))
	return result
}

func fG2gms(count int, vals []*Value) Value {
	var result Value
	var rnd int
	v1 := vals[0]
	v2 := vals[1]
	v3 := vals[2]
	v4 := vals[3]
	if count == 5 {
		v5 := vals[4]
		if v5.vType == V_ADDR {
			v5 = v5.vAddr()
		}
		if v5.vType != V_NUM || qisfrac(v5.vNum()) || qisneg(v5.vNum()) || zge31b(v5.vNum().num) {
			return errorValue(E_G2GMS_4)
		}
		rnd = qtoi(v5.vNum())
	} else {
		rnd = conf.quomod
	}
	if v2.vType != V_ADDR || v3.vType != V_ADDR || v4.vType != V_ADDR {
		return errorValue(E_G2GMS_1)
	}
	if v1.vType == V_ADDR {
		v1 = v1.vAddr()
	}
	v2 = v2.vAddr()
	v3 = v3.vAddr()
	v4 = v4.vAddr()
	if v1.vType != V_NUM || (v2.vType != V_NUM && v2.vType != V_NULL) || (v3.vType != V_NUM && v3.vType != V_NULL) || (v4.vType != V_NUM && v4.vType != V_NULL) {
		return errorValue(E_G2GMS_2)
	}
	s2 := int(v2.vSubtype)
	s3 := int(v3.vSubtype)
	s4 := int(v4.vSubtype)
	if (s2|s3|s4)&V_NOASSIGNTO != 0 {
		return errorValue(E_G2GMS_3)
	}
	freevalue(v2)
	freevalue(v3)
	freevalue(v4)
	v2.vType = V_NUM
	v3.vType = V_NUM
	v4.vType = V_NUM
	v2.vSubtype = uint32(s2)
	v3.vSubtype = uint32(s3)
	v4.vSubtype = uint32(s4)
	result.vType = v1.vType
	result.vSubtype = v1.vSubtype
	result.setNum(qmod(v1.vNum(), qfourhundred, rnd))
	v2.setNum(qint(result.vNum()))
	tmp := qsub(result.vNum(), v2.vNum())
	tmpM := qmuli(tmp, 60)
	v3.setNum(qint(tmpM))
	tmp = qsub(tmpM, v3.vNum())
	v4.setNum(qmuli(tmp, 60))
	return result
}

func fG2gm(count int, vals []*Value) Value {
	var result Value
	var rnd int
	v1 := vals[0]
	v2 := vals[1]
	v3 := vals[2]
	if count == 4 {
		v4 := vals[3]
		if v4.vType == V_ADDR {
			v4 = v4.vAddr()
		}
		if v4.vType != V_NUM || qisfrac(v4.vNum()) || qisneg(v4.vNum()) || zge31b(v4.vNum().num) {
			return errorValue(E_G2GM_4)
		}
		rnd = qtoi(v4.vNum())
	} else {
		rnd = conf.quomod
	}
	if v2.vType != V_ADDR || v3.vType != V_ADDR {
		return errorValue(E_G2GM_1)
	}
	if v1.vType == V_ADDR {
		v1 = v1.vAddr()
	}
	v2 = v2.vAddr()
	v3 = v3.vAddr()
	if v1.vType != V_NUM || (v2.vType != V_NUM && v2.vType != V_NULL) || (v3.vType != V_NUM && v3.vType != V_NULL) {
		return errorValue(E_G2GM_2)
	}
	s2 := int(v2.vSubtype)
	s3 := int(v3.vSubtype)
	if (s2|s3)&V_NOASSIGNTO != 0 {
		return errorValue(E_G2GM_3)
	}
	freevalue(v2)
	freevalue(v3)
	v2.vType = V_NUM
	v3.vType = V_NUM
	v2.vSubtype = uint32(s2)
	v3.vSubtype = uint32(s3)
	result.vType = v1.vType
	result.vSubtype = v1.vSubtype
	result.setNum(qmod(v1.vNum(), qfourhundred, rnd))
	v2.setNum(qint(result.vNum()))
	tmp := qsub(result.vNum(), v2.vNum())
	v3.setNum(qmuli(tmp, 60))
	return result
}

func fH2hms(count int, vals []*Value) Value {
	var result Value
	var rnd int
	v1 := vals[0]
	v2 := vals[1]
	v3 := vals[2]
	v4 := vals[3]
	if count == 5 {
		v5 := vals[4]
		if v5.vType == V_ADDR {
			v5 = v5.vAddr()
		}
		if v5.vType != V_NUM || qisfrac(v5.vNum()) || qisneg(v5.vNum()) || zge31b(v5.vNum().num) {
			return errorValue(E_H2HMS_4)
		}
		rnd = qtoi(v5.vNum())
	} else {
		rnd = conf.quomod
	}
	if v2.vType != V_ADDR || v3.vType != V_ADDR || v4.vType != V_ADDR {
		return errorValue(E_H2HMS_1)
	}
	if v1.vType == V_ADDR {
		v1 = v1.vAddr()
	}
	v2 = v2.vAddr()
	v3 = v3.vAddr()
	v4 = v4.vAddr()
	if v1.vType != V_NUM || (v2.vType != V_NUM && v2.vType != V_NULL) || (v3.vType != V_NUM && v3.vType != V_NULL) || (v4.vType != V_NUM && v4.vType != V_NULL) {
		return errorValue(E_H2HMS_2)
	}
	s2 := int(v2.vSubtype)
	s3 := int(v3.vSubtype)
	s4 := int(v4.vSubtype)
	if (s2|s3|s4)&V_NOASSIGNTO != 0 {
		return errorValue(E_H2HMS_3)
	}
	freevalue(v2)
	freevalue(v3)
	freevalue(v4)
	v2.vType = V_NUM
	v3.vType = V_NUM
	v4.vType = V_NUM
	v2.vSubtype = uint32(s2)
	v3.vSubtype = uint32(s3)
	v4.vSubtype = uint32(s4)
	result.vType = v1.vType
	result.vSubtype = v1.vSubtype
	result.setNum(qmod(v1.vNum(), qtwentyfour, rnd))
	v2.setNum(qint(result.vNum()))
	tmp := qsub(result.vNum(), v2.vNum())
	tmpM := qmuli(tmp, 60)
	v3.setNum(qint(tmpM))
	tmp = qsub(tmpM, v3.vNum())
	v4.setNum(qmuli(tmp, 60))
	return result
}

func fH2hm(count int, vals []*Value) Value {
	var result Value
	var rnd int
	v1 := vals[0]
	v2 := vals[1]
	v3 := vals[2]
	if count == 4 {
		v4 := vals[3]
		if v4.vType == V_ADDR {
			v4 = v4.vAddr()
		}
		if v4.vType != V_NUM || qisfrac(v4.vNum()) || qisneg(v4.vNum()) || zge31b(v4.vNum().num) {
			return errorValue(E_H2HM_4)
		}
		rnd = qtoi(v4.vNum())
	} else {
		rnd = conf.quomod
	}
	if v2.vType != V_ADDR || v3.vType != V_ADDR {
		return errorValue(E_H2HM_1)
	}
	if v1.vType == V_ADDR {
		v1 = v1.vAddr()
	}
	v2 = v2.vAddr()
	v3 = v3.vAddr()
	if v1.vType != V_NUM || (v2.vType != V_NUM && v2.vType != V_NULL) || (v3.vType != V_NUM && v3.vType != V_NULL) {
		return errorValue(E_H2HM_2)
	}
	s2 := int(v2.vSubtype)
	s3 := int(v3.vSubtype)
	if (s2|s3)&V_NOASSIGNTO != 0 {
		return errorValue(E_H2HM_3)
	}
	freevalue(v2)
	freevalue(v3)
	v2.vType = V_NUM
	v3.vType = V_NUM
	v2.vSubtype = uint32(s2)
	v3.vSubtype = uint32(s3)
	result.vType = v1.vType
	result.vSubtype = v1.vSubtype
	result.setNum(qmod(v1.vNum(), qtwentyfour, rnd))
	v2.setNum(qint(result.vNum()))
	tmp := qsub(result.vNum(), v2.vNum())
	v3.setNum(qmuli(tmp, 60))
	return result
}

func fDms2d(count int, vals []*Value) Value {
	var result Value
	var rnd int
	v1 := vals[0]
	v2 := vals[1]
	v3 := vals[2]
	if count == 4 {
		v4 := vals[3]
		if v4.vType == V_ADDR {
			v4 = v4.vAddr()
		}
		if v4.vType != V_NUM || qisfrac(v4.vNum()) || qisneg(v4.vNum()) || zge31b(v4.vNum().num) {
			return errorValue(E_DMS2D_2)
		}
		rnd = qtoi(v4.vNum())
	} else {
		rnd = conf.quomod
	}
	if v1.vType != V_NUM || v2.vType != V_NUM || v3.vType != V_NUM {
		return errorValue(E_DMS2D_1)
	}
	tmp := qdivi(v3.vNum(), 3600)
	tmp2 := qdivi(v2.vNum(), 60)
	tmp3 := qqadd(tmp2, tmp)
	tmp4 := qqadd(v1.vNum(), tmp3)
	result.vType = v1.vType
	result.vSubtype = v1.vSubtype
	result.setNum(qmod(tmp4, qthreesixty, rnd))
	return result
}

func fDm2d(count int, vals []*Value) Value {
	var result Value
	var rnd int
	v1 := vals[0]
	v2 := vals[1]
	if count == 3 {
		v3 := vals[2]
		if v3.vType == V_ADDR {
			v3 = v3.vAddr()
		}
		if v3.vType != V_NUM || qisfrac(v3.vNum()) || qisneg(v3.vNum()) || zge31b(v3.vNum().num) {
			return errorValue(E_DM2D_2)
		}
		rnd = qtoi(v3.vNum())
	} else {
		rnd = conf.quomod
	}
	if v1.vType != V_NUM || v2.vType != V_NUM {
		return errorValue(E_DM2D_1)
	}
	tmp := qdivi(v2.vNum(), 60)
	tmp2 := qqadd(v1.vNum(), tmp)
	result.vType = v1.vType
	result.vSubtype = v1.vSubtype
	result.setNum(qmod(tmp2, qthreesixty, rnd))
	return result
}

func fGms2g(count int, vals []*Value) Value {
	var result Value
	var rnd int
	v1 := vals[0]
	v2 := vals[1]
	v3 := vals[2]
	if count == 4 {
		v4 := vals[3]
		if v4.vType == V_ADDR {
			v4 = v4.vAddr()
		}
		if v4.vType != V_NUM || qisfrac(v4.vNum()) || qisneg(v4.vNum()) || zge31b(v4.vNum().num) {
			return errorValue(E_GMS2G_2)
		}
		rnd = qtoi(v4.vNum())
	} else {
		rnd = conf.quomod
	}
	if v1.vType != V_NUM || v2.vType != V_NUM || v3.vType != V_NUM {
		return errorValue(E_GMS2G_1)
	}
	tmp := qdivi(v3.vNum(), 3600)
	tmp2 := qdivi(v2.vNum(), 60)
	tmp3 := qqadd(tmp2, tmp)
	tmp4 := qqadd(v1.vNum(), tmp3)
	result.vType = v1.vType
	result.vSubtype = v1.vSubtype
	result.setNum(qmod(tmp4, qfourhundred, rnd))
	return result
}

func fGm2g(count int, vals []*Value) Value {
	var result Value
	var rnd int
	v1 := vals[0]
	v2 := vals[1]
	if count == 3 {
		v3 := vals[2]
		if v3.vType == V_ADDR {
			v3 = v3.vAddr()
		}
		if v3.vType != V_NUM || qisfrac(v3.vNum()) || qisneg(v3.vNum()) || zge31b(v3.vNum().num) {
			return errorValue(E_GM2G_2)
		}
		rnd = qtoi(v3.vNum())
	} else {
		rnd = conf.quomod
	}
	if v1.vType != V_NUM || v2.vType != V_NUM {
		return errorValue(E_GM2G_1)
	}
	tmp := qdivi(v2.vNum(), 60)
	tmp2 := qqadd(v1.vNum(), tmp)
	result.vType = v1.vType
	result.vSubtype = v1.vSubtype
	result.setNum(qmod(tmp2, qfourhundred, rnd))
	return result
}

func fHms2h(count int, vals []*Value) Value {
	var result Value
	var rnd int
	v1 := vals[0]
	v2 := vals[1]
	v3 := vals[2]
	if count == 4 {
		v4 := vals[3]
		if v4.vType == V_ADDR {
			v4 = v4.vAddr()
		}
		if v4.vType != V_NUM || qisfrac(v4.vNum()) || qisneg(v4.vNum()) || zge31b(v4.vNum().num) {
			return errorValue(E_HMS2H_2)
		}
		rnd = qtoi(v4.vNum())
	} else {
		rnd = conf.quomod
	}
	if v1.vType != V_NUM || v2.vType != V_NUM || v3.vType != V_NUM {
		return errorValue(E_HMS2H_1)
	}
	tmp := qdivi(v3.vNum(), 3600)
	tmp2 := qdivi(v2.vNum(), 60)
	tmp3 := qqadd(tmp2, tmp)
	tmp4 := qqadd(v1.vNum(), tmp3)
	result.vType = v1.vType
	result.vSubtype = v1.vSubtype
	result.setNum(qmod(tmp4, qtwentyfour, rnd))
	return result
}

func fHm2h(count int, vals []*Value) Value {
	var result Value
	var rnd int
	v1 := vals[0]
	v2 := vals[1]
	if count == 3 {
		v3 := vals[2]
		if v3.vType == V_ADDR {
			v3 = v3.vAddr()
		}
		if v3.vType != V_NUM || qisfrac(v3.vNum()) || qisneg(v3.vNum()) || zge31b(v3.vNum().num) {
			return errorValue(E_H2HM_2)
		}
		rnd = qtoi(v3.vNum())
	} else {
		rnd = conf.quomod
	}
	if v1.vType != V_NUM || v2.vType != V_NUM {
		return errorValue(E_H2HM_1)
	}
	tmp := qdivi(v2.vNum(), 60)
	tmp2 := qqadd(v1.vNum(), tmp)
	result.vType = v1.vType
	result.vSubtype = v1.vSubtype
	result.setNum(qmod(tmp2, qtwentyfour, rnd))
	return result
}

func fMmin(v1 *Value, v2 *Value) Value {
	var sixteen Value
	var res Value
	sixteen.vSubtype = V_NOSUBTYPE
	res.vSubtype = V_NOSUBTYPE
	sixteen.vType = V_NUM
	sixteen.setNum(itoq(16))
	modvalue(v1, v2, &sixteen, &res)
	return res
}

func fNear(count int, vals []*Number) *Number {
	err := conf.epsilon
	if count == 3 {
		if !checkEpsilon(vals[2]) {
			mathError("Invalid value for near epsilon: must be: 0 < epsilon < 1")
		}
		err = vals[2]
	}
	near := qnear(vals[0], vals[1], err)
	ret := itoq(near)
	return ret
}

func fCfsim(count int, vals []*Number) *Number {
	var R int
	if count > 1 {
		R = qtoi(vals[1])
	} else {
		R = conf.cfsim
	}
	return qcfsim(vals[0], R)
}

func fCfappr(count int, vals []*Number) *Number {
	var q *Number
	if count > 1 {
		q = vals[1]
	} else {
		q = conf.epsilon
	}
	var R int
	if count > 2 {
		R = qtoi(vals[2])
	} else {
		R = conf.cfappr
	}
	return qcfappr(vals[0], q, R)
}

func fCeil(val *Value) Value {
	var tmp Value
	var res Value
	res.vSubtype = V_NOSUBTYPE
	tmp.vSubtype = V_NOSUBTYPE
	tmp.vType = V_NUM
	tmp.setNum(qone)
	apprvalue(val, &tmp, &tmp, &res)
	return res
}

func fFloor(val *Value) Value {
	var tmp1 Value
	var tmp2 Value
	var res Value
	res.vSubtype = V_NOSUBTYPE
	tmp1.vSubtype = V_NOSUBTYPE
	tmp2.vSubtype = V_NOSUBTYPE
	tmp1.vType = V_NUM
	tmp1.setNum(qone)
	tmp2.vType = V_NUM
	tmp2.setNum(qzero)
	apprvalue(val, &tmp1, &tmp2, &res)
	return res
}

func fSqrt(count int, vals []*Value) Value {
	var tmp1 Value
	var tmp2 Value
	var result Value
	result.vSubtype = V_NOSUBTYPE
	tmp1.vSubtype = V_NOSUBTYPE
	tmp2.vSubtype = V_NOSUBTYPE
	if count > 2 {
		tmp2 = *vals[2]
	} else {
		tmp2.vType = V_NULL
	}
	if count > 1 {
		tmp1 = *vals[1]
	} else {
		tmp1.vType = V_NULL
	}
	sqrtvalue(vals[0], &tmp1, &tmp2, &result)
	return result
}

func fRoot(count int, vals []*Value) Value {
	var vp *Value
	var err Value
	var result Value
	err.vSubtype = V_NOSUBTYPE
	result.vSubtype = V_NOSUBTYPE
	if count > 2 {
		vp = vals[2]
	} else {
		err.setNum(conf.epsilon)
		err.vType = V_NUM
		vp = &err
	}
	if vp.vType != V_NUM || qiszero(vp.vNum()) {
		return errorValue(E_ROOT_3)
	}
	rootvalue(vals[0], vals[1], vp, &result)
	return result
}

func fPower(count int, vals []*Value) Value {
	var vp *Value
	var err Value
	var result Value
	err.vSubtype = V_NOSUBTYPE
	result.vSubtype = V_NOSUBTYPE
	if count > 2 {
		vp = vals[2]
	} else {
		err.setNum(conf.epsilon)
		err.vType = V_NUM
		vp = &err
	}
	if vp.vType != V_NUM || qisneg(vp.vNum()) || qiszero(vp.vNum()) {
		return errorValue(E_POWER_3)
	}
	powervalue(vals[0], vals[1], vp, &result)
	return result
}

func fPolar(count int, vals []*Value) Value {
	var vp *Value
	var err Value
	var result Value
	err.vSubtype = V_NOSUBTYPE
	result.vSubtype = V_NOSUBTYPE
	if count > 2 {
		vp = vals[2]
		if vp.vType != V_NUM || qisneg(vp.vNum()) || qiszero(vp.vNum()) {
			return errorValue(E_POLAR_2)
		}
	} else {
		err.setNum(conf.epsilon)
		err.vType = V_NUM
		vp = &err
	}
	if vp.vType != V_NUM || qisneg(vp.vNum()) || qiszero(vp.vNum()) {
		return errorValue(E_POLAR_2)
	}
	if vals[0].vType != V_NUM || vals[1].vType != V_NUM {
		return errorValue(E_POLAR_1)
	}
	c := cPolar(vals[0].vNum(), vals[1].vNum(), vp.vNum())
	result.setCom(c)
	result.vType = V_COM
	if cisreal(c) {
		result.setNum(cToQ(c, true))
		result.vType = V_NUM
	}
	return result
}

func fIlog(v1 *Value, v2 *Value) Value {
	var res Value
	if v2.vType != V_NUM || qisfrac(v2.vNum()) || qiszero(v2.vNum()) || qisunit(v2.vNum()) {
		return errorValue(E_ILOGB)
	}
	switch v1.vType {
	case V_NUM:
		res.setNum(qilog(v1.vNum(), v2.vNum().num))
	case V_COM:
		res.setNum(cIlog(v1.vCom(), v2.vNum().num))
	default:
		return errorValue(E_ILOG)
	}
	if res.vNum() == nil {
		return errorValue(E_LOGINF)
	}
	res.vType = V_NUM
	res.vSubtype = V_NOSUBTYPE
	return res
}

func fIlog2(vp *Value) Value {
	var res Value
	switch vp.vType {
	case V_NUM:
		res.setNum(qilog(vp.vNum(), two))
	case V_COM:
		res.setNum(cIlog(vp.vCom(), two))
	default:
		return errorValue(E_IBASE2_LOG)
	}
	if res.vNum() == nil {
		return errorValue(E_LOGINF)
	}
	res.vType = V_NUM
	res.vSubtype = V_NOSUBTYPE
	return res
}

func fIlog10(vp *Value) Value {
	var res Value
	switch vp.vType {
	case V_NUM:
		res.setNum(qilog(vp.vNum(), ten))
	case V_COM:
		res.setNum(cIlog(vp.vCom(), ten))
	default:
		return errorValue(E_IBASE10_LOG)
	}
	if res.vNum() == nil {
		return errorValue(E_LOGINF)
	}
	res.vType = V_NUM
	res.vSubtype = V_NOSUBTYPE
	return res
}

func fFaccnt(val1 *Number, val2 *Number) *Number {
	if qisfrac(val1) || qisfrac(val2) {
		mathError("Non-integral argument for fcnt")
	}
	return itoq(zdivcount(val1.num, val2.num))
}

func fMatfill(count int, vals []*Value) Value {
	var v3 *Value
	var result Value
	result.vSubtype = V_NOSUBTYPE
	v1 := vals[0]
	v2 := vals[1]
	if v1.vType != V_ADDR {
		return errorValue(E_MATFILL_1)
	}
	v1 = v1.vAddr()
	if v1.vSubtype&V_NOCOPYTO != 0 {
		return errorValue(E_MATFILL_3)
	}
	if v1.vType != V_MAT {
		return errorValue(E_MATFILL_2)
	}
	if v2.vType == V_ADDR {
		v2 = v2.vAddr()
	}
	if v2.vSubtype&V_NOASSIGNFROM != 0 {
		return errorValue(E_MATFILL_4)
	}
	if count == 3 {
		v3 = vals[2]
		if v3.vType == V_ADDR {
			v3 = v3.vAddr()
		}
		if v3.vSubtype&V_NOASSIGNFROM != 0 {
			return errorValue(E_MATFILL_4)
		}
	} else {
		v3 = nil
	}
	matfill(v1.vMat(), v2, v3)
	result.vType = V_NULL
	return result
}

func fMatsum(vp *Value) Value {
	var result Value
	result.vSubtype = V_NOSUBTYPE
	if vp.vType != V_MAT {
		return errorValue(E_MATSUM)
	}
	matsum(vp.vMat(), &result)
	return result
}

func fIsident(vp *Value) Value {
	var result Value
	result.vType = V_NUM
	result.vSubtype = V_NOSUBTYPE
	if vp.vType == V_MAT {
		result.setNum(itoq(b2i(matisident(vp.vMat()))))
	} else {
		result.setNum(itoq(0))
	}
	return result
}

func fMattrace(vp *Value) Value {
	if vp.vType != V_MAT {
		return errorValue(E_MATTRACE_1)
	}
	return mattrace(vp.vMat())
}

func fMattrans(vp *Value) Value {
	var result Value
	result.vSubtype = V_NOSUBTYPE
	if vp.vType != V_MAT {
		return errorValue(E_MATTRANS_1)
	}
	if vp.vMat().mDim > 2 {
		return errorValue(E_MATTRANS_2)
	}
	result.vType = V_MAT
	result.setMat(mattrans(vp.vMat()))
	return result
}

func fDet(vp *Value) Value {
	if vp.vType != V_MAT {
		return errorValue(E_DET_1)
	}
	return matdet(vp.vMat())
}

func fMatdim(vp *Value) Value {
	var result Value
	result.vType = V_NUM
	result.vSubtype = V_NOSUBTYPE
	switch vp.vType {
	case V_OBJ:
		result.setNum(itoq(vp.vObj().oActions.oaCount))
	case V_MAT:
		result.setNum(itoq(vp.vMat().mDim))
	default:
		return errorValue(E_MATDIM)
	}
	return result
}

func fMatmin(v1 *Value, v2 *Value) Value {
	var result Value
	result.vSubtype = V_NOSUBTYPE
	if v1.vType != V_MAT {
		return errorValue(E_MATMIN_1)
	}
	if v2.vType != V_NUM {
		return errorValue(E_MATMIN_2)
	}
	q := v2.vNum()
	if qisfrac(q) || qisneg(q) || qiszero(q) {
		return errorValue(E_MATMIN_2)
	}
	i := qtoi(q)
	if i > v1.vMat().mDim {
		return errorValue(E_MATMIN_3)
	}
	result.vType = V_NUM
	result.setNum(itoq(v1.vMat().mMin[i-1]))
	return result
}

func fMatmax(v1 *Value, v2 *Value) Value {
	var result Value
	result.vSubtype = V_NOSUBTYPE
	if v1.vType != V_MAT {
		return errorValue(E_MATMAX_1)
	}
	if v2.vType != V_NUM {
		return errorValue(E_MATMAX_2)
	}
	q := v2.vNum()
	if qisfrac(q) || qisneg(q) || qiszero(q) {
		return errorValue(E_MATMAX_2)
	}
	i := qtoi(q)
	if i > v1.vMat().mDim {
		return errorValue(E_MATMAX_3)
	}
	result.vType = V_NUM
	result.setNum(itoq(v1.vMat().mMax[i-1]))
	return result
}

func fCp(v1 *Value, v2 *Value) Value {
	var result Value
	result.vSubtype = V_NOSUBTYPE
	if v1.vType != V_MAT || v2.vType != V_MAT {
		return errorValue(E_CP_1)
	}
	m1 := v1.vMat()
	m2 := v2.vMat()
	if m1.mDim != 1 || m2.mDim != 1 {
		return errorValue(E_CP_2)
	}
	if m1.mSize != 3 || m2.mSize != 3 {
		return errorValue(E_CP_3)
	}
	result.vType = V_MAT
	result.setMat(matcross(m1, m2))
	return result
}

func fDp(v1 *Value, v2 *Value) Value {
	if v1.vType != V_MAT || v2.vType != V_MAT {
		return errorValue(E_DP_1)
	}
	m1 := v1.vMat()
	m2 := v2.vMat()
	if m1.mDim != 1 || m2.mDim != 1 {
		return errorValue(E_DP_2)
	}
	if m1.mSize != m2.mSize {
		return errorValue(E_DP_3)
	}
	return matdot(m1, m2)
}

func fStrlen(vp *Value) Value {
	var result Value
	if vp.vType != V_STR {
		return errorValue(E_STRLEN)
	}
	result.vType = V_NUM
	result.setNum(itoq(len(vp.vStr().text())))
	return result
}

func fStrcmp(v1 *Value, v2 *Value) Value {
	var result Value
	result.vSubtype = V_NOSUBTYPE
	if v1.vType != V_STR || v2.vType != V_STR {
		return errorValue(E_STRCMP)
	}
	flag := stringrel(v1.vStr(), v2.vStr())
	result.vType = V_NUM
	result.setNum(itoq(flag))
	return result
}

func fStrcasecmp(v1 *Value, v2 *Value) Value {
	var result Value
	result.vSubtype = V_NOSUBTYPE
	if v1.vType != V_STR || v2.vType != V_STR {
		return errorValue(E_STRCASECMP)
	}
	flag := stringcaserel(v1.vStr(), v2.vStr())
	result.vType = V_NUM
	result.setNum(itoq(flag))
	return result
}

func fStrncmp(v1 *Value, v2 *Value, v3 *Value) Value {
	var result Value
	result.vSubtype = V_NOSUBTYPE
	if v1.vType != V_STR || v2.vType != V_STR || v3.vType != V_NUM || qisneg(v3.vNum()) || qisfrac(v3.vNum()) || zge31b(v3.vNum().num) {
		return errorValue(E_STRNCMP)
	}
	n := qtoi(v3.vNum())
	flag := stringrel(strtrunc(v1.vStr(), n), strtrunc(v2.vStr(), n))
	result.vType = V_NUM
	result.setNum(itoq(flag))
	return result
}

func fStrncasecmp(v1 *Value, v2 *Value, v3 *Value) Value {
	var result Value
	result.vSubtype = V_NOSUBTYPE
	if v1.vType != V_STR || v2.vType != V_STR || v3.vType != V_NUM || qisneg(v3.vNum()) || qisfrac(v3.vNum()) || zge31b(v3.vNum().num) {
		return errorValue(E_STRNCASECMP)
	}
	n := qtoi(v3.vNum())
	flag := stringcaserel(strtrunc(v1.vStr(), n), strtrunc(v2.vStr(), n))
	result.vType = V_NUM
	result.setNum(itoq(flag))
	return result
}

func fStrtoupper(vp *Value) Value {
	var result Value
	result.vSubtype = V_NOSUBTYPE
	if vp.vType != V_STR {
		return errorValue(E_STRTOUPPER)
	}
	result.setStr(stringtoupper(vp.vStr()))
	result.vType = V_STR
	return result
}

func fStrtolower(vp *Value) Value {
	var result Value
	result.vSubtype = V_NOSUBTYPE
	if vp.vType != V_STR {
		return errorValue(E_STRTOLOWER)
	}
	result.setStr(stringtolower(vp.vStr()))
	result.vType = V_STR
	return result
}

func fStrcat(count int, vals []*Value) Value {
	var result Value
	var b []byte
	for _, vp := range vals[:count] {
		if vp.vType != V_STR {
			return errorValue(E_STRCAT)
		}
		b = append(b, vp.vStr().text()...)
	}
	result.vType = V_STR
	if len(b) == 0 {
		result.setStr(nullstring)
		return result
	}
	result.setStr(&String{sStr: b})
	return result
}

func fStrcpy(v1 *Value, v2 *Value) Value {
	var result Value
	result.vSubtype = V_NOSUBTYPE
	if v1.vType != V_STR || v2.vType != V_STR {
		return errorValue(E_STRCPY)
	}
	result.setStr(stringcpy(v1.vStr(), v2.vStr()))
	result.vType = V_STR
	return result
}

func fStrncpy(v1 *Value, v2 *Value, v3 *Value) Value {
	var result Value
	var num int
	result.vSubtype = V_NOSUBTYPE
	if v1.vType != V_STR || v2.vType != V_STR || v3.vType != V_NUM || qisfrac(v3.vNum()) || qisneg(v3.vNum()) {
		return errorValue(E_STRNCPY)
	}
	if zge31b(v3.vNum().num) {
		num = int(uint64(len(v2.vStr().sStr)))
	} else {
		num = qtoi(v3.vNum())
	}
	result.setStr(stringncpy(v1.vStr(), v2.vStr(), uint64(num)))
	result.vType = V_STR
	return result
}

func fSubstr(v1 *Value, v2 *Value, v3 *Value) Value {
	var result Value
	result.vSubtype = V_NOSUBTYPE
	if v1.vType != V_STR {
		return errorValue(E_SUBSTR_1)
	}
	if v2.vType != V_NUM || v3.vType != V_NUM {
		return errorValue(E_SUBSTR_2)
	}
	q1 := v2.vNum()
	q2 := v3.vNum()
	if qisfrac(q1) || qisneg(q1) || qisfrac(q2) || qisneg(q2) {
		return errorValue(E_SUBSTR_2)
	}
	start := uint64(qtoi(q1))
	ln := uint64(qtoi(q2))
	if start > 0 {
		start--
	}
	result.vType = V_STR
	if start >= uint64(len(v1.vStr().sStr)) || ln == 0 {
		result.setStr(nullstring)
		return result
	}
	if ln > (uint64(len(v1.vStr().sStr)) - start) {
		ln = uint64(len(v1.vStr().sStr)) - start
	}
	result.setStr(&String{sStr: append([]byte(nil), v1.vStr().sStr[start:start+ln]...)})
	return result
}

func fChar(vp *Value) Value {
	var ch byte
	var result Value
	result.vSubtype = V_NOSUBTYPE
	switch vp.vType {
	case V_NUM:
		if qisfrac(vp.vNum()) {
			return errorValue(E_CHAR)
		}
		ch = byte(zword(vp.vNum().num, 0))
		if qisneg(vp.vNum()) {
			ch = -ch
		}
	case V_OCTET:
		ch = byte(vp.vOctet().get())
	case V_STR:
		ch = vp.vStr().at(0)
	default:
		return errorValue(E_CHAR)
	}
	result.vType = V_STR
	result.setStr(charstring(int(ch)))
	return result
}

func fOrd(vp *Value) Value {
	var c []byte
	var result Value
	result.vSubtype = V_NOSUBTYPE
	switch vp.vType {
	case V_STR:
		c = vp.vStr().sStr
	case V_OCTET:
		c = []byte{vp.vOctet().get()}
	default:
		return errorValue(E_ORD)
	}
	if len(c) == 0 {
		c = []byte{0}
	}
	result.vType = V_NUM
	result.setNum(itoq(int(c[0] & 0xff)))
	return result
}

func fIsupper(vp *Value) Value {
	var c byte
	var result Value
	result.vSubtype = V_NOSUBTYPE
	switch vp.vType {
	case V_STR:
		c = vp.vStr().at(0)
	case V_OCTET:
		c = byte(vp.vOctet().get())
	default:
		return errorValue(E_ISUPPER)
	}
	result.vType = V_NUM
	result.setNum(itoq(tern(isupper(c), 1, 0)))
	return result
}

func fIslower(vp *Value) Value {
	var c byte
	var result Value
	result.vSubtype = V_NOSUBTYPE
	switch vp.vType {
	case V_STR:
		c = vp.vStr().at(0)
	case V_OCTET:
		c = byte(vp.vOctet().get())
	default:
		return errorValue(E_ISLOWER)
	}
	result.vType = V_NUM
	result.setNum(itoq(tern(islower(c), 1, 0)))
	return result
}

func fIsalnum(vp *Value) Value {
	var c byte
	var result Value
	result.vSubtype = V_NOSUBTYPE
	switch vp.vType {
	case V_STR:
		c = vp.vStr().at(0)
	case V_OCTET:
		c = byte(vp.vOctet().get())
	default:
		return errorValue(E_ISALNUM)
	}
	result.vType = V_NUM
	result.setNum(itoq(tern(isalnum(c), 1, 0)))
	return result
}

func fIsalpha(vp *Value) Value {
	var c byte
	var result Value
	result.vSubtype = V_NOSUBTYPE
	switch vp.vType {
	case V_STR:
		c = vp.vStr().at(0)
	case V_OCTET:
		c = byte(vp.vOctet().get())
	default:
		return errorValue(E_ISALPHA)
	}
	result.vType = V_NUM
	result.setNum(itoq(tern(isalpha(c), 1, 0)))
	return result
}

func fIscntrl(vp *Value) Value {
	var c byte
	var result Value
	result.vSubtype = V_NOSUBTYPE
	switch vp.vType {
	case V_STR:
		c = vp.vStr().at(0)
	case V_OCTET:
		c = byte(vp.vOctet().get())
	default:
		return errorValue(E_ISCNTRL)
	}
	result.vType = V_NUM
	result.setNum(itoq(tern(iscntrl(c), 1, 0)))
	return result
}

func fIsdigit(vp *Value) Value {
	var c byte
	var result Value
	result.vSubtype = V_NOSUBTYPE
	switch vp.vType {
	case V_STR:
		c = vp.vStr().at(0)
	case V_OCTET:
		c = byte(vp.vOctet().get())
	default:
		return errorValue(E_ISDIGIT)
	}
	result.vType = V_NUM
	result.setNum(itoq(tern(isdigit(c), 1, 0)))
	return result
}

func fIsgraph(vp *Value) Value {
	var c byte
	var result Value
	result.vSubtype = V_NOSUBTYPE
	switch vp.vType {
	case V_STR:
		c = vp.vStr().at(0)
	case V_OCTET:
		c = byte(vp.vOctet().get())
	default:
		return errorValue(E_ISGRAPH)
	}
	result.vType = V_NUM
	result.setNum(itoq(tern(isgraph(c), 1, 0)))
	return result
}

func fIsprint(vp *Value) Value {
	var c byte
	var result Value
	result.vSubtype = V_NOSUBTYPE
	switch vp.vType {
	case V_STR:
		c = vp.vStr().at(0)
	case V_OCTET:
		c = byte(vp.vOctet().get())
	default:
		return errorValue(E_ISPRINT)
	}
	result.vType = V_NUM
	result.setNum(itoq(tern(isprint(c), 1, 0)))
	return result
}

func fIspunct(vp *Value) Value {
	var c byte
	var result Value
	result.vSubtype = V_NOSUBTYPE
	switch vp.vType {
	case V_STR:
		c = vp.vStr().at(0)
	case V_OCTET:
		c = byte(vp.vOctet().get())
	default:
		return errorValue(E_ISPUNCT)
	}
	result.vType = V_NUM
	result.setNum(itoq(tern(ispunct(c), 1, 0)))
	return result
}

func fIsspace(vp *Value) Value {
	var c byte
	var result Value
	result.vSubtype = V_NOSUBTYPE
	switch vp.vType {
	case V_STR:
		c = vp.vStr().at(0)
	case V_OCTET:
		c = byte(vp.vOctet().get())
	default:
		return errorValue(E_ISSPACE)
	}
	result.vType = V_NUM
	result.setNum(itoq(tern(isspace(c), 1, 0)))
	return result
}

func fIsxdigit(vp *Value) Value {
	var c byte
	var result Value
	result.vSubtype = V_NOSUBTYPE
	switch vp.vType {
	case V_STR:
		c = vp.vStr().at(0)
	case V_OCTET:
		c = byte(vp.vOctet().get())
	default:
		return errorValue(E_ISXDIGIT)
	}
	result.vType = V_NUM
	result.setNum(itoq(tern(isxdigit(c), 1, 0)))
	return result
}

func fProtect(count int, vals []*Value) Value {
	var result Value
	result.vType = V_NULL
	result.vSubtype = V_NOSUBTYPE
	v1 := vals[0]
	haveNblock := v1.vType == V_NBLOCK
	if !haveNblock {
		if v1.vType != V_ADDR {
			return errorValue(E_PROTECT_1)
		}
		v1 = v1.vAddr()
	}
	if count == 1 {
		result.vType = V_NUM
		if haveNblock {
			result.setNum(itoq(v1.vNblock().subtype))
		} else {
			result.setNum(itoq(int(v1.vSubtype)))
		}
		return result
	}
	v2 := vals[1]
	if v2.vType == V_ADDR {
		v2 = v2.vAddr()
	}
	if v2.vType != V_NUM || qisfrac(v2.vNum()) || zge16b(v2.vNum().num) {
		return errorValue(E_PROTECT_2)
	}
	i := qtoi(v2.vNum())
	depth := 0
	if count > 2 {
		v3 := vals[2]
		if v3.vType == V_ADDR {
			v3 = v3.vAddr()
		}
		if v3.vType != V_NUM || qisfrac(v3.vNum()) || qisneg(v3.vNum()) || zge31b(v3.vNum().num) {
			return errorValue(E_PROTECT_3)
		}
		depth = qtoi(v3.vNum())
	}
	protecttodepth(v1, i, depth)
	return result
}

func fSize(vp *Value) Value {
	var result Value
	result.vSubtype = V_NOSUBTYPE
	if vp.vType == V_FILE {
		return fFsize(vp)
	} else {
		result.vType = V_NUM
		result.setNum(itoq(elmCount(vp)))
	}
	return result
}

func fSizeof(vp *Value) Value {
	var result Value
	result.vType = V_NUM
	result.vSubtype = V_NOSUBTYPE
	result.setNum(itoq(int(lsizeof(vp))))
	return result
}

func fMemsize(vp *Value) Value {
	var result Value
	result.vType = V_NUM
	result.vSubtype = V_NOSUBTYPE
	result.setNum(itoq(int(memsize(vp))))
	return result
}

func fSearch(count int, vals []*Value) Value {
	var end *Number
	var vsize Value
	var pos zvalue
	var indx zvalue
	var result Value
	lStart := 0
	lEnd := 0
	i := 0
	result.vSubtype = V_NOSUBTYPE
	vsize.vSubtype = V_NOSUBTYPE
	v1 := takeNext(&vals)
	v2 := takeNext(&vals)
	if (v1.vType == V_FILE || v1.vType == V_STR) && v2.vType != V_STR {
		return errorValue(E_SEARCH_2)
	}
	end = nil
	start := end
	if count > 2 {
		v3 := takeNext(&vals)
		if v3.vType != V_NUM && v3.vType != V_NULL {
			return errorValue(E_SEARCH_3)
		}
		if v3.vType == V_NUM {
			start = v3.vNum()
			if qisfrac(start) {
				return errorValue(E_SEARCH_3)
			}
		}
	}
	if count > 3 {
		v4 := vals[0]
		if v4.vType != V_NUM && v4.vType != V_NULL {
			return errorValue(E_SEARCH_4)
		}
		if v4.vType == V_NUM {
			end = v4.vNum()
			if qisfrac(end) {
				return errorValue(E_SEARCH_4)
			}
		}
	}
	result.vType = V_NULL
	vsize = fSize(v1)
	if vsize.vType != V_NUM {
		return errorValue(E_SEARCH_5)
	}
	size := vsize.vNum()
	if start != nil {
		if qisneg(start) {
			start = qqadd(size, start)
			if qisneg(start) {
				start = qzero
			}
		} else {
		}
	}
	if end != nil {
		if !qispos(end) {
			end = qqadd(size, end)
		} else {
			if qrel(end, size) > 0 {
				end = size
			} else {
			}
		}
	}
	if v1.vType == V_FILE {
		if count == 2 || (count == 4 && (start == nil || end == nil)) {
			i = ftellid(v1.vFile(), &pos)
			if i < 0 {
				return errorValue(E_SEARCH_5)
			}
			if count == 2 || (count == 4 && end != nil) {
				start = qalloc()
				start.num = pos
			} else {
				end = qalloc()
				end.num = pos
			}
		}
		if start == nil {
			start = qzero
		}
		if end == nil {
			end = size
		}
		ln := int(uint64(len(v2.vStr().sStr)))
		zlen := utoz(uint64(ln))
		tmp := zsub(end.num, zlen)
		i = fsearch(v1.vFile(), v2.vStr().text(), start.num, tmp, &indx)
		if i == 2 {
			result.vType = V_NUM
			result.setNum(start)
			return result
		}
		if i == EOF {
			return errorValue(errno)
		}
		if i < 0 {
			return errorValue(E_SEARCH_6)
		}
		if i == 0 {
			result.vType = V_NUM
			result.setNum(qalloc())
			result.vNum().num = indx
			result.vNum()
		}
		return result
	}
	if start == nil {
		start = qzero
	}
	if end == nil {
		end = size
	}
	if qrel(start, end) >= 0 {
		return result
	}
	lStart = ztolong(start.num)
	lEnd = ztolong(end.num)
	switch v1.vType {
	case V_MAT:
		i = matsearch(v1.vMat(), v2, lStart, lEnd, &indx)
	case V_LIST:
		i = listsearch(v1.vList(), v2, lStart, lEnd, &indx)
	case V_ASSOC:
		i = assocsearch(v1.vAssoc(), v2, lStart, lEnd, &indx)
	case V_STR:
		i = stringsearch(v1.vStr(), v2.vStr(), lStart, lEnd, &indx)
	default:
		return errorValue(E_SEARCH_1)
	}
	if i == 0 {
		result.vType = V_NUM
		result.setNum(qalloc())
		result.vNum().num = indx
	}
	return result
}

func fRsearch(count int, vals []*Value) Value {
	var end *Number
	var vsize Value
	var pos zvalue
	var indx zvalue
	var result Value
	var i int
	lStart := 0
	lEnd := 0
	vsize.vSubtype = V_NOSUBTYPE
	result.vSubtype = V_NOSUBTYPE
	v1 := takeNext(&vals)
	v2 := takeNext(&vals)
	if (v1.vType == V_FILE || v1.vType == V_STR) && v2.vType != V_STR {
		return errorValue(E_RSEARCH_2)
	}
	end = nil
	start := end
	if count > 2 {
		v3 := takeNext(&vals)
		if v3.vType != V_NUM && v3.vType != V_NULL {
			return errorValue(E_RSEARCH_3)
		}
		if v3.vType == V_NUM {
			start = v3.vNum()
			if qisfrac(start) {
				return errorValue(E_RSEARCH_3)
			}
		}
	}
	if count > 3 {
		v4 := vals[0]
		if v4.vType != V_NUM && v4.vType != V_NULL {
			return errorValue(E_RSEARCH_4)
		}
		if v4.vType == V_NUM {
			end = v4.vNum()
			if qisfrac(end) {
				return errorValue(E_RSEARCH_3)
			}
		}
	}
	result.vType = V_NULL
	vsize = fSize(v1)
	if vsize.vType != V_NUM {
		return errorValue(E_RSEARCH_5)
	}
	size := vsize.vNum()
	if start != nil {
		if qisneg(start) {
			start = qqadd(size, start)
			if qisneg(start) {
				start = qzero
			}
		} else {
		}
	}
	if end != nil {
		if !qispos(end) {
			end = qqadd(size, end)
		} else {
			if qrel(end, size) > 0 {
				end = size
			} else {
			}
		}
	}
	if v1.vType == V_FILE {
		if count == 2 || (count == 4 && (start == nil || end == nil)) {
			i = ftellid(v1.vFile(), &pos)
			if i < 0 {
				return errorValue(E_RSEARCH_5)
			}
			if count == 2 || (count == 4 && end != nil) {
				start = qalloc()
				start.num = pos
			} else {
				end = qalloc()
				end.num = pos
			}
		}
		qlen := utoq(uint64(len(v2.vStr().sStr)))
		qtmp := qsub(size, qlen)
		size = qtmp
		if count < 4 {
			end = start
			start = nil
		} else {
			qtmp = qsub(end, qlen)
			end = qtmp
		}
		if end == nil {
			end = size
		}
		if start == nil {
			start = qzero
		}
		if qrel(end, size) > 0 {
			end = size
		}
		if qrel(start, end) > 0 {
			return result
		}
		i = frsearch(v1.vFile(), v2.vStr().text(), end.num, start.num, &indx)
		if i == EOF {
			return errorValue(errno)
		}
		if i < 0 {
			return errorValue(E_RSEARCH_6)
		}
		if i == 0 {
			result.vType = V_NUM
			result.setNum(qalloc())
			result.vNum().num = indx
			result.vNum()
		}
		return result
	}
	if count < 4 {
		if start != nil {
			end = qinc(start)
		} else {
			end = size
		}
		start = qzero
	} else {
		if start == nil {
			start = qzero
		}
		if end == nil {
			end = size
		}
	}
	if qrel(start, end) >= 0 {
		return result
	}
	lStart = ztolong(start.num)
	lEnd = ztolong(end.num)
	switch v1.vType {
	case V_MAT:
		i = matrsearch(v1.vMat(), v2, lStart, lEnd, &indx)
	case V_LIST:
		i = listrsearch(v1.vList(), v2, lStart, lEnd, &indx)
	case V_ASSOC:
		i = assocrsearch(v1.vAssoc(), v2, lStart, lEnd, &indx)
	case V_STR:
		i = stringrsearch(v1.vStr(), v2.vStr(), lStart, lEnd, &indx)
	default:
		return errorValue(E_RSEARCH_1)
	}
	if i == 0 {
		result.vType = V_NUM
		result.setNum(qalloc())
		result.vNum().num = indx
	}
	return result
}

func fList(count int, vals []*Value) Value {
	var result Value
	result.vType = V_LIST
	result.vSubtype = V_NOSUBTYPE
	result.setList(listalloc())
	for postDec(&count) > 0 {
		insertlistlast(result.vList(), takeNext(&vals))
	}
	return result
}

func fAssoc(count int, vals []*Value) Value {
	var result Value
	result.vType = V_ASSOC
	result.vSubtype = V_NOSUBTYPE
	result.setAssoc(assocalloc(0))
	return result
}

func fIndices(v1 *Value, v2 *Value) Value {
	var result Value
	var lp *List
	if v2.vType != V_NUM || zge31b(v2.vNum().num) {
		return errorValue(E_INDICES_2)
	}
	switch v1.vType {
	case V_ASSOC:
		lp = associndices(v1.vAssoc(), qtoi(v2.vNum()))
	case V_MAT:
		lp = matindices(v1.vMat(), qtoi(v2.vNum()))
	default:
		return errorValue(E_INDICES_1)
	}
	result.vType = V_NULL
	result.vSubtype = V_NOSUBTYPE
	if lp != nil {
		result.vType = V_LIST
		result.setList(lp)
	}
	return result
}

func fListinsert(count int, vals []*Value) Value {
	var result Value
	result.vSubtype = V_NOSUBTYPE
	v1 := takeNext(&vals)
	if v1.vType != V_ADDR || v1.vAddr().vType != V_LIST {
		return errorValue(E_INSERT_1)
	}
	if v1.vAddr().vSubtype&V_NOREALLOC != 0 {
		return errorValue(E_LIST_1)
	}
	v2 := takeNext(&vals)
	if v2.vType == V_ADDR {
		v2 = v2.vAddr()
	}
	if v2.vType != V_NUM || qisfrac(v2.vNum()) {
		return errorValue(E_INSERT_2)
	}
	pos := qtoi(v2.vNum())
	count--
	for preDec(&count) > 0 {
		v3 := takeNext(&vals)
		if v3.vType == V_ADDR {
			v3 = v3.vAddr()
		}
		insertlistmiddle(v1.vAddr().vList(), postInc(&pos), v3)
	}
	result.vType = V_NULL
	return result
}

func fListpush(count int, vals []*Value) Value {
	var result Value
	result.vSubtype = V_NOSUBTYPE
	v1 := takeNext(&vals)
	if v1.vType != V_ADDR || v1.vAddr().vType != V_LIST {
		return errorValue(E_PUSH)
	}
	if v1.vAddr().vSubtype&V_NOREALLOC != 0 {
		return errorValue(E_LIST_3)
	}
	for preDec(&count) > 0 {
		v2 := takeNext(&vals)
		if v2.vType == V_ADDR {
			v2 = v2.vAddr()
		}
		insertlistfirst(v1.vAddr().vList(), v2)
	}
	result.vType = V_NULL
	return result
}

func fListappend(count int, vals []*Value) Value {
	var result Value
	result.vSubtype = V_NOSUBTYPE
	v1 := takeNext(&vals)
	if v1.vType != V_ADDR || v1.vAddr().vType != V_LIST {
		return errorValue(E_APPEND)
	}
	if v1.vAddr().vSubtype&V_NOREALLOC != 0 {
		return errorValue(E_LIST_4)
	}
	for preDec(&count) > 0 {
		v2 := takeNext(&vals)
		if v2.vType == V_ADDR {
			v2 = v2.vAddr()
		}
		insertlistlast(v1.vAddr().vList(), v2)
	}
	result.vType = V_NULL
	return result
}

func fListdelete(v1 *Value, v2 *Value) Value {
	var result Value
	result.vSubtype = V_NOSUBTYPE
	if v1.vType != V_ADDR || v1.vAddr().vType != V_LIST {
		return errorValue(E_DELETE_1)
	}
	if v1.vAddr().vSubtype&V_NOREALLOC != 0 {
		return errorValue(E_LIST_2)
	}
	if v2.vType == V_ADDR {
		v2 = v2.vAddr()
	}
	if v2.vType != V_NUM || qisfrac(v2.vNum()) {
		return errorValue(E_DELETE_2)
	}
	removelistmiddle(v1.vAddr().vList(), qtoi(v2.vNum()), &result)
	return result
}

func fListpop(vp *Value) Value {
	var result Value
	if vp.vType != V_ADDR || vp.vAddr().vType != V_LIST {
		return errorValue(E_POP)
	}
	if vp.vAddr().vSubtype&V_NOREALLOC != 0 {
		return errorValue(E_LIST_5)
	}
	removelistfirst(vp.vAddr().vList(), &result)
	return result
}

func fListremove(vp *Value) Value {
	var result Value
	if vp.vType != V_ADDR || vp.vAddr().vType != V_LIST {
		return errorValue(E_REMOVE)
	}
	if vp.vAddr().vSubtype&V_NOREALLOC != 0 {
		return errorValue(E_LIST_6)
	}
	removelistlast(vp.vAddr().vList(), &result)
	return result
}

// fUsertime: Return the current user time of calc in seconds.
func fUsertime() *Number {
	us, uu, _, _, ok := rusageTimes()
	if !ok {
		return qzero
	}
	return tvToQ(us, uu)
}

// fSystime: Return the current kernel time of calc in seconds.
// This is the kernel mode time only.
func fSystime() *Number {
	_, _, ss, su, ok := rusageTimes()
	if !ok {
		return qzero
	}
	return tvToQ(ss, su)
}

// fRuntime: Return the current user and kernel time of calc in seconds.
func fRuntime() *Number {
	us, uu, ss, su, ok := rusageTimes()
	if !ok {
		return qzero
	}
	return qqadd(tvToQ(us, uu), tvToQ(ss, su))
}

// fTime: return the number of second since the Epoch (00:00:00 1 Jan 1970 UTC).
func fTime() *Number {
	return itoq(int(time.Now().Unix()))
}

// fCtime: time in asctime()/ctime() format
func fCtime() Value {
	var res Value
	res.vSubtype = V_NOSUBTYPE
	res.vType = V_STR
	res.setStr(makenewstring(ctimeNow()))
	return res
}

func fFopen(v1 *Value, v2 *Value) Value {
	var result Value
	result.vSubtype = V_NOSUBTYPE
	if v1.vType != V_STR || v2.vType != V_STR {
		return errorValue(E_FOPEN_1)
	}
	var mode string
	mode = v2.vStr().text()
	if sat(mode, 0) != 'r' && sat(mode, 0) != 'w' && sat(mode, 0) != 'a' {
		return errorValue(E_FOPEN_2)
	}
	if sat(mode, 1) != 0 {
		if sat(mode, 1) != '+' && sat(mode, 1) != 'b' {
			return errorValue(E_FOPEN_2)
		}
		if sat(mode, 2) != 0 {
			if (sat(mode, 2) != '+' && sat(mode, 2) != 'b') || sat(mode, 1) == sat(mode, 2) {
				return errorValue(E_FOPEN_2)
			}
			if sat(mode, 3) != 0 {
				return errorValue(E_FOPEN_2)
			}
		}
	}
	errno = 0
	id := openid(v1.vStr().text(), v2.vStr().text())
	if id == FILEID_NONE {
		return errorValue(errno)
	}
	if id < 0 {
		return errorValue(-id)
	}
	result.vType = V_FILE
	result.setFile(id)
	return result
}

func fFpathopen(count int, vals []*Value) Value {
	var result Value
	var id int
	result.vSubtype = V_NOSUBTYPE
	if vals[0].vType != V_STR || vals[1].vType != V_STR {
		return errorValue(E_FPATHOPEN_1)
	}
	if count == 3 && vals[2].vType != V_STR {
		return errorValue(E_FPATHOPEN_1)
	}
	var mode string
	mode = vals[1].vStr().text()
	if sat(mode, 0) != 'r' && sat(mode, 0) != 'w' && sat(mode, 0) != 'a' {
		return errorValue(E_FPATHOPEN_2)
	}
	if sat(mode, 1) != 0 {
		if sat(mode, 1) != '+' && sat(mode, 1) != 'b' {
			return errorValue(E_FPATHOPEN_2)
		}
		if sat(mode, 2) != 0 {
			if (sat(mode, 2) != '+' && sat(mode, 2) != 'b') || sat(mode, 1) == sat(mode, 2) {
				return errorValue(E_FPATHOPEN_2)
			}
			if sat(mode, 3) != 0 {
				return errorValue(E_FPATHOPEN_2)
			}
		}
	}
	errno = 0
	if count == 2 {
		id = openpathid(vals[0].vStr().text(), vals[1].vStr().text(), calcpath)
	} else {
		id = openpathid(vals[0].vStr().text(), vals[1].vStr().text(), vals[2].vStr().text())
	}
	if id == FILEID_NONE {
		return errorValue(errno)
	}
	if id < 0 {
		return errorValue(-id)
	}
	result.vType = V_FILE
	result.setFile(id)
	return result
}

func fFreopen(count int, vals []*Value) Value {
	var result Value
	var id int
	result.vSubtype = V_NOSUBTYPE
	if vals[0].vType != V_FILE {
		return errorValue(E_FREOPEN_1)
	}
	if vals[1].vType != V_STR {
		return errorValue(E_FREOPEN_2)
	}
	var mode string
	mode = vals[1].vStr().text()
	if sat(mode, 0) != 'r' && sat(mode, 0) != 'w' && sat(mode, 0) != 'a' {
		return errorValue(E_FREOPEN_2)
	}
	if sat(mode, 1) != 0 {
		if sat(mode, 1) != '+' && sat(mode, 1) != 'b' {
			return errorValue(E_FREOPEN_2)
		}
		if sat(mode, 2) != 0 {
			if (sat(mode, 2) != '+' && sat(mode, 2) != 'b') || sat(mode, 1) == sat(mode, 2) {
				return errorValue(E_FOPEN_2)
			}
			if sat(mode, 3) != 0 {
				return errorValue(E_FREOPEN_2)
			}
		}
	}
	errno = 0
	if count == 2 {
		id = reopenid(vals[0].vFile(), mode, "")
	} else {
		if vals[2].vType != V_STR {
			return errorValue(E_FREOPEN_3)
		}
		id = reopenid(vals[0].vFile(), mode, vals[2].vStr().text())
	}
	if id == FILEID_NONE {
		return errorValue(errno)
	}
	result.vType = V_NULL
	return result
}

func fFclose(count int, vals []*Value) Value {
	var result Value
	var vp *Value
	var n int
	i := 0
	result.vSubtype = V_NOSUBTYPE
	errno = 0
	if count == 0 {
		i = closeall()
	} else {
		for n = 0; n < count; n++ {
			vp = vals[n]
			if vp.vType != V_FILE {
				return errorValue(E_FCLOSE_1)
			}
		}
		for n = 0; n < count; n++ {
			vp = vals[n]
			i = closeid(vp.vFile())
			if i < 0 {
				return errorValue(E_REWIND_2)
			}
		}
	}
	if i < 0 {
		return errorValue(errno)
	}
	result.vType = V_NULL
	return result
}

func fRm(count int, vals []*Value) Value {
	var result Value
	var i int
	result.vSubtype = V_NOSUBTYPE
	if !allowWrite {
		return errorValue(E_WRPERM)
	}
	for i = 0; i < count; i++ {
		if vals[i].vType != V_STR {
			return errorValue(E_RM_1)
		}
		if vals[i].vStr().at(0) == 0 {
			return errorValue(E_RM_1)
		}
	}
	force := b2i(vals[0].vStr().text() == "-f")
	if force != 0 {
		count--
		vals = vals[1:]
	}
	for i = 0; i < count; i++ {
		if err := os.Remove(vals[i].vStr().text()); force == 0 && err != nil {
			return errorValue(errnoOf(err))
		}
	}
	result.vType = V_NULL
	result.vSubtype = V_NOSUBTYPE
	return result
}

func fError(count int, vals []*Value) Value {
	var newerr int
	if count == 0 {
		newerr = setErrno(NULL_ERRNUM)
	} else {
		vp := vals[0]
		if vp.vType <= 0 {
			newerr = -vp.vType
			if !isValidErrnum(newerr) {
				return errorValue(E_ERROR_2)
			}
		} else {
			switch vp.vType {
			case V_STR:
				newerr = errsym2Errnum(vp.vStr().text())
				if !isValidErrnum(newerr) {
					return errorValue(E_ERROR_3)
				}
			case V_NUM:
				if qisfrac(vp.vNum()) {
					return errorValue(E_ERROR_4)
				}
				newerr = qtoi(vp.vNum())
				if !isValidErrnum(newerr) {
					return errorValue(E_ERROR_2)
				}
			default:
				return errorValue(E_ERROR_1)
			}
		}
	}
	return errorValue(newerr)
}

func fErrno(count int, vals []*Value) Value {
	var olderr int
	var result Value
	newerr := NULL_ERRNUM
	result.vType = V_NUM
	result.vSubtype = V_NOSUBTYPE
	if count == 0 {
		olderr = setErrno(NULL_ERRNUM)
	} else {
		vp := vals[0]
		if vp.vType <= 0 {
			newerr = -vp.vType
			if !isValidErrnum(newerr) {
				return errorValue(E_ERRNO_2)
			}
		} else {
			switch vp.vType {
			case V_STR:
				newerr = errsym2Errnum(vp.vStr().text())
				if !isValidErrnum(newerr) {
					return errorValue(E_ERRNO_3)
				}
			case V_NUM:
				if qisfrac(vp.vNum()) {
					return errorValue(E_ERRNO_4)
				}
				newerr = qtoi(vp.vNum())
				if !isValidErrnum(newerr) {
					return errorValue(E_ERRNO_2)
				}
			default:
				return errorValue(E_ERRNO_1)
			}
		}
	}
	olderr = setErrno(newerr)
	result.setNum(itoq(olderr))
	return result
}

func fStrerror(count int, vals []*Value) Value {
	var result Value
	errnum := NULL_ERRNUM
	result.vType = V_STR
	result.vSubtype = V_NOSUBTYPE
	if count == 0 {
		errnum = setErrno(NULL_ERRNUM)
	} else {
		vp := vals[0]
		if vp.vType <= 0 {
			errnum = -vp.vType
			if !isValidErrnum(errnum) {
				return errorValue(E_STRERROR_2)
			}
		} else {
			switch vp.vType {
			case V_STR:
				errnum = errsym2Errnum(vp.vStr().text())
				if !isValidErrnum(errnum) {
					return errorValue(E_STRERROR_3)
				}
			case V_NUM:
				if qisfrac(vp.vNum()) {
					return errorValue(E_STRERROR_5)
				}
				errnum = qtoi(vp.vNum())
				if !isValidErrnum(errnum) {
					return errorValue(E_STRERROR_2)
				}
			default:
				return errorValue(E_STRERROR_1)
			}
		}
	}
	errmsg := errnum2Errmsg(errnum)
	if errmsg == "" {
		return errorValue(E_STRERROR_4)
	}
	result.setStr(makenewstring(errmsg))
	return result
}

func fErrsym(vp *Value) Value {
	var result Value
	errnum := NULL_ERRNUM
	result.vSubtype = V_NOSUBTYPE
	if vp.vType <= 0 || vp.vType == V_NUM {
		if vp.vType <= 0 {
			errnum = -vp.vType
		} else {
			if qisfrac(vp.vNum()) {
				return errorValue(E_ERRSYM_4)
			}
			errnum = qtoi(vp.vNum())
		}
		if !isValidErrnum(errnum) {
			return errorValue(E_ERRSYM_2)
		}
		errsym := errnum2Errsym(errnum)
		if errsym == "" {
			return errorValue(E_ERRSYM_5)
		}
		result.vType = V_STR
		result.setStr(makenewstring(errsym))
	} else if vp.vType == V_STR {
		errnum = errsym2Errnum(vp.vStr().text())
		if !isValidErrnum(errnum) {
			return errorValue(E_ERRSYM_3)
		}
		result.vType = V_NUM
		result.setNum(itoq(errnum))
	}
	return result
}

func fErrcount(count int, vals []*Value) Value {
	var result Value
	result.vSubtype = V_NOSUBTYPE
	newcount := -1
	if count > 0 {
		vp := vals[0]
		if vp.vType != V_NUM || qisfrac(vp.vNum()) || qisneg(vp.vNum()) || zge31b(vp.vNum().num) {
			mathError("errcount argument out of range")
		}
		newcount = ztoi(vp.vNum().num)
	}
	oldcount := setErrcount(newcount)
	result.vType = V_NUM
	result.setNum(itoq(oldcount))
	return result
}

func fErrmax(count int, vals []*Value) Value {
	var result Value
	result.vSubtype = V_NOSUBTYPE
	oldmax := errmax
	if count > 0 {
		vp := vals[0]
		if vp.vType != V_NUM || qisfrac(vp.vNum()) || zge31b(vp.vNum().num) || zltnegone(vp.vNum().num) {
			eprintf("Out-of-range arg for errmax ignored\n")
		} else {
			errmax = ztoi(vp.vNum().num)
		}
	}
	result.vType = V_NUM
	result.setNum(itoq(oldmax))
	return result
}

func fStoponerror(count int, vals []*Value) Value {
	var result Value
	result.vSubtype = V_NOSUBTYPE
	oldval := stoponerror
	if count > 0 {
		vp := vals[0]
		if vp.vType != V_NUM || qisfrac(vp.vNum()) || zge31b(vp.vNum().num) || zltnegone(vp.vNum().num) {
			eprintf("Out-of-range arg for stoponerror ignored\n")
		} else {
			stoponerror = ztoi(vp.vNum().num)
		}
	}
	result.vType = V_NUM
	result.setNum(itoq(oldval))
	return result
}

func fIserror(vp *Value) Value {
	var res Value
	res.vSubtype = V_NOSUBTYPE
	res.vType = V_NUM
	res.setNum(itoq(tern(vp.vType < 0, -vp.vType, 0)))
	return res
}

func fNewerror(count int, vals []*Value) Value {
	var errnum int
	var str string
	str = ""
	if count > 0 && vals[0].vType == V_STR {
		str = vals[0].vStr().text()
	}
	if str == "" || str[0] == 0 {
		str = "???"
	}
	if nexterrnum == E__USERDEF {
		initstr(&newerrorstr)
	}
	index := findstr(&newerrorstr, str)
	if index >= 0 {
		errnum = E__USERDEF + index
	} else {
		if nexterrnum == E__USERMAX {
			mathError("Too many new error values")
		}
		errnum = postInc(&nexterrnum)
		addstr(&newerrorstr, str)
	}
	return errorValue(errnum)
}

func fFerror(vp *Value) Value {
	var result Value
	result.vSubtype = V_NOSUBTYPE
	if vp.vType != V_FILE {
		return errorValue(E_FERROR_1)
	}
	i := b2i(errorid(vp.vFile()))
	if i < 0 {
		return errorValue(E_FERROR_2)
	}
	result.vType = V_NUM
	result.setNum(itoq(i))
	return result
}

func fFeof(vp *Value) Value {
	var result Value
	result.vSubtype = V_NOSUBTYPE
	if vp.vType != V_FILE {
		return errorValue(E_FEOF_1)
	}
	i := b2i(eofid(vp.vFile()))
	if i < 0 {
		return errorValue(E_FEOF_2)
	}
	result.vType = V_NUM
	result.setNum(itoq(i))
	return result
}

func fFflush(count int, vals []*Value) Value {
	var result Value
	var n int
	result.vSubtype = V_NOSUBTYPE
	i := 0
	errno = 0
	if count == 0 {
		i = flushall()
	} else {
		for n = 0; n < count; n++ {
			if vals[n].vType != V_FILE {
				return errorValue(E_FFLUSH)
			}
		}
		for n = 0; n < count; n++ {
			i |= flushid(vals[n].vFile())
		}
	}
	if i == EOF {
		return errorValue(errno)
	}
	result.vType = V_NULL
	return result
}

func fFsize(vp *Value) Value {
	var result Value
	var ln zvalue
	result.vSubtype = V_NOSUBTYPE
	if vp.vType != V_FILE {
		return errorValue(E_FSIZE_1)
	}
	i := getsize(vp.vFile(), &ln)
	if i == EOF {
		return errorValue(errno)
	}
	if i != 0 {
		return errorValue(E_FSIZE_2)
	}
	result.vType = V_NUM
	result.setNum(qalloc())
	result.vNum().num = ln
	return result
}

func fFseek(count int, vals []*Value) Value {
	var result Value
	var whence int
	result.vSubtype = V_NOSUBTYPE
	errno = 0
	if vals[0].vType != V_FILE {
		return errorValue(E_FSEEK_1)
	}
	if vals[1].vType != V_NUM || qisfrac(vals[1].vNum()) {
		return errorValue(E_FSEEK_2)
	}
	if count == 2 {
		whence = 0
	} else {
		if vals[2].vType != V_NUM || qisfrac(vals[2].vNum()) || qisneg(vals[2].vNum()) {
			return errorValue(E_FSEEK_2)
		}
		if zhalves(vals[2].vNum().num) > 1 {
			return errorValue(E_FSEEK_2)
		}
		whence = int(zword(vals[2].vNum().num, 0))
		if whence > 2 {
			return errorValue(E_FSEEK_2)
		}
	}
	i := fseekid(vals[0].vFile(), vals[1].vNum().num, whence)
	result.vType = V_NULL
	if i == EOF {
		return errorValue(errno)
	}
	if i < 0 {
		return errorValue(E_FSEEK_3)
	}
	return result
}

func fFtell(vp *Value) Value {
	var result Value
	var pos zvalue
	result.vSubtype = V_NOSUBTYPE
	errno = 0
	if vp.vType != V_FILE {
		return errorValue(E_FTELL_1)
	}
	i := ftellid(vp.vFile(), &pos)
	if i < 0 {
		return errorValue(E_FTELL_2)
	}
	result.vType = V_NUM
	result.setNum(qalloc())
	result.vNum().num = pos
	return result
}

func fRewind(count int, vals []*Value) Value {
	var result Value
	var n int
	result.vSubtype = V_NOSUBTYPE
	if count == 0 {
		rewindall()
	} else {
		for n = 0; n < count; n++ {
			if vals[n].vType != V_FILE {
				return errorValue(E_REWIND_1)
			}
		}
		for n = 0; n < count; n++ {
			if rewindid(vals[n].vFile()) != 0 {
				return errorValue(E_REWIND_2)
			}
		}
	}
	result.vType = V_NULL
	return result
}

func fFprintf(count int, vals []*Value) Value {
	var result Value
	result.vSubtype = V_NOSUBTYPE
	if vals[0].vType != V_FILE {
		return errorValue(E_FPRINTF_1)
	}
	if vals[1].vType != V_STR {
		return errorValue(E_FPRINTF_2)
	}
	i := idprintf(vals[0].vFile(), vals[1].vStr().text(), count-2, vals[2:])
	if i > 0 {
		return errorValue(E_FPRINTF_3)
	}
	result.vType = V_NULL
	return result
}

func strscan(s string, count int, vals []*Value) int {
	var val Value
	n := 0
	val.vType = V_STR
	i := 0
	for i < len(s) {
		for i < len(s) && isspace(s[i]) {
			i++
		}
		if i >= len(s) || postDec(&count) == 0 {
			return n
		}
		s0 := i
		for i < len(s) && !isspace(s[i]) {
			i++
		}
		n++
		val.setStr(makenewstring(s[s0:i]))
		result := fEval(&val)
		vr := takeNext(&vals)
		if vr.vType == V_ADDR {
			vr = vr.vAddr()
			freevalue(vr)
			*vr = result
		}
	}
	return n
}

func filescan(id int, count int, vals []*Value) int {
	var str *String
	var val Value
	var result Value
	n := 0
	val.vType = V_STR
	val.vSubtype = V_NOSUBTYPE
	result.vSubtype = V_NOSUBTYPE
	for postDec(&count) > 0 {
		i := readid(id, 6, &str)
		if i == EOF {
			break
		}
		if i > 0 {
			return EOF
		}
		n++
		val.setStr(str)
		result = fEval(&val)
		vr := takeNext(&vals)
		if vr.vType == V_ADDR {
			vr = vr.vAddr()
			freevalue(vr)
			*vr = result
		}
	}
	return n
}

func fScan(count int, vals []*Value) Value {
	var result Value
	result.vSubtype = V_NOSUBTYPE
	cp, ok := nextline()
	if !ok {
		result.vType = V_NULL
		return result
	}
	i := strscan(cp, count, vals)
	result.vType = V_NUM
	result.setNum(itoq(i))
	return result
}

func fStrscan(count int, vals []*Value) Value {
	var result Value
	result.vSubtype = V_NOSUBTYPE
	vp := vals[0]
	if vp.vType == V_ADDR {
		vp = vp.vAddr()
	}
	if vp.vType != V_STR {
		return errorValue(E_STRSCAN)
	}
	i := strscan(vp.vStr().text(), count-1, vals[1:])
	result.vType = V_NUM
	result.setNum(itoq(i))
	return result
}

func fFscan(count int, vals []*Value) Value {
	var result Value
	result.vSubtype = V_NOSUBTYPE
	errno = 0
	vp := vals[0]
	if vp.vType == V_ADDR {
		vp = vp.vAddr()
	}
	if vp.vType != V_FILE {
		return errorValue(E_FSCAN_1)
	}
	i := filescan(vp.vFile(), count-1, vals[1:])
	if i == EOF {
		return errorValue(errno)
	}
	if i < 0 {
		return errorValue(E_FSCAN_2)
	}
	result.vType = V_NUM
	result.setNum(itoq(i))
	return result
}

func fScanf(count int, vals []*Value) Value {
	var result Value
	var i int
	result.vSubtype = V_NOSUBTYPE
	vp := vals[0]
	if vp.vType == V_ADDR {
		vp = vp.vAddr()
	}
	if vp.vType != V_STR {
		return errorValue(E_SCANF_1)
	}
	for i = 1; i < count; i++ {
		if vals[i].vType != V_ADDR {
			return errorValue(E_SCANF_2)
		}
	}
	i = fscanfid(FILEID_STDIN, vp.vStr().text(), count-1, vals[1:])
	if i < 0 {
		return errorValue(E_SCANF_3)
	}
	result.vType = V_NUM
	result.setNum(itoq(i))
	return result
}

func fStrscanf(count int, vals []*Value) Value {
	var result Value
	var i int
	result.vSubtype = V_NOSUBTYPE
	errno = 0
	vp := vals[0]
	if vp.vType == V_ADDR {
		vp = vp.vAddr()
	}
	if vp.vType != V_STR {
		return errorValue(E_STRSCANF_1)
	}
	vq := vals[1]
	if vq.vType == V_ADDR {
		vq = vq.vAddr()
	}
	if vq.vType != V_STR {
		return errorValue(E_STRSCANF_2)
	}
	for i = 2; i < count; i++ {
		if vals[i].vType != V_ADDR {
			return errorValue(E_STRSCANF_3)
		}
	}
	i = scanfstr(vp.vStr().text(), vq.vStr().text(), count-2, vals[2:])
	if i == EOF {
		return errorValue(errno)
	}
	if i < 0 {
		return errorValue(E_STRSCANF_4)
	}
	result.vType = V_NUM
	result.setNum(itoq(i))
	return result
}

func fFscanf(count int, vals []*Value) Value {
	var result Value
	var i int
	result.vSubtype = V_NOSUBTYPE
	vp := takeNext(&vals)
	if vp.vType == V_ADDR {
		vp = vp.vAddr()
	}
	if vp.vType != V_FILE {
		return errorValue(E_FSCANF_1)
	}
	sp := takeNext(&vals)
	if sp.vType == V_ADDR {
		sp = sp.vAddr()
	}
	if sp.vType != V_STR {
		return errorValue(E_FSCANF_2)
	}
	for i = 0; i < (count - 2); i++ {
		if vals[i].vType != V_ADDR {
			return errorValue(E_FSCANF_3)
		}
	}
	i = fscanfid(vp.vFile(), sp.vStr().text(), count-2, vals)
	if i == EOF {
		result.vType = V_NULL
		return result
	}
	if i < 0 {
		return errorValue(E_FSCANF_4)
	}
	result.vType = V_NUM
	result.setNum(itoq(i))
	return result
}

func fFputc(v1 *Value, v2 *Value) Value {
	var result Value
	var q *Number
	var ch int
	result.vSubtype = V_NOSUBTYPE
	if v1.vType != V_FILE {
		return errorValue(E_FPUTC_1)
	}
	switch v2.vType {
	case V_STR:
		ch = int(v2.vStr().at(0))
	case V_NUM:
		q = v2.vNum()
		if !qisint(q) {
			return errorValue(E_FPUTC_2)
		}
		if qisneg(q) {
			ch = int(-zword(q.num, 0) & 0xff)
		} else {
			ch = int(zword(q.num, 0) & 0xff)
		}
	case V_NULL:
		ch = 0
	default:
		return errorValue(E_FPUTC_2)
	}
	i := idfputc(v1.vFile(), ch)
	if i > 0 {
		return errorValue(E_FPUTC_3)
	}
	result.vType = V_NULL
	return result
}

func fFputs(count int, vals []*Value) Value {
	var result Value
	var i int
	result.vSubtype = V_NOSUBTYPE
	if vals[0].vType != V_FILE {
		return errorValue(E_FPUTS_1)
	}
	for i = 1; i < count; i++ {
		if vals[i].vType != V_STR {
			return errorValue(E_FPUTS_2)
		}
	}
	for i = 1; i < count; i++ {
		err := idfputs(vals[0].vFile(), vals[i].vStr())
		if err > 0 {
			return errorValue(E_FPUTS_3)
		}
	}
	result.vType = V_NULL
	return result
}

func fFputstr(count int, vals []*Value) Value {
	var result Value
	var i int
	result.vSubtype = V_NOSUBTYPE
	if vals[0].vType != V_FILE {
		return errorValue(E_FPUTSTR_1)
	}
	for i = 1; i < count; i++ {
		if vals[i].vType != V_STR {
			return errorValue(E_FPUTSTR_2)
		}
	}
	for i = 1; i < count; i++ {
		err := idfputstr(vals[0].vFile(), vals[i].vStr().text())
		if err > 0 {
			return errorValue(E_FPUTSTR_3)
		}
	}
	result.vType = V_NULL
	return result
}

func fPrintf(count int, vals []*Value) Value {
	var result Value
	result.vSubtype = V_NOSUBTYPE
	if vals[0].vType != V_STR {
		return errorValue(E_PRINTF_1)
	}
	i := idprintf(FILEID_STDOUT, vals[0].vStr().text(), count-1, vals[1:])
	if i != 0 {
		return errorValue(E_PRINTF_2)
	}
	result.vType = V_NULL
	return result
}

func fStrprintf(count int, vals []*Value) Value {
	var result Value
	result.vSubtype = V_NOSUBTYPE
	if vals[0].vType != V_STR {
		return errorValue(E_STRPRINTF_1)
	}
	mathDivertio()
	i := idprintf(FILEID_STDOUT, vals[0].vStr().text(), count-1, vals[1:])
	if i != 0 {
		return errorValue(E_STRPRINTF_2)
	}
	cp := mathGetdivertedio()
	result.vType = V_STR
	result.setStr(makenewstring(cp))
	return result
}

func fFgetc(vp *Value) Value {
	var result Value
	result.vSubtype = V_NOSUBTYPE
	if vp.vType != V_FILE {
		return errorValue(E_FGETC_1)
	}
	ch := getcharid(vp.vFile())
	if ch == -2 {
		return errorValue(E_FGETC_2)
	}
	result.vType = V_NULL
	if ch != EOF {
		result.vType = V_STR
		result.setStr(charstring(ch))
	}
	return result
}

func fUngetc(v1 *Value, v2 *Value) Value {
	var result Value
	var q *Number
	var ch int
	result.vSubtype = V_NOSUBTYPE
	errno = 0
	if v1.vType != V_FILE {
		return errorValue(E_UNGETC_1)
	}
	switch v2.vType {
	case V_STR:
		ch = int(v2.vStr().at(0))
	case V_NUM:
		q = v2.vNum()
		if !qisint(q) {
			return errorValue(E_UNGETC_2)
		}
		if qisneg(q) {
			ch = int(-zword(q.num, 0) & 0xff)
		} else {
			ch = int(zword(q.num, 0) & 0xff)
		}
	default:
		return errorValue(E_UNGETC_2)
	}
	i := idungetc(v1.vFile(), ch)
	if i == EOF {
		return errorValue(errno)
	}
	if i == -2 {
		return errorValue(E_UNGETC_3)
	}
	result.vType = V_NULL
	return result
}

func fFgetline(vp *Value) Value {
	var result Value
	var str *String
	result.vSubtype = V_NOSUBTYPE
	if vp.vType != V_FILE {
		return errorValue(E_FGETLINE_1)
	}
	i := readid(vp.vFile(), 9, &str)
	if i > 0 {
		return errorValue(E_FGETLINE_2)
	}
	result.vType = V_NULL
	if i == 0 {
		result.vType = V_STR
		result.setStr(str)
	}
	return result
}

func fFgets(vp *Value) Value {
	var result Value
	var str *String
	result.vSubtype = V_NOSUBTYPE
	if vp.vType != V_FILE {
		return errorValue(E_FGETS_1)
	}
	i := readid(vp.vFile(), 1, &str)
	if i > 0 {
		return errorValue(E_FGETS_2)
	}
	result.vType = V_NULL
	if i == 0 {
		result.vType = V_STR
		result.setStr(str)
	}
	return result
}

func fFgetstr(vp *Value) Value {
	var result Value
	var str *String
	result.vSubtype = V_NOSUBTYPE
	if vp.vType != V_FILE {
		return errorValue(E_FGETSTR_1)
	}
	i := readid(vp.vFile(), 10, &str)
	if i > 0 {
		return errorValue(E_FGETSTR_2)
	}
	result.vType = V_NULL
	if i == 0 {
		result.vType = V_STR
		result.setStr(str)
	}
	return result
}

func fFgetfield(vp *Value) Value {
	var result Value
	var str *String
	result.vSubtype = V_NOSUBTYPE
	if vp.vType != V_FILE {
		return errorValue(E_FGETFIELD_1)
	}
	i := readid(vp.vFile(), 14, &str)
	if i > 0 {
		return errorValue(E_FGETFIELD_2)
	}
	result.vType = V_NULL
	if i == 0 {
		result.vType = V_STR
		result.setStr(str)
	}
	return result
}

func fFgetfile(vp *Value) Value {
	var result Value
	var str *String
	result.vSubtype = V_NOSUBTYPE
	if vp.vType != V_FILE {
		return errorValue(E_FGETFILE_1)
	}
	i := readid(vp.vFile(), 0, &str)
	if i == 1 {
		return errorValue(E_FGETFILE_2)
	}
	if i == 3 {
		return errorValue(E_FGETFILE_3)
	}
	result.vType = V_NULL
	if i == 0 {
		result.vType = V_STR
		result.setStr(str)
	}
	return result
}

func fFiles(count int, vals []*Value) Value {
	var result Value
	result.vSubtype = V_NOSUBTYPE
	if count == 0 {
		result.vType = V_NUM
		result.setNum(itoq(MAXFILES))
		return result
	}
	if vals[0].vType != V_NUM || qisfrac(vals[0].vNum()) {
		return errorValue(E_FILES)
	}
	result.vType = V_NULL
	result.setFile(indexid(qtoi(vals[0].vNum())))
	if result.vFile() != FILEID_NONE {
		result.vType = V_FILE
	}
	return result
}

func fReverse(val *Value) Value {
	var res Value
	res.vType = val.vType
	res.vSubtype = val.vSubtype
	switch val.vType {
	case V_MAT:
		res.setMat(matcopy(val.vMat()))
		matreverse(res.vMat())
	case V_LIST:
		res.setList(listcopy(val.vList()))
		listreverse(res.vList())
	case V_STR:
		res.setStr(stringneg(val.vStr()))
		if res.vStr() == nil {
			return errorValue(E_STRNEG)
		}
	default:
		mathError("Bad argument type for reverse")
	}
	return res
}

func fSort(val *Value) Value {
	var res Value
	res.vType = val.vType
	res.vSubtype = val.vSubtype
	switch val.vType {
	case V_MAT:
		res.setMat(matcopy(val.vMat()))
		matsort(res.vMat())
	case V_LIST:
		res.setList(listcopy(val.vList()))
		listsort(res.vList())
	default:
		mathError("Bad argument type for sort")
	}
	return res
}

func fJoin(count int, vals []*Value) Value {
	var ep *ListElem
	var res Value
	res.vSubtype = V_NOSUBTYPE
	lp := listalloc()
	for postDec(&count) > 0 {
		if vals[0].vType != V_LIST {
			printf("Non-list argument for join\n")
			res.vType = V_NULL
			return res
		}
		for ep = vals[0].vList().lFirst; ep != nil; ep = ep.eNext {
			insertlistlast(lp, &ep.eValue)
		}
		vals = vals[1:]
	}
	res.vType = V_LIST
	res.setList(lp)
	return res
}

func fHead(v1 *Value, v2 *Value) Value {
	var res Value
	res.vSubtype = V_NOSUBTYPE
	if v2.vType != V_NUM || qisfrac(v2.vNum()) || zge31b(v2.vNum().num) {
		return errorValue(E_HEAD_2)
	}
	n := qtoi(v2.vNum())
	res.vType = v1.vType
	switch v1.vType {
	case V_LIST:
		if n == 0 {
			res.setList(listalloc())
		} else if n > 0 {
			res.setList(listsegment(v1.vList(), 0, n-1))
		} else {
			res.setList(listsegment(v1.vList(), -n-1, 0))
		}
		return res
	case V_STR:
		if n == 0 {
			res.setStr(nullstring)
		} else if n > 0 {
			res.setStr(stringsegment(v1.vStr(), 0, n-1))
		} else {
			res.setStr(stringsegment(v1.vStr(), -n-1, 0))
		}
		if res.vStr() == nil {
			return errorValue(E_STRHEAD)
		}
		return res
	default:
		return errorValue(E_HEAD_1)
	}
}

func fTail(v1 *Value, v2 *Value) Value {
	var res Value
	res.vSubtype = V_NOSUBTYPE
	if v2.vType != V_NUM || qisfrac(v2.vNum()) || zge31b(v2.vNum().num) {
		return errorValue(E_TAIL_1)
	}
	n := qtoi(v2.vNum())
	res.vType = v1.vType
	switch v1.vType {
	case V_LIST:
		if n == 0 {
			res.setList(listalloc())
		} else if n > 0 {
			res.setList(listsegment(v1.vList(), v1.vList().lCount-n, v1.vList().lCount-1))
		} else {
			res.setList(listsegment(v1.vList(), v1.vList().lCount-1, v1.vList().lCount+n))
		}
		return res
	case V_STR:
		if n == 0 {
			res.setStr(nullstring)
		} else if n > 0 {
			res.setStr(stringsegment(v1.vStr(), int(uint64(len(v1.vStr().sStr))-uint64(n)), int(uint64(len(v1.vStr().sStr))-1)))
		} else {
			res.setStr(stringsegment(v1.vStr(), int(uint64(len(v1.vStr().sStr))-1), int(uint64(len(v1.vStr().sStr))+uint64(n))))
		}
		if res.vStr() == nil {
			return errorValue(E_STRTAIL)
		}
		return res
	default:
		return errorValue(E_TAIL_1)
	}
}

func fSegment(count int, vals []*Value) Value {
	var result Value
	vp := vals[1]
	if vp.vType != V_NUM || qisfrac(vp.vNum()) || zge31b(vp.vNum().num) {
		return errorValue(E_SEG_2)
	}
	n1 := qtoi(vp.vNum())
	n2 := n1
	if count == 3 {
		vp = vals[2]
		if vp.vType != V_NUM || qisfrac(vp.vNum()) || zge31b(vp.vNum().num) {
			return errorValue(E_SEG_3)
		}
		n2 = qtoi(vp.vNum())
	}
	vp = vals[0]
	result.vType = vp.vType
	switch vp.vType {
	case V_LIST:
		result.setList(listsegment(vp.vList(), n1, n2))
		return result
	case V_STR:
		result.setStr(stringsegment(vp.vStr(), n1, n2))
		if result.vStr() == nil {
			return errorValue(E_STRSEG)
		}
		return result
	default:
		return errorValue(E_SEG_1)
	}
}

func fCmdbuf() Value {
	var result Value
	result.vType = V_STR
	result.setStr(makestring(cmdbuf))
	return result
}

func fGetenv(v1 *Value) Value {
	var result Value
	result.vSubtype = V_NOSUBTYPE
	if v1.vType != V_STR {
		mathError("Non-string argument for getenv")
	}
	result.vType = V_STR
	var str string
	str = getenv(v1.vStr().text())
	if str == "" {
		result.vType = V_NULL
	} else {
		result.setStr(makenewstring(str))
	}
	return result
}

func fIsatty(vp *Value) Value {
	var result Value
	result.vSubtype = V_NOSUBTYPE
	result.vType = V_NUM
	if vp.vType == V_FILE && isattyid(vp.vFile()) == 1 {
		result.setNum(itoq(1))
	} else {
		result.setNum(itoq(0))
	}
	return result
}

func fCalcTty() Value {
	var res Value
	if !calcTty(0) {
		return errorValue(E_TTY)
	}
	res.vType = V_NULL
	res.vSubtype = V_NOSUBTYPE
	return res
}

func fInputlevel() Value {
	var result Value
	result.vType = V_NUM
	result.vSubtype = V_NOSUBTYPE
	result.setNum(itoq(inputlevel()))
	return result
}

func fCalclevel() Value {
	var result Value
	result.vType = V_NUM
	result.vSubtype = V_NOSUBTYPE
	result.setNum(itoq(calclevel()))
	return result
}

func fCalcpath() Value {
	var result Value
	result.vType = V_STR
	result.vSubtype = V_NOSUBTYPE
	result.setStr(makenewstring(calcpath))
	return result
}

func fAccess(count int, vals []*Value) Value {
	var q *Number
	var s string
	var result Value
	result.vType = V_NULL
	result.vSubtype = V_NOSUBTYPE
	errno = 0
	if vals[0].vType != V_STR {
		return errorValue(E_ACCESS_1)
	}
	var fname string
	fname = vals[0].vStr().text()
	m := 0
	if count == 2 {
		switch vals[1].vType {
		case V_NUM:
			q = vals[1].vNum()
			if qisfrac(q) || qisneg(q) {
				return errorValue(E_ACCESS_2)
			}
			m = int(zword(q.num, 0) & 7)
		case V_STR:
			s = vals[1].vStr().text()
			for _, ch := range []byte(s) {
				switch ch {
				case 'r':
					m |= 4
				case 'w':
					m |= 2
				case 'x':
					m |= 1
				default:
					return errorValue(E_ACCESS_2)
				}
			}
		case V_NULL:
		default:
			return errorValue(E_ACCESS_2)
		}
	}
	if err := syscall.Access(fname, uint32(m)); err != nil {
		return errorValue(errnoOf(err))
	}
	return result
}

func fPutenv(count int, vals []*Value) Value {
	var result Value
	var putenvStr string
	result.vType = V_NUM
	result.vSubtype = V_NOSUBTYPE
	if count == 2 {
		if vals[0].vType != V_STR || vals[1].vType != V_STR {
			mathError("Non-string argument for putenv")
		}
		putenvStr = vals[0].vStr().text() + "=" + vals[1].vStr().text()
	} else {
		if vals[0].vType != V_STR {
			mathError("Non-string argument for putenv")
		}
		if !strings.Contains(vals[0].vStr().text(), "=") {
			mathError("putenv single arg string missing =")
		}
		putenvStr = vals[0].vStr().text()
	}
	result.setNum(itoq(mallocedPutenv(putenvStr)))
	return result
}

func fStrpos(haystack *Value, needle *Value) Value {
	var result Value
	var cindex int
	result.vType = V_NUM
	result.vSubtype = V_NOSUBTYPE
	if haystack.vType != V_STR || needle.vType != V_STR {
		mathError("Non-string argument for index")
	}
	cindex = strings.Index(haystack.vStr().text(), needle.vStr().text()) + 1
	result.setNum(itoq(cindex))
	return result
}

func fSystem(vp *Value) Value {
	var result Value
	result.vType = V_NUM
	result.vSubtype = V_NOSUBTYPE
	if vp.vType != V_STR {
		mathError("Non-string argument for system")
	}
	if !allowExec {
		mathError("execution disallowed by -m")
	}
	if conf.calcDebug&CALCDBG_SYSTEM != 0 {
		printf("%s\n", vp.vStr().text())
	}
	result.setNum(itoq(system(vp.vStr().text())))
	return result
}

func fSleep(count int, vals []*Value) Value {
	var time int
	var res Value
	res.vType = V_NULL
	res.vSubtype = V_NOSUBTYPE
	if count > 0 {
		if vals[0].vType != V_NUM || qisneg(vals[0].vNum()) {
			return errorValue(E_SLEEP)
		}
		if qisint(vals[0].vNum()) {
			if zge31b(vals[0].vNum().num) {
				return errorValue(E_SLEEP)
			}
			time = csleep(ztoi(vals[0].vNum().num))
		} else {
			q1 := qscale(vals[0].vNum(), 20)
			q2 := qint(q1)
			if zge31b(q2.num) {
				return errorValue(E_SLEEP)
			}
			usleep(ztoi(q2.num))
			return res
		}
	} else {
		time = csleep(1)
	}
	if time != 0 {
		res.vType = V_NUM
		res.setNum(itoq(time))
	}
	return res
}

// fBase: set the default output base/mode
func fBase(count int, vals []*Number) *Number {
	oldbase := 0
	if count != 1 {
		return baseValue(conf.outmode, conf.outmode)
	}
	if qisfrac(vals[0]) {
		return baseValue(mathSetmode(MODE_FRAC), conf.outmode)
	}
	if zhalves(vals[0].num) > (64 / 32) {
		return baseValue(mathSetmode(MODE_EXP), conf.outmode)
	}
	base := qtoi(vals[0])
	switch base {
	case -10:
		oldbase = mathSetmode(MODE_INT)
	case 2:
		oldbase = mathSetmode(MODE_BINARY)
	case 8:
		oldbase = mathSetmode(MODE_OCTAL)
	case 10:
		oldbase = mathSetmode(MODE_REAL)
	case 16:
		oldbase = mathSetmode(MODE_HEX)
	case 1000:
		oldbase = mathSetmode(MODE_ENG)
	default:
		mathError("Unsupported base")
	}
	return baseValue(oldbase, conf.outmode)
}

// fBase2: set the default secondary output base/mode
func fBase2(count int, vals []*Number) *Number {
	oldbase := 0
	if count != 1 {
		return baseValue(conf.outmode2, conf.outmode2)
	}
	if qisfrac(vals[0]) {
		return baseValue(mathSetmode2(MODE_FRAC), conf.outmode2)
	}
	if zhalves(vals[0].num) > (64 / 32) {
		return baseValue(mathSetmode2(MODE_EXP), conf.outmode2)
	}
	base := qtoi(vals[0])
	switch base {
	case 0:
		oldbase = mathSetmode2(MODE2_OFF)
	case -10:
		oldbase = mathSetmode2(MODE_INT)
	case 2:
		oldbase = mathSetmode2(MODE_BINARY)
	case 8:
		oldbase = mathSetmode2(MODE_OCTAL)
	case 10:
		oldbase = mathSetmode2(MODE_REAL)
	case 16:
		oldbase = mathSetmode2(MODE_HEX)
	case 1000:
		oldbase = mathSetmode2(MODE_ENG)
	default:
		mathError("Unsupported base")
	}
	return baseValue(oldbase, conf.outmode2)
}

// baseValue: return a numerical 'value' of the mode/base
func baseValue(mode int, defval int) *Number {
	var result *Number
	switch mode {
	case MODE_DEFAULT:
		switch defval {
		case MODE_DEFAULT:
			result = itoq(10)
		case MODE_FRAC:
			result = qalloc()
			result.den = itoz(3)
		case MODE_INT:
			result = itoq(-10)
		case MODE_REAL:
			result = itoq(10)
		case MODE_EXP:
			result = qalloc()
			result.num = ztenpow(20)
		case MODE_ENG:
			result = itoq(1000)
		case MODE_HEX:
			result = itoq(16)
		case MODE_OCTAL:
			result = itoq(8)
		case MODE_BINARY:
			result = itoq(2)
		case MODE2_OFF:
			result = itoq(0)
		default:
			result = itoq(0)
		}
	case MODE_FRAC:
		result = qalloc()
		result.den = itoz(3)
	case MODE_INT:
		result = itoq(-10)
	case MODE_REAL:
		result = itoq(10)
	case MODE_EXP:
		result = qalloc()
		result.num = ztenpow(20)
	case MODE_ENG:
		result = itoq(1000)
	case MODE_HEX:
		result = itoq(16)
	case MODE_OCTAL:
		result = itoq(8)
	case MODE_BINARY:
		result = itoq(2)
	case MODE2_OFF:
		result = itoq(0)
	default:
		result = itoq(0)
	}
	return result
}

func fCustom(count int, vals []*Value) Value {
	var result Value
	result.vType = V_NULL
	result.vSubtype = V_NOSUBTYPE
	if !allowCustom {
		eprintf("%sCalc must be run with a -C argument to use custom function\n", tern(conf.tabOk, "\t", ""))
		return errorValue(E_CUSTOM_ERROR)
	}
	if count <= 0 {
		showcustom()
	} else {
		if vals[0].vType != V_STR {
			mathError("custom: 1st arg not a string name")
		}
		result = custom(vals[0].vStr().text(), count-1, vals[1:])
	}
	return result
}

func fBlk(count int, vals []*Value) Value {
	var result Value
	var id int
	var vp *Value = nil
	result.vType = V_BLOCK
	result.vSubtype = V_NOSUBTYPE
	typ := V_NULL
	if count > 0 {
		vp = vals[0]
		typ = vp.vType
		if typ == V_STR || typ == V_NBLOCK || typ == V_BLOCK {
			vals = vals[1:]
			count--
		}
	}
	ln := -1
	chunk := -1
	if count > 0 && vals[0].vType != V_NULL {
		if vals[0].vType != V_NUM || qisfrac(vals[0].vNum()) {
			return errorValue(E_BLK_1)
		}
		if qisneg(vals[0].vNum()) || zge31b(vals[0].vNum().num) {
			return errorValue(E_BLK_2)
		}
		ln = qtoi(vals[0].vNum())
	}
	if count > 1 && vals[1].vType != V_NULL {
		if vals[1].vType != V_NUM || qisfrac(vals[1].vNum()) {
			return errorValue(E_BLK_3)
		}
		if qisneg(vals[1].vNum()) || zge31b(vals[1].vNum().num) {
			return errorValue(E_BLK_4)
		}
		chunk = qtoi(vals[1].vNum())
	}
	if typ == V_STR {
		result.vType = V_NBLOCK
		id = findnblockid(vp.vStr().text())
		if id < 0 {
			result.setNblock(createnblock(vp.vStr().text(), ln, chunk))
			return result
		}
		result.setNblock(reallocnblock(id, ln, chunk))
		return result
	}
	if typ == V_NBLOCK {
		result.vType = V_NBLOCK
		id = vp.vNblock().id
		result.setNblock(reallocnblock(id, ln, chunk))
		return result
	}
	if typ == V_BLOCK {
		result.vType = V_BLOCK
		result.setBlock(copyrealloc(vp.vBlock(), ln, chunk))
		return result
	}
	result.setBlock(blkalloc(ln, chunk))
	return result
}

func fBlkfree(vp *Value) Value {
	var result Value
	result.vType = V_NULL
	result.vSubtype = V_NOSUBTYPE
	id := 0
	switch vp.vType {
	case V_NBLOCK:
		id = vp.vNblock().id
	case V_STR:
		id = findnblockid(vp.vStr().text())
		if id < 0 {
			return errorValue(E_BLKFREE_1)
		}
	case V_NUM:
		if qisfrac(vp.vNum()) || qisneg(vp.vNum()) {
			return errorValue(E_BLKFREE_2)
		}
		if zge31b(vp.vNum().num) {
			return errorValue(E_BLKFREE_3)
		}
		id = qtoi(vp.vNum())
	default:
		return errorValue(E_BLKFREE_4)
	}
	id = removenblock(id)
	if id != 0 {
		return errorValue(id)
	}
	return result
}

func fBlocks(count int, vals []*Value) Value {
	var result Value
	result.vSubtype = V_NOSUBTYPE
	if count == 0 {
		result.vType = V_NUM
		result.setNum(itoq(countnblocks()))
		return result
	}
	if vals[0].vType != V_NUM || qisfrac(vals[0].vNum()) {
		return errorValue(E_BLOCKS_1)
	}
	id := qtoi(vals[0].vNum())
	nblk := findnblock(id)
	if nblk == nil {
		return errorValue(E_BLOCKS_2)
	} else {
		result.vType = V_NBLOCK
		result.setNblock(nblk)
	}
	return result
}

func fFree(count int, vals []*Value) Value {
	var result Value
	result.vSubtype = V_NOSUBTYPE
	result.vType = V_NULL
	for postDec(&count) > 0 {
		val := takeNext(&vals)
		if val.vType == V_ADDR {
			if val.vAddr().vType == V_NUM {
				markFreed(val.vAddr().vNum())
			}
			freevalue(val.vAddr())
		}
	}
	return result
}

func fFreeglobals() Value {
	var result Value
	result.vType = V_NULL
	result.vSubtype = V_NOSUBTYPE
	freeglobals()
	return result
}

func fFreeredc() Value {
	var result Value
	result.vType = V_NULL
	result.vSubtype = V_NOSUBTYPE
	freeredcdata()
	return result
}

func fFreestatics() Value {
	var result Value
	result.vType = V_NULL
	result.vSubtype = V_NOSUBTYPE
	freestatics()
	return result
}

// fCopy: copy consecutive items between values
//
//	copy(src, dst [, ssi [, num [, dsi]]])
//
// Copy 'num' consecutive items from 'src' with index 'ssi' to
// 'dest', starting at position with index 'dsi'.
func fCopy(count int, vals []*Value) Value {
	var result Value
	ssi := 0
	num := -1
	dsi := -1
	result.vType = V_NULL
	result.vSubtype = V_NOSUBTYPE
	switch count {
	case 5:
		if vals[4].vType != V_NULL {
			if vals[4].vType != V_NUM || qisfrac(vals[4].vNum()) || qisneg(vals[4].vNum()) {
				return errorValue(E_COPY_06)
			}
			if zge31b(vals[4].vNum().num) {
				return errorValue(E_COPY_07)
			}
			dsi = qtoi(vals[4].vNum())
		}
		fallthrough
	case 4:
		if vals[3].vType != V_NULL {
			if vals[3].vType != V_NUM || qisfrac(vals[3].vNum()) || qisneg(vals[3].vNum()) {
				return errorValue(E_COPY_01)
			}
			if zge31b(vals[3].vNum().num) {
				return errorValue(E_COPY_02)
			}
			num = qtoi(vals[3].vNum())
		}
		fallthrough
	case 3:
		if vals[2].vType != V_NULL {
			if vals[2].vType != V_NUM || qisfrac(vals[2].vNum()) || qisneg(vals[2].vNum()) {
				return errorValue(E_COPY_04)
			}
			if zge31b(vals[2].vNum().num) {
				return errorValue(E_COPY_05)
			}
			ssi = qtoi(vals[2].vNum())
		}
	}
	errtype := copystod(vals[0], ssi, num, vals[1], dsi)
	if errtype > 0 {
		return errorValue(errtype)
	}
	return result
}

// fBlkcpy: copy consecutive items between values
//
//	copy(dst, src [, num [, dsi [, ssi]]])
//
// Copy 'num' consecutive items from 'src' with index 'ssi' to
// 'dest', starting at position with index 'dsi'.
func fBlkcpy(count int, vals []*Value) Value {
	args := make([]*Value, 5)
	var nullValue Value
	nullValue.vSubtype = V_NOSUBTYPE
	args[0] = vals[1]
	args[1] = vals[0]
	nullValue.vType = V_NULL
	args[2] = &nullValue
	args[3] = &nullValue
	args[4] = &nullValue
	switch count {
	case 5:
		args[2] = vals[4]
		args[4] = vals[3]
		args[3] = vals[2]
	case 4:
		count = 5
		args[4] = vals[3]
		args[3] = vals[2]
	case 3:
		count = 4
		args[3] = vals[2]
	}
	return fCopy(count, args)
}

func fSha1(count int, vals []*Value) Value {
	var result Value
	var state *Hash
	var i int
	result.vSubtype = V_NOSUBTYPE
	if count == 0 {
		result.vType = V_HASH
		result.setHash(hashInit(SHA1_HASH_TYPE, nil))
	} else if count == 1 && vals[0].vType == V_HASH && vals[0].vHash().hashtype == SHA1_HASH_TYPE {
		state = hashCopy(vals[0].vHash())
		result.vType = V_NUM
		result.setNum(qalloc())
		result.vNum().num = hashFinal(state)
	} else {
		if vals[0].vType == V_HASH && vals[0].vHash().hashtype == SHA1_HASH_TYPE {
			state = hashCopy(vals[0].vHash())
			i = 1
		} else {
			state = hashInit(SHA1_HASH_TYPE, nil)
			i = 0
		}
		for {
			state = hashValue(SHA1_HASH_TYPE, vals[i], state)
			if !(preInc(&i) < count) {
				break
			}
		}
		result.vType = V_HASH
		result.setHash(state)
	}
	return result
}

func fArgv(count int, vals []*Value) Value {
	var result Value
	result.vSubtype = V_NOSUBTYPE
	if count == 0 {
		result.vType = V_NUM
		result.setNum(itoq(len(argvValue) + 1))
	} else {
		if vals[0].vType != V_NUM || qisfrac(vals[0].vNum()) || qisneg(vals[0].vNum()) || zge31b(vals[0].vNum().num) {
			mathError("argv argument must be a integer [0,2^31)")
		}
		arg := qtoi(vals[0].vNum())
		if arg == 0 {
			if scriptName == "" {
				result.vType = V_NULL
			} else {
				result.vType = V_STR
				result.setStr(makenewstring(scriptName))
			}
		} else if arg < len(argvValue)+1 {
			result.vType = V_STR
			result.setStr(makestring(argvValue[arg-1]))
		} else {
			result.vType = V_NULL
		}
	}
	return result
}

func fVersion() Value {
	var result Value
	result.vType = V_STR
	result.vSubtype = V_NOSUBTYPE
	result.setStr(makestring(version()))
	return result
}

// fVersin: versed trigonometric sine
func fVersin(count int, vals []*Value) Value {
	var result Value
	var c *Complex
	result.vSubtype = V_NOSUBTYPE
	eps := conf.epsilon
	if count == 2 {
		if !verifyEps(vals[1]) {
			return errorValue(E_VERSIN_1)
		}
		eps = vals[1].vNum()
	}
	switch vals[0].vType {
	case V_NUM:
		result.setNum(qversin(vals[0].vNum(), eps))
		result.vType = V_NUM
	case V_COM:
		c = cVersin(vals[0].vCom(), eps)
		if c == nil {
			return errorValue(E_VERSIN_3)
		}
		result.setCom(c)
		result.vType = V_COM
		if cisreal(c) {
			result.setNum(cToQ(c, true))
			result.vType = V_NUM
		}
	default:
		return errorValue(E_VERSIN_2)
	}
	return result
}

// fAversin: inverse versed trigonometric sine
func fAversin(count int, vals []*Value) Value {
	var result Value
	result.vSubtype = V_NOSUBTYPE
	eps := conf.epsilon
	if count == 2 {
		if !verifyEps(vals[1]) {
			return errorValue(E_AVERSIN_1)
		}
		eps = vals[1].vNum()
	}
	if vals[0].vType == V_NUM {
		result.setNum(qaversinOrNULL(vals[0].vNum(), eps))
		if result.vNum() != nil {
			result.vType = V_NUM
		} else {
			vals[0].setCom(qqtoc(vals[0].vNum(), qzero))
			vals[0].vType = V_COM
		}
	}
	if vals[0].vType == V_COM {
		c := cAversin(vals[0].vCom(), eps)
		if c == nil {
			return errorValue(E_AVERSIN_3)
		}
		result.setCom(c)
		result.vType = V_COM
		if cisreal(c) {
			result.setNum(cToQ(c, true))
			result.vType = V_NUM
		}
	}
	if vals[0].vType != V_NUM && vals[0].vType != V_COM {
		return errorValue(E_AVERSIN_2)
	}
	return result
}

// fCoversin: coversed trigonometric sine
func fCoversin(count int, vals []*Value) Value {
	var result Value
	var c *Complex
	result.vSubtype = V_NOSUBTYPE
	eps := conf.epsilon
	if count == 2 {
		if !verifyEps(vals[1]) {
			return errorValue(E_COVERSIN_1)
		}
		eps = vals[1].vNum()
	}
	switch vals[0].vType {
	case V_NUM:
		result.setNum(qcoversin(vals[0].vNum(), eps))
		result.vType = V_NUM
	case V_COM:
		c = cCoversin(vals[0].vCom(), eps)
		if c == nil {
			return errorValue(E_COVERSIN_3)
		}
		result.setCom(c)
		result.vType = V_COM
		if cisreal(c) {
			result.setNum(cToQ(c, true))
			result.vType = V_NUM
		}
	default:
		return errorValue(E_COVERSIN_2)
	}
	return result
}

// fAcoversin: inverse coversed trigonometric sine
func fAcoversin(count int, vals []*Value) Value {
	var result Value
	result.vSubtype = V_NOSUBTYPE
	eps := conf.epsilon
	if count == 2 {
		if !verifyEps(vals[1]) {
			return errorValue(E_ACOVERSIN_1)
		}
		eps = vals[1].vNum()
	}
	if vals[0].vType == V_NUM {
		result.setNum(qacoversinOrNULL(vals[0].vNum(), eps))
		if result.vNum() != nil {
			result.vType = V_NUM
		} else {
			vals[0].setCom(qqtoc(vals[0].vNum(), qzero))
			vals[0].vType = V_COM
		}
	}
	if vals[0].vType == V_COM {
		c := cAcoversin(vals[0].vCom(), eps)
		if c == nil {
			return errorValue(E_ACOVERSIN_3)
		}
		result.setCom(c)
		result.vType = V_COM
		if cisreal(c) {
			result.setNum(cToQ(c, true))
			result.vType = V_NUM
		}
	}
	if vals[0].vType != V_NUM && vals[0].vType != V_COM {
		return errorValue(E_ACOVERSIN_2)
	}
	return result
}

// fVercos: versed trigonometric cosine
func fVercos(count int, vals []*Value) Value {
	var result Value
	var c *Complex
	result.vSubtype = V_NOSUBTYPE
	eps := conf.epsilon
	if count == 2 {
		if !verifyEps(vals[1]) {
			return errorValue(E_VERCOS_1)
		}
		eps = vals[1].vNum()
	}
	switch vals[0].vType {
	case V_NUM:
		result.setNum(qvercos(vals[0].vNum(), eps))
		result.vType = V_NUM
	case V_COM:
		c = cVercos(vals[0].vCom(), eps)
		if c == nil {
			return errorValue(E_VERCOS_3)
		}
		result.setCom(c)
		result.vType = V_COM
		if cisreal(c) {
			result.setNum(cToQ(c, true))
			result.vType = V_NUM
		}
	default:
		return errorValue(E_VERCOS_2)
	}
	return result
}

// fAvercos: inverse versed trigonometric cosine
func fAvercos(count int, vals []*Value) Value {
	var result Value
	result.vSubtype = V_NOSUBTYPE
	eps := conf.epsilon
	if count == 2 {
		if !verifyEps(vals[1]) {
			return errorValue(E_AVERCOS_1)
		}
		eps = vals[1].vNum()
	}
	if vals[0].vType == V_NUM {
		result.setNum(qavercosOrNULL(vals[0].vNum(), eps))
		if result.vNum() != nil {
			result.vType = V_NUM
		} else {
			vals[0].setCom(qqtoc(vals[0].vNum(), qzero))
			vals[0].vType = V_COM
		}
	}
	if vals[0].vType == V_COM {
		c := cAvercos(vals[0].vCom(), eps)
		if c == nil {
			return errorValue(E_AVERCOS_3)
		}
		result.setCom(c)
		result.vType = V_COM
		if cisreal(c) {
			result.setNum(cToQ(c, true))
			result.vType = V_NUM
		}
	}
	if vals[0].vType != V_NUM && vals[0].vType != V_COM {
		return errorValue(E_AVERCOS_2)
	}
	return result
}

// fCovercos: coversed trigonometric cosine
func fCovercos(count int, vals []*Value) Value {
	var result Value
	var c *Complex
	result.vSubtype = V_NOSUBTYPE
	eps := conf.epsilon
	if count == 2 {
		if !verifyEps(vals[1]) {
			return errorValue(E_COVERCOS_1)
		}
		eps = vals[1].vNum()
	}
	switch vals[0].vType {
	case V_NUM:
		result.setNum(qcovercos(vals[0].vNum(), eps))
		result.vType = V_NUM
	case V_COM:
		c = cCovercos(vals[0].vCom(), eps)
		if c == nil {
			return errorValue(E_COVERCOS_3)
		}
		result.setCom(c)
		result.vType = V_COM
		if cisreal(c) {
			result.setNum(cToQ(c, true))
			result.vType = V_NUM
		}
	default:
		return errorValue(E_COVERCOS_2)
	}
	return result
}

// fAcovercos: inverse coversed trigonometric cosine
func fAcovercos(count int, vals []*Value) Value {
	var result Value
	result.vSubtype = V_NOSUBTYPE
	eps := conf.epsilon
	if count == 2 {
		if !verifyEps(vals[1]) {
			return errorValue(E_ACOVERCOS_1)
		}
		eps = vals[1].vNum()
	}
	if vals[0].vType == V_NUM {
		result.setNum(qacovercosOrNULL(vals[0].vNum(), eps))
		if result.vNum() != nil {
			result.vType = V_NUM
		} else {
			vals[0].setCom(qqtoc(vals[0].vNum(), qzero))
			vals[0].vType = V_COM
		}
	}
	if vals[0].vType == V_COM {
		c := cAcovercos(vals[0].vCom(), eps)
		if c == nil {
			return errorValue(E_ACOVERCOS_3)
		}
		result.setCom(c)
		result.vType = V_COM
		if cisreal(c) {
			result.setNum(cToQ(c, true))
			result.vType = V_NUM
		}
	}
	if vals[0].vType != V_NUM && vals[0].vType != V_COM {
		return errorValue(E_ACOVERCOS_2)
	}
	return result
}

// fHaversin: half versed trigonometric sine
func fHaversin(count int, vals []*Value) Value {
	var result Value
	var c *Complex
	result.vSubtype = V_NOSUBTYPE
	eps := conf.epsilon
	if count == 2 {
		if !verifyEps(vals[1]) {
			return errorValue(E_HAVERSIN_1)
		}
		eps = vals[1].vNum()
	}
	switch vals[0].vType {
	case V_NUM:
		result.setNum(qhaversin(vals[0].vNum(), eps))
		result.vType = V_NUM
	case V_COM:
		c = cHaversin(vals[0].vCom(), eps)
		if c == nil {
			return errorValue(E_HAVERSIN_3)
		}
		result.setCom(c)
		result.vType = V_COM
		if cisreal(c) {
			result.setNum(cToQ(c, true))
			result.vType = V_NUM
		}
	default:
		return errorValue(E_HAVERSIN_2)
	}
	return result
}

// fAhaversin: inverse half versed trigonometric sine
func fAhaversin(count int, vals []*Value) Value {
	var result Value
	result.vSubtype = V_NOSUBTYPE
	eps := conf.epsilon
	if count == 2 {
		if !verifyEps(vals[1]) {
			return errorValue(E_AHAVERSIN_1)
		}
		eps = vals[1].vNum()
	}
	if vals[0].vType == V_NUM {
		result.setNum(qahaversinOrNULL(vals[0].vNum(), eps))
		if result.vNum() != nil {
			result.vType = V_NUM
		} else {
			vals[0].setCom(qqtoc(vals[0].vNum(), qzero))
			vals[0].vType = V_COM
		}
	}
	if vals[0].vType == V_COM {
		c := cAhaversin(vals[0].vCom(), eps)
		if c == nil {
			return errorValue(E_AHAVERSIN_3)
		}
		result.setCom(c)
		result.vType = V_COM
		if cisreal(c) {
			result.setNum(cToQ(c, true))
			result.vType = V_NUM
		}
	}
	if vals[0].vType != V_NUM && vals[0].vType != V_COM {
		return errorValue(E_AHAVERSIN_2)
	}
	return result
}

// fHacoversin: half coversed trigonometric sine
func fHacoversin(count int, vals []*Value) Value {
	var result Value
	var c *Complex
	result.vSubtype = V_NOSUBTYPE
	eps := conf.epsilon
	if count == 2 {
		if !verifyEps(vals[1]) {
			return errorValue(E_HACOVERSIN_1)
		}
		eps = vals[1].vNum()
	}
	switch vals[0].vType {
	case V_NUM:
		result.setNum(qhacoversin(vals[0].vNum(), eps))
		result.vType = V_NUM
	case V_COM:
		c = cHacoversin(vals[0].vCom(), eps)
		if c == nil {
			return errorValue(E_HACOVERSIN_3)
		}
		result.setCom(c)
		result.vType = V_COM
		if cisreal(c) {
			result.setNum(cToQ(c, true))
			result.vType = V_NUM
		}
	default:
		return errorValue(E_HACOVERSIN_2)
	}
	return result
}

// fAhacoversin: inverse half coversed trigonometric sine
func fAhacoversin(count int, vals []*Value) Value {
	var result Value
	result.vSubtype = V_NOSUBTYPE
	eps := conf.epsilon
	if count == 2 {
		if !verifyEps(vals[1]) {
			return errorValue(E_AHACOVERSIN_1)
		}
		eps = vals[1].vNum()
	}
	if vals[0].vType == V_NUM {
		result.setNum(qahacoversinOrNULL(vals[0].vNum(), eps))
		if result.vNum() != nil {
			result.vType = V_NUM
		} else {
			vals[0].setCom(qqtoc(vals[0].vNum(), qzero))
			vals[0].vType = V_COM
		}
	}
	if vals[0].vType == V_COM {
		c := cAhacoversin(vals[0].vCom(), eps)
		if c == nil {
			return errorValue(E_AHACOVERSIN_3)
		}
		result.setCom(c)
		result.vType = V_COM
		if cisreal(c) {
			result.setNum(cToQ(c, true))
			result.vType = V_NUM
		}
	}
	if vals[0].vType != V_NUM && vals[0].vType != V_COM {
		return errorValue(E_AHACOVERSIN_2)
	}
	return result
}

// fHavercos: half versed trigonometric cosine
func fHavercos(count int, vals []*Value) Value {
	var result Value
	var c *Complex
	result.vSubtype = V_NOSUBTYPE
	eps := conf.epsilon
	if count == 2 {
		if !verifyEps(vals[1]) {
			return errorValue(E_HAVERCOS_1)
		}
		eps = vals[1].vNum()
	}
	switch vals[0].vType {
	case V_NUM:
		result.setNum(qhavercos(vals[0].vNum(), eps))
		result.vType = V_NUM
	case V_COM:
		c = cHavercos(vals[0].vCom(), eps)
		if c == nil {
			return errorValue(E_HAVERCOS_3)
		}
		result.setCom(c)
		result.vType = V_COM
		if cisreal(c) {
			result.setNum(cToQ(c, true))
			result.vType = V_NUM
		}
	default:
		return errorValue(E_HAVERCOS_2)
	}
	return result
}

// fAhavercos: inverse half versed trigonometric cosine
func fAhavercos(count int, vals []*Value) Value {
	var result Value
	result.vSubtype = V_NOSUBTYPE
	eps := conf.epsilon
	if count == 2 {
		if !verifyEps(vals[1]) {
			return errorValue(E_AHAVERCOS_1)
		}
		eps = vals[1].vNum()
	}
	if vals[0].vType == V_NUM {
		result.setNum(qahavercosOrNULL(vals[0].vNum(), eps))
		if result.vNum() != nil {
			result.vType = V_NUM
		} else {
			vals[0].setCom(qqtoc(vals[0].vNum(), qzero))
			vals[0].vType = V_COM
		}
	}
	if vals[0].vType == V_COM {
		c := cAhavercos(vals[0].vCom(), eps)
		if c == nil {
			return errorValue(E_AHAVERCOS_3)
		}
		result.setCom(c)
		result.vType = V_COM
		if cisreal(c) {
			result.setNum(cToQ(c, true))
			result.vType = V_NUM
		}
	}
	if vals[0].vType != V_NUM && vals[0].vType != V_COM {
		return errorValue(E_AHAVERCOS_2)
	}
	return result
}

// fHacovercos: half coversed trigonometric cosine
func fHacovercos(count int, vals []*Value) Value {
	var result Value
	var c *Complex
	result.vSubtype = V_NOSUBTYPE
	eps := conf.epsilon
	if count == 2 {
		if !verifyEps(vals[1]) {
			return errorValue(E_HACOVERCOS_1)
		}
		eps = vals[1].vNum()
	}
	switch vals[0].vType {
	case V_NUM:
		result.setNum(qhacovercos(vals[0].vNum(), eps))
		result.vType = V_NUM
	case V_COM:
		c = cHacovercos(vals[0].vCom(), eps)
		if c == nil {
			return errorValue(E_HACOVERCOS_3)
		}
		result.setCom(c)
		result.vType = V_COM
		if cisreal(c) {
			result.setNum(cToQ(c, true))
			result.vType = V_NUM
		}
	default:
		return errorValue(E_HACOVERCOS_2)
	}
	return result
}

// fAhacovercos: inverse half coversed trigonometric cosine
func fAhacovercos(count int, vals []*Value) Value {
	var result Value
	result.vSubtype = V_NOSUBTYPE
	eps := conf.epsilon
	if count == 2 {
		if !verifyEps(vals[1]) {
			return errorValue(E_AHACOVERCOS_1)
		}
		eps = vals[1].vNum()
	}
	if vals[0].vType == V_NUM {
		result.setNum(qahacovercosOrNULL(vals[0].vNum(), eps))
		if result.vNum() != nil {
			result.vType = V_NUM
		} else {
			vals[0].setCom(qqtoc(vals[0].vNum(), qzero))
			vals[0].vType = V_COM
		}
	}
	if vals[0].vType == V_COM {
		c := cAhacovercos(vals[0].vCom(), eps)
		if c == nil {
			return errorValue(E_AHACOVERCOS_3)
		}
		result.setCom(c)
		result.vType = V_COM
		if cisreal(c) {
			result.setNum(cToQ(c, true))
			result.vType = V_NUM
		}
	}
	if vals[0].vType != V_NUM && vals[0].vType != V_COM {
		return errorValue(E_AHACOVERCOS_2)
	}
	return result
}

// fExsec: exterior trigonometric secant
func fExsec(count int, vals []*Value) Value {
	var result Value
	var c *Complex
	result.vSubtype = V_NOSUBTYPE
	err := conf.epsilon
	if count == 2 {
		if !verifyEps(vals[1]) {
			return errorValue(E_EXSEC_1)
		}
		err = vals[1].vNum()
	}
	switch vals[0].vType {
	case V_NUM:
		result.setNum(qexsec(vals[0].vNum(), err))
		result.vType = V_NUM
	case V_COM:
		c = cExsec(vals[0].vCom(), err)
		if c == nil {
			return errorValue(E_EXSEC_3)
		}
		result.setCom(c)
		result.vType = V_COM
		if cisreal(c) {
			result.setNum(cToQ(c, true))
			result.vType = V_NUM
		}
	default:
		return errorValue(E_EXSEC_2)
	}
	return result
}

// fAexsec: inverse exterior trigonometric secant
func fAexsec(count int, vals []*Value) Value {
	var result Value
	result.vSubtype = V_NOSUBTYPE
	eps := conf.epsilon
	if count == 2 {
		if !verifyEps(vals[1]) {
			return errorValue(E_AEXSEC_1)
		}
		eps = vals[1].vNum()
	}
	if vals[0].vType == V_NUM {
		if qisnegone(vals[0].vNum()) {
			return errorValue(E_AEXSEC_3)
		}
		result.setNum(qaexsecOrNULL(vals[0].vNum(), eps))
		if result.vNum() != nil {
			result.vType = V_NUM
		} else {
			vals[0].setCom(qqtoc(vals[0].vNum(), qzero))
			vals[0].vType = V_COM
		}
	}
	if vals[0].vType == V_COM {
		c := cAexsec(vals[0].vCom(), eps)
		if c == nil {
			return errorValue(E_AEXSEC_3)
		}
		result.setCom(c)
		result.vType = V_COM
		if cisreal(c) {
			result.setNum(cToQ(c, true))
			result.vType = V_NUM
		}
	}
	if vals[0].vType != V_NUM && vals[0].vType != V_COM {
		return errorValue(E_AEXSEC_2)
	}
	return result
}

// fExcsc: exterior trigonometric cosecant
func fExcsc(count int, vals []*Value) Value {
	var result Value
	var c *Complex
	result.vSubtype = V_NOSUBTYPE
	err := conf.epsilon
	if count == 2 {
		if !verifyEps(vals[1]) {
			return errorValue(E_EXCSC_1)
		}
		err = vals[1].vNum()
	}
	switch vals[0].vType {
	case V_NUM:
		if qiszero(vals[0].vNum()) {
			return errorValue(E_EXCSC_3)
		}
		result.setNum(qexcsc(vals[0].vNum(), err))
		result.vType = V_NUM
	case V_COM:
		if ciszero(vals[0].vCom()) {
			return errorValue(E_EXCSC_3)
		}
		c = cExcsc(vals[0].vCom(), err)
		if c == nil {
			return errorValue(E_EXCSC_4)
		}
		result.setCom(c)
		result.vType = V_COM
		if cisreal(c) {
			result.setNum(cToQ(c, true))
			result.vType = V_NUM
		}
	default:
		return errorValue(E_EXCSC_2)
	}
	return result
}

// fAexcsc: exterior trigonometric cosecant
func fAexcsc(count int, vals []*Value) Value {
	var result Value
	result.vSubtype = V_NOSUBTYPE
	eps := conf.epsilon
	if count == 2 {
		if !verifyEps(vals[1]) {
			return errorValue(E_AEXCSC_1)
		}
		eps = vals[1].vNum()
	}
	if vals[0].vType == V_NUM {
		if qisnegone(vals[0].vNum()) {
			return errorValue(E_AEXCSC_3)
		}
		result.setNum(qaexcscOrNULL(vals[0].vNum(), eps))
		if result.vNum() != nil {
			result.vType = V_NUM
		} else {
			vals[0].setCom(qqtoc(vals[0].vNum(), qzero))
			vals[0].vType = V_COM
		}
	}
	if vals[0].vType == V_COM {
		c := cAexcsc(vals[0].vCom(), eps)
		if c == nil {
			return errorValue(E_AEXCSC_3)
		}
		result.setCom(c)
		result.vType = V_COM
		if cisreal(c) {
			result.setNum(cToQ(c, true))
			result.vType = V_NUM
		}
	}
	if vals[0].vType != V_NUM && vals[0].vType != V_COM {
		return errorValue(E_AEXCSC_2)
	}
	return result
}

// fCrd: trigonometric chord of a unit circle
func fCrd(count int, vals []*Value) Value {
	var result Value
	var c *Complex
	result.vSubtype = V_NOSUBTYPE
	err := conf.epsilon
	if count == 2 {
		if !verifyEps(vals[1]) {
			return errorValue(E_CRD_1)
		}
		err = vals[1].vNum()
	}
	switch vals[0].vType {
	case V_NUM:
		result.setNum(qcrd(vals[0].vNum(), err))
		result.vType = V_NUM
	case V_COM:
		c = cCrd(vals[0].vCom(), err)
		if c == nil {
			return errorValue(E_CRD_3)
		}
		result.setCom(c)
		result.vType = V_COM
		if cisreal(c) {
			result.setNum(cToQ(c, true))
			result.vType = V_NUM
		}
	default:
		return errorValue(E_CRD_2)
	}
	return result
}

// fAcrd: inverse trigonometric chord of a unit circle
func fAcrd(count int, vals []*Value) Value {
	var result Value
	result.vSubtype = V_NOSUBTYPE
	eps := conf.epsilon
	if count == 2 {
		if !verifyEps(vals[1]) {
			return errorValue(E_ACRD_1)
		}
		eps = vals[1].vNum()
	}
	if vals[0].vType == V_NUM {
		result.setNum(qacrdOrNULL(vals[0].vNum(), eps))
		if result.vNum() != nil {
			result.vType = V_NUM
		} else {
			vals[0].setCom(qqtoc(vals[0].vNum(), qzero))
			vals[0].vType = V_COM
		}
	}
	if vals[0].vType == V_COM {
		c := cAcrd(vals[0].vCom(), eps)
		if c == nil {
			return errorValue(E_ACRD_3)
		}
		result.setCom(c)
		result.vType = V_COM
		if cisreal(c) {
			result.setNum(cToQ(c, true))
			result.vType = V_NUM
		}
	}
	if vals[0].vType != V_NUM && vals[0].vType != V_COM {
		return errorValue(E_ACRD_2)
	}
	return result
}

// fCas: trigonometric chord of a unit circle
func fCas(count int, vals []*Value) Value {
	var result Value
	var c *Complex
	result.vSubtype = V_NOSUBTYPE
	err := conf.epsilon
	if count == 2 {
		if !verifyEps(vals[1]) {
			return errorValue(E_CAS_1)
		}
		err = vals[1].vNum()
	}
	switch vals[0].vType {
	case V_NUM:
		result.setNum(qcas(vals[0].vNum(), err))
		result.vType = V_NUM
	case V_COM:
		c = cCas(vals[0].vCom(), err)
		if c == nil {
			return errorValue(E_CAS_3)
		}
		result.setCom(c)
		result.vType = V_COM
		if cisreal(c) {
			result.setNum(cToQ(c, true))
			result.vType = V_NUM
		}
	default:
		return errorValue(E_CAS_2)
	}
	return result
}

// fCis: Euler's formula
func fCis(count int, vals []*Value) Value {
	var result Value
	var c *Complex
	var ctmp *Complex
	result.vSubtype = V_NOSUBTYPE
	eps := conf.epsilon
	if count == 2 {
		if !verifyEps(vals[1]) {
			return errorValue(E_CIS_1)
		}
		eps = vals[1].vNum()
	}
	switch vals[0].vType {
	case V_NUM:
		ctmp = qToC(vals[0].vNum())
		c = cCis(ctmp, eps)
		if c == nil {
			return errorValue(E_CIS_3)
		}
	case V_COM:
		c = cCis(vals[0].vCom(), eps)
		if c == nil {
			return errorValue(E_CIS_3)
		}
	default:
		return errorValue(E_CIS_2)
	}
	if cisreal(c) {
		result.setNum(cToQ(c, true))
		result.vType = V_NUM
		return result
	}
	result.setCom(c)
	result.vType = V_COM
	return result
}

// showerrors: Show the error-values created by newerror(str).
func showerrors() {
	var i int
	if nexterrnum == E__USERDEF {
		printf("No new error-values created\n")
	}
	for i = E__USERDEF; i < nexterrnum; i++ {
		printf("%d: %s\n", i, namestr(&newerrorstr, i-E__USERDEF))
	}
}

// mallocedPutenv: Keep track of malloced environment variable storage
//
// given:
//
//	str     a malloced string which will be given to putenv
//
// returns:
//
//	putenv() return value
//
// NOTE: The caller MUST pass a string that the caller has previously malloced.
func mallocedPutenv(str string) int {
	if str[0] == '=' {
		mathError("malloced_putenv = is first character in string!!")
	}
	k, v, _ := strings.Cut(str, "=")
	if os.Setenv(k, v) != nil {
		return -1
	}
	return 0
}

func fModify(v1 *Value, v2 *Value) Value {
	var ep *ListElem
	var res Value
	var vp *Value
	var subtype uint16
	if v1.vType != V_ADDR {
		return errorValue(E_MODIFY_1)
	}
	v1 = v1.vAddr()
	if v2.vType == V_ADDR {
		v2 = v2.vAddr()
	}
	if v2.vType != V_STR {
		return errorValue(E_MODIFY_2)
	}
	if v1.vSubtype&V_NONEWVALUE != 0 {
		return errorValue(E_MODIFY_3)
	}
	fp := findfunc(adduserfunc(v2.vStr().text()))
	if fp == nil {
		return errorValue(E_MODIFY_4)
	}
	switch v1.vType {
	case V_LIST:
		for ep = v1.vList().lFirst; ep != nil; ep = ep.eNext {
			subtype = uint16(ep.eValue.vSubtype)
			sp++
			*stk(0) = ep.eValue
			calculate(fp, 1)
			stk(0).vSubtype |= uint32(subtype)
			ep.eValue = *popv()
		}
	case V_MAT:
		tbl := v1.vMat().mTable[:v1.vMat().mSize]
		for i := range tbl {
			vp = &tbl[i]
			subtype = uint16(vp.vSubtype)
			sp++
			*stk(0) = *vp
			calculate(fp, 1)
			stk(0).vSubtype |= uint32(subtype)
			*vp = *popv()
		}
	case V_OBJ:
		tbl := v1.vObj().oTable[:v1.vObj().oActions.oaCount]
		for i := range tbl {
			vp = &tbl[i]
			subtype = uint16(vp.vSubtype)
			sp++
			*stk(0) = *vp
			calculate(fp, 1)
			stk(0).vSubtype |= uint32(subtype)
			*vp = *popv()
		}
	default:
		return errorValue(E_MODIFY_5)
	}
	res.vType = V_NULL
	res.vSubtype = V_NOSUBTYPE
	return res
}

func fForall(v1 *Value, v2 *Value) Value {
	var ep *ListElem
	var res Value
	res.vType = V_NULL
	res.vSubtype = V_NOSUBTYPE
	if v2.vType != V_STR {
		mathError("Non-string second argument for forall")
	}
	fp := findfunc(adduserfunc(v2.vStr().text()))
	if fp == nil {
		mathError("Undefined function for forall")
	}
	switch v1.vType {
	case V_LIST:
		for ep = v1.vList().lFirst; ep != nil; ep = ep.eNext {
			sp++
			copyvalue(&ep.eValue, stk(0))
			calculate(fp, 1)
			sp--
		}
	case V_MAT:
		tbl := v1.vMat().mTable[:v1.vMat().mSize]
		for i := range tbl {
			sp++
			copyvalue(&tbl[i], stk(0))
			calculate(fp, 1)
			sp--
		}
	default:
		mathError("Non list or matrix first argument for forall")
	}
	return res
}

func fSelect(v1 *Value, v2 *Value) Value {
	var ep *ListElem
	var res Value
	res.vType = V_LIST
	res.vSubtype = V_NOSUBTYPE
	if v1.vType != V_LIST {
		mathError("Non-list first argument for select")
	}
	if v2.vType != V_STR {
		mathError("Non-string second argument for select")
	}
	fp := findfunc(adduserfunc(v2.vStr().text()))
	if fp == nil {
		mathError("Undefined function for select")
	}
	lp := listalloc()
	for ep = v1.vList().lFirst; ep != nil; ep = ep.eNext {
		sp++
		copyvalue(&ep.eValue, stk(0))
		calculate(fp, 1)
		if testvalue(stk(0)) {
			insertlistlast(lp, &ep.eValue)
		}
		sp--
	}
	res.setList(lp)
	return res
}

func fCount(v1 *Value, v2 *Value) Value {
	var ep *ListElem
	var res Value
	n := 0
	res.vType = V_NUM
	res.vSubtype = V_NOSUBTYPE
	if v2.vType != V_STR {
		mathError("Non-string second argument for select")
	}
	fp := findfunc(adduserfunc(v2.vStr().text()))
	if fp == nil {
		mathError("Undefined function for select")
	}
	switch v1.vType {
	case V_LIST:
		for ep = v1.vList().lFirst; ep != nil; ep = ep.eNext {
			sp++
			copyvalue(&ep.eValue, stk(0))
			calculate(fp, 1)
			if testvalue(stk(0)) {
				n++
			}
			sp--
		}
	case V_MAT:
		tbl := v1.vMat().mTable[:v1.vMat().mSize]
		for i := range tbl {
			sp++
			copyvalue(&tbl[i], stk(0))
			calculate(fp, 1)
			if testvalue(stk(0)) {
				n++
			}
			sp--
		}
	default:
		mathError("Bad argument type for count")
	}
	res.setNum(itoq(n))
	return res
}

func fMakelist(v1 *Value) Value {
	var res Value
	res.vType = V_NULL
	res.vSubtype = V_NOSUBTYPE
	if v1.vType != V_NUM || qisfrac(v1.vNum()) || qisneg(v1.vNum()) {
		mathError("Bad argument for makelist")
	}
	if zge31b(v1.vNum().num) {
		mathError("makelist count >= 2^31")
	}
	n := qtoi(v1.vNum())
	lp := listalloc()
	for postDec(&n) > 0 {
		insertlistlast(lp, &res)
	}
	res.vType = V_LIST
	res.setList(lp)
	return res
}

func fRandperm(val *Value) Value {
	var res Value
	res.vSubtype = V_NOSUBTYPE
	res.vType = val.vType
	switch val.vType {
	case V_MAT:
		res.setMat(matcopy(val.vMat()))
		matrandperm(res.vMat())
	case V_LIST:
		res.setList(listcopy(val.vList()))
		listrandperm(res.vList())
	default:
		mathError("Bad argument type for randperm")
	}
	return res
}

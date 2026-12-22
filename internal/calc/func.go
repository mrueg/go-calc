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

// verifyEps reports whether veps, an argument of a builtin function that
// overrides the global epsilon, is a number with 0 < veps < 1.
func verifyEps(veps *Value) bool {
	return veps != nil && veps.vType == V_NUM && checkEpsilon(veps.vNum())
}

// epsilonArg returns the epsilon given by argument n, or the global epsilon
// if there are not more than n arguments.  It returns false if the argument
// is not a valid epsilon.
func epsilonArg(vals []*Value, n int) (*Number, bool) {
	if len(vals) <= n {
		return conf.epsilon, true
	}
	return vals[n].vNum(), verifyEps(vals[n])
}

// optionalArg returns argument n, or the null value if there are not more
// than n arguments.
func optionalArg(vals []*Value, n int) Value {
	if len(vals) <= n {
		return Value{}
	}
	return *vals[n]
}

// derefArg returns the value that an argument refers to if it is an address,
// or else the argument.
func derefArg(vp *Value) *Value {
	if vp.vType == V_ADDR {
		return vp.vAddr()
	}
	return vp
}

// roundingArg returns the rounding mode given by argument n, or the
// configured quomod mode if there are not more than n arguments.  It returns
// false if the argument is not an integer from 0 to 2^31-1.
func roundingArg(vals []*Value, n int) (int, bool) {
	if len(vals) <= n {
		return conf.quomod, true
	}
	vp := derefArg(vals[n])
	if vp.vType != V_NUM || qisfrac(vp.vNum()) || qisneg(vp.vNum()) || zge31b(vp.vNum().num) {
		return 0, false
	}
	return qtoi(vp.vNum()), true
}

// numOrError returns q as a value, or the error e if q is nil.
func numOrError(q *Number, e int) Value {
	if q == nil {
		return errorValue(e)
	}
	return numValue(q)
}

// comOrError is complexValue(c), or the error e if c is nil.
func comOrError(c *Complex, e int) Value {
	if c == nil {
		return errorValue(e)
	}
	return complexValue(c)
}

// isZeroArg reports whether vp is a real or complex zero.
func isZeroArg(vp *Value) bool {
	switch vp.vType {
	case V_NUM:
		return qiszero(vp.vNum())
	case V_COM:
		return ciszero(vp.vCom())
	}
	return false
}

// numFunc and comFunc compute a function of a real or complex number within
// the accuracy eps.  They may return nil if there is no result.
type (
	numFunc func(q, eps *Number) *Number
	comFunc func(c *Complex, eps *Number) *Complex
)

// applyFunc applies qf or cf to vp, depending on its type.  It returns the
// error badArg if vp is not a number, and failed if there is no result.
func applyFunc(vp *Value, eps *Number, qf numFunc, cf comFunc, badArg, failed int) Value {
	switch vp.vType {
	case V_NUM:
		return numOrError(qf(vp.vNum(), eps), failed)
	case V_COM:
		return comOrError(cf(vp.vCom(), eps), failed)
	}
	return errorValue(badArg)
}

// applyInverse is like applyFunc, but uses cf for the real numbers for which
// there is no real result.
func applyInverse(vp *Value, eps *Number, qf numFunc, cf comFunc, badArg, failed int) Value {
	if vp.vType == V_NUM {
		if q := qf(vp.vNum(), eps); q != nil {
			return numValue(q)
		}
		return comOrError(cf(&Complex{vp.vNum(), qzero}, eps), failed)
	}
	return applyFunc(vp, eps, qf, cf, badArg, failed)
}

// nameNewerrorstr returns the name of a user-described error code, or an
// empty string if there is none.
func nameNewerrorstr(errnum int) string {
	if !isValidErrnum(errnum) || errnum < E__USERDEF || errnum > E__USERMAX || errnum >= nexterrnum {
		return ""
	}
	return namestr(&newerrorstr, errnum-E__USERDEF)
}

func fEval(vp *Value) Value {
	if vp.vType != V_STR {
		return errorValue(E_EVAL_2)
	}
	switch openstring(vp.vStr().text()) {
	case -2:
		return errorValue(E_EVAL_3)
	case -1:
		return errorValue(E_EVAL_4)
	}
	oldfunc := curfunc
	enterfilescope()
	tempStoponerror := stoponerror
	stoponerror = -1
	ok := evaluate(true)
	stoponerror = tempStoponerror
	closeinput()
	exitfilescope()
	newfunc := curfunc
	curfunc = oldfunc
	result := newfunc.fSavedvalue
	newfunc.fSavedvalue = Value{}
	if !ok {
		return errorValue(E_EVAL)
	}
	sp--
	return result
}

func fPrompt(vp *Value) Value {
	openterminal()
	printvalue(vp, PRINT_SHORT)
	mathFlush()
	cp, ok := nextline()
	closeinput()
	if !ok {
		return Value{}
	}
	return strValue(makestring(cp))
}

func fDisplay(vals []*Value) Value {
	oldvalue := conf.outdigits
	if len(vals) > 0 {
		if vals[0].vType != V_NUM || qisfrac(vals[0].vNum()) || qisneg(vals[0].vNum()) || zge31b(vals[0].vNum().num) {
			eprintf("Out-of-range arg for display ignored\n")
		} else {
			conf.outdigits = qtoi(vals[0].vNum())
		}
	}
	return numValue(itoq(oldvalue))
}

func fNull(vals []*Value) Value { return Value{} }

func fStr(vp *Value) Value {
	switch vp.vType {
	case V_STR:
		return strValue(makenewstring(vp.vStr().text()))
	case V_NULL:
		return strValue(nullstring)
	case V_OCTET:
		return strValue(charstring(int(vp.vOctet().get())))
	case V_NUM:
		mathDivertio()
		qprintnum(vp.vNum(), MODE_DEFAULT, conf.outdigits)
		return strValue(makestring(mathGetdivertedio()))
	case V_COM:
		mathDivertio()
		comprint(vp.vCom())
		return strValue(makestring(mathGetdivertedio()))
	}
	return errorValue(E_STR)
}

func fEstr(vp *Value) Value {
	mathDivertio()
	printestr(vp)
	return strValue(makestring(mathGetdivertedio()))
}

func fName(vp *Value) Value {
	switch vp.vType {
	case V_NBLOCK:
		return strValue(makenewstring(vp.vNblock().name))
	case V_FILE:
		if name := findfname(vp.vFile()); name != "" {
			return strValue(makestring(name))
		}
	}
	return Value{}
}

func fPoly(vals []*Value) Value {
	var result Value
	if vals[0].vType == V_LIST {
		lp := listalloc()
		for _, vp := range vals[1:] {
			if vp.vType == V_LIST {
				insertitems(lp, vp.vList())
			} else {
				insertlistlast(lp, vp)
			}
		}
		if !evalpoly(vals[0].vList(), lp.lFirst, &result) {
			return numValue(qzero)
		}
		return result
	}
	last := len(vals) - 1
	x := vals[last]
	copyvalue(vals[0], &result)
	var tmp Value
	for i := 1; i < last; i++ {
		mulvalue(&result, x, &tmp)
		addvalue(vals[i], &tmp, &result)
	}
	return result
}

func fMne(val1 *Number, val2 *Number, val3 *Number) *Number {
	return itoq(b2i(!qdivides(qsub(val1, val2), val3)))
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

// errArg returns argument n, the integer that some functions return instead
// of failing, or nil if there are not more than n arguments.  Calc fails with
// the message msg if the argument is not an integer.
func errArg(vals []*Number, n int, msg string) *Number {
	if len(vals) <= n {
		return nil
	}
	if qisfrac(vals[n]) {
		mathError("%s", msg)
	}
	return vals[n]
}

// errOrFail returns err, the result of errArg.  Calc fails with the message
// msg if it is nil.
func errOrFail(err *Number, msg string) *Number {
	if err == nil {
		mathError("%s", msg)
	}
	return err
}

func fIsprime(vals []*Number) *Number {
	err := errArg(vals, 1, "2nd isprime arg must be an integer")
	if qisfrac(vals[0]) {
		return errOrFail(err, "non-integral arg for builtin function isprime")
	}
	switch zisprime(vals[0].num) {
	case 0:
		return qzero
	case 1:
		return qone
	}
	return errOrFail(err, "isprime argument is an odd value > 2^32")
}

func fNprime(vals []*Number) *Number {
	err := errArg(vals, 1, "2nd nextprime arg must be an integer")
	if qisfrac(vals[0]) {
		return errOrFail(err, "non-integral arg 1 for builtin function nextprime")
	}
	switch p := znprime(vals[0].num); p {
	case 0:
		return utoq(4294967311) // the first prime > 2^32
	case 1:
		return errOrFail(err, "nextprime arg 1 is >= 2^32")
	default:
		return utoq(p)
	}
}

func fPprime(vals []*Number) *Number {
	err := errArg(vals, 1, "2nd prevprime arg must be an integer")
	if qisfrac(vals[0]) {
		return errOrFail(err, "non-integral arg 1 for builtin function prevprime")
	}
	switch p := zpprime(vals[0].num); p {
	case 0:
		return qzero
	case 1:
		return errOrFail(err, "prevprime arg 1 is >= 2^32")
	default:
		return utoq(p)
	}
}

func fFactor(vals []*Number) *Number {
	err := errArg(vals, 2, "3rd factor arg must be an integer")
	limit := utoz(0xffffffff)
	if len(vals) >= 2 {
		if qisfrac(vals[1]) {
			return errOrFail(err, "non-integral arg 2 for builtin factor")
		}
		limit = vals[1].num
	}
	if qisfrac(vals[0]) {
		return errOrFail(err, "non-integral arg 1 for builtin pfactor")
	}
	factor := qalloc()
	if zfactor(vals[0].num, limit, &factor.num) < 0 {
		return errOrFail(err, "limit >= 2^32 for builtin factor")
	}
	return factor
}

func fPix(vals []*Number) *Number {
	err := errArg(vals, 1, "2nd pix arg must be an integer")
	if qisfrac(vals[0]) {
		return errOrFail(err, "non-integral arg 1 for builtin function pix")
	}
	if value := zpix(vals[0].num); value >= 0 {
		return utoq(uint64(value))
	}
	return errOrFail(err, "pix arg 1 is >= 2^32")
}

func fPrevcand(vals []*Number) *Number {
	count, skip, residue, modulus := one, one, zero, one
	if len(vals) > 4 {
		if !qisint(vals[4]) {
			mathError("prevcand 5th arg must both be integer")
		}
		modulus = vals[4].num
	}
	if len(vals) > 3 {
		if !qisint(vals[3]) {
			mathError("prevcand 4th arg must both be integer")
		}
		residue = vals[3].num
	}
	if len(vals) > 2 {
		if !qisint(vals[2]) {
			mathError("prevcand skip arg (3rd) must be an integer or omitted")
		}
		skip = vals[2].num
	}
	if len(vals) > 1 {
		if !qisint(vals[1]) {
			mathError("prevcand count arg (2nd) must be an integer or omitted")
		}
		count = vals[1].num
	}
	if !qisint(vals[0]) {
		mathError("prevcand search arg (1st) must be an integer")
	}
	if zge24b(count) {
		mathError("prevcand count arg (2nd) must be < 2^24")
	}
	var cand zvalue
	if !zprevcand(vals[0].num, ztoi(count), skip, residue, modulus, &cand) {
		return qzero
	}
	return qzint(cand)
}

// fNextcand implements the nextcand builtin.  Two of its messages name the
// wrong argument or function, as in C.
func fNextcand(vals []*Number) *Number {
	count, skip, residue, modulus := one, one, zero, one
	if len(vals) > 4 {
		if !qisint(vals[4]) {
			mathError("nextcand 5th args must be integer")
		}
		modulus = vals[4].num
	}
	if len(vals) > 3 {
		if !qisint(vals[3]) {
			mathError("nextcand 5th args must be integer")
		}
		residue = vals[3].num
	}
	if len(vals) > 2 {
		if !qisint(vals[2]) {
			mathError("nextcand skip arg (3rd) must be an integer or omitted")
		}
		skip = vals[2].num
	}
	if len(vals) > 1 {
		if !qisint(vals[1]) {
			mathError("nextcand count arg (2nd) must be an integer or omitted")
		}
		count = vals[1].num
	}
	if !qisint(vals[0]) {
		mathError("nextcand search arg (1st) must be an integer")
	}
	if zge24b(count) {
		mathError("prevcand count arg (2nd) must be < 2^24")
	}
	var cand zvalue
	if !znextcand(vals[0].num, ztoi(count), skip, residue, modulus, &cand) {
		return qzero
	}
	return qzint(cand)
}

func fSeed() *Number {
	return pseudoSeed()
}

func fRand(vals []*Number) *Number {
	switch len(vals) {
	case 0:
		return qzint(zrand(64))
	case 1:
		if !qisint(vals[0]) {
			mathError("rand limit must be an integer")
		}
		if zislezero(vals[0].num) {
			mathError("rand limit must > 0")
		}
		return qzint(zrandrange(zero, vals[0].num))
	default:
		if !qisint(vals[0]) || !qisint(vals[1]) {
			mathError("rand range must be integers")
		}
		return qzint(zrandrange(vals[0].num, vals[1].num))
	}
}

// fRandbit returns random bits.  A negative argument skips that many bits.
func fRandbit(vals []*Number) *Number {
	if len(vals) == 0 {
		return qzint(zrand(1))
	}
	if !qisint(vals[0]) {
		mathError("rand bit count must be an integer")
	}
	if zge31b(vals[0].num) {
		mathError("huge rand bit count")
	}
	cnt := ztolong(vals[0].num)
	if zisneg(vals[0].num) {
		zrandskip(cnt)
		return itoq(cnt)
	}
	return qzint(zrand(cnt))
}

func fSrand(vals []*Value) Value {
	result := Value{vType: V_RAND}
	if len(vals) == 0 {
		result.setRand(zsrand(nil, nil))
		return result
	}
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
	return result
}

func fRandom(vals []*Number) *Number {
	switch len(vals) {
	case 0:
		return qzint(zrandom(64))
	case 1:
		if !qisint(vals[0]) {
			mathError("random limit must be an integer")
		}
		if zislezero(vals[0].num) {
			mathError("random limit must > 0")
		}
		return qzint(zrandomrange(zero, vals[0].num))
	default:
		if !qisint(vals[0]) || !qisint(vals[1]) {
			mathError("random range must be integers")
		}
		return qzint(zrandomrange(vals[0].num, vals[1].num))
	}
}

// fRandombit returns random bits.  A negative argument skips that many bits.
func fRandombit(vals []*Number) *Number {
	if len(vals) == 0 {
		return qzint(zrandom(1))
	}
	if !qisint(vals[0]) {
		mathError("random bit count must be an integer")
	}
	if zge31b(vals[0].num) {
		mathError("huge random bit count")
	}
	cnt := ztolong(vals[0].num)
	if zisneg(vals[0].num) {
		zrandomskip(cnt)
		return itoq(cnt)
	}
	return qzint(zrandom(cnt))
}

func fSrandom(vals []*Value) Value {
	result := Value{vType: V_RANDOM}
	switch len(vals) {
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

func fPrimetest(vals []*Number) *Number {
	count, skip := qone, qone
	if len(vals) > 1 {
		count = vals[1]
	}
	if len(vals) > 2 {
		skip = vals[2]
	}
	return itoq(b2i(qprimetest(vals[0], count, skip)))
}

func fSetbit(vals []*Value) Value {
	bit := len(vals) < 3 || testvalue(vals[2])
	if vals[1].vType != V_NUM || qisfrac(vals[1].vNum()) {
		return errorValue(E_SETBIT_1)
	}
	if zge31b(vals[1].vNum().num) {
		return errorValue(E_SETBIT_2)
	}
	if vals[0].vType != V_STR {
		return errorValue(E_SETBIT_3)
	}
	if stringsetbit(vals[0].vStr(), qtoi(vals[1].vNum()), bit) != 0 {
		return errorValue(E_SETBIT_2)
	}
	return Value{}
}

func fDigit(vals []*Value) Value {
	if vals[0].vType != V_NUM {
		return errorValue(E_DGT_1)
	}
	if vals[1].vType != V_NUM || qisfrac(vals[1].vNum()) {
		return errorValue(E_DGT_2)
	}
	base := ten
	if len(vals) == 3 {
		if vals[2].vType != V_NUM || qisfrac(vals[2].vNum()) {
			return errorValue(E_DGT_3)
		}
		base = vals[2].vNum().num
	}
	return numOrError(qdigit(vals[0].vNum(), vals[1].vNum().num, base), E_DGT_3)
}

func fDigits(vals []*Value) Value {
	if vals[0].vType != V_NUM {
		return errorValue(E_DGTS_1)
	}
	base := ten
	if len(vals) > 1 {
		if vals[1].vType != V_NUM || qisfrac(vals[1].vNum()) || qiszero(vals[1].vNum()) || qisunit(vals[1].vNum()) {
			return errorValue(E_DGTS_2)
		}
		base = vals[1].vNum().num
	}
	return numValue(itoq(qdigits(vals[0].vNum(), base)))
}

func fPlaces(vals []*Value) Value {
	if vals[0].vType != V_NUM {
		return errorValue(E_PLCS_1)
	}
	if len(vals) == 1 {
		return numValue(itoq(qdecplaces(vals[0].vNum())))
	}
	if vals[1].vType != V_NUM || qisfrac(vals[1].vNum()) {
		return errorValue(E_PLCS_2)
	}
	places := qplaces(vals[0].vNum(), vals[1].vNum().num)
	if places == -2 {
		return errorValue(E_PLCS_2)
	}
	return numValue(itoq(places))
}

func fPopcnt(vals []*Number) *Number {
	bitval := 1
	if len(vals) == 2 && qiszero(vals[1]) {
		bitval = 0
	}
	n := zpopcnt(vals[0].num, bitval)
	if qisfrac(vals[0]) {
		n += zpopcnt(vals[0].den, bitval)
	}
	return itoq(n)
}

func fXor(vals []*Value) Value {
	result := *vals[0]
	for _, vp := range vals[1:] {
		if vp.vType != result.vType {
			return errorValue(E_XOR_1)
		}
	}
	switch result.vType {
	case V_NUM:
		q := result.vNum()
		for _, vp := range vals[1:] {
			q = qxor(q, vp.vNum())
		}
		result.setNum(q)
	case V_STR:
		s := result.vStr()
		for _, vp := range vals[1:] {
			s = stringxor(s, vp.vStr())
		}
		result.setStr(s)
	default:
		return errorValue(E_XOR_2)
	}
	return result
}

// extremeTerm returns the value that an argument or a list element
// contributes to a minimum or maximum: the result of listitems for a list,
// that of the given action for an object, and a copy of any other value.
func extremeTerm(vp *Value, listitems func(*List) Value, action int) Value {
	switch vp.vType {
	case V_LIST:
		return listitems(vp.vList())
	case V_OBJ:
		return objcall(action, vp, NULL_VALUE, NULL_VALUE)
	}
	var term Value
	copyvalue(vp, &term)
	return term
}

func minlistitems(lp *List) Value {
	var minv, rel Value
	for ep := lp.lFirst; ep != nil; ep = ep.eNext {
		term := extremeTerm(&ep.eValue, minlistitems, OBJ_MIN)
		if minv.vType == V_NULL {
			minv = term
			continue
		}
		if term.vType == V_NULL {
			continue
		}
		relvalue(&term, &minv, &rel)
		if rel.vType != V_NUM {
			return errorValue(E_LISTMIN)
		}
		if qisneg(rel.vNum()) {
			minv = term
		}
	}
	return minv
}

func maxlistitems(lp *List) Value {
	var maxv, rel Value
	for ep := lp.lFirst; ep != nil; ep = ep.eNext {
		term := extremeTerm(&ep.eValue, maxlistitems, OBJ_MAX)
		if maxv.vType == V_NULL {
			maxv = term
			continue
		}
		if term.vType == V_NULL {
			continue
		}
		relvalue(&maxv, &term, &rel)
		if rel.vType != V_NUM {
			return errorValue(E_LISTMAX)
		}
		if qisneg(rel.vNum()) {
			maxv = term
		}
	}
	return maxv
}

func fMin(vals []*Value) Value {
	var minv, rel Value
	for _, vp := range vals {
		term := extremeTerm(vp, minlistitems, OBJ_MIN)
		if minv.vType == V_NULL {
			minv = term
			continue
		}
		if term.vType == V_NULL {
			continue
		}
		if term.vType < 0 {
			return term
		}
		relvalue(&term, &minv, &rel)
		if rel.vType != V_NUM {
			return errorValue(E_MIN)
		}
		if qisneg(rel.vNum()) {
			minv = term
		}
	}
	return minv
}

func fMax(vals []*Value) Value {
	var maxv, rel Value
	for _, vp := range vals {
		term := extremeTerm(vp, maxlistitems, OBJ_MAX)
		if maxv.vType == V_NULL {
			maxv = term
			continue
		}
		if term.vType == V_NULL {
			continue
		}
		if term.vType < 0 {
			return term
		}
		relvalue(&maxv, &term, &rel)
		if rel.vType != V_NUM {
			return errorValue(E_MAX)
		}
		if qisneg(rel.vNum()) {
			maxv = term
		}
	}
	return maxv
}

func fGcd(vals []*Number) *Number {
	val := qqabs(vals[0])
	for _, v := range vals[1:] {
		val = qgcd(val, v)
	}
	return val
}

func fLcm(vals []*Number) *Number {
	val := qqabs(vals[0])
	for _, v := range vals[1:] {
		val = qlcm(val, v)
		if qiszero(val) {
			break
		}
	}
	return val
}

func fHash(vals []*Value) Value {
	var hash uint32 = QUICKHASH_BASIS
	for _, vp := range vals {
		hash = hashvalue(vp, hash)
	}
	return numValue(utoq(uint64(hash)))
}

func sumlistitems(lp *List) Value {
	var sum, term, tmp Value
	for ep := lp.lFirst; ep != nil; ep = ep.eNext {
		vp := &ep.eValue
		switch vp.vType {
		case V_LIST:
			term = sumlistitems(vp.vList())
			vp = &term
		case V_OBJ:
			term = objcall(OBJ_SUM, vp, NULL_VALUE, NULL_VALUE)
			vp = &term
		}
		addvalue(&sum, vp, &tmp)
		sum = tmp
		if sum.vType < 0 {
			break
		}
	}
	return sum
}

func fSum(vals []*Value) Value {
	var sum, term, tmp Value
	for _, vp := range vals {
		switch vp.vType {
		case V_LIST:
			term = sumlistitems(vp.vList())
			vp = &term
		case V_OBJ:
			term = objcall(OBJ_SUM, vp, NULL_VALUE, NULL_VALUE)
			vp = &term
		}
		addvalue(&sum, vp, &tmp)
		sum = tmp
		if sum.vType < 0 {
			break
		}
	}
	return sum
}

func fAvg(vals []*Value) Value {
	var sum, tmp Value
	n := 0
	for _, vp := range vals {
		if vp.vType == V_LIST {
			addlistitems(vp.vList(), &sum)
			n += countlistitems(vp.vList())
		} else {
			addvalue(&sum, vp, &tmp)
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
	div := numValue(itoq(n))
	divvalue(&sum, &div, &tmp)
	return tmp
}

func fFact(vp *Value) Value {
	if vp.vType == V_OBJ {
		return objcall(OBJ_FACT, vp, NULL_VALUE, NULL_VALUE)
	}
	if vp.vType != V_NUM {
		mathError("Non-real argument for fact()")
	}
	return numValue(qfact(vp.vNum()))
}

func fHmean(vals []*Value) Value {
	var sum, inv, tmp Value
	n := 0
	for _, vp := range vals {
		if vp.vType == V_LIST {
			addlistinv(vp.vList(), &sum)
			n += countlistitems(vp.vList())
		} else {
			invertvalue(vp, &inv)
			addvalue(&sum, &inv, &tmp)
			sum = tmp
			n++
		}
	}
	if n == 0 {
		return sum
	}
	count := numValue(itoq(n))
	divvalue(&count, &sum, &tmp)
	return tmp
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
	return qzint(zhnrmod(val1.num, val2.num, val3.num, val4.num))
}

func ssqlistitems(lp *List) Value {
	var sum, term, tmp Value
	for ep := lp.lFirst; ep != nil; ep = ep.eNext {
		if vp := &ep.eValue; vp.vType == V_LIST {
			term = ssqlistitems(vp.vList())
		} else {
			squarevalue(vp, &term)
		}
		addvalue(&sum, &term, &tmp)
		sum = tmp
		if sum.vType < 0 {
			break
		}
	}
	return sum
}

func fSsq(vals []*Value) Value {
	var sum, term, tmp Value
	for _, vp := range vals {
		if vp.vType == V_LIST {
			term = ssqlistitems(vp.vList())
		} else {
			squarevalue(vp, &term)
		}
		addvalue(&sum, &term, &tmp)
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
	return itoq(b2i(qdivides(qsub(val1, val2), val3)))
}

func fExp(vals []*Value) Value {
	eps, ok := epsilonArg(vals, 1)
	if !ok {
		return errorValue(E_EXP_1)
	}
	return applyFunc(vals[0], eps, qexp, cExp, E_EXP_2, E_EXP_3)
}

// logarithm applies a logarithm, which is complex for negative numbers, to
// vp.  It returns the error badArg if vp is not a number, isZero if it is
// zero, and failed if there is no result.
func logarithm(vp *Value, eps *Number, qf numFunc, cf comFunc, badArg, isZero, failed int) Value {
	if isZeroArg(vp) {
		return errorValue(isZero)
	}
	if vp.vType == V_NUM && qisneg(vp.vNum()) {
		return comOrError(cf(&Complex{vp.vNum(), qzero}, eps), failed)
	}
	return applyFunc(vp, eps, qf, cf, badArg, failed)
}

func fLn(vals []*Value) Value {
	eps, ok := epsilonArg(vals, 1)
	if !ok {
		return errorValue(E_LN_1)
	}
	// There is always a result, so that the last error is not used.
	return logarithm(vals[0], eps, qln, cLn, E_LN_2, E_LN_3, E_LN_3)
}

func fLog(vals []*Value) Value {
	eps, ok := epsilonArg(vals, 1)
	if !ok {
		return errorValue(E_LOG_1)
	}
	return logarithm(vals[0], eps, qlog, cLog, E_LOG_2, E_LOG_5, E_LOG_3)
}

func fLog2(vals []*Value) Value {
	eps, ok := epsilonArg(vals, 1)
	if !ok {
		return errorValue(E_LOG2_1)
	}
	return logarithm(vals[0], eps, qlog2, cLog2, E_LOG2_2, E_LOG2_4, E_LOG2_3)
}

// lnArg returns the natural logarithm of a number other than zero.
func lnArg(vp *Value, eps *Number) *Complex {
	if vp.vType == V_COM {
		return cLn(vp.vCom(), eps)
	}
	return cLn(&Complex{vp.vNum(), qzero}, eps)
}

func fLogn(vals []*Value) Value {
	eps, ok := epsilonArg(vals, 2)
	if !ok {
		return errorValue(E_LOGN_1)
	}
	x, n := vals[0], vals[1]
	if x.vType == V_NUM && n.vType == V_NUM {
		// The result is exact if both arguments are powers of two.
		log2X, okX := qispowerof2(x.vNum())
		log2N, okN := qispowerof2(n.vNum())
		if okX && okN {
			if qiszero(log2N) {
				return errorValue(E_LOGN_4)
			}
			return numValue(qqdiv(log2X, log2N))
		}
	}
	if x.vType != V_NUM && x.vType != V_COM {
		return errorValue(E_LOGN_2)
	}
	if isZeroArg(x) {
		return errorValue(E_LOGN_6)
	}
	if n.vType != V_NUM && n.vType != V_COM {
		return errorValue(E_LOGN_5)
	}
	if isZeroArg(n) {
		return errorValue(E_LOGN_4)
	}
	lnX := lnArg(x, eps)
	lnN := lnArg(n, eps)
	if ciszero(lnN) {
		return errorValue(E_LOGN_4)
	}
	if cisreal(lnN) {
		return complexValue(cDivq(lnX, lnN.real))
	}
	return complexValue(cDiv(lnX, lnN))
}

func fCos(vals []*Value) Value {
	eps, ok := epsilonArg(vals, 1)
	if !ok {
		return errorValue(E_COS_1)
	}
	return applyFunc(vals[0], eps, qcos, cCos, E_COS_2, E_COS_3)
}

// mulArg returns the product of a real or complex number and q, or the error
// badArg if vp is not a number.
func mulArg(vp *Value, q *Number, badArg int) Value {
	switch vp.vType {
	case V_NUM:
		return numValue(qmul(vp.vNum(), q))
	case V_COM:
		return comValue(cMulq(vp.vCom(), q))
	}
	return errorValue(badArg)
}

// divArg returns the quotient of a real or complex number and q, or the
// error badArg if vp is not a number.
func divArg(vp *Value, q *Number, badArg int) Value {
	switch vp.vType {
	case V_NUM:
		return numValue(qqdiv(vp.vNum(), q))
	case V_COM:
		return comValue(cDivq(vp.vCom(), q))
	}
	return errorValue(badArg)
}

// fD2r converts degrees to radians.
func fD2r(vals []*Value) Value {
	eps, ok := epsilonArg(vals, 1)
	if !ok {
		return errorValue(E_D2R_1)
	}
	return mulArg(vals[0], qpidiv180(eps), E_D2R_2)
}

// fR2d converts radians to degrees.
func fR2d(vals []*Value) Value {
	eps, ok := epsilonArg(vals, 1)
	if !ok {
		return errorValue(E_R2D_1)
	}
	return divArg(vals[0], qpidiv180(eps), E_R2D_2)
}

// fG2r converts gradians to radians.
func fG2r(vals []*Value) Value {
	eps, ok := epsilonArg(vals, 1)
	if !ok {
		return errorValue(E_G2R_1)
	}
	return mulArg(vals[0], qpidiv200(eps), E_G2R_2)
}

// fR2g converts radians to gradians.
func fR2g(vals []*Value) Value {
	eps, ok := epsilonArg(vals, 1)
	if !ok {
		return errorValue(E_R2G_1)
	}
	return divArg(vals[0], qpidiv200(eps), E_R2G_2)
}

// fD2g converts degrees to gradians.
func fD2g(vals []*Value) Value {
	return mulArg(vals[0], qtendivnine, E_D2G_1)
}

// fG2d converts gradians to degrees.
func fG2d(vals []*Value) Value {
	return mulArg(vals[0], qninedivten, E_G2D_1)
}

func fSin(vals []*Value) Value {
	eps, ok := epsilonArg(vals, 1)
	if !ok {
		return errorValue(E_SIN_1)
	}
	return applyFunc(vals[0], eps, qsin, cSin, E_SIN_2, E_SIN_3)
}

func fTan(vals []*Value) Value {
	eps, ok := epsilonArg(vals, 1)
	if !ok {
		return errorValue(E_TAN_1)
	}
	return applyFunc(vals[0], eps, qtan, cTan, E_TAN_2, E_TAN_5)
}

func fCot(vals []*Value) Value {
	eps, ok := epsilonArg(vals, 1)
	if !ok {
		return errorValue(E_COT_1)
	}
	if isZeroArg(vals[0]) {
		return errorValue(E_COT_5)
	}
	return applyFunc(vals[0], eps, qcot, cCot, E_COT_2, E_COT_6)
}

func fSec(vals []*Value) Value {
	eps, ok := epsilonArg(vals, 1)
	if !ok {
		return errorValue(E_SEC_1)
	}
	return applyFunc(vals[0], eps, qsec, cSec, E_SEC_2, E_SEC_5)
}

func fCsc(vals []*Value) Value {
	eps, ok := epsilonArg(vals, 1)
	if !ok {
		return errorValue(E_CSC_1)
	}
	if isZeroArg(vals[0]) {
		return errorValue(E_CSC_5)
	}
	return applyFunc(vals[0], eps, qcsc, cCsc, E_CSC_2, E_CSC_6)
}

func fSinh(vals []*Value) Value {
	eps, ok := epsilonArg(vals, 1)
	if !ok {
		return errorValue(E_SINH_1)
	}
	return applyFunc(vals[0], eps, qsinh, cSinh, E_SINH_2, E_SINH_3)
}

func fCosh(vals []*Value) Value {
	eps, ok := epsilonArg(vals, 1)
	if !ok {
		return errorValue(E_COSH_1)
	}
	return applyFunc(vals[0], eps, qcosh, cCosh, E_COSH_2, E_COSH_3)
}

func fTanh(vals []*Value) Value {
	eps, ok := epsilonArg(vals, 1)
	if !ok {
		return errorValue(E_TANH_1)
	}
	switch vals[0].vType {
	case V_NUM:
		return numValue(qtanh(vals[0].vNum(), eps))
	case V_COM:
		sinh := cSinh(vals[0].vCom(), eps)
		if sinh == nil {
			return errorValue(E_TANH_3)
		}
		cosh := cCosh(vals[0].vCom(), eps)
		if cosh == nil {
			return errorValue(E_TANH_4)
		}
		return quotient(sinh, cosh)
	}
	return errorValue(E_TANH_2)
}

// quotient returns c1 / c2 as a value.
func quotient(c1, c2 *Complex) Value {
	var result Value
	v1, v2 := comValue(c1), comValue(c2)
	divvalue(&v1, &v2, &result)
	return result
}

func fCoth(vals []*Value) Value {
	eps, ok := epsilonArg(vals, 1)
	if !ok {
		return errorValue(E_COTH_1)
	}
	switch vals[0].vType {
	case V_NUM:
		if qiszero(vals[0].vNum()) {
			return errorValue(E_DIVBYZERO)
		}
		return numValue(qcoth(vals[0].vNum(), eps))
	case V_COM:
		cosh := cCosh(vals[0].vCom(), eps)
		if cosh == nil {
			return errorValue(E_COTH_3)
		}
		sinh := cSinh(vals[0].vCom(), eps)
		if sinh == nil {
			return errorValue(E_COTH_4)
		}
		return quotient(cosh, sinh)
	}
	return errorValue(E_COTH_2)
}

// reciprocal returns 1 / c as a value, or the error e if c is nil.
func reciprocal(c *Complex, e int) Value {
	if c == nil {
		return errorValue(e)
	}
	var result Value
	v := comValue(c)
	invertvalue(&v, &result)
	return result
}

func fSech(vals []*Value) Value {
	eps, ok := epsilonArg(vals, 1)
	if !ok {
		return errorValue(E_SECH_1)
	}
	switch vals[0].vType {
	case V_NUM:
		return numValue(qsech(vals[0].vNum(), eps))
	case V_COM:
		return reciprocal(cCosh(vals[0].vCom(), eps), E_SECH_3)
	}
	return errorValue(E_SECH_2)
}

func fCsch(vals []*Value) Value {
	eps, ok := epsilonArg(vals, 1)
	if !ok {
		return errorValue(E_CSCH_1)
	}
	switch vals[0].vType {
	case V_NUM:
		if qiszero(vals[0].vNum()) {
			return errorValue(E_DIVBYZERO)
		}
		return numValue(qcsch(vals[0].vNum(), eps))
	case V_COM:
		return reciprocal(cSinh(vals[0].vCom(), eps), E_CSCH_3)
	}
	return errorValue(E_CSCH_2)
}

func fAtan(vals []*Value) Value {
	eps, ok := epsilonArg(vals, 1)
	if !ok {
		return errorValue(E_ATAN_1)
	}
	return applyFunc(vals[0], eps, qatan, cAtan, E_ATAN_2, E_ATAN_3)
}

func fAcot(vals []*Value) Value {
	eps, ok := epsilonArg(vals, 1)
	if !ok {
		return errorValue(E_ACOT_1)
	}
	return applyFunc(vals[0], eps, qacot, cAcot, E_ACOT_2, E_ACOT_3)
}

func fAsin(vals []*Value) Value {
	eps, ok := epsilonArg(vals, 1)
	if !ok {
		return errorValue(E_ASIN_1)
	}
	return applyInverse(vals[0], eps, qasin, cAsin, E_ASIN_2, E_ASIN_3)
}

func fAcos(vals []*Value) Value {
	eps, ok := epsilonArg(vals, 1)
	if !ok {
		return errorValue(E_ACOS_1)
	}
	return applyInverse(vals[0], eps, qacos, cAcos, E_ACOS_2, E_ACOS_3)
}

func fAsec(vals []*Value) Value {
	eps, ok := epsilonArg(vals, 1)
	if !ok {
		return errorValue(E_ASEC_1)
	}
	if vals[0].vType == V_NUM && qiszero(vals[0].vNum()) {
		return errorValue(E_ASEC_3)
	}
	return applyInverse(vals[0], eps, qasec, cAsec, E_ASEC_2, E_ASEC_3)
}

func fAcsc(vals []*Value) Value {
	eps, ok := epsilonArg(vals, 1)
	if !ok {
		return errorValue(E_ACSC_1)
	}
	if vals[0].vType == V_NUM && qiszero(vals[0].vNum()) {
		return errorValue(E_ACSC_3)
	}
	return applyInverse(vals[0], eps, qacsc, cAcsc, E_ACSC_2, E_ACSC_3)
}

func fAsinh(vals []*Value) Value {
	eps, ok := epsilonArg(vals, 1)
	if !ok {
		return errorValue(E_ASINH_1)
	}
	return applyFunc(vals[0], eps, qasinh, cAsinh, E_ASINH_2, E_ASINH_3)
}

func fAcosh(vals []*Value) Value {
	eps, ok := epsilonArg(vals, 1)
	if !ok {
		return errorValue(E_ACOSH_1)
	}
	return applyInverse(vals[0], eps, qacosh, cAcosh, E_ACOSH_2, E_ACOSH_3)
}

func fAtanh(vals []*Value) Value {
	eps, ok := epsilonArg(vals, 1)
	if !ok {
		return errorValue(E_ATANH_1)
	}
	return applyInverse(vals[0], eps, qatanh, cAtanh, E_ATANH_2, E_ATANH_3)
}

func fAcoth(vals []*Value) Value {
	eps, ok := epsilonArg(vals, 1)
	if !ok {
		return errorValue(E_ACOTH_1)
	}
	return applyInverse(vals[0], eps, qacoth, cAcoth, E_ACOTH_2, E_ACOTH_3)
}

func fAsech(vals []*Value) Value {
	eps, ok := epsilonArg(vals, 1)
	if !ok {
		return errorValue(E_SECH_1) // not E_ASECH_1, as in C
	}
	if vals[0].vType == V_NUM && qiszero(vals[0].vNum()) {
		return errorValue(E_ASECH_3)
	}
	return applyInverse(vals[0], eps, qasech, cAsech, E_ASECH_2, E_ASECH_3)
}

func fAcsch(vals []*Value) Value {
	eps, ok := epsilonArg(vals, 1)
	if !ok {
		return errorValue(E_ACSCH_1)
	}
	if vals[0].vType == V_NUM && qiszero(vals[0].vNum()) {
		return errorValue(E_ACSCH_3)
	}
	return applyInverse(vals[0], eps, qacsch, cAcsch, E_ACSCH_2, E_ACSCH_3)
}

func fGd(vals []*Value) Value {
	eps, ok := epsilonArg(vals, 1)
	if !ok {
		return errorValue(E_GD_1)
	}
	return gudermannian(vals[0], eps, cGd, E_GD_2, E_GD_3)
}

func fAgd(vals []*Value) Value {
	eps := conf.epsilon
	if len(vals) == 2 {
		if vals[1].vType != V_NUM || qiszero(vals[1].vNum()) {
			return errorValue(E_AGD_1)
		}
		eps = vals[1].vNum()
	}
	return gudermannian(vals[0], eps, cAgd, E_AGD_2, E_AGD_3)
}

// gudermannian applies cf, the Gudermannian function or its inverse, to vp.
// The errors are those of applyFunc.
func gudermannian(vp *Value, eps *Number, cf comFunc, badArg, failed int) Value {
	switch vp.vType {
	case V_NUM:
		if qiszero(vp.vNum()) {
			return numValue(qzero)
		}
		return comOrError(cf(&Complex{vp.vNum(), qzero}, eps), failed)
	case V_COM:
		return comOrError(cf(vp.vCom(), eps), failed)
	}
	return errorValue(badArg)
}

func fComb(v1 *Value, v2 *Value) Value {
	if v2.vType != V_NUM || qisfrac(v2.vNum()) {
		return errorValue(E_COMB_1)
	}
	if qisneg(v2.vNum()) {
		return numValue(qzero)
	}
	if qiszero(v2.vNum()) {
		return numValue(qone)
	}
	var result, factor, tmp Value
	if qisone(v2.vNum()) {
		copyvalue(v1, &result)
		return result
	}
	if v1.vType == V_NUM {
		return numOrError(qcomb(v1.vNum(), v2.vNum()), E_COMB_2)
	}
	if zge24b(v2.vNum().num) {
		return errorValue(E_COMB_2)
	}
	// Compute v1 * (v1-1)/2 * (v1-2)/3 * ... with n-1 fractions.
	copyvalue(v1, &result)
	decvalue(v1, &factor)
	div := numValue(qtwo)
	for n := qtoi(v2.vNum()); ; n-- {
		mulvalue(&result, &factor, &tmp)
		divvalue(&tmp, &div, &result)
		if n == 2 || !testvalue(&result) || result.vType < 0 {
			return result
		}
		decvalue(&factor, &tmp)
		factor = tmp
		incvalue(&div, &tmp)
		div = tmp
	}
}

func fBern(vp *Value) Value {
	if vp.vType != V_NUM || qisfrac(vp.vNum()) {
		return errorValue(E_BERN)
	}
	return numOrError(qbern(vp.vNum().num), E_BERN)
}

func fFreebern() Value {
	qfreebern()
	return Value{}
}

func fEuler(vp *Value) Value {
	if vp.vType != V_NUM || qisfrac(vp.vNum()) {
		return errorValue(E_EULER)
	}
	return numOrError(qeuler(vp.vNum().num), E_EULER)
}

func fFreeeuler() Value {
	qfreeeuler()
	return Value{}
}

func fCatalan(vp *Value) Value {
	if vp.vType != V_NUM || qisfrac(vp.vNum()) || zge31b(vp.vNum().num) {
		return errorValue(E_CTLN)
	}
	return numOrError(qcatalan(vp.vNum()), E_CTLN)
}

func fArg(vals []*Value) Value {
	eps := conf.epsilon
	if len(vals) == 2 {
		if vals[1].vType != V_NUM || qiszero(vals[1].vNum()) {
			return errorValue(E_ARG_1)
		}
		eps = vals[1].vNum()
	}
	switch vals[0].vType {
	case V_NUM:
		if qisneg(vals[0].vNum()) {
			return numValue(qpi(eps))
		}
		return numValue(qzero)
	case V_COM:
		c := vals[0].vCom()
		if ciszero(c) {
			return numValue(qzero)
		}
		return numValue(qatan2(c.imag, c.real, eps))
	}
	return errorValue(E_ARG_2)
}

func fLegtoleg(val1 *Number, val2 *Number) *Number {
	return qlegtoleg(val1, val2, false)
}

func fTrunc(vals []*Number) *Number {
	places := qzero
	if len(vals) == 2 {
		places = vals[1]
	}
	return qtrunc(vals[0], places)
}

func fBround(vals []*Value) Value {
	var res Value
	places := optionalArg(vals, 1)
	rnd := optionalArg(vals, 2)
	broundvalue(vals[0], &places, &rnd, &res)
	return res
}

func fAppr(vals []*Value) Value {
	var res Value
	unit := optionalArg(vals, 1)
	rnd := optionalArg(vals, 2)
	apprvalue(vals[0], &unit, &rnd, &res)
	return res
}

func fRound(vals []*Value) Value {
	var res Value
	places := optionalArg(vals, 1)
	rnd := optionalArg(vals, 2)
	roundvalue(vals[0], &places, &rnd, &res)
	return res
}

func fBtrunc(vals []*Number) *Number {
	places := qzero
	if len(vals) == 2 {
		places = vals[1]
	}
	return qbtrunc(vals[0], places)
}

func fQuo(vals []*Value) Value {
	var res Value
	rnd := optionalArg(vals, 2)
	quovalue(vals[0], vals[1], &rnd, &res)
	return res
}

func fMod(vals []*Value) Value {
	var res Value
	rnd := optionalArg(vals, 2)
	modvalue(vals[0], vals[1], &rnd, &res)
	return res
}

// isNumOrNull reports whether vp is a number or null, the only values which
// quomod and the like replace by a result.
func isNumOrNull(vp *Value) bool {
	return vp.vType == V_NUM || vp.vType == V_NULL
}

// replaceNum stores a number in vp and keeps its subtype.
func replaceNum(vp *Value, q *Number) {
	vp.vType = V_NUM
	vp.setNum(q)
}

func fQuomod(vals []*Value) Value {
	v3, v4 := vals[2], vals[3]
	if v3.vType != V_ADDR || v4.vType != V_ADDR || v3.vAddr() == v4.vAddr() {
		return errorValue(E_QUOMOD_1)
	}
	rnd, ok := roundingArg(vals, 4)
	if !ok {
		return errorValue(E_QUOMOD_2)
	}
	v1, v2 := derefArg(vals[0]), derefArg(vals[1])
	v3, v4 = v3.vAddr(), v4.vAddr()
	if v1.vType != V_NUM || v2.vType != V_NUM || !isNumOrNull(v3) || !isNumOrNull(v4) {
		return errorValue(E_QUOMOD_2)
	}
	if (v3.vSubtype|v4.vSubtype)&V_NOASSIGNTO != 0 {
		return errorValue(E_QUOMOD_3)
	}
	var quo, mod *Number
	res := qquomod(v1.vNum(), v2.vNum(), &quo, &mod, rnd)
	replaceNum(v3, quo)
	replaceNum(v4, mod)
	return boolValue(res)
}

// splitUnits implements d2dms, d2dm and the like.  It reduces vals[0] modulo
// a full circle or day and stores the whole units, minutes and, if n is 3,
// seconds in the n variables whose addresses follow.  The next argument is
// the optional rounding mode.  The result is the reduced number.
//
// It returns the error badAddr if a variable is not an address, badType if
// an argument or variable has the wrong type, noAssign if a variable must not
// be changed, and badRnd for a bad rounding mode.
func splitUnits(vals []*Value, n int, modulus *Number, badAddr, badType, noAssign, badRnd int) Value {
	rnd, ok := roundingArg(vals, n+1)
	if !ok {
		return errorValue(badRnd)
	}
	parts := vals[1 : n+1]
	for _, vp := range parts {
		if vp.vType != V_ADDR {
			return errorValue(badAddr)
		}
	}
	v1 := derefArg(vals[0])
	if v1.vType != V_NUM {
		return errorValue(badType)
	}
	for _, vp := range parts {
		if !isNumOrNull(vp.vAddr()) {
			return errorValue(badType)
		}
	}
	for _, vp := range parts {
		if vp.vAddr().vSubtype&V_NOASSIGNTO != 0 {
			return errorValue(noAssign)
		}
	}
	result := numValue(qmod(v1.vNum(), modulus, rnd))
	result.vSubtype = v1.vSubtype
	rest := result.vNum()
	for _, vp := range parts[:n-1] {
		whole := qint(rest)
		replaceNum(vp.vAddr(), whole)
		rest = qmuli(qsub(rest, whole), 60)
	}
	replaceNum(parts[n-1].vAddr(), rest)
	return result
}

func fD2dms(vals []*Value) Value {
	return splitUnits(vals, 3, qthreesixty, E_D2DMS_1, E_D2DMS_2, E_D2DMS_3, E_D2DMS_4)
}

func fD2dm(vals []*Value) Value {
	return splitUnits(vals, 2, qthreesixty, E_D2DM_1, E_D2DM_2, E_D2DM_3, E_D2DM_4)
}

func fG2gms(vals []*Value) Value {
	return splitUnits(vals, 3, qfourhundred, E_G2GMS_1, E_G2GMS_2, E_G2GMS_3, E_G2GMS_4)
}

func fG2gm(vals []*Value) Value {
	return splitUnits(vals, 2, qfourhundred, E_G2GM_1, E_G2GM_2, E_G2GM_3, E_G2GM_4)
}

func fH2hms(vals []*Value) Value {
	return splitUnits(vals, 3, qtwentyfour, E_H2HMS_1, E_H2HMS_2, E_H2HMS_3, E_H2HMS_4)
}

func fH2hm(vals []*Value) Value {
	return splitUnits(vals, 2, qtwentyfour, E_H2HM_1, E_H2HM_2, E_H2HM_3, E_H2HM_4)
}

// joinUnits implements dms2d, dm2d and the like.  It adds up the units,
// minutes and, if n is 3, seconds in the first n arguments and reduces the
// sum modulo a full circle or day.  The next argument is the optional
// rounding mode.
//
// It returns the error badType if one of the n arguments is not a number, and
// badRnd for a bad rounding mode.
func joinUnits(vals []*Value, n int, modulus *Number, badType, badRnd int) Value {
	rnd, ok := roundingArg(vals, n)
	if !ok {
		return errorValue(badRnd)
	}
	for _, vp := range vals[:n] {
		if vp.vType != V_NUM {
			return errorValue(badType)
		}
	}
	sum := vals[n-1].vNum()
	for i := n - 2; i >= 0; i-- {
		sum = qqadd(vals[i].vNum(), qdivi(sum, 60))
	}
	result := numValue(qmod(sum, modulus, rnd))
	result.vSubtype = vals[0].vSubtype
	return result
}

func fDms2d(vals []*Value) Value {
	return joinUnits(vals, 3, qthreesixty, E_DMS2D_1, E_DMS2D_2)
}

func fDm2d(vals []*Value) Value {
	return joinUnits(vals, 2, qthreesixty, E_DM2D_1, E_DM2D_2)
}

func fGms2g(vals []*Value) Value {
	return joinUnits(vals, 3, qfourhundred, E_GMS2G_1, E_GMS2G_2)
}

func fGm2g(vals []*Value) Value {
	return joinUnits(vals, 2, qfourhundred, E_GM2G_1, E_GM2G_2)
}

func fHms2h(vals []*Value) Value {
	return joinUnits(vals, 3, qtwentyfour, E_HMS2H_1, E_HMS2H_2)
}

func fHm2h(vals []*Value) Value {
	// The errors are not E_HM2H_1 and E_HM2H_2, as in C.
	return joinUnits(vals, 2, qtwentyfour, E_H2HM_1, E_H2HM_2)
}

func fMmin(v1 *Value, v2 *Value) Value {
	var res Value
	rnd := numValue(itoq(16))
	modvalue(v1, v2, &rnd, &res)
	return res
}

func fNear(vals []*Number) *Number {
	eps := conf.epsilon
	if len(vals) == 3 {
		eps = vals[2]
		if !checkEpsilon(eps) {
			mathError("Invalid value for near epsilon: must be: 0 < epsilon < 1")
		}
	}
	return itoq(qnear(vals[0], vals[1], eps))
}

func fCfsim(vals []*Number) *Number {
	rnd := conf.cfsim
	if len(vals) > 1 {
		rnd = qtoi(vals[1])
	}
	return qcfsim(vals[0], rnd)
}

func fCfappr(vals []*Number) *Number {
	eps := conf.epsilon
	if len(vals) > 1 {
		eps = vals[1]
	}
	rnd := conf.cfappr
	if len(vals) > 2 {
		rnd = qtoi(vals[2])
	}
	return qcfappr(vals[0], eps, rnd)
}

func fCeil(val *Value) Value {
	var res Value
	tmp := numValue(qone)
	apprvalue(val, &tmp, &tmp, &res)
	return res
}

func fFloor(val *Value) Value {
	var res Value
	unit, rnd := numValue(qone), numValue(qzero)
	apprvalue(val, &unit, &rnd, &res)
	return res
}

func fSqrt(vals []*Value) Value {
	var result Value
	eps := optionalArg(vals, 1)
	rnd := optionalArg(vals, 2)
	sqrtvalue(vals[0], &eps, &rnd, &result)
	return result
}

func fRoot(vals []*Value) Value {
	eps := numValue(conf.epsilon)
	if len(vals) > 2 {
		eps = *vals[2]
	}
	if eps.vType != V_NUM || qiszero(eps.vNum()) {
		return errorValue(E_ROOT_3)
	}
	var result Value
	rootvalue(vals[0], vals[1], &eps, &result)
	return result
}

func fPower(vals []*Value) Value {
	eps := numValue(conf.epsilon)
	if len(vals) > 2 {
		eps = *vals[2]
	}
	if eps.vType != V_NUM || qisneg(eps.vNum()) || qiszero(eps.vNum()) {
		return errorValue(E_POWER_3)
	}
	var result Value
	powervalue(vals[0], vals[1], &eps, &result)
	return result
}

func fPolar(vals []*Value) Value {
	eps := conf.epsilon
	if len(vals) > 2 {
		if vals[2].vType != V_NUM || qisneg(vals[2].vNum()) || qiszero(vals[2].vNum()) {
			return errorValue(E_POLAR_2)
		}
		eps = vals[2].vNum()
	}
	if vals[0].vType != V_NUM || vals[1].vType != V_NUM {
		return errorValue(E_POLAR_1)
	}
	return complexValue(cPolar(vals[0].vNum(), vals[1].vNum(), eps))
}

// ilogValue returns the integer part of the logarithm of vp for the given
// base, or the error badArg if vp is not a number.
func ilogValue(vp *Value, base zvalue, badArg int) Value {
	switch vp.vType {
	case V_NUM:
		return numOrError(qilog(vp.vNum(), base), E_LOGINF)
	case V_COM:
		return numOrError(cIlog(vp.vCom(), base), E_LOGINF)
	}
	return errorValue(badArg)
}

func fIlog(v1 *Value, v2 *Value) Value {
	if v2.vType != V_NUM || qisfrac(v2.vNum()) || qiszero(v2.vNum()) || qisunit(v2.vNum()) {
		return errorValue(E_ILOGB)
	}
	return ilogValue(v1, v2.vNum().num, E_ILOG)
}

func fIlog2(vp *Value) Value {
	return ilogValue(vp, two, E_IBASE2_LOG)
}

func fIlog10(vp *Value) Value {
	return ilogValue(vp, ten, E_IBASE10_LOG)
}

func fFaccnt(val1 *Number, val2 *Number) *Number {
	if qisfrac(val1) || qisfrac(val2) {
		mathError("Non-integral argument for fcnt")
	}
	return itoq(zdivcount(val1.num, val2.num))
}

func fMatfill(vals []*Value) Value {
	if vals[0].vType != V_ADDR {
		return errorValue(E_MATFILL_1)
	}
	v1 := vals[0].vAddr()
	if v1.vSubtype&V_NOCOPYTO != 0 {
		return errorValue(E_MATFILL_3)
	}
	if v1.vType != V_MAT {
		return errorValue(E_MATFILL_2)
	}
	v2 := derefArg(vals[1])
	if v2.vSubtype&V_NOASSIGNFROM != 0 {
		return errorValue(E_MATFILL_4)
	}
	var v3 *Value
	if len(vals) == 3 {
		v3 = derefArg(vals[2])
		if v3.vSubtype&V_NOASSIGNFROM != 0 {
			return errorValue(E_MATFILL_4)
		}
	}
	matfill(v1.vMat(), v2, v3)
	return Value{}
}

func fMatsum(vp *Value) Value {
	if vp.vType != V_MAT {
		return errorValue(E_MATSUM)
	}
	var result Value
	matsum(vp.vMat(), &result)
	return result
}

func fIsident(vp *Value) Value {
	return boolValue(vp.vType == V_MAT && matisident(vp.vMat()))
}

func fMattrace(vp *Value) Value {
	if vp.vType != V_MAT {
		return errorValue(E_MATTRACE_1)
	}
	return mattrace(vp.vMat())
}

func fMattrans(vp *Value) Value {
	if vp.vType != V_MAT {
		return errorValue(E_MATTRANS_1)
	}
	if vp.vMat().mDim > 2 {
		return errorValue(E_MATTRANS_2)
	}
	return matValue(mattrans(vp.vMat()))
}

func fDet(vp *Value) Value {
	if vp.vType != V_MAT {
		return errorValue(E_DET_1)
	}
	return matdet(vp.vMat())
}

func fMatdim(vp *Value) Value {
	switch vp.vType {
	case V_OBJ:
		return numValue(itoq(vp.vObj().oActions.oaCount))
	case V_MAT:
		return numValue(itoq(vp.vMat().mDim))
	}
	return errorValue(E_MATDIM)
}

func fMatmin(v1 *Value, v2 *Value) Value {
	if v1.vType != V_MAT {
		return errorValue(E_MATMIN_1)
	}
	if v2.vType != V_NUM || qisfrac(v2.vNum()) || qisneg(v2.vNum()) || qiszero(v2.vNum()) {
		return errorValue(E_MATMIN_2)
	}
	i := qtoi(v2.vNum())
	if i > v1.vMat().mDim {
		return errorValue(E_MATMIN_3)
	}
	return numValue(itoq(v1.vMat().mMin[i-1]))
}

func fMatmax(v1 *Value, v2 *Value) Value {
	if v1.vType != V_MAT {
		return errorValue(E_MATMAX_1)
	}
	if v2.vType != V_NUM || qisfrac(v2.vNum()) || qisneg(v2.vNum()) || qiszero(v2.vNum()) {
		return errorValue(E_MATMAX_2)
	}
	i := qtoi(v2.vNum())
	if i > v1.vMat().mDim {
		return errorValue(E_MATMAX_3)
	}
	return numValue(itoq(v1.vMat().mMax[i-1]))
}

func fCp(v1 *Value, v2 *Value) Value {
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
	return matValue(matcross(m1, m2))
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
	if vp.vType != V_STR {
		return errorValue(E_STRLEN)
	}
	return numValue(itoq(len(vp.vStr().text())))
}

func fStrcmp(v1 *Value, v2 *Value) Value {
	if v1.vType != V_STR || v2.vType != V_STR {
		return errorValue(E_STRCMP)
	}
	return numValue(itoq(stringrel(v1.vStr(), v2.vStr())))
}

func fStrcasecmp(v1 *Value, v2 *Value) Value {
	if v1.vType != V_STR || v2.vType != V_STR {
		return errorValue(E_STRCASECMP)
	}
	return numValue(itoq(stringcaserel(v1.vStr(), v2.vStr())))
}

func fStrncmp(v1 *Value, v2 *Value, v3 *Value) Value {
	if v1.vType != V_STR || v2.vType != V_STR || v3.vType != V_NUM || qisneg(v3.vNum()) || qisfrac(v3.vNum()) || zge31b(v3.vNum().num) {
		return errorValue(E_STRNCMP)
	}
	n := qtoi(v3.vNum())
	return numValue(itoq(stringrel(strtrunc(v1.vStr(), n), strtrunc(v2.vStr(), n))))
}

func fStrncasecmp(v1 *Value, v2 *Value, v3 *Value) Value {
	if v1.vType != V_STR || v2.vType != V_STR || v3.vType != V_NUM || qisneg(v3.vNum()) || qisfrac(v3.vNum()) || zge31b(v3.vNum().num) {
		return errorValue(E_STRNCASECMP)
	}
	n := qtoi(v3.vNum())
	return numValue(itoq(stringcaserel(strtrunc(v1.vStr(), n), strtrunc(v2.vStr(), n))))
}

func fStrtoupper(vp *Value) Value {
	if vp.vType != V_STR {
		return errorValue(E_STRTOUPPER)
	}
	return strValue(stringtoupper(vp.vStr()))
}

func fStrtolower(vp *Value) Value {
	if vp.vType != V_STR {
		return errorValue(E_STRTOLOWER)
	}
	return strValue(stringtolower(vp.vStr()))
}

func fStrcat(vals []*Value) Value {
	var b []byte
	for _, vp := range vals {
		if vp.vType != V_STR {
			return errorValue(E_STRCAT)
		}
		b = append(b, vp.vStr().text()...)
	}
	if len(b) == 0 {
		return strValue(nullstring)
	}
	return strValue(&String{sStr: b})
}

func fStrcpy(v1 *Value, v2 *Value) Value {
	if v1.vType != V_STR || v2.vType != V_STR {
		return errorValue(E_STRCPY)
	}
	return strValue(stringcpy(v1.vStr(), v2.vStr()))
}

func fStrncpy(v1 *Value, v2 *Value, v3 *Value) Value {
	if v1.vType != V_STR || v2.vType != V_STR || v3.vType != V_NUM || qisfrac(v3.vNum()) || qisneg(v3.vNum()) {
		return errorValue(E_STRNCPY)
	}
	num := len(v2.vStr().sStr)
	if !zge31b(v3.vNum().num) {
		num = qtoi(v3.vNum())
	}
	return strValue(stringncpy(v1.vStr(), v2.vStr(), uint64(num)))
}

func fSubstr(v1 *Value, v2 *Value, v3 *Value) Value {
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
	start := max(qtoi(q1)-1, 0)
	ln := qtoi(q2)
	str := v1.vStr().sStr
	if start >= len(str) || ln == 0 {
		return strValue(nullstring)
	}
	str = str[start:]
	return strValue(newBytes(append([]byte(nil), str[:min(ln, len(str))]...)))
}

func fChar(vp *Value) Value {
	var ch byte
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
		ch = vp.vOctet().get()
	case V_STR:
		ch = vp.vStr().at(0)
	default:
		return errorValue(E_CHAR)
	}
	return strValue(charstring(int(ch)))
}

func fOrd(vp *Value) Value {
	switch vp.vType {
	case V_STR:
		return numValue(itoq(int(vp.vStr().at(0))))
	case V_OCTET:
		return numValue(itoq(int(vp.vOctet().get())))
	}
	return errorValue(E_ORD)
}

// ctypeTest tests the first character of a string, or an octet, with
// pred; e is the error for any other type.
func ctypeTest(vp *Value, e int, pred func(byte) bool) Value {
	var c byte
	switch vp.vType {
	case V_STR:
		c = vp.vStr().at(0)
	case V_OCTET:
		c = vp.vOctet().get()
	default:
		return errorValue(e)
	}
	return boolValue(pred(c))
}

func fIsupper(vp *Value) Value { return ctypeTest(vp, E_ISUPPER, isupper) }

func fIslower(vp *Value) Value { return ctypeTest(vp, E_ISLOWER, islower) }

func fIsalnum(vp *Value) Value { return ctypeTest(vp, E_ISALNUM, isalnum) }

func fIsalpha(vp *Value) Value { return ctypeTest(vp, E_ISALPHA, isalpha) }

func fIscntrl(vp *Value) Value { return ctypeTest(vp, E_ISCNTRL, iscntrl) }

func fIsdigit(vp *Value) Value { return ctypeTest(vp, E_ISDIGIT, isdigit) }

func fIsgraph(vp *Value) Value { return ctypeTest(vp, E_ISGRAPH, isgraph) }

func fIsprint(vp *Value) Value { return ctypeTest(vp, E_ISPRINT, isprint) }

func fIspunct(vp *Value) Value { return ctypeTest(vp, E_ISPUNCT, ispunct) }

func fIsspace(vp *Value) Value { return ctypeTest(vp, E_ISSPACE, isspace) }

func fIsxdigit(vp *Value) Value { return ctypeTest(vp, E_ISXDIGIT, isxdigit) }

func fProtect(vals []*Value) Value {
	v1 := vals[0]
	if v1.vType != V_NBLOCK && v1.vType != V_ADDR {
		return errorValue(E_PROTECT_1)
	}
	v1 = derefArg(v1)
	if len(vals) == 1 {
		if vals[0].vType == V_NBLOCK {
			return numValue(itoq(v1.vNblock().subtype))
		}
		return numValue(itoq(int(v1.vSubtype)))
	}
	v2 := derefArg(vals[1])
	if v2.vType != V_NUM || qisfrac(v2.vNum()) || zge16b(v2.vNum().num) {
		return errorValue(E_PROTECT_2)
	}
	i := qtoi(v2.vNum())
	depth := 0
	if len(vals) > 2 {
		v3 := derefArg(vals[2])
		if v3.vType != V_NUM || qisfrac(v3.vNum()) || qisneg(v3.vNum()) || zge31b(v3.vNum().num) {
			return errorValue(E_PROTECT_3)
		}
		depth = qtoi(v3.vNum())
	}
	protecttodepth(v1, i, depth)
	return Value{}
}

// fSize returns the number of elements of a value, or the length of a file.
// It is neither the sizeof nor the memsize of the value.
func fSize(vp *Value) Value {
	if vp.vType == V_FILE {
		return fFsize(vp)
	}
	return numValue(itoq(elmCount(vp)))
}

func fSizeof(vp *Value) Value {
	return numValue(itoq(int(lsizeof(vp))))
}

func fMemsize(vp *Value) Value {
	return numValue(itoq(int(memsize(vp))))
}

// searchErrs are the errors of search and rsearch that differ only in
// their number.
type searchErrs struct{ needle, start, end, endFrac, size int }

// searchRange checks the arguments of search and rsearch.  It returns the
// size of vals[0] and the positions vals[2] and vals[3], or nil for those
// that are not given.  Negative positions count from the end.  If e is not
// 0, it is the number of the error to return.
func searchRange(vals []*Value, errs searchErrs) (start, end, size *Number, e int) {
	v1, v2 := vals[0], vals[1]
	if (v1.vType == V_FILE || v1.vType == V_STR) && v2.vType != V_STR {
		return nil, nil, nil, errs.needle
	}
	if len(vals) > 2 && vals[2].vType != V_NULL {
		if vals[2].vType != V_NUM || qisfrac(vals[2].vNum()) {
			return nil, nil, nil, errs.start
		}
		start = vals[2].vNum()
	}
	if len(vals) > 3 && vals[3].vType != V_NULL {
		if vals[3].vType != V_NUM {
			return nil, nil, nil, errs.end
		}
		end = vals[3].vNum()
		if qisfrac(end) {
			return nil, nil, nil, errs.endFrac
		}
	}
	vsize := fSize(v1)
	if vsize.vType != V_NUM {
		return nil, nil, nil, errs.size
	}
	size = vsize.vNum()
	if start != nil && qisneg(start) {
		start = qqadd(size, start)
		if qisneg(start) {
			start = qzero
		}
	}
	if end != nil {
		if !qispos(end) {
			end = qqadd(size, end)
		} else if qrel(end, size) > 0 {
			end = size
		}
	}
	if v1.vType == V_FILE && (len(vals) == 2 || len(vals) == 4 && (start == nil || end == nil)) {
		// The current position stands for the start, unless only the end
		// is missing.
		var pos zvalue
		if ftellid(v1.vFile(), &pos) < 0 {
			return nil, nil, nil, errs.size
		}
		if len(vals) == 2 || end != nil {
			start = qzint(pos)
		} else {
			end = qzint(pos)
		}
	}
	return start, end, size, 0
}

func fSearch(vals []*Value) Value {
	start, end, size, e := searchRange(vals, searchErrs{
		needle: E_SEARCH_2, start: E_SEARCH_3, end: E_SEARCH_4, endFrac: E_SEARCH_4, size: E_SEARCH_5,
	})
	if e != 0 {
		return errorValue(e)
	}
	if start == nil {
		start = qzero
	}
	if end == nil {
		end = size
	}
	v1, v2 := vals[0], vals[1]
	var indx zvalue
	if v1.vType == V_FILE {
		last := zsub(end.num, utoz(uint64(len(v2.vStr().sStr))))
		switch i := fsearch(v1.vFile(), v2.vStr().text(), start.num, last, &indx); {
		case i == 0:
			return numValue(qzint(indx))
		case i == 2: // the empty string is found at once
			return numValue(start)
		case i == EOF:
			return errorValue(errno)
		case i < 0:
			return errorValue(E_SEARCH_6)
		}
		return Value{}
	}
	if qrel(start, end) >= 0 {
		return Value{}
	}
	lStart, lEnd := ztolong(start.num), ztolong(end.num)
	var i int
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
	if i != 0 {
		return Value{}
	}
	return numValue(qzint(indx))
}

func fRsearch(vals []*Value) Value {
	// The error for a fractional end is that of the start, as in C.
	start, end, size, e := searchRange(vals, searchErrs{
		needle: E_RSEARCH_2, start: E_RSEARCH_3, end: E_RSEARCH_4, endFrac: E_RSEARCH_3, size: E_RSEARCH_5,
	})
	if e != 0 {
		return errorValue(e)
	}
	v1, v2 := vals[0], vals[1]
	var indx zvalue
	if v1.vType == V_FILE {
		// Here end is the last position where the string can start.
		qlen := utoq(uint64(len(v2.vStr().sStr)))
		size = qsub(size, qlen)
		if len(vals) < 4 {
			start, end = nil, start
		} else {
			end = qsub(end, qlen)
		}
		if start == nil {
			start = qzero
		}
		if end == nil || qrel(end, size) > 0 {
			end = size
		}
		if qrel(start, end) > 0 {
			return Value{}
		}
		switch i := frsearch(v1.vFile(), v2.vStr().text(), end.num, start.num, &indx); {
		case i == 0:
			return numValue(qzint(indx))
		case i == EOF:
			return errorValue(errno)
		case i < 0:
			return errorValue(E_RSEARCH_6)
		}
		return Value{}
	}
	if len(vals) < 4 && start != nil {
		// A single position is that of the last element to look at.
		start, end = nil, qinc(start)
	}
	if start == nil {
		start = qzero
	}
	if end == nil {
		end = size
	}
	if qrel(start, end) >= 0 {
		return Value{}
	}
	lStart, lEnd := ztolong(start.num), ztolong(end.num)
	var i int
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
	if i != 0 {
		return Value{}
	}
	return numValue(qzint(indx))
}

func fList(vals []*Value) Value {
	lp := listalloc()
	for _, vp := range vals {
		insertlistlast(lp, vp)
	}
	return listValue(lp)
}

func fAssoc(vals []*Value) Value {
	result := Value{vType: V_ASSOC}
	result.setAssoc(assocalloc(0))
	return result
}

func fIndices(v1 *Value, v2 *Value) Value {
	if v2.vType != V_NUM || zge31b(v2.vNum().num) {
		return errorValue(E_INDICES_2)
	}
	var lp *List
	switch v1.vType {
	case V_ASSOC:
		lp = associndices(v1.vAssoc(), qtoi(v2.vNum()))
	case V_MAT:
		lp = matindices(v1.vMat(), qtoi(v2.vNum()))
	default:
		return errorValue(E_INDICES_1)
	}
	if lp == nil {
		return Value{}
	}
	return listValue(lp)
}

// listArg returns the list that vp is the address of.  If e is not 0, it is
// the number of the error to return: bad if vp is something else, or
// protected if elements cannot be added to or removed from the list.
func listArg(vp *Value, bad, protected int) (lp *List, e int) {
	if vp.vType != V_ADDR || vp.vAddr().vType != V_LIST {
		return nil, bad
	}
	if vp.vAddr().vSubtype&V_NOREALLOC != 0 {
		return nil, protected
	}
	return vp.vAddr().vList(), 0
}

func fListinsert(vals []*Value) Value {
	lp, e := listArg(vals[0], E_INSERT_1, E_LIST_1)
	if e != 0 {
		return errorValue(e)
	}
	v2 := derefArg(vals[1])
	if v2.vType != V_NUM || qisfrac(v2.vNum()) {
		return errorValue(E_INSERT_2)
	}
	pos := qtoi(v2.vNum())
	for i, vp := range vals[2:] {
		insertlistmiddle(lp, pos+i, derefArg(vp))
	}
	return Value{}
}

func fListpush(vals []*Value) Value {
	lp, e := listArg(vals[0], E_PUSH, E_LIST_3)
	if e != 0 {
		return errorValue(e)
	}
	for _, vp := range vals[1:] {
		insertlistfirst(lp, derefArg(vp))
	}
	return Value{}
}

func fListappend(vals []*Value) Value {
	lp, e := listArg(vals[0], E_APPEND, E_LIST_4)
	if e != 0 {
		return errorValue(e)
	}
	for _, vp := range vals[1:] {
		insertlistlast(lp, derefArg(vp))
	}
	return Value{}
}

func fListdelete(v1 *Value, v2 *Value) Value {
	lp, e := listArg(v1, E_DELETE_1, E_LIST_2)
	if e != 0 {
		return errorValue(e)
	}
	v2 = derefArg(v2)
	if v2.vType != V_NUM || qisfrac(v2.vNum()) {
		return errorValue(E_DELETE_2)
	}
	var result Value
	removelistmiddle(lp, qtoi(v2.vNum()), &result)
	return result
}

func fListpop(vp *Value) Value {
	lp, e := listArg(vp, E_POP, E_LIST_5)
	if e != 0 {
		return errorValue(e)
	}
	var result Value
	removelistfirst(lp, &result)
	return result
}

func fListremove(vp *Value) Value {
	lp, e := listArg(vp, E_REMOVE, E_LIST_6)
	if e != 0 {
		return errorValue(e)
	}
	var result Value
	removelistlast(lp, &result)
	return result
}

// fUsertime returns the current user time of calc in seconds.
func fUsertime() *Number {
	us, uu, _, _, ok := rusageTimes()
	if !ok {
		return qzero
	}
	return tvToQ(us, uu)
}

// fSystime returns the current kernel time of calc in seconds.
// This is the kernel mode time only.
func fSystime() *Number {
	_, _, ss, su, ok := rusageTimes()
	if !ok {
		return qzero
	}
	return tvToQ(ss, su)
}

// fRuntime returns the current user and kernel time of calc in seconds.
func fRuntime() *Number {
	us, uu, ss, su, ok := rusageTimes()
	if !ok {
		return qzero
	}
	return qqadd(tvToQ(us, uu), tvToQ(ss, su))
}

// fTime returns the number of seconds since the Epoch (00:00:00 1 Jan 1970 UTC).
func fTime() *Number {
	return itoq(int(time.Now().Unix()))
}

// fCtime returns the time in the format of ctime().
func fCtime() Value {
	return strValue(makenewstring(ctimeNow()))
}

// openModeError checks a mode for fopen: r, w or a, then + and b at most
// once in any order.  It returns 0 for a valid mode, badThird if the third
// character is wrong, and bad for other errors.
func openModeError(mode string, bad, badThird int) int {
	plusOrB := func(c byte) bool { return c == '+' || c == 'b' }
	switch c := at(mode, 0); {
	case c != 'r' && c != 'w' && c != 'a':
		return bad
	case len(mode) == 1:
		return 0
	case !plusOrB(mode[1]):
		return bad
	case len(mode) == 2:
		return 0
	case !plusOrB(mode[2]) || mode[1] == mode[2]:
		return badThird
	case len(mode) > 3:
		return bad
	}
	return 0
}

// openedFile returns the value for the result of openid or openpathid.
func openedFile(id int) Value {
	if id == FILEID_NONE {
		return errorValue(errno)
	}
	if id < 0 {
		return errorValue(-id)
	}
	return fileValue(id)
}

func fFopen(v1 *Value, v2 *Value) Value {
	if v1.vType != V_STR || v2.vType != V_STR {
		return errorValue(E_FOPEN_1)
	}
	mode := v2.vStr().text()
	if e := openModeError(mode, E_FOPEN_2, E_FOPEN_2); e != 0 {
		return errorValue(e)
	}
	errno = 0
	return openedFile(openid(v1.vStr().text(), mode))
}

func fFpathopen(vals []*Value) Value {
	if !allOfType(vals, V_STR) {
		return errorValue(E_FPATHOPEN_1)
	}
	mode := vals[1].vStr().text()
	if e := openModeError(mode, E_FPATHOPEN_2, E_FPATHOPEN_2); e != 0 {
		return errorValue(e)
	}
	path := calcpath
	if len(vals) == 3 {
		path = vals[2].vStr().text()
	}
	errno = 0
	return openedFile(openpathid(vals[0].vStr().text(), mode, path))
}

func fFreopen(vals []*Value) Value {
	if vals[0].vType != V_FILE {
		return errorValue(E_FREOPEN_1)
	}
	if vals[1].vType != V_STR {
		return errorValue(E_FREOPEN_2)
	}
	mode := vals[1].vStr().text()
	// The error for the third character is that of fopen, as in C.
	if e := openModeError(mode, E_FREOPEN_2, E_FOPEN_2); e != 0 {
		return errorValue(e)
	}
	errno = 0
	name := ""
	if len(vals) == 3 {
		if vals[2].vType != V_STR {
			return errorValue(E_FREOPEN_3)
		}
		name = vals[2].vStr().text()
	}
	if reopenid(vals[0].vFile(), mode, name) == FILEID_NONE {
		return errorValue(errno)
	}
	return Value{}
}

// allOfType reports whether all the values are of type typ.
func allOfType(vals []*Value, typ int) bool {
	for _, vp := range vals {
		if vp.vType != typ {
			return false
		}
	}
	return true
}

func fFclose(vals []*Value) Value {
	errno = 0
	if len(vals) == 0 {
		if closeall() < 0 {
			return errorValue(errno)
		}
		return Value{}
	}
	if !allOfType(vals, V_FILE) {
		return errorValue(E_FCLOSE_1)
	}
	for _, vp := range vals {
		if closeid(vp.vFile()) < 0 {
			return errorValue(E_REWIND_2)
		}
	}
	return Value{}
}

func fRm(vals []*Value) Value {
	if !allowWrite {
		return errorValue(E_WRPERM)
	}
	for _, v := range vals {
		if v.vType != V_STR || v.vStr().at(0) == 0 {
			return errorValue(E_RM_1)
		}
	}
	force := vals[0].vStr().text() == "-f"
	if force {
		vals = vals[1:]
	}
	for _, v := range vals {
		if err := os.Remove(v.vStr().text()); err != nil && !force {
			return errorValue(errnoOf(err))
		}
	}
	return Value{}
}

// errnumArg returns the error number that vp stands for: an error value, a
// name such as "E_STRING", or a number.  If e is not 0, it is the number of
// the error to return, one of the arguments.
func errnumArg(vp *Value, badType, badNum, badSym, frac int) (errnum, e int) {
	switch {
	case vp.vType <= 0:
		errnum, e = -vp.vType, badNum
	case vp.vType == V_STR:
		errnum, e = errsym2Errnum(vp.vStr().text()), badSym
	case vp.vType == V_NUM:
		if qisfrac(vp.vNum()) {
			return 0, frac
		}
		errnum, e = int(int32(qtoi(vp.vNum()))), badNum // an int in C
	default:
		return 0, badType
	}
	if !isValidErrnum(errnum) {
		return 0, e
	}
	return errnum, 0
}

func fError(vals []*Value) Value {
	if len(vals) == 0 {
		return errorValue(setErrno(NULL_ERRNUM))
	}
	errnum, e := errnumArg(vals[0], E_ERROR_1, E_ERROR_2, E_ERROR_3, E_ERROR_4)
	if e != 0 {
		return errorValue(e)
	}
	return errorValue(errnum)
}

func fErrno(vals []*Value) Value {
	newerr := NULL_ERRNUM // does not change errno
	if len(vals) > 0 {
		var e int
		newerr, e = errnumArg(vals[0], E_ERRNO_1, E_ERRNO_2, E_ERRNO_3, E_ERRNO_4)
		if e != 0 {
			return errorValue(e)
		}
	}
	return numValue(itoq(setErrno(newerr)))
}

func fStrerror(vals []*Value) Value {
	var errnum int
	if len(vals) == 0 {
		errnum = setErrno(NULL_ERRNUM)
	} else {
		var e int
		errnum, e = errnumArg(vals[0], E_STRERROR_1, E_STRERROR_2, E_STRERROR_3, E_STRERROR_5)
		if e != 0 {
			return errorValue(e)
		}
	}
	errmsg := errnum2Errmsg(errnum)
	if errmsg == "" {
		return errorValue(E_STRERROR_4)
	}
	return strValue(makenewstring(errmsg))
}

// fErrsym converts an error number to its name, and a name to its number.
func fErrsym(vp *Value) Value {
	if vp.vType > 0 && vp.vType != V_NUM && vp.vType != V_STR {
		return Value{}
	}
	errnum, e := errnumArg(vp, 0, E_ERRSYM_2, E_ERRSYM_3, E_ERRSYM_4)
	if e != 0 {
		return errorValue(e)
	}
	if vp.vType == V_STR {
		return numValue(itoq(errnum))
	}
	errsym := errnum2Errsym(errnum)
	if errsym == "" {
		return errorValue(E_ERRSYM_5)
	}
	return strValue(makenewstring(errsym))
}

func fErrcount(vals []*Value) Value {
	newcount := -1
	if len(vals) > 0 {
		vp := vals[0]
		if vp.vType != V_NUM || qisfrac(vp.vNum()) || qisneg(vp.vNum()) || zge31b(vp.vNum().num) {
			mathError("errcount argument out of range")
		}
		newcount = ztoi(vp.vNum().num)
	}
	oldcount := setErrcount(newcount)
	return numValue(itoq(oldcount))
}

func fErrmax(vals []*Value) Value {
	oldmax := errmax
	if len(vals) > 0 {
		vp := vals[0]
		if vp.vType != V_NUM || qisfrac(vp.vNum()) || zge31b(vp.vNum().num) || zltnegone(vp.vNum().num) {
			eprintf("Out-of-range arg for errmax ignored\n")
		} else {
			errmax = ztoi(vp.vNum().num)
		}
	}
	return numValue(itoq(oldmax))
}

func fStoponerror(vals []*Value) Value {
	oldval := stoponerror
	if len(vals) > 0 {
		vp := vals[0]
		if vp.vType != V_NUM || qisfrac(vp.vNum()) || zge31b(vp.vNum().num) || zltnegone(vp.vNum().num) {
			eprintf("Out-of-range arg for stoponerror ignored\n")
		} else {
			stoponerror = ztoi(vp.vNum().num)
		}
	}
	return numValue(itoq(oldval))
}

func fIserror(vp *Value) Value {
	return numValue(itoq(max(-vp.vType, 0)))
}

func fNewerror(vals []*Value) Value {
	str := ""
	if len(vals) > 0 && vals[0].vType == V_STR {
		str = vals[0].vStr().text()
	}
	if str == "" {
		str = "???"
	}
	if nexterrnum == E__USERDEF {
		initstr(&newerrorstr)
	}
	if index := findstr(&newerrorstr, str); index >= 0 {
		return errorValue(E__USERDEF + index)
	}
	if nexterrnum == E__USERMAX {
		mathError("Too many new error values")
	}
	errnum := nexterrnum
	nexterrnum++
	addstr(&newerrorstr, str)
	return errorValue(errnum)
}

func fFerror(vp *Value) Value {
	if vp.vType != V_FILE {
		return errorValue(E_FERROR_1)
	}
	return boolValue(errorid(vp.vFile()))
}

func fFeof(vp *Value) Value {
	if vp.vType != V_FILE {
		return errorValue(E_FEOF_1)
	}
	return boolValue(eofid(vp.vFile()))
}

func fFflush(vals []*Value) Value {
	errno = 0
	if !allOfType(vals, V_FILE) {
		return errorValue(E_FFLUSH)
	}
	i := 0
	if len(vals) == 0 {
		i = flushall()
	}
	for _, vp := range vals {
		i |= flushid(vp.vFile())
	}
	if i == EOF {
		return errorValue(errno)
	}
	return Value{}
}

func fFsize(vp *Value) Value {
	if vp.vType != V_FILE {
		return errorValue(E_FSIZE_1)
	}
	var ln zvalue
	switch getsize(vp.vFile(), &ln) {
	case 0:
		return numValue(qzint(ln))
	case EOF:
		return errorValue(errno)
	}
	return errorValue(E_FSIZE_2)
}

func fFseek(vals []*Value) Value {
	errno = 0
	if vals[0].vType != V_FILE {
		return errorValue(E_FSEEK_1)
	}
	if vals[1].vType != V_NUM || qisfrac(vals[1].vNum()) {
		return errorValue(E_FSEEK_2)
	}
	whence := 0
	if len(vals) == 3 {
		if vals[2].vType != V_NUM || qisfrac(vals[2].vNum()) || qisneg(vals[2].vNum()) {
			return errorValue(E_FSEEK_2)
		}
		whence = qtoi(vals[2].vNum())
		if whence > 2 {
			return errorValue(E_FSEEK_2)
		}
	}
	i := fseekid(vals[0].vFile(), vals[1].vNum().num, whence)
	if i == EOF {
		return errorValue(errno)
	}
	if i < 0 {
		return errorValue(E_FSEEK_3)
	}
	return Value{}
}

func fFtell(vp *Value) Value {
	errno = 0
	if vp.vType != V_FILE {
		return errorValue(E_FTELL_1)
	}
	var pos zvalue
	if ftellid(vp.vFile(), &pos) < 0 {
		return errorValue(E_FTELL_2)
	}
	return numValue(qzint(pos))
}

func fRewind(vals []*Value) Value {
	if len(vals) == 0 {
		rewindall()
		return Value{}
	}
	if !allOfType(vals, V_FILE) {
		return errorValue(E_REWIND_1)
	}
	for _, vp := range vals {
		if rewindid(vp.vFile()) != 0 {
			return errorValue(E_REWIND_2)
		}
	}
	return Value{}
}

func fFprintf(vals []*Value) Value {
	if vals[0].vType != V_FILE {
		return errorValue(E_FPRINTF_1)
	}
	if vals[1].vType != V_STR {
		return errorValue(E_FPRINTF_2)
	}
	if idprintf(vals[0].vFile(), vals[1].vStr().text(), vals[2:]) > 0 {
		return errorValue(E_FPRINTF_3)
	}
	return Value{}
}

// scanVar evaluates str, and stores the result in the variable that vp is
// the address of, if it is one.
func scanVar(str *String, vp *Value) {
	val := strValue(str)
	result := fEval(&val)
	if vp.vType == V_ADDR {
		*vp.vAddr() = result
	}
}

// strscan evaluates the words of s and stores the results in vals.  It
// returns the number of words used.
func strscan(s string, vals []*Value) int {
	n := 0
	for word := range strings.FieldsFuncSeq(s, func(r rune) bool { return r < 0x80 && isspace(byte(r)) }) {
		if n == len(vals) {
			break
		}
		scanVar(makenewstring(word), vals[n])
		n++
	}
	return n
}

// filescan evaluates words read from a file and stores the results in vals.
// It returns the number of words read, or EOF if reading fails.
func filescan(id int, vals []*Value) int {
	for n, vp := range vals {
		var str *String
		i := readid(id, 6, &str)
		if i == EOF {
			return n
		}
		if i > 0 {
			return EOF
		}
		scanVar(str, vp)
	}
	return len(vals)
}

func fScan(vals []*Value) Value {
	cp, ok := nextline()
	if !ok {
		return Value{}
	}
	return numValue(itoq(strscan(cp, vals)))
}

func fStrscan(vals []*Value) Value {
	vp := derefArg(vals[0])
	if vp.vType != V_STR {
		return errorValue(E_STRSCAN)
	}
	return numValue(itoq(strscan(vp.vStr().text(), vals[1:])))
}

func fFscan(vals []*Value) Value {
	errno = 0
	vp := derefArg(vals[0])
	if vp.vType != V_FILE {
		return errorValue(E_FSCAN_1)
	}
	i := filescan(vp.vFile(), vals[1:])
	if i == EOF {
		return errorValue(errno)
	}
	return numValue(itoq(i))
}

func fScanf(vals []*Value) Value {
	vp := derefArg(vals[0])
	if vp.vType != V_STR {
		return errorValue(E_SCANF_1)
	}
	if !allOfType(vals[1:], V_ADDR) {
		return errorValue(E_SCANF_2)
	}
	i := fscanfid(FILEID_STDIN, vp.vStr().text(), vals[1:])
	if i < 0 {
		return errorValue(E_SCANF_3)
	}
	return numValue(itoq(i))
}

func fStrscanf(vals []*Value) Value {
	errno = 0
	vp := derefArg(vals[0])
	if vp.vType != V_STR {
		return errorValue(E_STRSCANF_1)
	}
	vq := derefArg(vals[1])
	if vq.vType != V_STR {
		return errorValue(E_STRSCANF_2)
	}
	if !allOfType(vals[2:], V_ADDR) {
		return errorValue(E_STRSCANF_3)
	}
	i := scanfstr(vp.vStr().text(), vq.vStr().text(), vals[2:])
	if i == EOF {
		return errorValue(errno)
	}
	if i < 0 {
		return errorValue(E_STRSCANF_4)
	}
	return numValue(itoq(i))
}

func fFscanf(vals []*Value) Value {
	vp, sp := derefArg(vals[0]), derefArg(vals[1])
	if vp.vType != V_FILE {
		return errorValue(E_FSCANF_1)
	}
	if sp.vType != V_STR {
		return errorValue(E_FSCANF_2)
	}
	if !allOfType(vals[2:], V_ADDR) {
		return errorValue(E_FSCANF_3)
	}
	i := fscanfid(vp.vFile(), sp.vStr().text(), vals[2:])
	if i == EOF {
		return Value{}
	}
	if i < 0 {
		return errorValue(E_FSCANF_4)
	}
	return numValue(itoq(i))
}

// charArg returns the character given by a string or an integer, or false
// for other values.
func charArg(vp *Value) (byte, bool) {
	switch vp.vType {
	case V_STR:
		return vp.vStr().at(0), true
	case V_NUM:
		q := vp.vNum()
		if !qisint(q) {
			return 0, false
		}
		ch := byte(zword(q.num, 0))
		if qisneg(q) {
			ch = -ch
		}
		return ch, true
	}
	return 0, false
}

func fFputc(v1 *Value, v2 *Value) Value {
	if v1.vType != V_FILE {
		return errorValue(E_FPUTC_1)
	}
	ch, ok := charArg(v2)
	if !ok && v2.vType != V_NULL {
		return errorValue(E_FPUTC_2)
	}
	if idfputc(v1.vFile(), int(ch)) > 0 {
		return errorValue(E_FPUTC_3)
	}
	return Value{}
}

func fFputs(vals []*Value) Value {
	if vals[0].vType != V_FILE {
		return errorValue(E_FPUTS_1)
	}
	if !allOfType(vals[1:], V_STR) {
		return errorValue(E_FPUTS_2)
	}
	for _, vp := range vals[1:] {
		if idfputs(vals[0].vFile(), vp.vStr()) > 0 {
			return errorValue(E_FPUTS_3)
		}
	}
	return Value{}
}

func fFputstr(vals []*Value) Value {
	if vals[0].vType != V_FILE {
		return errorValue(E_FPUTSTR_1)
	}
	if !allOfType(vals[1:], V_STR) {
		return errorValue(E_FPUTSTR_2)
	}
	for _, vp := range vals[1:] {
		if idfputstr(vals[0].vFile(), vp.vStr().text()) > 0 {
			return errorValue(E_FPUTSTR_3)
		}
	}
	return Value{}
}

func fPrintf(vals []*Value) Value {
	if vals[0].vType != V_STR {
		return errorValue(E_PRINTF_1)
	}
	if idprintf(FILEID_STDOUT, vals[0].vStr().text(), vals[1:]) != 0 {
		return errorValue(E_PRINTF_2)
	}
	return Value{}
}

func fStrprintf(vals []*Value) Value {
	if vals[0].vType != V_STR {
		return errorValue(E_STRPRINTF_1)
	}
	mathDivertio()
	i := idprintf(FILEID_STDOUT, vals[0].vStr().text(), vals[1:])
	str := mathGetdivertedio()
	if i != 0 {
		return errorValue(E_STRPRINTF_2)
	}
	return strValue(makenewstring(str))
}

func fFgetc(vp *Value) Value {
	if vp.vType != V_FILE {
		return errorValue(E_FGETC_1)
	}
	switch ch := getcharid(vp.vFile()); ch {
	case -2:
		return errorValue(E_FGETC_2)
	case EOF:
		return Value{}
	default:
		return strValue(charstring(ch))
	}
}

func fUngetc(v1 *Value, v2 *Value) Value {
	errno = 0
	if v1.vType != V_FILE {
		return errorValue(E_UNGETC_1)
	}
	c, ok := charArg(v2)
	if !ok {
		return errorValue(E_UNGETC_2)
	}
	ch := int(c)
	if ch == 0xff && v2.vType == V_STR {
		ch = EOF // char is signed in C, so this cannot be pushed back
	}
	switch idungetc(v1.vFile(), ch) {
	case EOF:
		return errorValue(errno)
	case -2:
		return errorValue(E_UNGETC_3)
	}
	return Value{}
}

// readString reads a string from the file vp with the given flags of readid.
// It returns null at the end of the file, and else the errors badFile if vp
// is not a file and failed if it cannot be read.
func readString(vp *Value, flags, badFile, failed int) Value {
	if vp.vType != V_FILE {
		return errorValue(badFile)
	}
	var str *String
	i := readid(vp.vFile(), flags, &str)
	if i > 0 {
		return errorValue(failed)
	}
	if i != 0 {
		return Value{}
	}
	return strValue(str)
}

func fFgetline(vp *Value) Value { return readString(vp, 9, E_FGETLINE_1, E_FGETLINE_2) }

func fFgets(vp *Value) Value { return readString(vp, 1, E_FGETS_1, E_FGETS_2) }

func fFgetstr(vp *Value) Value { return readString(vp, 10, E_FGETSTR_1, E_FGETSTR_2) }

func fFgetfield(vp *Value) Value { return readString(vp, 14, E_FGETFIELD_1, E_FGETFIELD_2) }

func fFgetfile(vp *Value) Value {
	if vp.vType != V_FILE {
		return errorValue(E_FGETFILE_1)
	}
	var str *String
	switch readid(vp.vFile(), 0, &str) {
	case 0:
		return strValue(str)
	case 1:
		return errorValue(E_FGETFILE_2)
	case 3:
		return errorValue(E_FGETFILE_3)
	}
	return Value{}
}

func fFiles(vals []*Value) Value {
	if len(vals) == 0 {
		return numValue(itoq(MAXFILES))
	}
	if vals[0].vType != V_NUM || qisfrac(vals[0].vNum()) {
		return errorValue(E_FILES)
	}
	id := indexid(qtoi(vals[0].vNum()))
	if id == FILEID_NONE {
		return Value{}
	}
	return fileValue(id)
}

func fReverse(val *Value) Value {
	res := Value{vType: val.vType, vSubtype: val.vSubtype}
	switch val.vType {
	case V_MAT:
		res.setMat(matcopy(val.vMat()))
		matreverse(res.vMat())
	case V_LIST:
		res.setList(listcopy(val.vList()))
		listreverse(res.vList())
	case V_STR:
		res.setStr(stringneg(val.vStr()))
	default:
		mathError("Bad argument type for reverse")
	}
	return res
}

func fSort(val *Value) Value {
	res := Value{vType: val.vType, vSubtype: val.vSubtype}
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

func fJoin(vals []*Value) Value {
	lp := listalloc()
	for _, vp := range vals {
		if vp.vType != V_LIST {
			printf("Non-list argument for join\n")
			return Value{}
		}
		for ep := vp.vList().lFirst; ep != nil; ep = ep.eNext {
			insertlistlast(lp, &ep.eValue)
		}
	}
	return listValue(lp)
}

// segmentValue returns the elements n1 to n2 of a list or string, in reverse
// order if n1 > n2.
func segmentValue(vp *Value, n1, n2 int) Value {
	if vp.vType == V_LIST {
		return listValue(listsegment(vp.vList(), n1, n2))
	}
	return strValue(stringsegment(vp.vStr(), n1, n2))
}

// emptyLike returns an empty list or string, whichever vp is.
func emptyLike(vp *Value) Value {
	if vp.vType == V_LIST {
		return listValue(listalloc())
	}
	return strValue(nullstring)
}

func fHead(v1 *Value, v2 *Value) Value {
	if v2.vType != V_NUM || qisfrac(v2.vNum()) || zge31b(v2.vNum().num) {
		return errorValue(E_HEAD_2)
	}
	if v1.vType != V_LIST && v1.vType != V_STR {
		return errorValue(E_HEAD_1)
	}
	n := qtoi(v2.vNum())
	switch {
	case n > 0:
		return segmentValue(v1, 0, n-1)
	case n < 0:
		return segmentValue(v1, -n-1, 0)
	}
	return emptyLike(v1)
}

func fTail(v1 *Value, v2 *Value) Value {
	if v2.vType != V_NUM || qisfrac(v2.vNum()) || zge31b(v2.vNum().num) {
		return errorValue(E_TAIL_1)
	}
	if v1.vType != V_LIST && v1.vType != V_STR {
		return errorValue(E_TAIL_1)
	}
	n := qtoi(v2.vNum())
	size := elmCount(v1)
	switch {
	case n > 0:
		return segmentValue(v1, size-n, size-1)
	case n < 0:
		return segmentValue(v1, size-1, size+n)
	}
	return emptyLike(v1)
}

func fSegment(vals []*Value) Value {
	vp := vals[1]
	if vp.vType != V_NUM || qisfrac(vp.vNum()) || zge31b(vp.vNum().num) {
		return errorValue(E_SEG_2)
	}
	n1 := qtoi(vp.vNum())
	n2 := n1
	if len(vals) == 3 {
		vp = vals[2]
		if vp.vType != V_NUM || qisfrac(vp.vNum()) || zge31b(vp.vNum().num) {
			return errorValue(E_SEG_3)
		}
		n2 = qtoi(vp.vNum())
	}
	if vals[0].vType != V_LIST && vals[0].vType != V_STR {
		return errorValue(E_SEG_1)
	}
	return segmentValue(vals[0], n1, n2)
}

func fCmdbuf() Value {
	return strValue(makestring(cmdbuf))
}

func fGetenv(v1 *Value) Value {
	if v1.vType != V_STR {
		mathError("Non-string argument for getenv")
	}
	// Not getenv(): option -e does not apply here, and a variable may be
	// set but empty.
	str, ok := os.LookupEnv(v1.vStr().text())
	if !ok {
		return Value{}
	}
	return strValue(makenewstring(str))
}

func fIsatty(vp *Value) Value {
	return boolValue(vp.vType == V_FILE && isattyid(vp.vFile()) == 1)
}

func fCalcTty() Value {
	if !calcTty(0) {
		return errorValue(E_TTY)
	}
	return Value{}
}

func fInputlevel() Value {
	return numValue(itoq(inputlevel()))
}

func fCalclevel() Value {
	return numValue(itoq(calclevel()))
}

func fCalcpath() Value {
	return strValue(makenewstring(calcpath))
}

func fAccess(vals []*Value) Value {
	errno = 0
	if vals[0].vType != V_STR {
		return errorValue(E_ACCESS_1)
	}
	fname := vals[0].vStr().text()
	m := 0
	if len(vals) == 2 {
		switch vals[1].vType {
		case V_NUM:
			q := vals[1].vNum()
			if qisfrac(q) || qisneg(q) {
				return errorValue(E_ACCESS_2)
			}
			m = int(zword(q.num, 0) & 7)
		case V_STR:
			for _, ch := range []byte(vals[1].vStr().text()) {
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
	return Value{}
}

func fPutenv(vals []*Value) Value {
	var putenvStr string
	if len(vals) == 2 {
		if vals[0].vType != V_STR || vals[1].vType != V_STR {
			mathError("Non-string argument for putenv")
		}
		putenvStr = vals[0].vStr().text()
		if len(putenvStr) == len(vals[0].vStr().sStr) {
			putenvStr += "=" + vals[1].vStr().text()
		} // else a NUL character ends the string before the =
	} else {
		if vals[0].vType != V_STR {
			mathError("Non-string argument for putenv")
		}
		if !strings.Contains(vals[0].vStr().text(), "=") {
			mathError("putenv single arg string missing =")
		}
		putenvStr = vals[0].vStr().text()
	}
	return numValue(itoq(mallocedPutenv(putenvStr)))
}

func fStrpos(haystack *Value, needle *Value) Value {
	if haystack.vType != V_STR || needle.vType != V_STR {
		mathError("Non-string argument for index")
	}
	return numValue(itoq(strings.Index(haystack.vStr().text(), needle.vStr().text()) + 1))
}

func fSystem(vp *Value) Value {
	if vp.vType != V_STR {
		mathError("Non-string argument for system")
	}
	if !allowExec {
		mathError("execution disallowed by -m")
	}
	if conf.calcDebug&CALCDBG_SYSTEM != 0 {
		printf("%s\n", vp.vStr().text())
	}
	return numValue(itoq(system(vp.vStr().text())))
}

// fSleep sleeps for a number of seconds, 1 by default.  If it is interrupted,
// it returns the number of whole seconds left.
func fSleep(vals []*Value) Value {
	secs := 1
	if len(vals) > 0 {
		if vals[0].vType != V_NUM || qisneg(vals[0].vNum()) {
			return errorValue(E_SLEEP)
		}
		q := vals[0].vNum()
		if !qisint(q) {
			usecs := qint(qscale(q, 20)) // 2^20 is near enough to a million
			if zge31b(usecs.num) {
				return errorValue(E_SLEEP)
			}
			usleep(ztoi(usecs.num))
			return Value{}
		}
		if zge31b(q.num) {
			return errorValue(E_SLEEP)
		}
		secs = ztoi(q.num)
	}
	left := csleep(secs)
	if left == 0 {
		return Value{}
	}
	return numValue(itoq(left))
}

// baseMode returns the output mode for an argument of base or base2.
func baseMode(q *Number) int {
	if qisfrac(q) {
		return MODE_FRAC
	}
	if zhalves(q.num) > 64/32 {
		return MODE_EXP
	}
	switch qtoi(q) {
	case 0:
		return MODE2_OFF
	case -10:
		return MODE_INT
	case 2:
		return MODE_BINARY
	case 8:
		return MODE_OCTAL
	case 10:
		return MODE_REAL
	case 16:
		return MODE_HEX
	case 1000:
		return MODE_ENG
	}
	mathError("Unsupported base")
	return 0
}

// fBase sets the default output base, or mode, and returns the old one.
func fBase(vals []*Number) *Number {
	if len(vals) != 1 {
		return baseValue(conf.outmode)
	}
	mode := baseMode(vals[0])
	if mode == MODE2_OFF {
		mathError("Unsupported base")
	}
	return baseValue(mathSetmode(mode))
}

// fBase2 sets the secondary output base, or mode, and returns the old one.
func fBase2(vals []*Number) *Number {
	if len(vals) != 1 {
		return baseValue(conf.outmode2)
	}
	return baseValue(mathSetmode2(baseMode(vals[0])))
}

// baseValue returns the number that stands for an output mode in base and
// base2.
func baseValue(mode int) *Number {
	switch mode {
	case MODE_DEFAULT, MODE_REAL:
		return itoq(10)
	case MODE_FRAC:
		return &Number{one, itoz(3)}
	case MODE_INT:
		return itoq(-10)
	case MODE_EXP:
		return qzint(ztenpow(20))
	case MODE_ENG:
		return itoq(1000)
	case MODE_HEX:
		return itoq(16)
	case MODE_OCTAL:
		return itoq(8)
	case MODE_BINARY:
		return itoq(2)
	}
	return itoq(0)
}

func fCustom(vals []*Value) Value {
	if !allowCustom {
		tab := ""
		if conf.tabOk {
			tab = "\t"
		}
		eprintf("%sCalc must be run with a -C argument to use custom function\n", tab)
		return errorValue(E_CUSTOM_ERROR)
	}
	if len(vals) == 0 {
		showcustom()
		return Value{}
	}
	if vals[0].vType != V_STR {
		mathError("custom: 1st arg not a string name")
	}
	return custom(vals[0].vStr().text(), vals[1:])
}

// fBlk creates or reallocates a block:
//
//	blk([block or name of a named block, ] [length [, chunksize]])
func fBlk(vals []*Value) Value {
	var vp *Value
	if len(vals) > 0 {
		switch vals[0].vType {
		case V_STR, V_NBLOCK, V_BLOCK:
			vp, vals = vals[0], vals[1:]
		}
	}
	// The default is the old length and chunk size, if there is one.
	ln, chunk := -1, -1
	if len(vals) > 0 && vals[0].vType != V_NULL {
		if vals[0].vType != V_NUM || qisfrac(vals[0].vNum()) {
			return errorValue(E_BLK_1)
		}
		if qisneg(vals[0].vNum()) || zge31b(vals[0].vNum().num) {
			return errorValue(E_BLK_2)
		}
		ln = qtoi(vals[0].vNum())
	}
	if len(vals) > 1 && vals[1].vType != V_NULL {
		if vals[1].vType != V_NUM || qisfrac(vals[1].vNum()) {
			return errorValue(E_BLK_3)
		}
		if qisneg(vals[1].vNum()) || zge31b(vals[1].vNum().num) {
			return errorValue(E_BLK_4)
		}
		chunk = qtoi(vals[1].vNum())
	}
	switch {
	case vp == nil:
		return blockValue(blkalloc(ln, chunk))
	case vp.vType == V_BLOCK:
		return blockValue(copyrealloc(vp.vBlock(), ln, chunk))
	case vp.vType == V_NBLOCK:
		return nblockValue(reallocnblock(vp.vNblock().id, ln, chunk))
	}
	name := vp.vStr().text()
	if id := findnblockid(name); id >= 0 {
		return nblockValue(reallocnblock(id, ln, chunk))
	}
	return nblockValue(createnblock(name, ln, chunk))
}

func fBlkfree(vp *Value) Value {
	var id int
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
	if e := removenblock(id); e != 0 {
		return errorValue(e)
	}
	return Value{}
}

func fBlocks(vals []*Value) Value {
	if len(vals) == 0 {
		return numValue(itoq(countnblocks()))
	}
	if vals[0].vType != V_NUM || qisfrac(vals[0].vNum()) {
		return errorValue(E_BLOCKS_1)
	}
	nblk := findnblock(int(int32(qtoi(vals[0].vNum())))) // an int in C
	if nblk == nil {
		return errorValue(E_BLOCKS_2)
	}
	return nblockValue(nblk)
}

func fFree(vals []*Value) Value {
	for _, val := range vals {
		if val.vType == V_ADDR {
			if val.vAddr().vType == V_NUM {
				markFreed(val.vAddr().vNum())
			}
			freevalue(val.vAddr())
		}
	}
	return Value{}
}

func fFreeglobals() Value {
	freeglobals()
	return Value{}
}

func fFreeredc() Value {
	freeredcdata()
	return Value{}
}

func fFreestatics() Value {
	freestatics()
	return Value{}
}

// fCopy copies num consecutive items of src, from index ssi on, to dst, from
// index dsi on:
//
//	copy(src, dst [, ssi [, num [, dsi]]])
func fCopy(vals []*Value) Value {
	ssi := 0
	num := -1
	dsi := -1
	// optional stores the integer argument i in p, if it is given, or
	// returns an error code: bad if it is not a count, big if it is too large.
	optional := func(i int, p *int, bad, big int) int {
		if i >= len(vals) || vals[i].vType == V_NULL {
			return 0
		}
		if vals[i].vType != V_NUM || qisfrac(vals[i].vNum()) || qisneg(vals[i].vNum()) {
			return bad
		}
		if zge31b(vals[i].vNum().num) {
			return big
		}
		*p = qtoi(vals[i].vNum())
		return 0
	}
	if e := optional(4, &dsi, E_COPY_06, E_COPY_07); e != 0 {
		return errorValue(e)
	}
	if e := optional(3, &num, E_COPY_01, E_COPY_02); e != 0 {
		return errorValue(e)
	}
	if e := optional(2, &ssi, E_COPY_04, E_COPY_05); e != 0 {
		return errorValue(e)
	}
	if e := copystod(vals[0], ssi, num, vals[1], dsi); e > 0 {
		return errorValue(e)
	}
	return Value{}
}

// fBlkcpy is fCopy with the arguments in another order:
//
//	blkcpy(dst, src [, num [, dsi [, ssi]]])
func fBlkcpy(vals []*Value) Value {
	// copy() takes the source first, and its arguments may be null.
	var null Value
	args := []*Value{vals[1], vals[0], &null, &null, &null}
	if len(vals) > 2 {
		args[3] = vals[2]
	}
	if len(vals) > 3 {
		args[4] = vals[3]
	}
	if len(vals) > 4 {
		args[2] = vals[4]
	}
	return fCopy(args)
}

// fSha1 returns a new hash state without arguments, the final hash if the
// only argument is a hash state, and else the state after hashing the
// arguments, starting from the first one if it is a hash state.
func fSha1(vals []*Value) Value {
	var state *Hash
	if len(vals) > 0 && vals[0].vType == V_HASH && vals[0].vHash().hashtype == SHA1_HASH_TYPE {
		state = hashCopy(vals[0].vHash())
		vals = vals[1:]
		if len(vals) == 0 {
			return numValue(qzint(hashFinal(state)))
		}
	} else {
		state = hashInit(SHA1_HASH_TYPE)
	}
	for _, vp := range vals {
		state = hashValue(SHA1_HASH_TYPE, vp, state)
	}
	result := Value{vType: V_HASH}
	result.setHash(state)
	return result
}

// fArgv returns the number of arguments, or one of them.  Argument 0 is the
// name of the program or script.
func fArgv(vals []*Value) Value {
	if len(vals) == 0 {
		return numValue(itoq(len(argvValue) + 1))
	}
	if vals[0].vType != V_NUM || qisfrac(vals[0].vNum()) || qisneg(vals[0].vNum()) || zge31b(vals[0].vNum().num) {
		mathError("argv argument must be a integer [0,2^31)")
	}
	arg := qtoi(vals[0].vNum())
	switch {
	case arg == 0 && scriptName != "":
		return strValue(makenewstring(scriptName))
	case arg > 0 && arg <= len(argvValue):
		return strValue(makestring(argvValue[arg-1]))
	}
	return Value{}
}

func fVersion() Value {
	return strValue(makestring(version()))
}

// trigValue calls the real or complex form of a function for vals[0], with
// the optional tolerance vals[1].  The errors are for a bad tolerance, a bad
// type of argument and a function without a result.
func trigValue(vals []*Value, qf numFunc, cf comFunc, badEps, badType, failed int) Value {
	eps, ok := epsilonArg(vals, 1)
	if !ok {
		return errorValue(badEps)
	}
	switch vals[0].vType {
	case V_NUM:
		return numValue(qf(vals[0].vNum(), eps))
	case V_COM:
		return comOrError(cf(vals[0].vCom(), eps), failed)
	}
	return errorValue(badType)
}

// inverseTrigValue is trigValue for functions that have a complex result for
// some real arguments, for which qf returns nil.  As in C, such an argument
// is itself changed to a complex value, even if it is a variable.
func inverseTrigValue(vals []*Value, qf numFunc, cf comFunc, badEps, badType, failed int) Value {
	eps, ok := epsilonArg(vals, 1)
	if !ok {
		return errorValue(badEps)
	}
	vp := vals[0]
	if vp.vType == V_NUM {
		if q := qf(vp.vNum(), eps); q != nil {
			return numValue(q)
		}
		vp.setCom(qqtoc(vp.vNum(), qzero))
		vp.vType = V_COM
	}
	if vp.vType != V_COM {
		return errorValue(badType)
	}
	return comOrError(cf(vp.vCom(), eps), failed)
}

// fVersin returns the versed sine.
func fVersin(vals []*Value) Value {
	return trigValue(vals, qversin, cVersin, E_VERSIN_1, E_VERSIN_2, E_VERSIN_3)
}

// fAversin returns the inverse of the versed sine.
func fAversin(vals []*Value) Value {
	return inverseTrigValue(vals, qaversinOrNULL, cAversin, E_AVERSIN_1, E_AVERSIN_2, E_AVERSIN_3)
}

// fCoversin returns the coversed sine.
func fCoversin(vals []*Value) Value {
	return trigValue(vals, qcoversin, cCoversin, E_COVERSIN_1, E_COVERSIN_2, E_COVERSIN_3)
}

// fAcoversin returns the inverse of the coversed sine.
func fAcoversin(vals []*Value) Value {
	return inverseTrigValue(vals, qacoversinOrNULL, cAcoversin, E_ACOVERSIN_1, E_ACOVERSIN_2, E_ACOVERSIN_3)
}

// fVercos returns the versed cosine.
func fVercos(vals []*Value) Value {
	return trigValue(vals, qvercos, cVercos, E_VERCOS_1, E_VERCOS_2, E_VERCOS_3)
}

// fAvercos returns the inverse of the versed cosine.
func fAvercos(vals []*Value) Value {
	return inverseTrigValue(vals, qavercosOrNULL, cAvercos, E_AVERCOS_1, E_AVERCOS_2, E_AVERCOS_3)
}

// fCovercos returns the coversed cosine.
func fCovercos(vals []*Value) Value {
	return trigValue(vals, qcovercos, cCovercos, E_COVERCOS_1, E_COVERCOS_2, E_COVERCOS_3)
}

// fAcovercos returns the inverse of the coversed cosine.
func fAcovercos(vals []*Value) Value {
	return inverseTrigValue(vals, qacovercosOrNULL, cAcovercos, E_ACOVERCOS_1, E_ACOVERCOS_2, E_ACOVERCOS_3)
}

// fHaversin returns the half versed sine.
func fHaversin(vals []*Value) Value {
	return trigValue(vals, qhaversin, cHaversin, E_HAVERSIN_1, E_HAVERSIN_2, E_HAVERSIN_3)
}

// fAhaversin returns the inverse of the half versed sine.
func fAhaversin(vals []*Value) Value {
	return inverseTrigValue(vals, qahaversinOrNULL, cAhaversin, E_AHAVERSIN_1, E_AHAVERSIN_2, E_AHAVERSIN_3)
}

// fHacoversin returns the half coversed sine.
func fHacoversin(vals []*Value) Value {
	return trigValue(vals, qhacoversin, cHacoversin, E_HACOVERSIN_1, E_HACOVERSIN_2, E_HACOVERSIN_3)
}

// fAhacoversin returns the inverse of the half coversed sine.
func fAhacoversin(vals []*Value) Value {
	return inverseTrigValue(vals, qahacoversinOrNULL, cAhacoversin, E_AHACOVERSIN_1, E_AHACOVERSIN_2, E_AHACOVERSIN_3)
}

// fHavercos returns the half versed cosine.
func fHavercos(vals []*Value) Value {
	return trigValue(vals, qhavercos, cHavercos, E_HAVERCOS_1, E_HAVERCOS_2, E_HAVERCOS_3)
}

// fAhavercos returns the inverse of the half versed cosine.
func fAhavercos(vals []*Value) Value {
	return inverseTrigValue(vals, qahavercosOrNULL, cAhavercos, E_AHAVERCOS_1, E_AHAVERCOS_2, E_AHAVERCOS_3)
}

// fHacovercos returns the half coversed cosine.
func fHacovercos(vals []*Value) Value {
	return trigValue(vals, qhacovercos, cHacovercos, E_HACOVERCOS_1, E_HACOVERCOS_2, E_HACOVERCOS_3)
}

// fAhacovercos returns the inverse of the half coversed cosine.
func fAhacovercos(vals []*Value) Value {
	return inverseTrigValue(vals, qahacovercosOrNULL, cAhacovercos, E_AHACOVERCOS_1, E_AHACOVERCOS_2, E_AHACOVERCOS_3)
}

// fExsec returns the exterior secant.
func fExsec(vals []*Value) Value {
	return trigValue(vals, qexsec, cExsec, E_EXSEC_1, E_EXSEC_2, E_EXSEC_3)
}

// fAexsec returns the inverse of the exterior secant.
func fAexsec(vals []*Value) Value {
	if _, ok := epsilonArg(vals, 1); ok && vals[0].vType == V_NUM && qisnegone(vals[0].vNum()) {
		return errorValue(E_AEXSEC_3)
	}
	return inverseTrigValue(vals, qaexsecOrNULL, cAexsec, E_AEXSEC_1, E_AEXSEC_2, E_AEXSEC_3)
}

// fExcsc returns the exterior cosecant.
func fExcsc(vals []*Value) Value {
	if _, ok := epsilonArg(vals, 1); ok && isZeroArg(vals[0]) {
		return errorValue(E_EXCSC_3)
	}
	return trigValue(vals, qexcsc, cExcsc, E_EXCSC_1, E_EXCSC_2, E_EXCSC_4)
}

// fAexcsc returns the inverse of the exterior cosecant.
func fAexcsc(vals []*Value) Value {
	if _, ok := epsilonArg(vals, 1); ok && vals[0].vType == V_NUM && qisnegone(vals[0].vNum()) {
		return errorValue(E_AEXCSC_3)
	}
	return inverseTrigValue(vals, qaexcscOrNULL, cAexcsc, E_AEXCSC_1, E_AEXCSC_2, E_AEXCSC_3)
}

// fCrd returns the chord of a unit circle.
func fCrd(vals []*Value) Value {
	return trigValue(vals, qcrd, cCrd, E_CRD_1, E_CRD_2, E_CRD_3)
}

// fAcrd returns the inverse of the chord of a unit circle.
func fAcrd(vals []*Value) Value {
	return inverseTrigValue(vals, qacrdOrNULL, cAcrd, E_ACRD_1, E_ACRD_2, E_ACRD_3)
}

// fCas returns the cosine plus the sine.
func fCas(vals []*Value) Value {
	return trigValue(vals, qcas, cCas, E_CAS_1, E_CAS_2, E_CAS_3)
}

// fCis returns cos(x) + i*sin(x), Euler's formula.
func fCis(vals []*Value) Value {
	eps, ok := epsilonArg(vals, 1)
	if !ok {
		return errorValue(E_CIS_1)
	}
	switch vals[0].vType {
	case V_NUM:
		return comOrError(cCis(qToC(vals[0].vNum()), eps), E_CIS_3)
	case V_COM:
		return comOrError(cCis(vals[0].vCom(), eps), E_CIS_3)
	}
	return errorValue(E_CIS_2)
}

// showerrors shows the error values created by newerror(str).
func showerrors() {
	if nexterrnum == E__USERDEF {
		printf("No new error-values created\n")
	}
	for i := E__USERDEF; i < nexterrnum; i++ {
		printf("%d: %s\n", i, namestr(&newerrorstr, i-E__USERDEF))
	}
}

// mallocedPutenv sets the environment variable given by str, of the form
// name=value.  It returns 0, or -1 if it fails.
func mallocedPutenv(str string) int {
	k, v, ok := strings.Cut(str, "=")
	if !ok {
		mathError("malloced_putenv = not found in string!!")
	}
	if k == "" {
		mathError("malloced_putenv = is first character in string!!")
	}
	if os.Setenv(k, v) != nil {
		return -1
	}
	return 0
}

func fModify(v1 *Value, v2 *Value) Value {
	if v1.vType != V_ADDR {
		return errorValue(E_MODIFY_1)
	}
	v1 = v1.vAddr()
	v2 = derefArg(v2)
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
	// modify replaces a value by the result of the function for it.
	modify := func(vp *Value) {
		subtype := vp.vSubtype
		sp++
		*stk(0) = *vp
		calculate(fp, 1)
		stk(0).vSubtype |= subtype
		*vp = *popv()
	}
	switch v1.vType {
	case V_LIST:
		for ep := v1.vList().lFirst; ep != nil; ep = ep.eNext {
			modify(&ep.eValue)
		}
	case V_MAT:
		tbl := v1.vMat().mTable[:v1.vMat().mSize]
		for i := range tbl {
			modify(&tbl[i])
		}
	case V_OBJ:
		tbl := v1.vObj().oTable[:v1.vObj().oActions.oaCount]
		for i := range tbl {
			modify(&tbl[i])
		}
	default:
		return errorValue(E_MODIFY_5)
	}
	return Value{}
}

// calcTest calls the user function fp with a copy of vp, and returns the
// truth value of the result.
func calcTest(fp *Func, vp *Value) bool {
	sp++
	copyvalue(vp, stk(0))
	calculate(fp, 1)
	ok := testvalue(stk(0))
	sp--
	return ok
}

func fForall(v1 *Value, v2 *Value) Value {
	if v2.vType != V_STR {
		mathError("Non-string second argument for forall")
	}
	fp := findfunc(adduserfunc(v2.vStr().text()))
	if fp == nil {
		mathError("Undefined function for forall")
	}
	switch v1.vType {
	case V_LIST:
		for ep := v1.vList().lFirst; ep != nil; ep = ep.eNext {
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
	return Value{}
}

func fSelect(v1 *Value, v2 *Value) Value {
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
	for ep := v1.vList().lFirst; ep != nil; ep = ep.eNext {
		if calcTest(fp, &ep.eValue) {
			insertlistlast(lp, &ep.eValue)
		}
	}
	return listValue(lp)
}

func fCount(v1 *Value, v2 *Value) Value {
	if v2.vType != V_STR {
		mathError("Non-string second argument for select")
	}
	fp := findfunc(adduserfunc(v2.vStr().text()))
	if fp == nil {
		mathError("Undefined function for select")
	}
	n := 0
	switch v1.vType {
	case V_LIST:
		for ep := v1.vList().lFirst; ep != nil; ep = ep.eNext {
			if calcTest(fp, &ep.eValue) {
				n++
			}
		}
	case V_MAT:
		tbl := v1.vMat().mTable[:v1.vMat().mSize]
		for i := range tbl {
			if calcTest(fp, &tbl[i]) {
				n++
			}
		}
	default:
		mathError("Bad argument type for count")
	}
	return numValue(itoq(n))
}

func fMakelist(v1 *Value) Value {
	if v1.vType != V_NUM || qisfrac(v1.vNum()) || qisneg(v1.vNum()) {
		mathError("Bad argument for makelist")
	}
	if zge31b(v1.vNum().num) {
		mathError("makelist count >= 2^31")
	}
	lp := listalloc()
	var null Value
	for range qtoi(v1.vNum()) {
		insertlistlast(lp, &null)
	}
	return listValue(lp)
}

func fRandperm(val *Value) Value {
	res := Value{vType: val.vType}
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

package calc

import "slices"

// builtin describes a builtin function.
type builtin struct {
	name    string
	minargs int
	maxargs int
	flags   int
	opcode  int
	numfunc any // function of numbers
	valfunc any // function of values
	desc    string
}

const (
	IN = 1024 // maximum number of arguments
	FE = 0x01 // the last argument is epsilon, conf.epsilon if missing
	FA = 0x02 // pass addresses of arguments
)

var builtins []builtin

func init() {
	builtins = []builtin{
		{"abs", 1, 2, 0, OP_ABS, nil, nil, "absolute value, within accuracy b"},
		{"access", 1, 2, 0, OP_NOP, nil, fAccess, "determine accessibility of file a for mode b"},
		{"acos", 1, 2, 0, OP_NOP, nil, fAcos, "inverse cosine of a, within accuracy b"},
		{"acosh", 1, 2, 0, OP_NOP, nil, fAcosh, "inverse hyperbolic cosine of a, within accuracy b"},
		{"acot", 1, 2, 0, OP_NOP, nil, fAcot, "inverse cotangent of a, within accuracy b"},
		{"acoth", 1, 2, 0, OP_NOP, nil, fAcoth, "inverse hyperbolic cotangent of a, within accuracy b"},
		{"acovercos", 1, 2, 0, OP_NOP, nil, fAcovercos, "inverse coversed cosine of a, within accuracy b"},
		{"acoversin", 1, 2, 0, OP_NOP, nil, fAcoversin, "inverse coversed sine of a, within accuracy b"},
		{"acrd", 1, 2, 0, OP_NOP, nil, fAcrd, "angle of unit circle chord with length a, within accuracy b"},
		{"acsc", 1, 2, 0, OP_NOP, nil, fAcsc, "inverse cosecant of a, within accuracy b"},
		{"acsch", 1, 2, 0, OP_NOP, nil, fAcsch, "inverse csch of a, within accuracy b"},
		{"aexcsc", 1, 2, 0, OP_NOP, nil, fAexcsc, "inverse exterior cosecant of a, within accuracy b"},
		{"aexsec", 1, 2, 0, OP_NOP, nil, fAexsec, "inverse exterior secant of a, within accuracy b"},
		{"agd", 1, 2, 0, OP_NOP, nil, fAgd, "inverse Gudermannian function"},
		{"ahacovercos", 1, 2, 0, OP_NOP, nil, fAhacovercos, "inverse half coversed cosine of a, within accuracy b"},
		{"ahacoversin", 1, 2, 0, OP_NOP, nil, fAhacoversin, "inverse half coversed sine of a, within accuracy b"},
		{"ahavercos", 1, 2, 0, OP_NOP, nil, fAhavercos, "inverse half versed cosine of a, within accuracy b"},
		{"ahaversin", 1, 2, 0, OP_NOP, nil, fAhaversin, "inverse half versed sine of a, within accuracy b"},
		{"append", 1, IN, FA, OP_NOP, nil, fListappend, "append values to end of list"},
		{"appr", 1, 3, 0, OP_NOP, nil, fAppr, "approximate a by multiple of b using rounding c"},
		{"arg", 1, 2, 0, OP_NOP, nil, fArg, "argument (the angle) of complex number"},
		{"argv", 0, 1, 0, OP_NOP, nil, fArgv, "calc argc or argv string"},
		{"asec", 1, 2, 0, OP_NOP, nil, fAsec, "inverse secant of a, within accuracy b"},
		{"asech", 1, 2, 0, OP_NOP, nil, fAsech, "inverse hyperbolic secant of a, within accuracy b"},
		{"asin", 1, 2, 0, OP_NOP, nil, fAsin, "inverse sine of a, within accuracy b"},
		{"asinh", 1, 2, 0, OP_NOP, nil, fAsinh, "inverse hyperbolic sine of a, within accuracy b"},
		{"assoc", 0, 0, 0, OP_NOP, nil, fAssoc, "create new association array"},
		{"atan", 1, 2, 0, OP_NOP, nil, fAtan, "inverse tangent of a, within accuracy b"},
		{"atan2", 2, 3, FE, OP_NOP, qatan2, nil, "angle to point (b,a) within accuracy c"},
		{"atanh", 1, 2, 0, OP_NOP, nil, fAtanh, "inverse hyperbolic tangent of a, within accuracy b"},
		{"avercos", 1, 2, 0, OP_NOP, nil, fAvercos, "inverse versed cosine of a, within accuracy b"},
		{"aversin", 1, 2, 0, OP_NOP, nil, fAversin, "inverse versed sine of a, within accuracy b"},
		{"avg", 0, IN, 0, OP_NOP, nil, fAvg, "arithmetic mean of values"},
		{"base", 0, 1, 0, OP_NOP, fBase, nil, "set default output base"},
		{"base2", 0, 1, 0, OP_NOP, fBase2, nil, "set default secondary output base"},
		{"bernoulli", 1, 1, 0, OP_NOP, nil, fBern, "Bernoulli number for index a"},
		{"bit", 2, 2, 0, OP_BIT, nil, nil, "whether bit b in value a is set"},
		{"blk", 0, 3, 0, OP_NOP, nil, fBlk, "block with or without name, octet number, chunksize"},
		{"blkcpy", 2, 5, 0, OP_NOP, nil, fBlkcpy, "copy value to/from a block: blkcpy(d,s,len,di,si)"},
		{"blkfree", 1, 1, 0, OP_NOP, nil, fBlkfree, "free all storage from a named block"},
		{"blocks", 0, 1, 0, OP_NOP, nil, fBlocks, "named block with specified index, or null value"},
		{"bround", 1, 3, 0, OP_NOP, nil, fBround, "round value a to b number of binary places"},
		{"btrunc", 1, 2, 0, OP_NOP, fBtrunc, nil, "truncate a to b number of binary places"},
		{"calclevel", 0, 0, 0, OP_NOP, nil, fCalclevel, "current calculation level"},
		{"calcpath", 0, 0, 0, OP_NOP, nil, fCalcpath, "current CALCPATH search path value"},
		{"calc_tty", 0, 0, 0, OP_NOP, nil, fCalcTty, "set tty for interactivity"},
		{"cas", 1, 2, 0, OP_NOP, nil, fCas, "cosine plus sine, within accuracy b"},
		{"catalan", 1, 1, 0, OP_NOP, nil, fCatalan, "catalan number for index a"},
		{"ceil", 1, 1, 0, OP_NOP, nil, fCeil, "smallest integer greater than or equal to number"},
		{"cfappr", 1, 3, 0, OP_NOP, fCfappr, nil, "approximate a, within accuracy b using\n\t\t\tcontinued fractions"},
		{"cfsim", 1, 2, 0, OP_NOP, fCfsim, nil, "simplify number using continued fractions"},
		{"char", 1, 1, 0, OP_NOP, nil, fChar, "character corresponding to integer value"},
		{"cis", 1, 2, 0, OP_NOP, nil, fCis, "Euler's formula, within accuracy b"},
		{"cmdbuf", 0, 0, 0, OP_NOP, nil, fCmdbuf, "command buffer"},
		{"cmp", 2, 2, 0, OP_CMP, nil, nil, "compare values returning -1, 0, or 1"},
		{"comb", 2, 2, 0, OP_NOP, nil, fComb, "combinatorial number a!/b!(a-b)!"},
		{"config", 1, 2, 0, OP_SETCONFIG, nil, nil, "set or read configuration value"},
		{"conj", 1, 1, 0, OP_CONJUGATE, nil, nil, "complex conjugate of value"},
		{"copy", 2, 5, 0, OP_NOP, nil, fCopy, "copy value to/from a block: copy(s,d,len,si,di)"},
		{"cos", 1, 2, 0, OP_NOP, nil, fCos, "cosine of value a, within accuracy b"},
		{"cosh", 1, 2, 0, OP_NOP, nil, fCosh, "hyperbolic cosine of a, within accuracy b"},
		{"cot", 1, 2, 0, OP_NOP, nil, fCot, "cotangent of a, within accuracy b"},
		{"coth", 1, 2, 0, OP_NOP, nil, fCoth, "hyperbolic cotangent of a, within accuracy b"},
		{"count", 2, 2, 0, OP_NOP, nil, fCount, "count listr/matrix elements satisfying some condition"},
		{"covercos", 1, 2, 0, OP_NOP, nil, fCovercos, "coversed cosine of value a, within accuracy b"},
		{"coversin", 1, 2, 0, OP_NOP, nil, fCoversin, "coversed sine of value a, within accuracy b"},
		{"cp", 2, 2, 0, OP_NOP, nil, fCp, "cross product of two vectors"},
		{"crd", 1, 2, 0, OP_NOP, nil, fCrd, "length of unit circle chord with angle a, within accuracy b"},
		{"csc", 1, 2, 0, OP_NOP, nil, fCsc, "cosecant of a, within accuracy b"},
		{"csch", 1, 2, 0, OP_NOP, nil, fCsch, "hyperbolic cosecant of a, within accuracy b"},
		{"ctime", 0, 0, 0, OP_NOP, nil, fCtime, "date and time as string"},
		{"custom", 0, IN, 0, OP_NOP, nil, fCustom, "custom builtin function interface"},
		{"d2dm", 3, 4, FA, OP_NOP, nil, fD2dm, "convert a to b deg, c min, rounding type d\n"},
		{"d2dms", 4, 5, FA, OP_NOP, nil, fD2dms, "convert a to b deg, c min, d sec, rounding type e\n"},
		{"d2g", 1, 2, 0, OP_NOP, nil, fD2g, "convert degrees to gradians"},
		{"d2r", 1, 2, 0, OP_NOP, nil, fD2r, "convert degrees to radians"},
		{"delete", 2, 2, FA, OP_NOP, nil, fListdelete, "delete element from list a at position b"},
		{"den", 1, 1, 0, OP_DENOMINATOR, qden, nil, "denominator of fraction"},
		{"det", 1, 1, 0, OP_NOP, nil, fDet, "determinant of matrix"},
		{"digit", 2, 3, 0, OP_NOP, nil, fDigit, "digit at specified decimal place of number"},
		{"digits", 1, 2, 0, OP_NOP, nil, fDigits, "number of digits in base b representation of a"},
		{"display", 0, 1, 0, OP_NOP, nil, fDisplay, "number of decimal digits for displaying numbers"},
		{"dm2d", 2, 3, 0, OP_NOP, nil, fDm2d, "convert a deg, b min to degrees, rounding type c\n"},
		{"dms2d", 3, 4, 0, OP_NOP, nil, fDms2d, "convert a deg, b min, c sec to degrees, rounding type d\n"},
		{"dp", 2, 2, 0, OP_NOP, nil, fDp, "dot product of two vectors"},
		{"epsilon", 0, 1, 0, OP_SETEPSILON, nil, nil, "set or read allowed error for real calculations"},
		{"errcount", 0, 1, 0, OP_NOP, nil, fErrcount, "set or read error count"},
		{"errmax", 0, 1, 0, OP_NOP, nil, fErrmax, "set or read maximum for error count"},
		{"errno", 0, 1, 0, OP_NOP, nil, fErrno, "set or read calc_errno"},
		{"error", 0, 1, 0, OP_NOP, nil, fError, "generate error value"},
		{"errsym", 1, 1, 0, OP_NOP, nil, fErrsym, "convert between E_STRING errsym into a errnum number"},
		{"estr", 1, 1, 0, OP_NOP, nil, fEstr, "exact text string representation of value"},
		{"euler", 1, 1, 0, OP_NOP, nil, fEuler, "Euler number"},
		{"eval", 1, 1, 0, OP_NOP, nil, fEval, "evaluate expression from string to value"},
		{"excsc", 1, 2, 0, OP_NOP, nil, fExcsc, "exterior cosecant of a, within accuracy b"},
		{"exp", 1, 2, 0, OP_NOP, nil, fExp, "exponential of value a, within accuracy b"},
		{"exsec", 1, 2, 0, OP_NOP, nil, fExsec, "exterior secant of a, within accuracy b"},
		{"fact", 1, 1, 0, OP_NOP, nil, fFact, "factorial"},
		{"factor", 1, 3, 0, OP_NOP, fFactor, nil, "lowest prime factor < b of a, return c if error"},
		{"fclose", 0, IN, 0, OP_NOP, nil, fFclose, "close file"},
		{"fcnt", 2, 2, 0, OP_NOP, fFaccnt, nil, "count of times one number divides another"},
		{"feof", 1, 1, 0, OP_NOP, nil, fFeof, "whether EOF reached for file"},
		{"ferror", 1, 1, 0, OP_NOP, nil, fFerror, "whether error occurred for file"},
		{"fflush", 0, IN, 0, OP_NOP, nil, fFflush, "flush output to file(s)"},
		{"fgetc", 1, 1, 0, OP_NOP, nil, fFgetc, "read next char from file"},
		{"fgetfield", 1, 1, 0, OP_NOP, nil, fFgetfield, "read next white-space delimited field from file"},
		{"fgetfile", 1, 1, 0, OP_NOP, nil, fFgetfile, "read to end of file"},
		{"fgetline", 1, 1, 0, OP_NOP, nil, fFgetline, "read next line from file, newline removed"},
		{"fgets", 1, 1, 0, OP_NOP, nil, fFgets, "read next line from file, newline is kept"},
		{"fgetstr", 1, 1, 0, OP_NOP, nil, fFgetstr, "read next null-terminated string from file, null\n\t\t\tcharacter is kept"},
		{"fib", 1, 1, 0, OP_NOP, qfib, nil, "Fibonacci number F(n)"},
		{"files", 0, 1, 0, OP_NOP, nil, fFiles, "return opened file or max number of opened files"},
		{"floor", 1, 1, 0, OP_NOP, nil, fFloor, "greatest integer less than or equal to number"},
		{"fopen", 2, 2, 0, OP_NOP, nil, fFopen, "open file name a in mode b"},
		{"forall", 2, 2, 0, OP_NOP, nil, fForall, "do function for all elements of list or matrix"},
		{"fpathopen", 2, 3, 0, OP_NOP, nil, fFpathopen, "open file name a in mode b, search for a along\n\t\t\tCALCPATH or path c"},
		{"fprintf", 2, IN, 0, OP_NOP, nil, fFprintf, "print formatted output to opened file"},
		{"fputc", 2, 2, 0, OP_NOP, nil, fFputc, "write a character to a file"},
		{"fputs", 2, IN, 0, OP_NOP, nil, fFputs, "write one or more strings to a file"},
		{"fputstr", 2, IN, 0, OP_NOP, nil, fFputstr, "write one or more null-terminated strings to a file"},
		{"frac", 1, 1, 0, OP_FRAC, qfrac, nil, "fractional part of value"},
		{"free", 0, IN, FA, OP_NOP, nil, fFree, "free listed or all global variables"},
		{"freebernoulli", 0, 0, 0, OP_NOP, nil, fFreebern, "free stored Bernoulli numbers"},
		{"freeeuler", 0, 0, 0, OP_NOP, nil, fFreeeuler, "free stored Euler numbers"},
		{"freeglobals", 0, 0, 0, OP_NOP, nil, fFreeglobals, "free all global and visible static variables"},
		{"freeredc", 0, 0, 0, OP_NOP, nil, fFreeredc, "free redc data cache"},
		{"freestatics", 0, 0, 0, OP_NOP, nil, fFreestatics, "free all un-scoped static variables"},
		{"frem", 2, 2, 0, OP_NOP, qfacrem, nil, "number with all occurrences of factor removed"},
		{"freopen", 2, 3, 0, OP_NOP, nil, fFreopen, "reopen a file stream to a named file"},
		{"fscan", 2, IN, FA, OP_NOP, nil, fFscan, "scan a file for assignments to one or\n\t\t\tmore variables"},
		{"fscanf", 2, IN, FA, OP_NOP, nil, fFscanf, "formatted scan of a file for assignment to one\n\t\t\tor more variables"},
		{"fseek", 2, 3, 0, OP_NOP, nil, fFseek, "seek to position b (offset from c) in file a"},
		{"fsize", 1, 1, 0, OP_NOP, nil, fFsize, "return the size of the file"},
		{"ftell", 1, 1, 0, OP_NOP, nil, fFtell, "return the file position"},
		{"g2d", 1, 2, 0, OP_NOP, nil, fG2d, "convert gradians to degrees"},
		{"g2gm", 3, 4, FA, OP_NOP, nil, fG2gm, "convert a to b grads, c min, rounding type d\n"},
		{"g2gms", 4, 5, FA, OP_NOP, nil, fG2gms, "convert a to b grads, c min, d sec, rounding type e\n"},
		{"g2r", 1, 2, 0, OP_NOP, nil, fG2r, "convert gradians to radians"},
		{"gcd", 1, IN, 0, OP_NOP, fGcd, nil, "greatest common divisor"},
		{"gcdrem", 2, 2, 0, OP_NOP, qgcdrem, nil, "a divided repeatedly by gcd with b"},
		{"gd", 1, 2, 0, OP_NOP, nil, fGd, "Gudermannian function"},
		{"getenv", 1, 1, 0, OP_NOP, nil, fGetenv, "value of environment variable (or NULL)"},
		{"gm2g", 2, 3, 0, OP_NOP, nil, fGm2g, "convert a grads, b min to grads, rounding type c\n"},
		{"gms2g", 3, 4, 0, OP_NOP, nil, fGms2g, "convert a grads, b min, c sec to grads, rounding type d\n"},
		{"h2hm", 3, 4, FA, OP_NOP, nil, fH2hm, "convert a to b hours, c min, rounding type d\n"},
		{"h2hms", 4, 5, FA, OP_NOP, nil, fH2hms, "convert a to b hours, c min, d sec, rounding type e\n"},
		{"hacovercos", 1, 2, 0, OP_NOP, nil, fHacovercos, "half coversed cosine of value a, within accuracy b"},
		{"hacoversin", 1, 2, 0, OP_NOP, nil, fHacoversin, "half coversed sine of value a, within accuracy b"},
		{"hash", 1, IN, 0, OP_NOP, nil, fHash, "return non-negative hash value for one or\n\t\t\tmore values"},
		{"havercos", 1, 2, 0, OP_NOP, nil, fHavercos, "half versed cosine of value a, within accuracy b"},
		{"haversin", 1, 2, 0, OP_NOP, nil, fHaversin, "half versed sine of value a, within accuracy b"},
		{"head", 2, 2, 0, OP_NOP, nil, fHead, "return list of specified number at head of a list"},
		{"highbit", 1, 1, 0, OP_HIGHBIT, nil, nil, "high bit number in base 2 representation"},
		{"hm2h", 2, 3, 0, OP_NOP, nil, fHm2h, "convert a hours, b min to hours, rounding type c\n"},
		{"hmean", 0, IN, 0, OP_NOP, nil, fHmean, "harmonic mean of values"},
		{"hms2h", 3, 4, 0, OP_NOP, nil, fHms2h, "convert a hours, b min, c sec to hours, rounding type d\n"},
		{"hnrmod", 4, 4, 0, OP_NOP, fHnrmod, nil, "v mod h*2^n+r, h>0, n>0, r  =  -1, 0 or 1"},
		{"hypot", 2, 3, FE, OP_NOP, qhypot, nil, "hypotenuse of right triangle, within accuracy c"},
		{"ilog", 2, 2, 0, OP_NOP, nil, fIlog, "integral log of a to integral base b"},
		{"ilog10", 1, 1, 0, OP_NOP, nil, fIlog10, "integral log of a number base 10"},
		{"ilog2", 1, 1, 0, OP_NOP, nil, fIlog2, "integral log of a number base 2"},
		{"ilogn", 2, 2, 0, OP_NOP, nil, fIlog, "same is ilog"},
		{"im", 1, 1, 0, OP_IM, nil, nil, "imaginary part of complex number"},
		{"indices", 2, 2, 0, OP_NOP, nil, fIndices, "indices of a specified assoc or mat value"},
		{"inputlevel", 0, 0, 0, OP_NOP, nil, fInputlevel, "current input depth"},
		{"insert", 2, IN, FA, OP_NOP, nil, fListinsert, "insert values c ... into list a at position b"},
		{"int", 1, 1, 0, OP_INT, qint, nil, "integer part of value"},
		{"inverse", 1, 1, 0, OP_INVERT, nil, nil, "multiplicative inverse of value"},
		{"iroot", 2, 2, 0, OP_NOP, qiroot, nil, "integer b'th root of a"},
		{"isalnum", 1, 1, 0, OP_NOP, nil, fIsalnum, "whether character is alpha-numeric"},
		{"isalpha", 1, 1, 0, OP_NOP, nil, fIsalpha, "whether character is alphabetic"},
		{"isassoc", 1, 1, 0, OP_ISASSOC, nil, nil, "whether a value is an association"},
		{"isatty", 1, 1, 0, OP_NOP, nil, fIsatty, "whether a file is a tty"},
		{"isblk", 1, 1, 0, OP_ISBLK, nil, nil, "whether a value is a block"},
		{"iscntrl", 1, 1, 0, OP_NOP, nil, fIscntrl, "whether character is a control character"},
		{"isconfig", 1, 1, 0, OP_ISCONFIG, nil, nil, "whether a value is a config state"},
		{"isdefined", 1, 1, 0, OP_ISDEFINED, nil, nil, "whether a string names a function"},
		{"isdigit", 1, 1, 0, OP_NOP, nil, fIsdigit, "whether character is a digit"},
		{"iserror", 1, 1, 0, OP_NOP, nil, fIserror, "where a value is an error"},
		{"iseven", 1, 1, 0, OP_ISEVEN, nil, nil, "whether a value is an even integer"},
		{"isfile", 1, 1, 0, OP_ISFILE, nil, nil, "whether a value is a file"},
		{"isgraph", 1, 1, 0, OP_NOP, nil, fIsgraph, "whether character is a graphical character"},
		{"ishash", 1, 1, 0, OP_ISHASH, nil, nil, "whether a value is a hash state"},
		{"isident", 1, 1, 0, OP_NOP, nil, fIsident, "returns 1 if identity matrix"},
		{"isint", 1, 1, 0, OP_ISINT, nil, nil, "whether a value is an integer"},
		{"islist", 1, 1, 0, OP_ISLIST, nil, nil, "whether a value is a list"},
		{"islower", 1, 1, 0, OP_NOP, nil, fIslower, "whether character is lower case"},
		{"ismat", 1, 1, 0, OP_ISMAT, nil, nil, "whether a value is a matrix"},
		{"ismult", 2, 2, 0, OP_NOP, fIsmult, nil, "whether a is a multiple of b"},
		{"isnull", 1, 1, 0, OP_ISNULL, nil, nil, "whether a value is the null value"},
		{"isnum", 1, 1, 0, OP_ISNUM, nil, nil, "whether a value is a number"},
		{"isobj", 1, 1, 0, OP_ISOBJ, nil, nil, "whether a value is an object"},
		{"isobjtype", 1, 1, 0, OP_ISOBJTYPE, nil, nil, "whether a string names an object type"},
		{"isoctet", 1, 1, 0, OP_ISOCTET, nil, nil, "whether a value is an octet"},
		{"isodd", 1, 1, 0, OP_ISODD, nil, nil, "whether a value is an odd integer"},
		{"isprime", 1, 2, 0, OP_NOP, fIsprime, nil, "whether a is a small prime, return b if error"},
		{"isprint", 1, 1, 0, OP_NOP, nil, fIsprint, "whether character is printable"},
		{"isptr", 1, 1, 0, OP_ISPTR, nil, nil, "whether a value is a pointer"},
		{"ispunct", 1, 1, 0, OP_NOP, nil, fIspunct, "whether character is a punctuation"},
		{"isqrt", 1, 1, 0, OP_NOP, qisqrt, nil, "integer part of square root"},
		{"isrand", 1, 1, 0, OP_ISRAND, nil, nil, "whether a value is a subtractive 100 state"},
		{"israndom", 1, 1, 0, OP_ISRANDOM, nil, nil, "whether a value is a Blum state"},
		{"isreal", 1, 1, 0, OP_ISREAL, nil, nil, "whether a value is a real number"},
		{"isrel", 2, 2, 0, OP_NOP, fIsrel, nil, "whether two numbers are relatively prime"},
		{"issimple", 1, 1, 0, OP_ISSIMPLE, nil, nil, "whether value is a simple type"},
		{"isspace", 1, 1, 0, OP_NOP, nil, fIsspace, "whether character is a space character"},
		{"issq", 1, 1, 0, OP_NOP, fIssquare, nil, "whether or not number is a square"},
		{"isstr", 1, 1, 0, OP_ISSTR, nil, nil, "whether a value is a string"},
		{"istype", 2, 2, 0, OP_ISTYPE, nil, nil, "whether the type of a is same as the type of b"},
		{"isupper", 1, 1, 0, OP_NOP, nil, fIsupper, "whether character is upper case"},
		{"isxdigit", 1, 1, 0, OP_NOP, nil, fIsxdigit, "whether character is a hexadecimal digit"},
		{"jacobi", 2, 2, 0, OP_NOP, qjacobi, nil, "-1  = > a is not quadratic residue mod b\n\t\t\t1  = > b is composite, or a is quad residue of b"},
		{"join", 1, IN, 0, OP_NOP, nil, fJoin, "join one or more lists into one list"},
		{"lcm", 1, IN, 0, OP_NOP, fLcm, nil, "least common multiple"},
		{"lcmfact", 1, 1, 0, OP_NOP, qlcmfact, nil, "lcm of all integers up till number"},
		{"lfactor", 2, 2, 0, OP_NOP, qlowfactor, nil, "lowest prime factor of a in first b primes"},
		{"links", 1, 1, 0, OP_LINKS, nil, nil, "links to number or string value"},
		{"list", 0, IN, 0, OP_NOP, nil, fList, "create list of specified values"},
		{"ln", 1, 2, 0, OP_NOP, nil, fLn, "natural logarithm of value a, within accuracy b"},
		{"log", 1, 2, 0, OP_NOP, nil, fLog, "base 10 logarithm of value a, within accuracy b"},
		{"log2", 1, 2, 0, OP_NOP, nil, fLog2, "base 2 logarithm of value a, within accuracy b"},
		{"logn", 2, 3, 0, OP_NOP, nil, fLogn, "base b logarithm of value a, within accuracy c"},
		{"lowbit", 1, 1, 0, OP_LOWBIT, nil, nil, "low bit number in base 2 representation"},
		{"ltol", 1, 2, FE, OP_NOP, fLegtoleg, nil, "leg-to-leg of unit right triangle (sqrt(1 - a^2))"},
		{"makelist", 1, 1, 0, OP_NOP, nil, fMakelist, "create a list with a null elements"},
		{"matdim", 1, 1, 0, OP_NOP, nil, fMatdim, "number of dimensions of matrix"},
		{"matfill", 2, 3, FA, OP_NOP, nil, fMatfill, "fill matrix with value b (value c on diagonal)"},
		{"matmax", 2, 2, 0, OP_NOP, nil, fMatmax, "maximum index of matrix a dim b"},
		{"matmin", 2, 2, 0, OP_NOP, nil, fMatmin, "minimum index of matrix a dim b"},
		{"matsum", 1, 1, 0, OP_NOP, nil, fMatsum, "sum the numeric values in a matrix"},
		{"mattrace", 1, 1, 0, OP_NOP, nil, fMattrace, "return the trace of a square matrix"},
		{"mattrans", 1, 1, 0, OP_NOP, nil, fMattrans, "transpose of matrix"},
		{"max", 0, IN, 0, OP_NOP, nil, fMax, "maximum value"},
		{"memsize", 1, 1, 0, OP_NOP, nil, fMemsize, "number of octets used by the value, including overhead"},
		{"meq", 3, 3, 0, OP_NOP, fMeq, nil, "whether a and b are equal modulo c"},
		{"min", 0, IN, 0, OP_NOP, nil, fMin, "minimum value"},
		{"minv", 2, 2, 0, OP_NOP, qminv, nil, "inverse of a modulo b"},
		{"mmin", 2, 2, 0, OP_NOP, nil, fMmin, "a mod b value with smallest abs value"},
		{"mne", 3, 3, 0, OP_NOP, fMne, nil, "whether a and b are not equal modulo c"},
		{"mod", 2, 3, 0, OP_NOP, nil, fMod, "residue of a modulo b, rounding type c"},
		{"modify", 2, 2, FA, OP_NOP, nil, fModify, "modify elements of a list or matrix"},
		{"name", 1, 1, 0, OP_NOP, nil, fName, "name assigned to block or file"},
		{"near", 2, 3, 0, OP_NOP, fNear, nil, "sign of (abs(a-b) - c)"},
		{"newerror", 0, 1, 0, OP_NOP, nil, fNewerror, "create new error type with message a"},
		{"nextcand", 1, 5, 0, OP_NOP, fNextcand, nil, "smallest value  =  =  d mod e > a, ptest(a,b,c) true"},
		{"nextprime", 1, 2, 0, OP_NOP, fNprime, nil, "return next small prime, return b if err"},
		{"norm", 1, 1, 0, OP_NORM, nil, nil, "norm of a value (square of absolute value)"},
		{"null", 0, IN, 0, OP_NOP, nil, fNull, "null value"},
		{"num", 1, 1, 0, OP_NUMERATOR, qnum, nil, "numerator of fraction"},
		{"ord", 1, 1, 0, OP_NOP, nil, fOrd, "integer corresponding to character value"},
		{"param", 1, 1, 0, OP_ARGVALUE, nil, nil, "value of parameter n (or parameter count if n\n\t\t\tis zero)"},
		{"perm", 2, 2, 0, OP_NOP, qperm, nil, "permutation number a!/(a-b)!"},
		{"pfact", 1, 1, 0, OP_NOP, qpfact, nil, "product of primes up till number"},
		{"pi", 0, 1, FE, OP_NOP, qpi, nil, "value of pi, within accuracy a"},
		{"pix", 1, 2, 0, OP_NOP, fPix, nil, "number of primes < =  a < 2^32, return b if error"},
		{"places", 1, 2, 0, OP_NOP, nil, fPlaces, "places after \"decimal\" point (-1 if infinite)"},
		{"pmod", 3, 3, 0, OP_NOP, qpowermod, nil, "mod of a power (a ^ b (mod c))"},
		{"polar", 2, 3, 0, OP_NOP, nil, fPolar, "complex value of polar coordinate (a * exp(b*1i))"},
		{"poly", 1, IN, 0, OP_NOP, nil, fPoly, "evaluates a polynomial given its coefficients\n\t\t\tor coefficient-list"},
		{"pop", 1, 1, FA, OP_NOP, nil, fListpop, "pop value from front of list"},
		{"popcnt", 1, 2, 0, OP_NOP, fPopcnt, nil, "number of bits in a that match b (or 1)"},
		{"power", 2, 3, 0, OP_NOP, nil, fPower, "value a raised to the power b, within accuracy c"},
		{"prevcand", 1, 5, 0, OP_NOP, fPrevcand, nil, "largest value  =  =  d mod e < a, ptest(a,b,c) true"},
		{"prevprime", 1, 2, 0, OP_NOP, fPprime, nil, "return previous small prime, return b if err"},
		{"printf", 1, IN, 0, OP_NOP, nil, fPrintf, "print formatted output to stdout"},
		{"prompt", 1, 1, 0, OP_NOP, nil, fPrompt, "prompt for input line using value a"},
		{"protect", 1, 3, FA, OP_NOP, nil, fProtect, "read or set protection level for variable"},
		{"ptest", 1, 3, 0, OP_NOP, fPrimetest, nil, "probabilistic primality test"},
		{"push", 1, IN, FA, OP_NOP, nil, fListpush, "push values onto front of list"},
		{"putenv", 1, 2, 0, OP_NOP, nil, fPutenv, "define an environment variable"},
		{"quo", 2, 3, 0, OP_NOP, nil, fQuo, "integer quotient of a by b, rounding type c"},
		{"quomod", 4, 5, FA, OP_NOP, nil, fQuomod, "set c and d to quotient and remainder of a\n\t\t\tdivided by b"},
		{"r2d", 1, 2, 0, OP_NOP, nil, fR2d, "convert radians to degrees"},
		{"r2g", 1, 2, 0, OP_NOP, nil, fR2g, "convert radians to gradians"},
		{"rand", 0, 2, 0, OP_NOP, fRand, nil, "subtractive 100 random number [0,2^64), [0,a), or [a,b)"},
		{"randbit", 0, 1, 0, OP_NOP, fRandbit, nil, "subtractive 100 random number [0,2^a)"},
		{"random", 0, 2, 0, OP_NOP, fRandom, nil, "Blum-Blum-Shub random number [0,2^64), [0,a), or [a,b)"},
		{"randombit", 0, 1, 0, OP_NOP, fRandombit, nil, "Blum-Blum-Sub random number [0,2^a)"},
		{"randperm", 1, 1, 0, OP_NOP, nil, fRandperm, "random permutation of a list or matrix"},
		{"rcin", 2, 2, 0, OP_NOP, qredcin, nil, "convert normal number a to REDC number mod b"},
		{"rcmul", 3, 3, 0, OP_NOP, qredcmul, nil, "multiply REDC numbers a and b mod c"},
		{"rcout", 2, 2, 0, OP_NOP, qredcout, nil, "convert REDC number a mod b to normal number"},
		{"rcpow", 3, 3, 0, OP_NOP, qredcpower, nil, "raise REDC number a to power b mod c"},
		{"rcsq", 2, 2, 0, OP_NOP, qredcsquare, nil, "square REDC number a mod b"},
		{"re", 1, 1, 0, OP_RE, nil, nil, "real part of complex number"},
		{"remove", 1, 1, FA, OP_NOP, nil, fListremove, "remove value from end of list"},
		{"reverse", 1, 1, 0, OP_NOP, nil, fReverse, "reverse a copy of a matrix or list"},
		{"rewind", 0, IN, 0, OP_NOP, nil, fRewind, "rewind file(s)"},
		{"rm", 1, IN, 0, OP_NOP, nil, fRm, "remove file(s), -f turns off no-such-file errors"},
		{"root", 2, 3, 0, OP_NOP, nil, fRoot, "value a taken to the b'th root, within accuracy c"},
		{"round", 1, 3, 0, OP_NOP, nil, fRound, "round value a to b number of decimal places"},
		{"rsearch", 2, 4, 0, OP_NOP, nil, fRsearch, "reverse search matrix or list for value b\n\t\t\tstarting at index c"},
		{"runtime", 0, 0, 0, OP_NOP, fRuntime, nil, "user and kernel mode CPU time in seconds"},
		{"saveval", 1, 1, 0, OP_SAVEVAL, nil, nil, "set flag for saving values"},
		{"scale", 2, 2, 0, OP_SCALE, nil, nil, "scale value up or down by a power of two"},
		{"scan", 1, IN, FA, OP_NOP, nil, fScan, "scan standard input for assignment to one\n\t\t\tor more variables"},
		{"scanf", 2, IN, FA, OP_NOP, nil, fScanf, "formatted scan of standard input for assignment\n\t\t\tto variables"},
		{"search", 2, 4, 0, OP_NOP, nil, fSearch, "search matrix or list for value b starting\n\t\t\tat index c"},
		{"sec", 1, 2, 0, OP_NOP, nil, fSec, "secant of a, within accuracy b"},
		{"sech", 1, 2, 0, OP_NOP, nil, fSech, "hyperbolic secant of a, within accuracy b"},
		{"seed", 0, 0, 0, OP_NOP, fSeed, nil, "return a 64 bit seed for a pseudo-random generator"},
		{"segment", 2, 3, 0, OP_NOP, nil, fSegment, "specified segment of specified list"},
		{"select", 2, 2, 0, OP_NOP, nil, fSelect, "form sublist of selected elements from list"},
		{"setbit", 2, 3, 0, OP_NOP, nil, fSetbit, "set specified bit in string"},
		{"sgn", 1, 1, 0, OP_SGN, qsign, nil, "sign of value (-1, 0, 1)"},
		{"sha1", 0, IN, 0, OP_NOP, nil, fSha1, "Secure Hash Algorithm (SHS-1 FIPS Pub 180-1)"},
		{"sin", 1, 2, 0, OP_NOP, nil, fSin, "sine of value a, within accuracy b"},
		{"sinh", 1, 2, 0, OP_NOP, nil, fSinh, "hyperbolic sine of a, within accuracy b"},
		{"size", 1, 1, 0, OP_NOP, nil, fSize, "total number of elements in value"},
		{"sizeof", 1, 1, 0, OP_NOP, nil, fSizeof, "number of octets used to hold the value"},
		{"sleep", 0, 1, 0, OP_NOP, nil, fSleep, "suspend operation for a seconds"},
		{"sort", 1, 1, 0, OP_NOP, nil, fSort, "sort a copy of a matrix or list"},
		{"sqrt", 1, 3, 0, OP_NOP, nil, fSqrt, "square root of value a, within accuracy b"},
		{"srand", 0, 1, 0, OP_NOP, nil, fSrand, "seed the rand() function"},
		{"srandom", 0, 4, 0, OP_NOP, nil, fSrandom, "seed the random() function"},
		{"ssq", 1, IN, 0, OP_NOP, nil, fSsq, "sum of squares of values"},
		{"stoponerror", 0, 1, 0, OP_NOP, nil, fStoponerror, "assign value to stoponerror flag"},
		{"str", 1, 1, 0, OP_NOP, nil, fStr, "simple value converted to string"},
		{"strcasecmp", 2, 2, 0, OP_NOP, nil, fStrcasecmp, "compare two strings case independent"},
		{"strcat", 1, IN, 0, OP_NOP, nil, fStrcat, "concatenate strings together"},
		{"strcmp", 2, 2, 0, OP_NOP, nil, fStrcmp, "compare two strings"},
		{"strcpy", 2, 2, 0, OP_NOP, nil, fStrcpy, "copy string to string"},
		{"strerror", 0, 1, 0, OP_NOP, nil, fStrerror, "string describing error type"},
		{"strlen", 1, 1, 0, OP_NOP, nil, fStrlen, "length of string"},
		{"strncasecmp", 3, 3, 0, OP_NOP, nil, fStrncasecmp, "compare strings a, b to c characters case independent"},
		{"strncmp", 3, 3, 0, OP_NOP, nil, fStrncmp, "compare strings a, b to c characters"},
		{"strncpy", 3, 3, 0, OP_NOP, nil, fStrncpy, "copy up to c characters from string to string"},
		{"strpos", 2, 2, 0, OP_NOP, nil, fStrpos, "index of first occurrence of b in a"},
		{"strprintf", 1, IN, 0, OP_NOP, nil, fStrprintf, "return formatted output as a string"},
		{"strscan", 2, IN, FA, OP_NOP, nil, fStrscan, "scan a string for assignments to one or more variables"},
		{"strscanf", 2, IN, FA, OP_NOP, nil, fStrscanf, "formatted scan of string for assignments to variables"},
		{"strtolower", 1, 1, 0, OP_NOP, nil, fStrtolower, "Make string lower case"},
		{"strtoupper", 1, 1, 0, OP_NOP, nil, fStrtoupper, "Make string upper case"},
		{"substr", 3, 3, 0, OP_NOP, nil, fSubstr, "substring of a from position b for c chars"},
		{"sum", 0, IN, 0, OP_NOP, nil, fSum, "sum of list or object sums and/or other terms"},
		{"swap", 2, 2, 0, OP_SWAP, nil, nil, "swap values of variables a and b (can be dangerous)"},
		{"system", 1, 1, 0, OP_NOP, nil, fSystem, "call Unix command"},
		{"systime", 0, 0, 0, OP_NOP, fSystime, nil, "kernel mode CPU time in seconds"},
		{"tail", 2, 2, 0, OP_NOP, nil, fTail, "retain list of specified number at tail of list"},
		{"tan", 1, 2, 0, OP_NOP, nil, fTan, "tangent of a, within accuracy b"},
		{"tanh", 1, 2, 0, OP_NOP, nil, fTanh, "hyperbolic tangent of a, within accuracy b"},
		{"test", 1, 1, 0, OP_TEST, nil, nil, "test that value is nonzero"},
		{"time", 0, 0, 0, OP_NOP, fTime, nil, "number of seconds since 00:00:00 1 Jan 1970 UTC"},
		{"trunc", 1, 2, 0, OP_NOP, fTrunc, nil, "truncate a to b number of decimal places"},
		{"ungetc", 2, 2, 0, OP_NOP, nil, fUngetc, "unget char read from file"},
		{"usertime", 0, 0, 0, OP_NOP, fUsertime, nil, "user mode CPU time in seconds"},
		{"vercos", 1, 2, 0, OP_NOP, nil, fVercos, "versed cosine of value a, within accuracy b"},
		{"versin", 1, 2, 0, OP_NOP, nil, fVersin, "versed sine of value a, within accuracy b"},
		{"version", 0, 0, 0, OP_NOP, nil, fVersion, "calc version string"},
		{"xor", 1, IN, 0, OP_NOP, nil, fXor, "logical xor"},
	}
}

// showbuiltins lists the builtin functions.
func showbuiltins() {
	printf("\nName\tArgs\tDescription\n\n")
	for i, bp := range builtins {
		printf("%-14s ", bp.name)
		switch {
		case bp.maxargs == IN:
			printf("%d+    ", bp.minargs)
		case bp.minargs == bp.maxargs:
			printf("%-6d", bp.minargs)
		default:
			printf("%d-%-4d", bp.minargs, bp.maxargs)
		}
		printf("%s\n", bp.desc)
		if i%33 == 32 {
			stdout.flush()
			if stdin.getc() == 27 {
				break
			}
		}
	}
	printf("\n")
}

// builtinfunc calls a builtin function with the top argcount values of
// the stack as arguments.
func builtinfunc(index, argcount int) Value {
	if index < 0 || index >= len(builtins) {
		mathError("Bad built-in function index")
	}
	bp := &builtins[index]
	if argcount < bp.minargs {
		mathError("Too few arguments for builtin function \"%s\"", bp.name)
	}
	if argcount > bp.maxargs || argcount > IN {
		mathError("Too many arguments for builtin function \"%s\"", bp.name)
	}
	valargs := make([]*Value, argcount)
	for i := range valargs {
		vp := stk(i + 1 - argcount)
		if bp.flags&FA == 0 {
			vp = derefArg(vp)
		}
		valargs[i] = vp
	}
	switch f := bp.valfunc.(type) {
	case nil: // a function of numbers
	case func() Value:
		return f()
	case func(*Value) Value:
		return f(valargs[0])
	case func(*Value, *Value) Value:
		return f(valargs[0], valargs[1])
	case func(*Value, *Value, *Value) Value:
		return f(valargs[0], valargs[1], valargs[2])
	case func(*Value, *Value, *Value, *Value) Value:
		return f(valargs[0], valargs[1], valargs[2], valargs[3])
	case func([]*Value) Value:
		return f(valargs)
	default:
		mathError("Bad builtin function type for \"%s\"", bp.name)
	}
	numargs := make([]*Number, argcount, argcount+1)
	for i, vp := range valargs {
		if vp.vType != V_NUM {
			mathError("Non-real argument for builtin function %s", bp.name)
		}
		numargs[i] = vp.vNum()
	}
	if bp.flags&FE != 0 && argcount < bp.maxargs {
		numargs = append(numargs, conf.epsilon)
	}
	switch f := bp.numfunc.(type) {
	case func([]*Number) *Number:
		return numValue(f(numargs))
	case func() *Number:
		return numValue(f())
	case func(*Number) *Number:
		return numValue(f(numargs[0]))
	case func(*Number, *Number) *Number:
		return numValue(f(numargs[0], numargs[1]))
	case func(*Number, *Number, *Number) *Number:
		return numValue(f(numargs[0], numargs[1], numargs[2]))
	case func(*Number, *Number, *Number, *Number) *Number:
		return numValue(f(numargs[0], numargs[1], numargs[2], numargs[3]))
	}
	mathError("Bad builtin function call")
	return Value{}
}

// getbuiltinfunc returns the index of a builtin function or -1.
func getbuiltinfunc(name string) int {
	return slices.IndexFunc(builtins, func(b builtin) bool { return b.name == name })
}

// builtinname returns the name of a builtin function, or an empty string for
// a bad index.
func builtinname(index int) string {
	if index < 0 || index >= len(builtins) {
		return ""
	}
	return builtins[index].name
}

// builtincheck reports a wrong number of arguments for a builtin.
func builtincheck(index int, count int) {
	if index < 0 || index >= len(builtins) {
		mathError("Unknown built in index")
	}
	bp := &builtins[index]
	if count < bp.minargs {
		scanerror(T_NULL, "Too few arguments for builtin function \"%s\"", bp.name)
	}
	if count > bp.maxargs {
		scanerror(T_NULL, "Too many arguments for builtin function \"%s\"", bp.name)
	}
}

// builtinopcode returns the opcode that implements a builtin function, or
// OP_NOP if the function has to be called.
func builtinopcode(index int) int {
	if index < 0 || index >= len(builtins) {
		return OP_NOP
	}
	return builtins[index].opcode
}

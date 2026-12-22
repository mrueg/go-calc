package calc

import (
	"bytes"
	"cmp"
	"math/bits"
	"slices"
)

// OPCODE operands that are indexes into tables take one word.
const PTR_SIZE = 1

// initstr empties a string table.
func initstr(hp *StringHead) {
	hp.list = nil
	hp.index = map[string]int{}
}

// addstr appends a name to a table and returns it.
func addstr(hp *StringHead, str string) string {
	if str == "" {
		return ""
	}
	if hp.index == nil {
		hp.index = map[string]int{}
	}
	if _, ok := hp.index[str]; !ok {
		hp.index[str] = len(hp.list)
	}
	hp.list = append(hp.list, str)
	return str
}

// findstr returns the index of a name or -1.
func findstr(hp *StringHead, str string) int {
	if i, ok := hp.index[str]; ok {
		return i
	}
	return -1
}

// namestr returns the name with a given index, "" if there is none.
func namestr(hp *StringHead, n int) string {
	if n < 0 || n >= len(hp.list) {
		return ""
	}
	return hp.list[n]
}

func addliteral(s string) string { return s }

var nullstring = &String{}

// text returns the string up to its first NUL.
func (s *String) text() string {
	if s == nil {
		return ""
	}
	return cstr(s.sStr)
}

func newBytes(b []byte) *String { return &String{sStr: b} }

// makestring returns a calc string with the given contents.
func makestring(str string) *String    { return &String{sStr: []byte(str)} }
func makenewstring(str string) *String { return makestring(str) }
func charstring(ch int) *String        { return &String{sStr: []byte{byte(ch)}} }
func stringcopy(s *String) *String     { return &String{sStr: bytes.Clone(s.sStr)} }

func stringadd(s1, s2 *String) *String {
	return newBytes(slices.Concat(s1.sStr, s2.sStr))
}

// stringneg reverses a string.
func stringneg(s *String) *String {
	if len(s.sStr) <= 1 {
		return s
	}
	r := stringcopy(s)
	slices.Reverse(r.sStr)
	return r
}

func stringsub(s1, s2 *String) *String { return stringadd(s1, stringneg(s2)) }

// stringmul repeats a string q times, where q may be a fraction.
func stringmul(q *Number, str *String) *String {
	if len(str.sStr) == 0 {
		return str
	}
	n := qint(qmul(qqabs(q), itoq(len(str.sStr))))
	if zge31b(n.num) {
		return nil
	}
	ln := qtoi(n)
	if ln == 0 {
		return makestring("")
	}
	if qisneg(q) {
		str = stringneg(str)
	}
	return newBytes(bytes.Repeat(str.sStr, ln/len(str.sStr)+1)[:ln])
}

func stringand(s1, s2 *String) *String {
	r := make([]byte, min(len(s1.sStr), len(s2.sStr)))
	for i := range r {
		r[i] = s1.sStr[i] & s2.sStr[i]
	}
	return newBytes(r)
}

// stringlonger applies op to the common part of two strings and copies the
// rest from the longer one.
func stringlonger(s1, s2 *String, op func(a, b byte) byte) *String {
	if len(s1.sStr) < len(s2.sStr) {
		s1, s2 = s2, s1
	}
	if len(s2.sStr) == 0 {
		return s1
	}
	r := stringcopy(s1)
	for i, c := range s2.sStr {
		r.sStr[i] = op(r.sStr[i], c)
	}
	return r
}

func stringor(s1, s2 *String) *String {
	return stringlonger(s1, s2, func(a, b byte) byte { return a | b })
}

func stringxor(s1, s2 *String) *String {
	return stringlonger(s1, s2, func(a, b byte) byte { return a ^ b })
}

func stringdiff(s1, s2 *String) *String {
	if len(s1.sStr) == 0 {
		return s1
	}
	r := stringcopy(s1)
	for i := range min(len(r.sStr), len(s2.sStr)) {
		r.sStr[i] &^= s2.sStr[i]
	}
	return r
}

func stringcomp(s *String) *String {
	r := stringcopy(s)
	for i := range r.sStr {
		r.sStr[i] = ^r.sStr[i]
	}
	return r
}

// stringsegment returns characters n1 to n2, reversed if n1 > n2.  As in C
// calc, where an index is compared with the length as an unsigned value, the
// result is empty if both indexes are out of range, even on opposite sides.
func stringsegment(s *String, n1, n2 int) *String {
	ln := len(s.sStr)
	if (n1 < 0 || n1 >= ln) && (n2 < 0 || n2 >= ln) {
		return makestring("")
	}
	n1 = min(max(n1, 0), ln-1)
	n2 = min(max(n2, 0), ln-1)
	r := newBytes(bytes.Clone(s.sStr[min(n1, n2) : max(n1, n2)+1]))
	if n1 > n2 {
		slices.Reverse(r.sStr)
	}
	return r
}

// stringshift shifts the bits of a string, to higher positions if n > 0.
// The length does not change.
func stringshift(s *String, n int) *String {
	ln := len(s.sStr)
	if ln == 0 || n == 0 {
		return s
	}
	right := n < 0
	if right {
		n = -n
	}
	j := uint(n & 7)
	n = min(n>>3, ln)
	r := make([]byte, ln)
	var ch byte
	if right {
		for i := ln - 1; i >= n; i-- {
			r[i-n] = s.sStr[i]>>j | ch
			ch = s.sStr[i] << (8 - j)
		}
	} else {
		for i := range ln - n {
			r[i+n] = s.sStr[i]<<j | ch
			ch = s.sStr[i] >> (8 - j)
		}
	}
	return newBytes(r)
}

func toupper(c int) int {
	if c >= 'a' && c <= 'z' {
		return c - 'a' + 'A'
	}
	return c
}

func tolower(c int) int {
	if c >= 'A' && c <= 'Z' {
		return c - 'A' + 'a'
	}
	return c
}

// stringtoupper converts a string in place.
func stringtoupper(s *String) *String {
	for i, c := range s.sStr {
		s.sStr[i] = byte(toupper(int(c)))
	}
	return s
}

// stringtolower converts a string in place.
func stringtolower(s *String) *String {
	for i, c := range s.sStr {
		s.sStr[i] = byte(tolower(int(c)))
	}
	return s
}

// stringcpy overwrites the start of s1 with s2, keeping the length of s1.
func stringcpy(s1, s2 *String) *String {
	if n := copy(s1.sStr, s2.sStr); n < len(s1.sStr) {
		s1.sStr[n] = 0
	}
	return s1
}

// stringncpy overwrites num characters of s1 with s2 padded with NULs.
func stringncpy(s1, s2 *String, num uint64) *String {
	n := int(min(num, uint64(len(s1.sStr))))
	k := copy(s1.sStr[:n], s2.sStr)
	clear(s1.sStr[k:n])
	return s1
}

// stringcontent returns the number of nonzero bits.
func stringcontent(s *String) int {
	n := 0
	for _, c := range s.sStr {
		n += bits.OnesCount8(c)
	}
	return n
}

func stringhighbit(s *String) int {
	for i, c := range slices.Backward(s.sStr) {
		if c != 0 {
			return i<<3 + bits.Len8(c) - 1
		}
	}
	return -1
}

func stringlowbit(s *String) int {
	for i, c := range s.sStr {
		if c != 0 {
			return i<<3 + bits.TrailingZeros8(c)
		}
	}
	return -1
}

// stringcmp reports whether two strings differ.
func stringcmp(s1, s2 *String) bool { return !bytes.Equal(s1.sStr, s2.sStr) }

// stringrel compares two strings.
func stringrel(s1, s2 *String) int { return bytes.Compare(s1.sStr, s2.sStr) }

// foldchar returns the value by which stringcaserel orders a character: that
// of glibc's tolower for a signed char, where '\xff' is EOF.
func foldchar(c byte) int {
	if c == 0xff {
		return -1
	}
	return tolower(int(c))
}

// stringcaserel compares two strings, ignoring case.
func stringcaserel(s1, s2 *String) int {
	for i := range min(len(s1.sStr), len(s2.sStr)) {
		if c := cmp.Compare(foldchar(s1.sStr[i]), foldchar(s2.sStr[i])); c != 0 {
			return c
		}
	}
	return cmp.Compare(len(s1.sStr), len(s2.sStr))
}

// stringbit returns a bit of a string, -1 if the index is out of range.
func stringbit(s *String, index int) int {
	if index < 0 || index>>3 >= len(s.sStr) {
		return -1
	}
	return int(s.sStr[index>>3]>>(index&7)) & 1
}

// stringtest reports whether a string has a nonzero character.
func stringtest(s *String) bool {
	return slices.ContainsFunc(s.sStr, func(c byte) bool { return c != 0 })
}

func stringsetbit(s *String, index int, val bool) int {
	if index < 0 {
		return 1
	}
	if index>>3 >= len(s.sStr) {
		return 2
	}
	s.sStr[index>>3] &^= 1 << (index & 7)
	if val {
		s.sStr[index>>3] |= 1 << (index & 7)
	}
	return 0
}

// stringsearch looks for the first occurrence of s2 in s1[start:end].
func stringsearch(s1, s2 *String, start, end int, index *zvalue) int {
	start = max(start, 0)
	if end < start+len(s2.sStr) {
		return -1
	}
	if len(s2.sStr) == 0 {
		*index = itoz(start)
		return 0
	}
	if i := bytes.Index(s1.sStr[start:min(end, len(s1.sStr))], s2.sStr); i >= 0 {
		*index = itoz(start + i)
		return 0
	}
	return -1
}

// stringrsearch looks for the last occurrence of s2 in s1[start:end].
func stringrsearch(s1, s2 *String, start, end int, index *zvalue) int {
	start = max(start, 0)
	end = min(end, len(s1.sStr))
	if end < start+len(s2.sStr) {
		return -1
	}
	if len(s2.sStr) == 0 {
		*index = itoz(start)
		return 0
	}
	if i := bytes.LastIndex(s1.sStr[start:end], s2.sStr); i >= 0 {
		*index = itoz(start + i)
		return 0
	}
	return -1
}

// String constants, referred to by index from compiled code.  The first one
// added is preceded by the null string.
var stringconsts []*String

// addstring returns the index of a string constant, adding it if needed.
func addstring(str string) int {
	if len(stringconsts) == 0 {
		stringconsts = append(stringconsts, nullstring)
	}
	for i, s := range stringconsts {
		if string(s.sStr) == str {
			return i
		}
	}
	stringconsts = append(stringconsts, makestring(str))
	return len(stringconsts) - 1
}

func findstring(index int) *String {
	if index < 0 || index >= len(stringconsts) {
		mathError("Bad index for findstring")
	}
	return stringconsts[index]
}

// printechar prints the first character of a string the way it could appear
// in a string literal.  The next character is needed to disambiguate octal
// escapes.
func printechar(s []byte) int {
	ch := s[0]
	if ch >= ' ' && ch < 127 && ch != '\\' && ch != '"' && ch != '\'' {
		mathChr(int(ch))
		return 1
	}
	mathChr('\\')
	if i := bytes.IndexByte([]byte("\a\b\f\n\r\t\v\\\"'\x00\x1b"), ch); i >= 0 {
		if ch == 0 && len(s) > 1 && s[1] >= '0' && s[1] < '8' {
			mathStr("000")
			return 4
		}
		mathChr(int("abfnrtv\\\"'0e"[i]))
		return 2
	}
	mathFmt("x%02x", ch)
	return 4
}

// fitstring prints a string, leaving out the middle if it is too wide.
func fitstring(str []byte, ln, width int) {
	ln = min(ln, len(str))
	most := (width - 3) / 2
	if ln == 0 {
		return
	}
	i := 0
	for n := 0; i < ln && n < most; i++ {
		n += printechar(str[i:])
	}
	if i >= ln {
		return
	}
	var ch, nch byte
	j := ln
	for n := 0; j > i && n < most; j, nch = j-1, ch {
		ch = str[j-1]
		n++
		if ch >= ' ' && ch <= 127 && ch != '\\' && ch != '"' {
			continue
		}
		n++
		if bytes.IndexByte([]byte("\a\b\f\n\r\t\v\\\"'\x1b"), ch) >= 0 {
			continue
		}
		if ch >= 64 || nch >= '0' && nch <= '7' {
			n += 2
			continue
		}
		if ch >= 8 {
			n++
		}
	}
	if j > i {
		mathStr("...")
	}
	for ; j < ln; j++ {
		printechar(str[j:])
	}
}

func strprint(s *String) {
	for i := range s.sStr {
		printechar(s.sStr[i:])
	}
}

// showstrings lists the strings in use.  C calc lists every string object
// with a reference count; the Go port has no such counts and lists the
// null string and the string literals instead.
func showstrings() {
	printf("Index  Links  Length  String\n")
	printf("-----  -----  ------  ------\n")
	printf("    0  %5d        0  \"\"\n", 1)
	count := 1
	for i, s := range stringconsts {
		if len(s.sStr) != 0 {
			count++
			showliteral(i, s)
		}
	}
	printf("\nNumber: %d\n", count)
}

// showliterals lists the string literals of the program, and the null string
// if there are any.
func showliterals() {
	printf("Index  Links  Length  String\n")
	printf("-----  -----  ------  ------\n")
	for i, s := range stringconsts {
		showliteral(i, s)
	}
	printf("\nNumber: %d\n", len(stringconsts))
}

func showliteral(index int, s *String) {
	printf("%5d  %5d  %6d  \"", index, 1, len(s.sStr))
	fitstring(s.sStr, len(s.sStr), 50)
	printf("\"\n")
}

// at returns character i of a string, 0 past its end like the NUL of a C
// string.
func (s *String) at(i int) byte {
	if i < len(s.sStr) {
		return s.sStr[i]
	}
	return 0
}

// strtrunc returns s cut to at most n characters.
func strtrunc(s *String, n int) *String {
	if n < len(s.sStr) {
		return &String{sStr: s.sStr[:n]}
	}
	return s
}

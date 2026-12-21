package calc

import (
	"math/big"
	"slices"
)

// Copying between strings, blocks, numbers, files, matrices and lists, for
// the copy and blkcpy builtins.

// copystod copies num elements of svp starting at ssi to dvp starting at
// dsi.  It returns 0 or an error code.
func copystod(svp *Value, ssi, num int, dvp *Value, dsi int) int {
	var sblk, dblk *Block
	if svp.vSubtype&V_NOCOPYFROM != 0 {
		return E_COPY_13
	}
	if dvp.vSubtype&V_NOCOPYTO != 0 {
		return E_COPY_14
	}
	noreloc := dvp.vSubtype&V_NOREALLOC != 0
	switch svp.vType {
	case V_NBLOCK:
		if svp.vNblock().subtype&V_NOCOPYFROM != 0 {
			return E_COPY_15
		}
		sblk = svp.vNblock().blk
		if sblk.data == nil {
			return E_COPY_08
		}
	case V_BLOCK:
		sblk = svp.vBlock()
	case V_STR, V_OCTET, V_NUM, V_FILE, V_MAT, V_LIST:
	default:
		return E_COPY_09
	}
	switch dvp.vType {
	case V_NBLOCK:
		if dvp.vNblock().subtype&V_NOCOPYTO != 0 {
			return E_COPY_16
		}
		noreloc = noreloc || dvp.vNblock().subtype&V_NOREALLOC != 0
		dblk = dvp.vNblock().blk
		if dblk.data == nil {
			return E_COPY_10
		}
	case V_BLOCK:
		noreloc = dvp.vSubtype&V_NOREALLOC != 0
		dblk = dvp.vBlock()
	case V_STR, V_NUM, V_FILE, V_MAT, V_LIST:
	default:
		return E_COPY_11
	}
	switch svp.vType {
	case V_BLOCK, V_NBLOCK:
		switch dvp.vType {
		case V_BLOCK, V_NBLOCK:
			return copyblk2blk(sblk, ssi, num, dblk, dsi, noreloc)
		case V_NUM:
			var n *Number
			rt := copyblk2num(sblk, ssi, num, dvp.vNum(), dsi, &n)
			if rt == 0 && n != nil {
				dvp.setNum(n)
			}
			return rt
		case V_FILE:
			return copyblk2file(sblk, ssi, num, dvp.vFile(), dsi)
		case V_MAT:
			return copyblk2mat(sblk, ssi, num, dvp.vMat(), dsi)
		case V_STR:
			return copyblk2str(sblk, ssi, num, dvp.vStr(), dsi)
		}
		return E_COPY_12
	case V_STR:
		switch dvp.vType {
		case V_BLOCK, V_NBLOCK:
			return copystr2blk(svp.vStr(), ssi, num, dblk, dsi, noreloc)
		case V_FILE:
			return copystr2file(svp.vStr(), ssi, num, dvp.vFile(), dsi)
		case V_STR:
			return copystr2str(svp.vStr(), ssi, num, dvp.vStr(), dsi)
		}
		return E_COPY_12
	case V_OCTET:
		ostr := octetCString(svp.vOctet())
		switch dvp.vType {
		case V_BLOCK, V_NBLOCK:
			return copyostr2blk(ostr, ssi, num, dblk, dsi, noreloc)
		case V_STR:
			return copyostr2str(ostr, ssi, num, dvp.vStr(), dsi)
		}
		return E_COPY_12
	case V_NUM:
		if dblk != nil {
			return copynum2blk(svp.vNum(), ssi, num, dblk, dsi, noreloc)
		}
	case V_FILE:
		if dblk != nil {
			return copyfile2blk(svp.vFile(), ssi, num, dblk, dsi, noreloc)
		}
	case V_MAT:
		if dblk != nil {
			return copymat2blk(svp.vMat(), ssi, num, dblk, dsi, noreloc)
		}
		switch dvp.vType {
		case V_MAT:
			return copymat2mat(svp.vMat(), ssi, num, dvp.vMat(), dsi)
		case V_LIST:
			return copymat2list(svp.vMat(), ssi, num, dvp.vList(), dsi)
		}
	case V_LIST:
		if dblk != nil {
			return E_COPY_12
		}
		switch dvp.vType {
		case V_MAT:
			return copylist2mat(svp.vList(), ssi, num, dvp.vMat(), dsi)
		case V_LIST:
			return copylist2list(svp.vList(), ssi, num, dvp.vList(), dsi)
		}
	}
	return E_COPY_12
}

// octetCString returns the NUL-terminated string that starts at an octet,
// which is what C calc copies from an octet.
func octetCString(o Octet) []byte {
	var b []byte
	switch {
	case o.str != nil:
		b = o.str.sStr
	case o.blk != nil:
		b = o.blk.data
	}
	if o.i >= len(b) {
		return nil
	}
	b = b[o.i:]
	for i, c := range b {
		if c == 0 {
			return b[:i]
		}
	}
	return b
}

// checkRange checks and completes a source range of a container with n
// elements.  ok is false with an error code in rc, or true with rc 0 if
// there is something to copy.
func checkRange(ssi, num, n int, emptyFirst bool) (int, int, bool) {
	if ssi > n {
		return 0, E_COPY_02, false
	}
	if num < 0 {
		num = n - ssi
	}
	if emptyFirst && num == 0 {
		return 0, 0, false
	}
	if ssi+num > n {
		return 0, E_COPY_05, false
	}
	if num == 0 {
		return 0, 0, false
	}
	return num, 0, true
}

// storeValues replaces destination values, keeping their subtypes.
func storeValues(dst []*Value, src []Value) {
	for i, vq := range dst {
		subtype := vq.vSubtype
		freevalue(vq)
		*vq = src[i]
		vq.vSubtype |= subtype
	}
}

func matPtrs(m *Matrix, start, n int) []*Value {
	r := make([]*Value, n)
	for i := range r {
		r[i] = &m.mTable[start+i]
	}
	return r
}

func listPtrs(lp *List, start, n int) []*Value {
	r := make([]*Value, n)
	ep := listelement(lp, start)
	for i := range r {
		r[i] = &ep.eValue
		ep = ep.eNext
	}
	return r
}

func copyValues(src []*Value) []Value {
	r := make([]Value, len(src))
	for i, vp := range src {
		copyvalue(vp, &r[i])
	}
	return r
}

func copymat2mat(smat *Matrix, ssi, num int, dmat *Matrix, dsi int) int {
	num, rc, ok := checkRange(ssi, num, smat.mSize, false)
	if !ok {
		return rc
	}
	dsi = max(dsi, 0)
	if dsi+num > dmat.mSize {
		return E_COPY_07
	}
	storeValues(matPtrs(dmat, dsi, num), copyValues(matPtrs(smat, ssi, num)))
	return 0
}

func copyblk2mat(blk *Block, ssi, num int, dmat *Matrix, dsi int) int {
	num, rc, ok := checkRange(ssi, num, blk.datalen, false)
	if !ok {
		return rc
	}
	dsi = max(dsi, 0)
	if dsi+num > dmat.mSize {
		return E_COPY_07
	}
	vals := make([]Value, num)
	for i := range vals {
		vals[i].vType = V_NUM
		vals[i].vSubtype = V_NOSUBTYPE
		vals[i].setNum(itoq(int(blk.data[ssi+i])))
	}
	storeValues(matPtrs(dmat, dsi, num), vals)
	return 0
}

// growBlock makes room for newlen octets in a block.
func growBlock(dblk *Block, newlen int, noreloc bool) int {
	if newlen >= dblk.maxsize {
		if noreloc {
			return E_COPY_17
		}
		dblk.resizeData((1 + newlen/dblk.blkchunk) * dblk.blkchunk)
	}
	return 0
}

func copymat2blk(smat *Matrix, ssi, num int, dblk *Block, dsi int, noreloc bool) int {
	num, rc, ok := checkRange(ssi, num, smat.mSize, true)
	if !ok {
		return rc
	}
	if dsi < 0 {
		dsi = dblk.datalen
	}
	newlen := dsi + num
	if newlen <= 0 {
		return E_COPY_07
	}
	if rc := growBlock(dblk, newlen, noreloc); rc != 0 {
		return rc
	}
	for i := 0; i < num; i++ {
		copy2octet(&smat.mTable[ssi+i], dblk.data[dsi+i:dsi+i+1])
	}
	dblk.datalen = max(dblk.datalen, newlen)
	return 0
}

func copymat2list(smat *Matrix, ssi, num int, lp *List, dsi int) int {
	num, rc, ok := checkRange(ssi, num, smat.mSize, true)
	if !ok {
		return rc
	}
	dsi = max(dsi, 0)
	if dsi+num > lp.lCount {
		return E_COPY_07
	}
	vals := copyValues(matPtrs(smat, ssi, num))
	storeValues(listPtrs(lp, dsi, num), vals)
	return 0
}

func copylist2mat(lp *List, ssi, num int, dmat *Matrix, dsi int) int {
	num, rc, ok := checkRange(ssi, num, lp.lCount, true)
	if !ok {
		return rc
	}
	dsi = max(dsi, 0)
	if dsi+num > dmat.mSize {
		return E_COPY_07
	}
	storeValues(matPtrs(dmat, dsi, num), copyValues(listPtrs(lp, ssi, num)))
	return 0
}

func copylist2list(slp *List, ssi, num int, dlp *List, dsi int) int {
	num, rc, ok := checkRange(ssi, num, slp.lCount, true)
	if !ok {
		return rc
	}
	dsi = max(dsi, 0)
	if dsi+num > dlp.lCount {
		return E_COPY_07
	}
	vals := copyValues(listPtrs(slp, ssi, num))
	storeValues(listPtrs(dlp, dsi, num), vals)
	return 0
}

// writeToFile writes octets to an open file, at position dsi unless dsi is
// negative or the file is stdout or stderr.
func writeToFile(b []byte, id int, dsi int) int {
	fiop := findid(id, 1)
	if fiop == nil {
		return E_COPYF_1
	}
	fp := fiop.fp
	if id == 1 || id == 2 {
		if fp.write(b) != nil || fp.flush() != nil {
			return E_COPYF_3
		}
		return 0
	}
	if dsi >= 0 {
		if fp.seek(int64(dsi), 0) != nil {
			return E_COPYF_2
		}
	}
	if fp.write(b) != nil {
		return E_COPYF_3
	}
	fp.flush()
	return 0
}

func copyblk2file(sblk *Block, ssi, num int, id int, dsi int) int {
	if ssi > sblk.datalen {
		return E_COPY_02
	}
	if num < 0 {
		num = sblk.datalen - ssi
	}
	if num == 0 {
		return 0
	}
	if num > sblk.datalen-ssi {
		return E_COPY_05
	}
	return writeToFile(sblk.data[ssi:ssi+num], id, dsi)
}

func copyfile2blk(id int, ssi, num int, dblk *Block, dsi int, noreloc bool) int {
	if id < 3 {
		return E_COPYF_1
	}
	fiop := findid(id, 0)
	if fiop == nil {
		return E_COPYF_1
	}
	fp := fiop.fp
	fp.flush()
	st, err := fp.stat()
	if err != nil {
		return E_COPYF_2
	}
	if st.Size > 1<<31-1 {
		return E_COPY_05
	}
	num, rc, ok := checkRange(ssi, num, int(st.Size), true)
	if !ok {
		return rc
	}
	if fp.seek(int64(ssi), 0) != nil {
		return E_COPYF_2
	}
	if dsi < 0 {
		dsi = dblk.datalen
	}
	newlen := dsi + num
	if newlen <= 0 {
		return E_COPY_07
	}
	if rc := growBlock(dblk, newlen, noreloc); rc != 0 {
		return rc
	}
	for i := 0; i < num; i++ {
		c := fp.getc()
		if c == EOF {
			return E_COPYF_4
		}
		dblk.data[dsi+i] = byte(c)
	}
	dblk.datalen = max(dblk.datalen, newlen)
	return 0
}

func copystr2file(str *String, ssi, num int, id int, dsi int) int {
	ln := len(str.sStr)
	if ssi >= ln {
		return E_COPY_02
	}
	if num < 0 {
		num = ln - ssi
	}
	if num <= 0 {
		return 0
	}
	if num > ln-ssi {
		return E_COPY_05
	}
	return writeToFile(str.sStr[ssi:ssi+num], id, dsi)
}

func copyblk2blk(sblk *Block, ssi, num int, dblk *Block, dsi int, noreloc bool) int {
	num, rc, ok := checkRange(ssi, num, sblk.datalen, true)
	if !ok {
		return rc
	}
	if dsi < 0 {
		dsi = dblk.datalen
	}
	newlen := dsi + num
	if newlen <= 0 {
		return E_COPY_07
	}
	src := slices.Clone(sblk.data[ssi : ssi+num])
	if rc := growBlock(dblk, newlen, noreloc); rc != 0 {
		return rc
	}
	copy(dblk.data[dsi:], src)
	dblk.datalen = max(dblk.datalen, newlen)
	return 0
}

func copystr2blk(str *String, ssi, num int, dblk *Block, dsi int, noreloc bool) int {
	ln := len(str.sStr)
	if ssi >= ln {
		return E_COPY_02
	}
	if num < 0 {
		num = ln - ssi
	}
	if num <= 0 {
		return 0
	}
	if num > ln-ssi {
		return E_COPY_05
	}
	if dsi < 0 {
		dsi = dblk.datalen
	}
	newlen := dsi + num + 1
	if newlen <= 0 {
		return E_COPY_07
	}
	if rc := growBlock(dblk, newlen, noreloc); rc != 0 {
		return rc
	}
	copy(dblk.data[dsi:], str.sStr[ssi:ssi+num])
	dblk.data[dsi+num] = 0
	dblk.datalen = max(dblk.datalen, newlen)
	return 0
}

// copybytes2str overwrites the octets of dstr from dsi on, without changing
// its length.
func copybytes2str(src []byte, ssi, num int, dstr *String, dsi int) int {
	if num < 0 || ssi+num > len(src) {
		num = len(src) - ssi
	}
	if num <= 0 {
		return 0
	}
	dsi = max(dsi, 0)
	if dsi+num > len(dstr.sStr) {
		num = len(dstr.sStr) - dsi
	}
	if num > 0 {
		copy(dstr.sStr[dsi:dsi+num], src[ssi:ssi+num])
	}
	return 0
}

func copystr2str(sstr *String, ssi, num int, dstr *String, dsi int) int {
	return copybytes2str(sstr.sStr, ssi, num, dstr, dsi)
}

func copyblk2str(sblk *Block, ssi, num int, dstr *String, dsi int) int {
	return copybytes2str(sblk.data[:sblk.datalen], ssi, num, dstr, dsi)
}

func copyostr2str(sstr []byte, ssi, num int, dstr *String, dsi int) int {
	return copybytes2str(sstr, ssi, num, dstr, dsi)
}

// copyostr2blk copies a NUL-terminated string, including the NUL, to a
// block.
func copyostr2blk(str []byte, ssi, num int, dblk *Block, dsi int, noreloc bool) int {
	src := append(slices.Clone(str), 0)
	ln := len(src)
	if ssi > ln {
		return E_COPY_02
	}
	if num < 0 || ssi+num > ln {
		num = ln - ssi
	}
	if num <= 0 {
		return 0
	}
	if dsi < 0 {
		dsi = dblk.datalen
	}
	newlen := dsi + num
	if newlen <= 0 {
		return E_COPY_07
	}
	if rc := growBlock(dblk, newlen, noreloc); rc != 0 {
		return rc
	}
	copy(dblk.data[dsi:], src[ssi:ssi+num])
	dblk.datalen = max(dblk.datalen, newlen)
	return 0
}

// copynum2blk copies 32-bit words of the numerator of a number to a block,
// as little-endian octets.
func copynum2blk(snum *Number, ssi, num int, dblk *Block, dsi int, noreloc bool) int {
	n := zhalves(snum.num)
	num, rc, ok := checkRange(ssi, num, n, true)
	if !ok {
		return rc
	}
	if dsi < 0 {
		dsi = dblk.datalen
	}
	newlen := dsi + num*4
	if newlen <= 0 {
		return E_COPY_07
	}
	if rc := growBlock(dblk, newlen, noreloc); rc != 0 {
		return rc
	}
	copy(dblk.data[dsi:], zhalfBytes(snum.num)[ssi*4:(ssi+num)*4])
	dblk.datalen = max(dblk.datalen, newlen)
	return 0
}

// copyblk2num copies octets of a block into the numerator of a number,
// starting at 32-bit word dsi.  Like C calc, the result is an integer.
func copyblk2num(sblk *Block, ssi, num int, dnum *Number, dsi int, res **Number) int {
	num, rc, ok := checkRange(ssi, num, sblk.datalen, true)
	if !ok {
		return rc
	}
	n := zhalves(dnum.num)
	if dsi < 0 {
		dsi = n
	}
	newlen := dsi + (num+3)/4
	if newlen <= 0 {
		return E_COPY_07
	}
	b := make([]byte, newlen*4)
	copy(b, zhalfBytes(dnum.num))
	copy(b[dsi*4:], sblk.data[ssi:ssi+num])
	slices.Reverse(b)
	z := new(big.Int).SetBytes(b)
	ret := qalloc()
	ret.num = zsetsign(z, zisneg(dnum.num))
	*res = ret
	return 0
}

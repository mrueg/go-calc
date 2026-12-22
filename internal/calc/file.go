package calc

import (
	"fmt"
	"io"
	"math"
	"math/big"
	"os"
	"strings"

	"golang.org/x/sys/unix"
	"golang.org/x/term"
)

// File ids of the standard streams.
const (
	FILEID_NONE   = -1
	FILEID_STDIN  = 0
	FILEID_STDOUT = 1
	FILEID_STDERR = 2
	MODE_LEN      = 3 // length of the longest mode string, "rb+"
	READSIZE      = 1024
)

// FileIO is a file opened by the calc language.
type FileIO struct {
	id        int    // id of the file
	fp        *File  // the open stream
	dev       uint64 // device of the file
	inode     uint64 // inode of the file
	name      string // name of the file, "" if the slot is unused
	reading   bool   // open for reading
	writing   bool   // open for writing
	appending bool   // open for appending
	action    byte   // 'r' or 'w' for the last action, 0 if none
	mode      string // mode the file was opened with
}

var (
	files   [MAXFILES]FileIO
	ioindex [MAXFILES]int // slots of the open files, in order of opening
	lastid  = FILEID_STDERR
	idnum   = 3 // number of open files
)

// fileInit sets up the entries for the standard streams.
func fileInit() {
	files[0] = FileIO{id: FILEID_STDIN, fp: stdin, name: "(stdin)", reading: true, action: 'r', mode: "r"}
	files[1] = FileIO{id: FILEID_STDOUT, fp: stdout, name: "(stdout)", writing: true, action: 'w', mode: "w"}
	files[2] = FileIO{id: FILEID_STDERR, fp: stderr, name: "(stderr)", writing: true, action: 'w', mode: "w"}
	for i := 0; i < 3; i++ {
		if st, err := files[i].fp.stat(); err == nil {
			files[i].dev, files[i].inode = devIno(&st)
		}
		ioindex[i] = i
	}
	lastid = FILEID_STDERR
	idnum = 3
	// Descriptors inherited from the parent are listed as well, opened
	// in the widest mode their access mode allows, as C's fdopen does.
	// This relies on fileInit running before calc opens any file of its
	// own and before anything starts Go's network poller.
	for fd := 3; fd < MAXFILES; fd++ {
		fl, err := unix.FcntlInt(uintptr(fd), unix.F_GETFL, 0)
		if err != nil {
			continue
		}
		var mode string
		switch fl & unix.O_ACCMODE {
		case unix.O_RDWR:
			mode = "r+"
		case unix.O_RDONLY:
			mode = "r"
		case unix.O_WRONLY:
			mode = "w"
		default:
			continue
		}
		name := fmt.Sprintf("descriptor[%d]", fd)
		initFileio(&files[idnum], name, mode, idnum, newFile(os.NewFile(uintptr(fd), name)))
		ioindex[idnum] = idnum
		idnum++
		lastid++
	}
}

// initFileio fills in a file table entry.
func initFileio(fiop *FileIO, name, mode string, id int, fp *File) {
	st, _ := fp.stat()
	dev, ino := devIno(&st)
	*fiop = FileIO{id: id, fp: fp, name: name, dev: dev, inode: ino}
	modestr := ""
	if mode != "" {
		switch mode[0] {
		case 'r':
			modestr = "r"
			fiop.reading = true
		case 'w':
			modestr = "w"
			fiop.writing = true
		case 'a':
			modestr = "a"
			fiop.writing = true
			fiop.appending = true
		}
	}
	if modestr != "" {
		if strings.Contains(mode, "b") {
			modestr += "b"
		}
		if strings.Contains(mode, "+") {
			if modestr[0] == 'r' {
				fiop.writing = true
			} else {
				fiop.reading = true
			}
			modestr += "+"
		}
	}
	fiop.mode = modestr
}

// freeslot returns the index of an unused slot of the file table.
func freeslot() int {
	for i := 3; i < MAXFILES; i++ {
		if files[i].name == "" {
			return i
		}
	}
	mathError("This should not happen in openid()!!!")
	return -1
}

// openid opens a file and returns its id, FILEID_NONE if that fails.
func openid(name, mode string) int {
	if idnum >= MAXFILES {
		return -E_MANYOPEN
	}
	i := freeslot()
	fp := fOpen(name, mode)
	if fp == nil {
		return FILEID_NONE
	}
	lastid++
	ioindex[idnum] = i
	idnum++
	initFileio(&files[i], name, mode, lastid, fp)
	return lastid
}

// openpathid opens a file found in a list of directories.
func openpathid(name, mode, pathlist string) int {
	if idnum >= MAXFILES {
		return -E_MANYOPEN
	}
	i := freeslot()
	fp, openpath := fPathopen(name, mode, pathlist)
	if fp == nil {
		return FILEID_NONE
	}
	lastid++
	ioindex[idnum] = i
	idnum++
	initFileio(&files[i], openpath, mode, lastid, fp)
	return lastid
}

// reopenid reopens a file id with another mode, and possibly another file
// if name is not "".
func reopenid(id int, mode, name string) int {
	if id == FILEID_STDIN || id == FILEID_STDOUT || id == FILEID_STDERR {
		mathError("Cannot freopen stdin, stdout, or stderr")
	}
	var fiop *FileIO
	var fp *File
	i := ioslot(id, 3)
	if i == idnum {
		if name == "" {
			eprintf("File not open, need file name\n")
			return FILEID_NONE
		}
		if idnum >= MAXFILES {
			eprintf("Too many open files\n")
			return FILEID_NONE
		}
		j := freeslot()
		fiop = &files[j]
		fp = fOpen(name, mode)
		if fp == nil {
			eprintf("Cannot open file\n")
			return FILEID_NONE
		}
		ioindex[idnum] = j
		idnum++
		fiop.id = id
	} else {
		fiop = &files[ioindex[i]]
		fiop.fp.close()
		if name == "" {
			fp = fOpen(fiop.name, mode)
		} else {
			fp = fOpen(name, mode)
		}
		if fp == nil {
			fiop.name = ""
			idnum--
			for ; i < idnum; i++ {
				ioindex[i] = ioindex[i+1]
			}
			return FILEID_NONE
		}
	}
	if name == "" {
		name = fiop.name
	}
	initFileio(fiop, name, mode, id, fp)
	return id
}

// ioslot returns the position in ioindex of the open file id, searching
// from position from, or idnum if it is not open.
func ioslot(id, from int) int {
	for i := from; i < idnum; i++ {
		if files[ioindex[i]].id == id {
			return i
		}
	}
	return idnum
}

// findid returns the entry of an open file, nil if there is none.  If
// writable is 1 or 0, the file must be open for writing or reading.
func findid(id int, writable int) *FileIO {
	if id < 0 || id > lastid {
		return nil
	}
	i := ioslot(id, 0)
	if i == idnum {
		return nil
	}
	fiop := &files[ioindex[i]]
	if writable >= 0 {
		if writable != 0 && !fiop.writing || writable == 0 && !fiop.reading {
			return nil
		}
	}
	return fiop
}

func validid(id int) bool { return findid(id, -1) != nil }

// indexid converts a number to a file id.
func indexid(index int) int {
	if index < 0 || index > lastid {
		return FILEID_NONE
	}
	return index
}

// closeid closes a file.  It returns 1 if it was not open, EOF on error.
func closeid(id int) int {
	if id == FILEID_STDIN || id == FILEID_STDOUT || id == FILEID_STDERR {
		mathError("Cannot close stdin, stdout, or stderr")
	}
	i := ioslot(id, 3)
	if i == idnum {
		return 1
	}
	fiop := &files[ioindex[i]]
	idnum--
	for ; i < idnum; i++ {
		ioindex[i] = ioindex[i+1]
	}
	fiop.name = ""
	bad := fiop.fp.ferror()
	if fiop.fp.close() != nil {
		bad = true
	}
	fiop.fp = nil
	if bad {
		return EOF
	}
	return 0
}

// closeall closes all files but the standard streams.
func closeall() int {
	err := 0
	for i := 3; i < idnum; i++ {
		fiop := &files[ioindex[i]]
		if fiop.fp != nil {
			fiop.name = ""
			if fiop.fp.close() != nil {
				err = EOF
			}
			fiop.fp = nil
		}
	}
	idnum = 3
	return err
}

// errorid reports whether a file has its error indicator set.
func errorid(id int) bool {
	fiop := findid(id, -1)
	if fiop == nil {
		return true
	}
	return fiop.fp.ferror()
}

// eofid reports whether a file is at its end.
func eofid(id int) bool {
	fiop := findid(id, -1)
	if fiop == nil {
		return true
	}
	return fiop.fp.feof()
}

func flushfp(fp *File) int {
	if fp.flush() != nil {
		return EOF
	}
	return 0
}

// flushid flushes a file open for writing.
func flushid(id int) int {
	fiop := findid(id, -1)
	if fiop == nil || !fiop.writing || fiop.action == 'r' {
		return 0
	}
	return flushfp(fiop.fp)
}

// flushall flushes all files open for writing but the standard streams.
func flushall() int {
	err := 0
	for i := 3; i < idnum; i++ {
		fiop := &files[ioindex[i]]
		if fiop.writing && fiop.action != 'r' {
			err |= flushfp(fiop.fp)
		}
	}
	return err
}

// toReading prepares a file for reading after writing.
func (fiop *FileIO) toReading() bool {
	if fiop.action == 'w' {
		if fiop.fp.flush() != nil {
			return false
		}
	}
	fiop.action = 'r'
	return true
}

// toWriting prepares a file for writing after reading.
func (fiop *FileIO) toWriting() {
	if fiop.action == 'r' {
		fiop.fp.syncRead()
	}
	fiop.action = 'w'
}

func isspacec(c int) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\v' || c == '\f' || c == '\r'
}

// readid reads a string from a file.  The flags select the characters that
// end it: 1 newline, 2 NUL, 4 white space (leading white space is skipped).
// With flag 8 the terminating character is not included.  It returns 0 on
// success, EOF at end of file, and a positive number on other errors.
func readid(id int, flags int, retstr **String) int {
	fiop := findid(id, 0)
	if fiop == nil {
		return 1
	}
	nlstop := flags&1 != 0
	nullstop := flags&2 != 0
	wsstop := flags&4 != 0
	rmstop := flags&8 != 0
	fp := fiop.fp
	if !fiop.toReading() {
		return 3
	}
	var c int
	if wsstop {
		for {
			c = fp.getc()
			if !isspacec(c) {
				break
			}
		}
		fp.ungetc(c)
	}
	var str []byte
	for {
		c = fp.getc()
		if c == EOF {
			break
		}
		stop := nlstop && c == '\n' || nullstop && c == 0 || wsstop && isspacec(c)
		if stop && rmstop {
			break
		}
		str = append(str, byte(c))
		if stop {
			break
		}
	}
	if len(str) == 0 && c == EOF {
		return EOF
	}
	*retstr = newBytes(str)
	return 0
}

// getcharid reads a character from a file.
func getcharid(id int) int {
	fiop := findid(id, 0)
	if fiop == nil {
		return -2
	}
	if !fiop.toReading() {
		return -3
	}
	return fiop.fp.getc()
}

// printid prints a file value.
func printid(id int, flags int) int {
	fiop := findid(id, -1)
	if fiop == nil {
		if flags&PRINT_UNAMBIG != 0 {
			mathFmt("FILE %d closed", id)
		} else {
			mathStr("\"\"")
		}
		return 1
	}
	if flags&PRINT_UNAMBIG == 0 {
		mathChr('"')
		mathStr(fiop.name)
		mathChr('"')
		return 0
	}
	mathFmt("FILE %d \"%s\" (%s", id, fiop.name, fiop.mode)
	fp := fiop.fp
	pos, err := fp.tell()
	if err != nil || pos < 0 {
		if fp.fd() > 2 {
			mathStr("Error while determining file position!")
		}
		mathChr(')')
		return 0
	}
	mathStr(", pos ")
	zprintval(big.NewInt(pos), 0, 0)
	if fp.ferror() {
		mathStr(", error")
	}
	if fp.feof() {
		mathStr(", eof")
	}
	mathChr(')')
	printf(" fileno: %d ", fp.fd())
	return 0
}

// octetString returns the bytes from an octet up to the next NUL.
func octetString(o Octet) string { return string(octetCString(o)) }

// printformatted prints a value for idprintf.
func printformatted(vp *Value, printstring, printchar bool) {
	var data []byte
	switch vp.vType {
	case V_OCTET:
		switch {
		case printstring:
			mathStr(octetString(vp.vOctet()))
		case printchar:
			mathChr(int(vp.vOctet().get()))
		default:
			printvalue(vp, PRINT_NORMAL)
		}
		return
	case V_BLOCK:
		data = vp.vBlock().data
	case V_NBLOCK:
		if vp.vNblock().blk == nil || vp.vNblock().blk.data == nil {
			if !printstring && !printchar {
				printvalue(vp, PRINT_NORMAL)
			}
			return
		}
		data = vp.vNblock().blk.data
	default:
		printvalue(vp, PRINT_NORMAL)
		return
	}
	switch {
	case printstring:
		mathStr(cstr(data))
	case printchar:
		if len(data) > 0 {
			mathChr(int(data[0]))
		} else {
			mathChr(0)
		}
	default:
		printvalue(vp, PRINT_NORMAL)
	}
}

// idprintf prints values to a file according to a format.
func idprintf(id int, format string, count int, vals []*Value) int {
	fiop := findid(id, 1)
	if fiop == nil {
		return 1
	}
	fiop.toWriting()
	printstring := false
	printchar := false
	mathSetfp(fiop.fp)
	p := 0
	next := func() int {
		c := int(at(format, p))
		if p < len(format) {
			p++
		}
		return c
	}
	for {
		ch := next()
		if ch == 0 {
			break
		}
		if ch != '%' {
			mathChr(ch)
			continue
		}
		didneg := false
		didprecision := false
		width, precision := 0, 0
		ch = next()
		if ch == '-' {
			didneg = true
			ch = next()
		}
		for ch >= '0' && ch <= '9' {
			width = width*10 + ch - '0'
			ch = next()
		}
		if ch == '.' {
			didprecision = true
			ch = next()
			for ch >= '0' && ch <= '9' {
				precision = precision*10 + ch - '0'
				ch = next()
			}
		}
		// C keeps both in a long, which wraps the same way.  A value
		// beyond 31 bits, the limit config("display") also sets, would
		// not fit in memory: C hangs, and here it is an error.
		if uint(width) > math.MaxInt32 || uint(precision) > math.MaxInt32 {
			mathSetfp(stdout)
			mathError("printf width or precision is too large")
		}
		if ch == 'l' {
			ch = next()
		}
		oldmode := conf.outmode
		newmode := oldmode
		olddigits := conf.outdigits
		newdigits := olddigits
		if didprecision {
			newdigits = precision
		}
		switch ch {
		case 's':
			printstring = true
			printchar = true
		case 'c':
			printchar = true
		case 'd':
		case 'f':
			newmode = MODE_REAL
		case 'e':
			newmode = MODE_EXP
		case 'n':
			newmode = MODE_ENG
		case 'g':
			newmode = MODE_REAL_AUTO
		case 'r':
			newmode = MODE_FRAC
		case 'o':
			newmode = MODE_OCTAL
		case 'x':
			newmode = MODE_HEX
		case 'b':
			newmode = MODE_BINARY
		case 0:
			mathSetfp(stdout)
			return 0
		default:
			mathChr(ch)
			continue
		}
		count--
		if count < 0 {
			mathPad(width)
			continue
		}
		vp := vals[0]
		vals = vals[1:]
		mathSetdigits(newdigits)
		mathSetmode(newmode)
		if width == 0 || vp.vType == V_MAT || vp.vType == V_LIST {
			printformatted(vp, printstring, printchar)
			mathSetmode(oldmode)
			mathSetdigits(olddigits)
			continue
		}
		mathDivertio()
		printformatted(vp, printstring, printchar)
		str := mathGetdivertedio()
		if strings.Contains(str, "\n") {
			width = 0
		}
		str = cutNul(str)
		if !didneg {
			mathPad(width - len(str))
		}
		mathStr(str)
		if didneg {
			mathPad(width - len(str))
		}
		mathSetmode(oldmode)
		mathSetdigits(olddigits)
	}
	mathSetfp(stdout)
	return 0
}

// idfputc writes a character to a file.
func idfputc(id int, ch int) int {
	fiop := findid(id, 1)
	if fiop == nil {
		return 1
	}
	fiop.toWriting()
	mathSetfp(fiop.fp)
	mathChr(ch)
	mathSetfp(stdout)
	return 0
}

// idungetc pushes a character back onto a file being read.
func idungetc(id int, ch int) int {
	fiop := findid(id, 0)
	if fiop == nil || fiop.action != 'r' {
		return -2
	}
	return fiop.fp.ungetc(ch)
}

// idfputs writes a string to a file.
func idfputs(id int, str *String) int {
	fiop := findid(id, 1)
	if fiop == nil {
		return 1
	}
	fiop.toWriting()
	fiop.fp.write(str.sStr)
	return 0
}

// idfputstr writes a string and a NUL to a file.
func idfputstr(id int, str string) int {
	fiop := findid(id, 1)
	if fiop == nil {
		return 1
	}
	fiop.toWriting()
	mathSetfp(fiop.fp)
	mathStr(str)
	mathChr(0)
	mathSetfp(stdout)
	return 0
}

func rewindfp(fp *File) {
	_ = fp.seek(0, io.SeekStart)
	fp.clearerr()
}

// rewindid moves to the start of a file.
func rewindid(id int) int {
	fiop := findid(id, -1)
	if fiop == nil {
		return 1
	}
	rewindfp(fiop.fp)
	fiop.action = 0
	return 0
}

// rewindall rewinds all files but the standard streams.
func rewindall() {
	for i := 3; i < idnum; i++ {
		fiop := &files[ioindex[i]]
		rewindfp(fiop.fp)
		fiop.action = 0
	}
}

// getloc returns the position in a file.
func getloc(id int, res *zvalue) int {
	fiop := findid(id, -1)
	if fiop == nil {
		return -1
	}
	pos, err := fiop.fp.tell()
	if err != nil || pos < 0 {
		return -1
	}
	*res = big.NewInt(pos)
	return 0
}

// ftellid returns the position in a file.
func ftellid(id int, res *zvalue) int {
	fiop := findid(id, -1)
	if fiop == nil {
		return -2
	}
	pos, err := fiop.fp.tell()
	if err != nil || pos < 0 {
		return -2
	}
	*res = big.NewInt(pos)
	return 0
}

// inRangeOffT reports whether a position fits in a file offset.
func inRangeOffT(z zvalue) bool { return z.IsInt64() }

// fseekid moves within a file.
func fseekid(id int, offset zvalue, whence int) int {
	if !inRangeOffT(offset) {
		return -3
	}
	off := offset.Int64()
	fiop := findid(id, -1)
	if fiop == nil {
		return -2
	}
	if whence < 0 || whence > 2 {
		return -3
	}
	if fiop.fp.seek(off, whence) != nil {
		return -1
	}
	return 0
}

// getsize returns the size of a file.
func getsize(id int, res *zvalue) int {
	fiop := findid(id, -1)
	if fiop == nil {
		return 1
	}
	if fiop.fp == nil {
		return 2
	}
	st, err := fiop.fp.stat()
	if err != nil {
		return -1
	}
	*res = big.NewInt(st.Size)
	return 0
}

// getDevice returns the device of a file.
func getDevice(id int, dev *zvalue) int {
	fiop := findid(id, -1)
	if fiop == nil {
		return -1
	}
	*dev = new(big.Int).SetUint64(fiop.dev)
	return 0
}

// getInode returns the inode of a file.
func getInode(id int, inode *zvalue) int {
	fiop := findid(id, -1)
	if fiop == nil {
		return -1
	}
	*inode = new(big.Int).SetUint64(fiop.inode)
	return 0
}

// showfiles lists the open files.
func showfiles() {
	var listed [MAXFILES]bool
	var inodes [MAXFILES]uint64
	var sizes [MAXFILES]int64
	for i := 0; i < idnum; i++ {
		fiop := &files[ioindex[i]]
		st, err := fiop.fp.stat()
		if err != nil {
			printf("Bad fstat for file %d\n", fiop.id)
			sizes[i] = -1
		} else {
			_, inodes[i] = devIno(&st)
			sizes[i] = st.Size
		}
	}
	for i := 0; i < idnum; i++ {
		if listed[i] {
			continue
		}
		fiop := &files[ioindex[i]]
		printf("\t")
		printid(fiop.id, PRINT_UNAMBIG)
		if sizes[i] == -1 {
			mathChr('\n')
			continue
		}
		printf(" size = %d\n", sizes[i])
		for j := i + 1; j < idnum; j++ {
			if listed[j] || sizes[j] == -1 {
				continue
			}
			if inodes[j] == inodes[i] {
				listed[j] = true
				printf("\t  = ")
				printid(files[ioindex[j]].id, PRINT_UNAMBIG)
				printf("\n")
			}
		}
	}
	printf("\tNumber open = %d\n", idnum)
	printf("\tLastid = %d\n", lastid)
}

// getscanfield reads characters that are (or, with negative scannum, are
// not) among the scannum characters of scanset, up to width characters.
func getscanfield(fp *File, skip bool, width int, scannum int, scanset string, strptr *string) {
	comp := scannum < 0
	if comp {
		scannum = -scannum
	}
	var str []byte
	chnum := 0
	var c int
	for {
		c = fp.getc()
		if c == EOF || c == 0 {
			break
		}
		chnum++
		if scannum != 0 && (strings.IndexByte(scanset[:scannum], byte(c)) < 0) != comp {
			break
		}
		if !skip {
			str = append(str, byte(c))
		}
		if chnum == width {
			break
		}
	}
	if !(width != 0 && chnum == width) && c != 0 {
		fp.ungetc(c)
	}
	if !skip {
		*strptr = string(str)
	}
}

// getscanwhite reads white space, or with negative scannum, characters
// that are not white space.
func getscanwhite(fp *File, skip bool, width int, scannum int, strptr *string) {
	comp := scannum < 0
	if comp {
		scannum = -scannum
	}
	var str []byte
	chnum := 0
	var c int
	for {
		c = fp.getc()
		if c == EOF || c == 0 {
			break
		}
		chnum++
		if scannum != 0 && !isspacec(c) != comp {
			break
		}
		if !skip {
			str = append(str, byte(c))
		}
		if chnum == width {
			break
		}
	}
	if !(width != 0 && chnum == width) && c != 0 {
		fp.ungetc(c)
	}
	if !skip {
		*strptr = string(str)
	}
}

// fscanfile reads values from a file according to a scanf format and
// assigns them to the variables vals point to.  It returns the number of
// assignments, or EOF at end of file.
func fscanfile(fp *File, format string, count int, vals []*Value) int {
	if fp.feof() {
		return EOF
	}
	p := 0
	next := func() byte {
		c := at(format, p)
		p++
		return c
	}
	assign := func() *Value {
		v := vals[0]
		vals = vals[1:]
		count--
		if v.vType != V_ADDR {
			mathError("fscanfile: assigning to non-variable")
		}
		return v.vAddr()
	}
	assnum := 0
	for {
		var f byte
		var c int
		for {
			f = next()
			if isspacec(int(f)) {
				getscanwhite(fp, true, 0, 6, nil)
				for {
					f = next()
					if !isspacec(int(f)) {
						break
					}
				}
			}
			c = fp.getc()
			if c == EOF {
				return assnum
			}
			if f == '%' {
				f = next()
				if f != '%' && f != 0 {
					break
				}
			}
			if int(f) != c || f == 0 {
				fp.ungetc(c)
				return assnum
			}
		}
		fp.ungetc(c)
		skip := f == '*'
		if !skip && count == 0 {
			return assnum
		}
		if skip {
			f = next()
		}
		width := 0
		for f >= '0' && f <= '9' {
			width = 10*width + int(f-'0')
			f = next()
		}
		var str string
		switch f {
		case 'c':
			if width == 0 {
				width = 1
			}
			getscanfield(fp, skip, width, 0, "", &str)
		case 's':
			getscanwhite(fp, true, 0, 6, nil)
			if fp.feof() {
				return assnum
			}
			getscanwhite(fp, skip, width, -6, &str)
		case '[':
			f = at(format, p)
			comp := f == '^'
			if comp {
				p++
				f = at(format, p)
			}
			start := p
			if f == 0 {
				return assnum
			}
			from := p
			if f == ']' {
				from++
			}
			end := -1
			if from <= len(format) {
				if k := strings.IndexByte(format[from:], ']'); k >= 0 {
					end = from + k
				}
			}
			if end < 0 {
				return assnum
			}
			scannum := end - start
			if comp {
				scannum = -scannum
			}
			p = end + 1
			getscanfield(fp, skip, width, scannum, format[start:end], &str)
		case 'f', 'e', 'r', 'i':
			getscanwhite(fp, true, 0, 6, nil)
			if fp.feof() {
				return assnum
			}
			if skip {
				fskipnum(fp)
				continue
			}
			assnum++
			v := assign()
			subtype := v.vSubtype
			freevalue(v)
			freadsum(fp, v)
			v.vSubtype = subtype
			continue
		case 'n':
			assnum++
			v := assign()
			subtype := v.vSubtype
			freevalue(v)
			cur, err := fp.tell()
			if err != nil || cur < 0 {
				mathError("fscanfile: failed to ftello file")
			}
			*v = Value{vType: V_NUM, vSubtype: subtype}
			v.setNum(qzint(big.NewInt(cur)))
			continue
		default:
			eprintf("Unsupported scan specifier")
			return assnum
		}
		if !skip {
			assnum++
			v := assign()
			subtype := v.vSubtype
			freevalue(v)
			*v = Value{vType: V_STR, vSubtype: subtype}
			v.setStr(makestring(str))
		}
	}
}

// fscanfid reads values from a file according to a format.
func fscanfid(id int, format string, count int, vals []*Value) int {
	fiop := findid(id, 0)
	if fiop == nil {
		return -2
	}
	if !fiop.toReading() {
		return -4
	}
	return fscanfile(fiop.fp, format, count, vals)
}

// scanfstr reads values from a string according to a format.
func scanfstr(str, format string, count int, vals []*Value) int {
	return fscanfile(memFile([]byte(str)), format, count, vals)
}

// fgetch reads a character like C code reading into a char: EOF stays -1.
func fgetch(fp *File) int { return fp.getc() }

// freadnum reads a number, possibly imaginary, from a file.
func freadnum(fp *File, valptr *Value) {
	decimals, exp := 0, 0
	sign, negexp, havedp, imag, exptoobig := false, false, false, false, false
	ch := fgetch(fp)
	if ch == '+' || ch == '-' {
		sign = ch == '-'
		ch = fgetch(fp)
	}
	num := new(big.Int)
	ten := big.NewInt(10)
	for {
		if ch >= '0' && ch <= '9' {
			num.Mul(num, ten)
			num.Add(num, big.NewInt(int64(ch-'0')))
			if havedp {
				decimals++
			}
		} else if ch == '.' {
			havedp = true
		} else {
			break
		}
		ch = fgetch(fp)
	}
	if ch == 'e' || ch == 'E' {
		ch = fgetch(fp)
		if ch == '+' || ch == '-' {
			negexp = ch == '-'
			ch = fgetch(fp)
		}
		for ch >= '0' && ch <= '9' {
			if !exptoobig {
				exp = exp*10 + ch - '0'
				if exp > 1000000 {
					exptoobig = true
				}
			}
			ch = fgetch(fp)
		}
	}
	if ch == 'i' || ch == 'I' {
		imag = true
	} else {
		fp.ungetc(ch)
	}
	if num.Sign() == 0 {
		*valptr = Value{vType: V_NUM}
		valptr.setNum(qzero)
		return
	}
	if exptoobig {
		*valptr = errorValue(E_BIGEXP)
		return
	}
	if sign {
		num.Neg(num)
	}
	var z zvalue = num
	zden := ztenpow(decimals)
	if exp != 0 {
		tmp := ztenpow(exp)
		if negexp {
			zden = zmul(zden, tmp)
		} else {
			z = zmul(z, tmp)
		}
	}
	if !zisunit(z) && !zisunit(zden) {
		div := zgcd(z, zden)
		if !zisunit(div) {
			z = zequo(z, div)
			zden = zequo(zden, div)
		}
	}
	q := &Number{z, zden}
	if imag {
		c := comalloc()
		c.imag = q
		*valptr = Value{vType: V_COM}
		valptr.setCom(c)
	} else {
		*valptr = Value{vType: V_NUM}
		valptr.setNum(q)
	}
}

// freadsum reads a sum of products of numbers.
func freadsum(fp *File, valptr *Value) {
	var v1, v2, v3 Value
	freadprod(fp, &v1)
	ch := fgetch(fp)
	for ch == '+' || ch == '-' {
		freadprod(fp, &v2)
		if ch == '+' {
			addvalue(&v1, &v2, &v3)
		} else {
			subvalue(&v1, &v2, &v3)
		}
		v1 = v3
		ch = fgetch(fp)
	}
	fp.ungetc(ch)
	*valptr = v1
}

// freadprod reads a product or quotient of numbers.
func freadprod(fp *File, valptr *Value) {
	var v1, v2, v3 Value
	freadnum(fp, &v1)
	ch := fgetch(fp)
	for ch == '*' || ch == '/' {
		freadnum(fp, &v2)
		if ch == '*' {
			mulvalue(&v1, &v2, &v3)
		} else {
			divvalue(&v1, &v2, &v3)
		}
		v1 = v3
		ch = fgetch(fp)
	}
	fp.ungetc(ch)
	*valptr = v1
}

// fskipnum skips what freadsum would read.
func fskipnum(fp *File) {
	var ch int
	for {
		ch = fgetch(fp)
		if ch == '+' || ch == '-' {
			ch = fgetch(fp)
		}
		for ch >= '0' && ch <= '9' || ch == '.' {
			ch = fgetch(fp)
		}
		if ch == 'e' || ch == 'E' {
			ch = fgetch(fp)
			if ch == '+' || ch == '-' {
				ch = fgetch(fp)
			}
			for ch >= '0' && ch <= '9' {
				ch = fgetch(fp)
			}
		}
		if ch == 'i' || ch == 'I' {
			ch = fgetch(fp)
		}
		if ch != '/' && ch != '*' && ch != '+' && ch != '-' {
			break
		}
	}
	fp.ungetc(ch)
}

// isattyid reports whether a file is a terminal: 1 if it is, 0 if not, -2
// if it is not open.
func isattyid(id int) int {
	fiop := findid(id, -1)
	if fiop == nil {
		return -2
	}
	if fd := fiop.fp.fd(); fd >= 0 && term.IsTerminal(fd) {
		return 1
	}
	return 0
}

// fsearch looks for a string in a file between the positions start and
// end.  It returns 0 and the position in res if it is found, 1 if not, and
// other values on errors.
func fsearch(id int, str string, start, end zvalue, res *zvalue) int {
	if !inRangeOffT(start) {
		return -6
	}
	fstart := start.Int64()
	if !inRangeOffT(end) {
		return -7
	}
	fend := end.Int64()
	fiop := findid(id, 0)
	if fiop == nil {
		return -2
	}
	fp := fiop.fp
	if fiop.action == 'w' {
		fp.flush()
	}
	if fend < fstart {
		return 1
	}
	if fp.seek(fstart, io.SeekStart) != nil {
		return EOF
	}
	if str == "" || str[0] == 0 {
		return 2
	}
	str = cutNul(str)
	c := str[0]
	rest := str[1:]
	zoneRemain := fend - fstart
	fp.clearerr()
	for {
		r := fp.getc()
		if r == EOF {
			break
		}
		if byte(r) == c {
			cur, err := fp.tell()
			if err != nil {
				return -3
			}
			k := 0
			for ; k < len(rest); k++ {
				r = fp.getc()
				if r == EOF || byte(r) != rest[k] {
					break
				}
			}
			if r == EOF {
				break
			}
			if k == len(rest) {
				found, err := fp.tell()
				if err != nil {
					return -5
				}
				found--
				*res = big.NewInt(found - int64(len(rest)))
				return 0
			}
			if fp.seek(cur, io.SeekStart) != nil {
				return -4
			}
		}
		if zoneRemain <= 0 {
			if fp.seek(fend+1, io.SeekStart) != nil {
				return EOF
			}
			break
		}
		zoneRemain--
	}
	if fp.ferror() {
		return EOF
	}
	return 1
}

// frsearch looks backwards for a string in a file, starting at position
// first and going down to last.
func frsearch(id int, str string, first, last zvalue, res *zvalue) int {
	if !inRangeOffT(first) {
		return -6
	}
	ffirst := first.Int64()
	if !inRangeOffT(last) {
		return -7
	}
	flast := last.Int64()
	fiop := findid(id, 0)
	if fiop == nil {
		return -2
	}
	fp := fiop.fp
	if fiop.action == 'w' {
		fp.flush()
	}
	str = cutNul(str)
	if str == "" {
		if fp.seek(ffirst, io.SeekStart) != nil {
			return EOF
		}
		*res = big.NewInt(ffirst)
		return 0
	}
	c := str[0]
	rest := str[1:]
	fp.clearerr()
	for cur := ffirst; cur >= flast; cur-- {
		if fp.seek(cur, io.SeekStart) != nil {
			return EOF
		}
		r := fp.getc()
		if r == EOF {
			return EOF
		}
		if byte(r) == c {
			k := 0
			for k < len(rest) {
				r = fp.getc()
				if r == EOF || byte(r) != rest[k] {
					break
				}
				k++
			}
			if r == EOF {
				return EOF
			}
			if k == len(rest) {
				*res = big.NewInt(cur)
				fp.ungetc(r)
				return 0
			}
		}
	}
	if fp.seek(flast, io.SeekStart) != nil {
		return EOF
	}
	if fp.ferror() {
		return EOF
	}
	return 1
}

// findfname returns the name of an open file, "" if it is not open.
func findfname(id int) string {
	fiop := findid(id, -1)
	if fiop == nil {
		return ""
	}
	return fiop.name
}

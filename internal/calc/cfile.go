package calc

import (
	"bytes"
	"errors"
	"hash/fnv"
	"io"
	"io/fs"
	"os"
	"strings"
	"sync"
	"syscall"
)

const EOF = -1

// File is a buffered stream with the semantics of a C stdio FILE, which is
// what the calc language exposes: a single position shared by reads and
// writes, sticky end-of-file and error indicators, and unget.
type File struct {
	f        *os.File
	rbuf     []byte // data read from f but not yet consumed
	wbuf     []byte // data accepted but not yet written to f
	store    []byte // backing storage for rbuf
	eof      bool
	err      error
	unbuf    bool // write through immediately
	linebuf  bool // flush after each newline
	appendTo bool
	mem      *bytes.Reader // contents of a read-only file in memory, used instead of f
	memIno   uint64        // identifies an embedded file, for read -once

	// wmu guards wbuf: the interrupt handler writes its messages to
	// stdout from a goroutine of its own.
	wmu sync.Mutex
}

// embeddedFS holds the files installed below defaultSharedir, for use when
// they are not installed.  It may be nil.
var embeddedFS fs.FS

// memFile returns a read-only File with the given contents.
func memFile(b []byte) *File { return &File{mem: bytes.NewReader(b)} }

func (fp *File) rawRead(p []byte) (int, error) {
	if fp.mem != nil {
		return fp.mem.Read(p)
	}
	return fp.f.Read(p)
}

func (fp *File) rawSeek(off int64, whence int) (int64, error) {
	if fp.mem != nil {
		return fp.mem.Seek(off, whence)
	}
	return fp.f.Seek(off, whence)
}

// stat returns information about the open file.
func (fp *File) stat() (syscall.Stat_t, error) {
	var st syscall.Stat_t
	if fp.mem != nil {
		st.Size = fp.mem.Size()
		st.Dev-- // all ones or -1: a device number no real file has; the type differs by OS
		st.Ino = fp.memIno
		return st, nil
	}
	err := syscall.Fstat(fp.fd(), &st)
	return st, err
}

// devIno returns the device and inode numbers of a file.
func devIno(st *syscall.Stat_t) (dev, ino uint64) {
	return uint64(st.Dev), uint64(st.Ino) //nolint:unconvert // the field types depend on the system
}

// reopen makes fp a stream on f, with no buffered data and its indicators
// cleared, like freopen(3), which also drops the buffering set by setbuf.
func (fp *File) reopen(f *os.File) {
	fp.wmu.Lock()
	defer fp.wmu.Unlock()
	fp.f, fp.mem, fp.memIno = f, nil, 0
	fp.rbuf, fp.wbuf = nil, fp.wbuf[:0]
	fp.eof, fp.err = false, nil
	fp.unbuf, fp.linebuf, fp.appendTo = false, false, false
}

func (fp *File) ferror() bool { return fp.err != nil }
func (fp *File) feof() bool   { return fp.eof }

const fileBufSize = 8192

func newFile(f *os.File) *File { return &File{f: f} }

var (
	stdin  = newFile(os.Stdin)
	stdout = newFile(os.Stdout)
	stderr = &File{f: os.Stderr, unbuf: true}
)

func (fp *File) fd() int {
	if fp.f == nil {
		return -1
	}
	return int(fp.f.Fd())
}

func (fp *File) flush() error {
	fp.wmu.Lock()
	defer fp.wmu.Unlock()
	return fp.flushLocked()
}

func (fp *File) flushLocked() error {
	if len(fp.wbuf) == 0 {
		return nil
	}
	if fp.f == nil {
		fp.wbuf = fp.wbuf[:0]
		fp.err = syscall.EBADF
		return fp.err
	}
	_, err := fp.f.Write(fp.wbuf)
	fp.wbuf = fp.wbuf[:0]
	if err != nil {
		fp.err = err
		errno = errnoOf(err)
	}
	return err
}

// syncRead gives up any read-ahead so that the OS file position matches the
// logical one.
func (fp *File) syncRead() {
	if len(fp.rbuf) > 0 {
		_, _ = fp.rawSeek(-int64(len(fp.rbuf)), io.SeekCurrent)
		fp.rbuf = nil
	}
}

func (fp *File) write(b []byte) error {
	if len(b) == 0 {
		return nil
	}
	fp.syncRead()
	fp.wmu.Lock()
	defer fp.wmu.Unlock()
	fp.wbuf = append(fp.wbuf, b...)
	if fp.unbuf || len(fp.wbuf) >= fileBufSize {
		return fp.flushLocked()
	}
	if fp.linebuf && bytes.IndexByte(b, '\n') >= 0 {
		return fp.flushLocked()
	}
	return nil
}

func (fp *File) puts(s string) error { return fp.write([]byte(s)) }
func (fp *File) putc(c byte) error   { return fp.write([]byte{c}) }

// getc returns the next byte or EOF.
func (fp *File) getc() int {
	if len(fp.rbuf) == 0 {
		if fp.eof {
			return EOF
		}
		if fp == stdin {
			_ = stdout.flush()
		}
		_ = fp.flush()
		if fp.store == nil {
			fp.store = make([]byte, fileBufSize)
		}
		buf := fp.store
		if fp.unbuf {
			// Read no more than is used, so that other processes
			// sharing the file find the rest, as with setbuf(fp, NULL).
			buf = buf[:1]
		}
		for {
			n, err := fp.rawRead(buf)
			if n > 0 {
				fp.rbuf = fp.store[:n]
				break
			}
			if err == nil || errors.Is(err, syscall.EINTR) {
				continue
			}
			if errors.Is(err, io.EOF) {
				fp.eof = true
			} else {
				fp.err = err
				errno = errnoOf(err)
			}
			return EOF
		}
	}
	c := fp.rbuf[0]
	fp.rbuf = fp.rbuf[1:]
	return int(c)
}

// ungetc pushes one byte back in front of the unread data.
func (fp *File) ungetc(c int) int {
	if c == EOF {
		return EOF
	}
	// Step back into the buffer the byte came from if there is room, so
	// that ungetc does not copy all the data read ahead.
	if start := len(fp.store) - cap(fp.rbuf); start > 0 && fp.inStore() {
		fp.store[start-1] = byte(c)
		fp.rbuf = fp.store[start-1 : start+len(fp.rbuf)]
	} else {
		fp.rbuf = append([]byte{byte(c)}, fp.rbuf...)
	}
	fp.eof = false
	return c
}

// inStore tells whether rbuf is a part of store reaching to its end, as it
// is after getc filled it.
func (fp *File) inStore() bool {
	c := cap(fp.rbuf)
	return c > 0 && c <= len(fp.store) && &fp.rbuf[:c][c-1] == &fp.store[len(fp.store)-1]
}

func (fp *File) seek(off int64, whence int) error {
	if err := fp.flush(); err != nil {
		return err
	}
	if whence == io.SeekCurrent {
		off -= int64(len(fp.rbuf))
	}
	_, err := fp.rawSeek(off, whence)
	if err == nil {
		fp.rbuf = nil
		fp.eof = false
	} else {
		errno = errnoOf(err)
	}
	return err
}

func (fp *File) tell() (int64, error) {
	if len(fp.wbuf) > 0 && fp.appendTo {
		_ = fp.flush()
	}
	p, err := fp.rawSeek(0, io.SeekCurrent)
	if err != nil {
		errno = errnoOf(err)
		return -1, err
	}
	return p - int64(len(fp.rbuf)) + int64(len(fp.wbuf)), nil
}

func (fp *File) close() error {
	err := fp.flush()
	if fp.f == nil {
		return err
	}
	if e := fp.f.Close(); err == nil {
		err = e
	}
	return err
}

func (fp *File) clearerr() { fp.eof, fp.err = false, nil }

// fopen opens a file with a C mode string.
func fopen(name, mode string) (*File, error) {
	if mode == "" {
		return nil, syscall.EINVAL
	}
	plus := strings.Contains(mode[1:], "+")
	var flags int
	switch mode[0] {
	case 'r':
	case 'w':
		flags = os.O_CREATE | os.O_TRUNC
	case 'a':
		flags = os.O_CREATE | os.O_APPEND
	default:
		return nil, syscall.EINVAL
	}
	switch {
	case plus:
		flags |= os.O_RDWR
	case mode[0] == 'r':
		flags |= os.O_RDONLY
	default:
		flags |= os.O_WRONLY
	}
	readOnly := mode[0] == 'r' && !plus
	if readOnly && embeddedFirst {
		if fp := openEmbedded(name); fp != nil {
			return fp, nil
		}
	}
	f, err := openRaw(name, flags)
	if err != nil {
		if readOnly {
			if fp := openEmbedded(name); fp != nil {
				return fp, nil
			}
		}
		errno = errnoOf(err)
		return nil, err
	}
	fp := newFile(f)
	fp.appendTo = mode[0] == 'a'
	if fp.appendTo && !plus {
		// As in glibc, the position of a file open only for appending
		// starts at the end.
		_, _ = f.Seek(0, io.SeekEnd)
	}
	return fp, nil
}

// openRaw opens a file with a plain system call.  os.OpenFile would register
// the file with the runtime poller, which keeps descriptors of its own, and
// files would not get the descriptor numbers they get in C.
func openRaw(name string, flags int) (*os.File, error) {
	fd, err := syscall.Open(name, flags|syscall.O_CLOEXEC, 0o666)
	if err != nil {
		return nil, &os.PathError{Op: "open", Path: name, Err: err}
	}
	return os.NewFile(uintptr(fd), name), nil
}

// embeddedFirst makes calc use its embedded copy of a file below
// defaultSharedir even when the file exists on disk.  It is set by the
// environment variable GOCALC_EMBEDDED, so that the files of another
// installed calc do not take their place, for example in tests.
var embeddedFirst = os.Getenv("GOCALC_EMBEDDED") != ""

// openEmbedded opens the embedded copy of a file below defaultSharedir, or
// returns nil if there is none.
func openEmbedded(name string) *File {
	if embeddedFS == nil || !strings.HasPrefix(name, defaultSharedir+"/") {
		return nil
	}
	b, err := fs.ReadFile(embeddedFS, strings.TrimPrefix(name, defaultSharedir+"/"))
	if err != nil {
		return nil
	}
	fp := memFile(b)
	h := fnv.New64a()
	_, _ = h.Write([]byte(name))
	fp.memIno = h.Sum64()
	return fp
}

// errno is the number of the last failed system call, as in C.
var errno int

// errnoOf extracts the system error number from an error.
func errnoOf(err error) int {
	if e, ok := errors.AsType[syscall.Errno](err); ok {
		return int(e)
	}
	if err == nil {
		return 0
	}
	if errors.Is(err, os.ErrClosed) {
		return int(syscall.EBADF)
	}
	return int(syscall.EIO)
}

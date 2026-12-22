package calc

import (
	"os"
	"os/exec"
	"path"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/unix"
)

// The pipe/fork/exec custom functions of custom/u_pfe.c.  Error messages
// keep the C file name and line numbers so that they read the same.

const (
	pfeReadStrlDflt = 1024 // default count for custom("read")
	pfeSizeBuffer   = 4096 // read buffer size of custom("pread")
)

// pfeError reports a failed system call like the C math_error calls with
// __FILE__ and __LINE__.
func pfeError(custname string, line int, what string, err error) {
	if what != "" {
		what += ": "
	}
	mathError("%s: u_pfe.c: %d: %s%s", custname, line, what, strerror(errnoOf(err)))
}

func pfeNum(n int) Value { return numValue(itoq(n)) }

// pfeArgRequire raises an error if argument idx (counted from 0) of a
// custom function was not given.
func pfeArgRequire(custname string, vals []*Value, idx int, name string) {
	if idx >= len(vals) {
		mathError("%s: argument %d (%s) is required", custname, idx+1, name)
	}
}

// pfeFdSet adds fd to a descriptor set for select, which holds only
// descriptors below FD_SETSIZE.
func pfeFdSet(custname string, fds *unix.FdSet, fd int) {
	if fd < 0 || fd >= 8*int(unsafe.Sizeof(*fds)) {
		mathError("%s: descriptor %d is out of range for select", custname, fd)
	}
	fds.Set(fd)
}

func pfeTypeRequire(custname string, vals []*Value, idx int, name string, wanted int) {
	pfeArgRequire(custname, vals, idx, name)
	if vals[idx].vType != wanted {
		mathError("%s: argment %d (%s) must be of type %s (%s given)", custname, idx+1, name,
			custType2str(wanted), custType2str(vals[idx].vType))
	}
}

func pfeRefTypeRequire(custname string, vals []*Value, idx int, name string, wanted int) {
	pfeArgRequire(custname, vals, idx, name)
	if vals[idx].vType != V_VPTR {
		mathError("%s: argment %d (%s) must be address (%s given) of type %s", custname, idx+1, name,
			custType2str(vals[idx].vType), custType2str(wanted))
	}
	if vals[idx].vAddr().vType != wanted {
		mathError("%s: argment %d (%s) must be address of type %s (%s given)", custname, idx+1, name,
			custType2str(wanted), custType2str(vals[idx].vAddr().vType))
	}
}

func pfeGetLong(custname string, vals []*Value, idx int, name string) int {
	pfeTypeRequire(custname, vals, idx, name, V_NUM)
	return qtoi(vals[idx].vNum())
}

// results of the optional argument checks
const (
	valvOptOOB = iota
	valvOptNull
	valvOptRefNull
	valvOptGood
	valvOptBad
)

func pfeOptionalTypeCheck(count int, vals []*Value, idx int, wanted int) int {
	if idx > count || idx >= len(vals) {
		return valvOptOOB
	}
	switch vals[idx].vType {
	case V_NULL:
		return valvOptNull
	case wanted:
		return valvOptGood
	}
	return valvOptBad
}

func pfeOptionalRefTypeCheck(count int, vals []*Value, idx int, wanted int) int {
	if idx > count || idx >= len(vals) {
		return valvOptOOB
	}
	if vals[idx].vType == V_NULL {
		return valvOptNull
	}
	if vals[idx].vType != V_VPTR {
		return valvOptBad
	}
	switch vals[idx].vAddr().vType {
	case V_NULL:
		return valvOptRefNull
	case wanted:
		return valvOptGood
	}
	return valvOptBad
}

// pfeOptional returns the optional argument at *idx if it has the wanted
// type, advancing *idx, or dflt.
func pfeOptional(count int, vals []*Value, idx *int, wanted int, ref bool, dflt *Value) *Value {
	var chk int
	if ref {
		chk = pfeOptionalRefTypeCheck(count, vals, *idx, wanted)
	} else {
		chk = pfeOptionalTypeCheck(count, vals, *idx, wanted)
	}
	switch chk {
	case valvOptBad:
		return dflt
	case valvOptNull:
		*idx++
		return dflt
	case valvOptOOB:
		return dflt
	}
	v := vals[*idx]
	if ref {
		v = v.vAddr()
	}
	*idx++
	return v
}

func pfeAssocSetInt(ap *Assoc, index Value, value int) {
	vp := associndex(ap, true, 1, []*Value{&index})
	*vp = pfeNum(value)
}

func pfeStrIndex(s string) Value {
	var v Value
	v.vType = V_STR
	v.setStr(makenewstring(s))
	return v
}

// uPfeFork would fork the process.  The Go runtime cannot continue in a
// forked child, so this is not supported; use pfe instead.
func uPfeFork(name string, count int, vals []*Value) Value {
	mathError("fork: fork is not supported by this implementation of calc")
	return Value{}
}

func uPfePipe(name string, count int, vals []*Value) Value {
	var fds [2]int
	if err := unix.Pipe(fds[:]); err != nil {
		pfeError("pipe", 385, "", err)
	}
	ap := assocalloc(2)
	pfeAssocSetInt(ap, pfeNum(0), fds[0])
	pfeAssocSetInt(ap, pfeNum(1), fds[1])
	var result Value
	result.vType = V_ASSOC
	result.setAssoc(ap)
	return result
}

// pfeArgs converts a list of strings to an argument vector.
func pfeArgs(custname string, lp *List) []string {
	var args []string
	s := 0
	for el := lp.lFirst; el != nil; el = el.eNext {
		if el.eValue.vType != V_STR {
			mathError("%s: argment 2 (args) element %d must be of type string (%s given)", custname, s,
				custType2str(el.eValue.vType))
		}
		args = append(args, el.eValue.vStr().text())
		s++
	}
	return args
}

// pfeLookPath finds a program like execvp(3) does.
func pfeLookPath(file string) (string, error) {
	if strings.Contains(file, "/") {
		return file, nil
	}
	p, err := exec.LookPath(file)
	if err != nil {
		return "", syscall.ENOENT
	}
	return p, nil
}

func uPfeExecvp(name string, count int, vals []*Value) Value {
	const custname = "execvp"
	pfeTypeRequire(custname, vals, 0, "file", V_STR)
	path := vals[0].vStr().text()
	pfeTypeRequire(custname, vals, 1, "args", V_LIST)
	args := pfeArgs(custname, vals[1].vList())
	p, err := pfeLookPath(path)
	if err == nil {
		stdout.flush()
		err = syscall.Exec(p, args, os.Environ())
	}
	pfeError(custname, 778, "", err)
	return pfeNum(errnoOf(err))
}

func uPfeDup(name string, count int, vals []*Value) Value {
	fd, err := unix.Dup(pfeGetLong("dup", vals, 0, "source"))
	if err != nil {
		pfeError("dup", 810, "", err)
	}
	return pfeNum(fd)
}

func uPfeDup2(name string, count int, vals []*Value) Value {
	src := pfeGetLong("dup2", vals, 0, "source")
	dst := pfeGetLong("dup2", vals, 1, "target")
	if err := unix.Dup2(src, dst); err != nil {
		pfeError("dup2", 842, "", err)
	}
	return pfeNum(dst)
}

func uPfeClose(name string, count int, vals []*Value) Value {
	if err := unix.Close(pfeGetLong("close", vals, 0, "fd")); err != nil {
		pfeError("close", 873, "", err)
	}
	return pfeNum(0)
}

func uPfeWrite(name string, count int, vals []*Value) Value {
	pfeTypeRequire("write", vals, 1, "string", V_STR)
	s := vals[1].vStr()
	n, err := unix.Write(pfeGetLong("write", vals, 0, "fd"), s.sStr)
	if err != nil {
		pfeError("write", 908, "", err)
	}
	return pfeNum(n)
}

func uPfeRead(name string, count int, vals []*Value) Value {
	strl := pfeReadStrlDflt
	if count >= 2 {
		strl = pfeGetLong("read", vals, 1, "count")
		if strl < 0 {
			mathError("read: argument 2 (count) must not be negative")
		}
	}
	buf := make([]byte, strl)
	r, err := unix.Read(pfeGetLong("read", vals, 0, "fd"), buf)
	if err != nil {
		pfeError("read", 948, "", err)
	}
	if r == 0 {
		return Value{vType: V_NULL}
	}
	var result Value
	result.vType = V_STR
	result.setStr(makestring(cstr(buf[:r])))
	return result
}

// pfeFdList reads an optional address of a list of descriptors into fds.
func pfeFdList(custname string, count int, vals []*Value, idx *int, name string, fds *unix.FdSet, setsize *int) *Value {
	switch pfeOptionalRefTypeCheck(count, vals, *idx, V_LIST) {
	case valvOptBad:
		return nil
	case valvOptNull:
		*idx++
		return nil
	case valvOptOOB:
		return nil
	case valvOptRefNull:
		mathError("%s: argument %d (%s) address of type null is not allowed", custname, *idx, name)
	}
	list := vals[*idx].vAddr()
	*idx++
	s := 0
	for el := list.vList().lFirst; el != nil; el = el.eNext {
		if el.eValue.vType != V_NUM {
			mathError("%s: argument %d (%s) element %d must be of type number (%s given)", custname, *idx, name, s,
				custType2str(el.eValue.vType))
		}
		i := qtoi(el.eValue.vNum())
		if *setsize < i+1 {
			*setsize = i + 1
		}
		pfeFdSet(custname, fds, i)
		s++
	}
	return list
}

// pfeFdGet returns a list of the descriptors of in that are set in fds.
func pfeFdGet(in *List, fds *unix.FdSet) Value {
	out := listalloc()
	for el := in.lFirst; el != nil; el = el.eNext {
		if fds.IsSet(qtoi(el.eValue.vNum())) {
			var o Value
			copyvalue(&el.eValue, &o)
			insertlistlast(out, &o)
		}
	}
	var v Value
	v.vType = V_LIST
	v.setList(out)
	return v
}

func uPfeSelect(name string, count int, vals []*Value) Value {
	const custname = "select"
	v := 0
	ssz := 0
	var rds, wts, ers unix.FdSet
	rdl := pfeFdList(custname, count, vals, &v, "reading", &rds, &ssz)
	wtl := pfeFdList(custname, count, vals, &v, "writing", &wts, &ssz)
	erl := pfeFdList(custname, count, vals, &v, "exceptional", &ers, &ssz)
	dflt := pfeNum(-1)
	tn := pfeOptional(count, vals, &v, V_NUM, false, &dflt).vNum()
	var tp *unix.Timeval
	switch {
	case qisneg(tn):
	case qisint(tn):
		if zge31b(tn.num) {
			mathError("sizeof(timeout) > 31 bytes")
		}
		tv := unix.NsecToTimeval(int64(ztoi(tn.num)) * 1e9)
		tp = &tv
	default:
		q2 := qint(qscale(tn, 20))
		if zge31b(q2.num) {
			mathError("sizeof(timeout as microseconds) > 31 bytes")
		}
		usec := int64(ztoi(q2.num))
		tv := unix.NsecToTimeval(usec * 1e3)
		tp = &tv
	}
	r, err := unix.Select(ssz, &rds, &wts, &ers, tp)
	if err != nil {
		pfeError(custname, 1154, "", err)
	}
	if rdl != nil {
		*rdl = pfeFdGet(rdl.vList(), &rds)
	}
	if wtl != nil {
		*wtl = pfeFdGet(wtl.vList(), &wts)
	}
	if erl != nil {
		*erl = pfeFdGet(erl.vList(), &ers)
	}
	return pfeNum(r)
}

var pfePollEvents = []struct {
	name string
	bit  int16
}{
	{"err", unix.POLLERR},
	{"hup", unix.POLLHUP},
	{"in", unix.POLLIN},
	{"nval", unix.POLLNVAL},
	{"out", unix.POLLOUT},
	{"pri", unix.POLLPRI},
	{"rdband", 0x80},
	{"rdnorm", 0x40},
	{"wrband", 0x200},
	{"wrnorm", 0x100},
}

func uPfePoll(name string, count int, vals []*Value) Value {
	const custname = "poll"
	const iName = "list of list(fd[, event1[, ...eventN]])"
	pfeTypeRequire(custname, vals, 0, iName, V_LIST)
	pfeRefTypeRequire(custname, vals, 1, "list", V_LIST)
	ov := vals[1].vAddr()
	v := 2
	dflt := pfeNum(-1)
	tn := pfeOptional(count, vals, &v, V_NUM, false, &dflt).vNum()
	if !qisint(tn) {
		mathError("%s: argument 2 (timeout) must be integer", custname)
	}
	t := qtoi(tn)
	il := vals[0].vList()
	pollfds := make([]unix.PollFd, il.lCount)
	s := 0
	for el := il.lFirst; el != nil; el = el.eNext {
		if el.eValue.vType != V_LIST {
			mathError("%s: argument %d (%s) element %d must be of type list (%s given)", custname, 1, iName, s,
				custType2str(el.eValue.vType))
		}
		elEl := el.eValue.vList().lFirst
		if elEl == nil {
			mathError("%s: argument %d (%s) element %d must not be empty", custname, 1, iName, s)
		}
		if elEl.eValue.vType != V_NUM {
			mathError("%s: argument %d (%s) element %d element %d must be of type number (%s given)", custname, 1, iName, s, 1,
				custType2str(elEl.eValue.vType))
		}
		if !qisint(elEl.eValue.vNum()) {
			mathError("%s: argument %d (%s) element %d element %d must be integer (%s given)", custname, 1, iName, s, 1,
				custType2str(elEl.eValue.vType))
		}
		pollfds[s].Fd = int32(qtoi(elEl.eValue.vNum()))
		elElS := 1
		for elEl = elEl.eNext; elEl != nil; elEl = elEl.eNext {
			if elEl.eValue.vType != V_STR {
				mathError("%s: argument %d (%s) element %d element %d must be of type string (%s given)", custname, 1, iName, s,
					elElS, custType2str(elEl.eValue.vType))
			}
			str := elEl.eValue.vStr().text()
			found := false
			for _, e := range pfePollEvents {
				if e.name == str {
					pollfds[s].Events |= e.bit
					found = true
					break
				}
			}
			if !found {
				mathError("%s: argument %d (%s) element %d element %d must be a string containing one of the "+
					"event names from POSIX poll.h or the manual for poll, lowercase without poll prefix (%s given)",
					custname, 1, iName, s, elElS, str)
			}
			elElS++
		}
		s++
	}
	r, err := unix.Poll(pollfds, t)
	if err != nil {
		pfeError(custname, 1303, "", err)
	}
	ol := listalloc()
	for _, p := range pollfds {
		ap := assocalloc(0)
		for _, e := range pfePollEvents {
			if p.Revents&e.bit == e.bit {
				pfeAssocSetInt(ap, pfeStrIndex(e.name), int(e.bit))
			}
		}
		var o Value
		o.vType = V_ASSOC
		o.setAssoc(ap)
		insertlistlast(ol, &o)
	}
	ov.setList(ol)
	return pfeNum(r)
}

func uPfeWait4(name string, count int, vals []*Value) Value {
	const custname = "wait4"
	v := 0
	pidNum := pfeOptional(count, vals, &v, V_NUM, false, nil)
	pfeRefTypeRequire(custname, vals, v, "status", V_ASSOC)
	sttAssoc := vals[v].vAddr()
	v++
	optList := pfeOptional(count, vals, &v, V_LIST, false, nil)
	usgAssoc := pfeOptional(count, vals, &v, V_ASSOC, true, nil)
	if pidNum == nil && optList != nil {
		mathError("%s: argument 1 (pid) being null doesn't support options list", custname)
	}
	if pidNum == nil && usgAssoc != nil {
		mathError("%s: argument 1 (pid) being null doesn't support usage assoc", custname)
	}
	opts := 0
	if optList != nil {
		s := 0
		for el := optList.vList().lFirst; el != nil; el = el.eNext {
			if el.eValue.vType != V_STR {
				mathError("%s: options list element %d must be of type string (%s given)", custname, s,
					custType2str(el.eValue.vType))
			}
			switch opt := el.eValue.vStr().text(); opt {
			case "nohang":
				opts |= unix.WNOHANG
			case "untraced":
				opts |= unix.WUNTRACED
			default:
				mathError("%s: options list element %d must be one of \"nohang\" or \"untraced\" (%s given)", custname, s, opt)
			}
			s++
		}
	}
	var stt unix.WaitStatus
	var usg unix.Rusage
	var usgP *unix.Rusage
	if usgAssoc != nil {
		usgP = &usg
	}
	pid := -1
	if pidNum != nil {
		pid = qtoi(pidNum.vNum())
	}
	r, err := unix.Wait4(pid, &stt, opts, usgP)
	if err != nil {
		pfeError(custname, 1431, "", err)
	}
	ap := sttAssoc.vAssoc()
	if stt.Exited() {
		pfeAssocSetInt(ap, pfeStrIndex("exited"), 1)
		pfeAssocSetInt(ap, pfeStrIndex("exitstatus"), stt.ExitStatus())
	}
	if stt.Signaled() {
		pfeAssocSetInt(ap, pfeStrIndex("signaled"), 1)
		pfeAssocSetInt(ap, pfeStrIndex("termsig"), int(stt.Signal()))
		pfeAssocSetInt(ap, pfeStrIndex("coredump"), b2i(stt.CoreDump()))
	}
	if stt.Stopped() {
		pfeAssocSetInt(ap, pfeStrIndex("stopped"), 1)
		pfeAssocSetInt(ap, pfeStrIndex("stopsig"), int(stt.StopSignal()))
	}
	return pfeNum(r)
}

// uPfePfe starts a program with pipes for its standard input, output and
// error.  The C version forks and then execs; here the child is started
// with a single fork and exec, which has the same effect.
func uPfePfe(name string, count int, vals []*Value) Value {
	const custname = "pfe"
	// The arguments are checked before any pipe is made, so that an
	// error does not leave pipes open.
	pfeRefTypeRequire(custname, vals, 0, "in", V_NUM)
	pfeRefTypeRequire(custname, vals, 1, "out", V_NUM)
	pfeRefTypeRequire(custname, vals, 2, "err", V_NUM)
	pfeTypeRequire(custname, vals, 3, "args", V_LIST)
	args := pfeArgs(custname, vals[3].vList())
	if len(args) == 0 {
		pfeError(custname, 1578, "execvp", syscall.EFAULT)
	}
	path, err := pfeLookPath(args[0])
	if err != nil {
		pfeError(custname, 1578, "execvp", err)
	}
	// All ends are close-on-exec: ForkExec dup2s the child's ends onto
	// its descriptors 0 to 2, which clears the flag there.  Every pipe
	// made is closed again if an error follows.
	var fds [6]int
	opened, started := 0, false
	defer func() {
		if !started {
			for _, fd := range fds[:opened] {
				_ = unix.Close(fd)
			}
		}
	}()
	for i, what := range []string{"(in) pipe", "(out) pipe", "(err) pipe"} {
		if err := cloexecPipe(fds[2*i : 2*i+2]); err != nil {
			pfeError(custname, 1493+3*i, what, err)
		}
		opened += 2
	}
	// The child reads from the in pipe and writes to the other two.
	childEnds := [3]int{fds[0], fds[3], fds[5]}
	stdout.flush()
	child, err := syscall.ForkExec(path, args, &syscall.ProcAttr{
		Env:   os.Environ(),
		Files: []uintptr{uintptr(childEnds[0]), uintptr(childEnds[1]), uintptr(childEnds[2])},
	})
	if err != nil {
		pfeError(custname, 1578, "execvp", err)
	}
	started = true
	vals[0].vAddr().setNum(itoq(fds[1]))
	vals[1].vAddr().setNum(itoq(fds[2]))
	vals[2].vAddr().setNum(itoq(fds[4]))
	for i, what := range []string{"in", "out", "err"} {
		if err := unix.Close(childEnds[i]); err != nil {
			pfeError(custname, 1517+3*i, "child: (parent "+what+") close", err)
		}
	}
	return pfeNum(child)
}

// cloexecPipe makes a pipe whose ends are both close-on-exec.  It holds
// syscall.ForkLock, as os.Pipe does where there is no pipe2 (darwin), so
// that no child started meanwhile inherits the ends.
func cloexecPipe(p []int) error {
	syscall.ForkLock.RLock()
	defer syscall.ForkLock.RUnlock()
	if err := unix.Pipe(p); err != nil {
		return err
	}
	unix.CloseOnExec(p[0])
	unix.CloseOnExec(p[1])
	return nil
}

func uPfePwrite(name string, count int, vals []*Value) Value {
	const custname = "pwrite"
	pfeTypeRequire(custname, vals, 1, "string", V_STR)
	s := vals[1].vStr()
	fd := pfeGetLong(custname, vals, 0, "fd")
	w, err := unix.Write(fd, s.sStr)
	if err != nil {
		pfeError(custname, 1620, "write", err)
	}
	if err := unix.Close(fd); err != nil {
		pfeError(custname, 1626, "close", err)
	}
	return pfeNum(w)
}

func uPfePread(name string, count int, vals []*Value) Value {
	const custname = "pread"
	pid := pfeGetLong(custname, vals, 0, "pid")
	out := pfeGetLong(custname, vals, 1, "out")
	errfd := pfeGetLong(custname, vals, 2, "err")
	var rbs unix.FdSet
	pfeFdSet(custname, &rbs, out)
	pfeFdSet(custname, &rbs, errfd)
	ssz := max(out, errfd, 0)
	var o, e []byte
	eoo, eoe := false, false
	var pco, pce error
	buf := make([]byte, pfeSizeBuffer)
	for !eoo || !eoe {
		rcs := rbs
		var nvm, nvm2 unix.FdSet
		if _, err := unix.Select(1+ssz, &rcs, &nvm, &nvm2, nil); err != nil {
			if err == unix.EINTR {
				continue
			}
			pfeError(custname, 1722, "select", err)
		}
		if rcs.IsSet(out) {
			r, err := unix.Read(out, buf)
			if err != nil {
				mathError("%s: u_pfe.c: %d: (out, %d) read: %s", custname, 1728, len(cstr(o)), strerror(errnoOf(err)))
			}
			if r > 0 {
				o = append(o, buf[:r]...)
			} else {
				pco = unix.Close(out)
				rbs.Clear(out)
				eoo = true
			}
		}
		if rcs.IsSet(errfd) {
			r, err := unix.Read(errfd, buf)
			if err != nil {
				mathError("%s: u_pfe.c: %d: (err, %d) read: %s", custname, 1747, len(cstr(e)), strerror(errnoOf(err)))
			}
			if r > 0 {
				e = append(e, buf[:r]...)
			} else {
				pce = unix.Close(errfd)
				rbs.Clear(errfd)
				eoe = true
			}
		}
	}
	if pco != nil {
		pfeError(custname, 1766, "(out) close", pco)
	}
	if pce != nil {
		pfeError(custname, 1769, "(err) close", pce)
	}
	var stt unix.WaitStatus
	if _, err := unix.Wait4(pid, &stt, 0, nil); err != nil {
		pfeError(custname, 1775, "wait4", err)
	}
	status := 0
	if stt.Exited() {
		status += stt.ExitStatus()
	}
	if stt.Stopped() {
		status += 128 + int(stt.StopSignal())
	}
	if stt.Signaled() {
		status += 128 + int(stt.Signal())
	}
	list := listalloc()
	n := pfeNum(status)
	insertlistlast(list, &n)
	for _, b := range [][]byte{o, e} {
		var sv Value
		sv.vType = V_STR
		sv.setStr(makestring(cstr(b)))
		insertlistlast(list, &sv)
	}
	var result Value
	result.vType = V_LIST
	result.setList(list)
	return result
}

func uVaddGetpid(name string, count int, vals []*Value) Value {
	return pfeNum(os.Getpid())
}

func uVaddGetppid(name string, count int, vals []*Value) Value {
	return pfeNum(os.Getppid())
}

func uVaddGetcwd(name string, count int, vals []*Value) Value {
	dir, err := os.Getwd()
	if err != nil {
		pfeError("getcwd", 1862, "", err)
	}
	return pfeStrIndex(dir)
}

func uVaddInputname(name string, count int, vals []*Value) Value {
	buf := inputname()
	if buf == "" {
		buf = tern(inputisterminal(), "<terminal>", "<anonymous>")
	}
	return pfeStrIndex(buf)
}

// posixDirname behaves like dirname(3) from libgen.h.  basename(3) is
// path.Base, but path.Dir would also clean the path.
func posixDirname(p string) string {
	if p == "" {
		return "."
	}
	p = strings.TrimRight(p, "/")
	if p == "" {
		return "/"
	}
	i := strings.LastIndexByte(p, '/')
	if i < 0 {
		return "."
	}
	p = strings.TrimRight(p[:i], "/")
	if p == "" {
		return "/"
	}
	return p
}

func uVaddBasename(name string, count int, vals []*Value) Value {
	pfeTypeRequire("basename", vals, 0, "path", V_STR)
	return pfeStrIndex(path.Base(vals[0].vStr().text()))
}

func uVaddDirname(name string, count int, vals []*Value) Value {
	pfeTypeRequire("dirname", vals, 0, "path", V_STR)
	return pfeStrIndex(posixDirname(vals[0].vStr().text()))
}

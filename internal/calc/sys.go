package calc

import (
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

// rusageTimes returns the user and system time used by the process as
// (seconds, microseconds) pairs.
func rusageTimes() (us, uu, ss, su int64, ok bool) {
	var r syscall.Rusage
	if syscall.Getrusage(syscall.RUSAGE_SELF, &r) != nil {
		return 0, 0, 0, 0, false
	}
	return int64(r.Utime.Sec), int64(r.Utime.Usec), int64(r.Stime.Sec), int64(r.Stime.Usec), true //nolint:unconvert // the field type depends on the architecture
}

func tvToQ(sec, usec int64) *Number {
	return qqadd(itoq(int(sec)), iitoq(int(usec), 1000000))
}

// ctimeNow formats the current time like C ctime(3).
func ctimeNow() string {
	return time.Now().Format("Mon Jan _2 15:04:05 2006") + "\n"
}

func isupper(c byte) bool { return c >= 'A' && c <= 'Z' }
func islower(c byte) bool { return c >= 'a' && c <= 'z' }
func isalpha(c byte) bool { return isupper(c) || islower(c) }
func isalnum(c byte) bool { return isalpha(c) || isdigit(c) }
func iscntrl(c byte) bool { return c < 32 || c == 127 }
func isgraph(c byte) bool { return c > 32 && c < 127 }
func isprint(c byte) bool { return c >= 32 && c < 127 }
func ispunct(c byte) bool { return isgraph(c) && !isalnum(c) }
func isspace(c byte) bool { return c == ' ' || c >= '\t' && c <= '\r' }

// csleep sleeps like sleep(3); an interrupt ends it early and the
// remaining seconds are returned.
func csleep(sec int) int {
	end := time.Now().Add(time.Duration(sec) * time.Second)
	for time.Now().Before(end) {
		if abortlevel.Load() > 0 {
			return int(time.Until(end).Seconds() + 0.999)
		}
		time.Sleep(10 * time.Millisecond)
	}
	return 0
}

func usleep(usec int) { time.Sleep(time.Duration(usec) * time.Microsecond) }

var savedTermios = map[int]*unix.Termios{}

// calcTty puts a terminal in non-canonical mode without echo.
func calcTty(fd int) bool {
	orig, ok := savedTermios[fd]
	if !ok {
		t, err := unix.IoctlGetTermios(fd, ioctlGetTermios)
		if err != nil {
			if conf.calcDebug&CALCDBG_TTY != 0 {
				printf("calc_tty: Cannot tcgetattr fd %d\n", fd)
			}
			return false
		}
		orig = t
	}
	cur := *orig
	cur.Lflag &^= unix.ECHO | unix.ECHOE | unix.ECHOK | unix.ICANON
	cur.Iflag |= unix.ISTRIP
	cur.Cc[unix.VMIN] = 1
	cur.Cc[unix.VTIME] = 0
	if err := unix.IoctlSetTermios(fd, ioctlSetTermios, &cur); err != nil {
		if conf.calcDebug&CALCDBG_TTY != 0 {
			printf("calc_tty: Cannot tcsetattr fd %d\n", fd)
		}
		return false
	}
	if conf.calcDebug&CALCDBG_TTY != 0 {
		printf("calc_tty: stty -ECHO -ECHOE -ECHOK -ICANON +ISTRIP VMIN=1 VTIME=0: fd %d\n", fd)
	}
	savedTermios[fd] = orig
	return true
}

// origTty restores the terminal state saved by calcTty.
func origTty(fd int) bool {
	orig, ok := savedTermios[fd]
	if !ok {
		return false
	}
	if unix.IoctlSetTermios(fd, ioctlSetTermios, orig) != nil {
		return false
	}
	delete(savedTermios, fd)
	return true
}

package calc

// The table of custom functions, in the order of custom/custtbl.c.
func init() {
	cust = []customFunc{
		{"argv", "information about its args, returns arg count", 0, MAX_CUSTOM_ARGS, cArgv},
		{"devnull", "does nothing", 0, MAX_CUSTOM_ARGS, cDevnull},
		{"help", "help for custom functions", 1, 1, cHelp},
		{"sysinfo", "return a calc #define value", 0, 1, cSysinfo},
		{"pzasusb8", "print ZVALUE as uint8_t", 0, 1, cPzasusb8},
		{"pmodm127", "calculate q mod 2^(2^127-1)", 1, 1, cPmodm127},
		{"register", "get or set customer registers", 1, 2, cRegister},
		{"fork", "create process", 0, 0, uPfeFork},
		{"pipe", "create descriptor pair for interprocess communication", 0, 0, uPfePipe},
		{"dup", "duplicate a file descriptor", 1, 1, uPfeDup},
		{"dup2", "duplicate a file descriptor", 2, 2, uPfeDup2},
		{"close", "remove a file descriptor", 1, 1, uPfeClose},
		{"execvp", "execute a file", 2, 2, uPfeExecvp},
		{"write", "write output", 2, 2, uPfeWrite},
		{"read", "read input", 1, 2, uPfeRead},
		{"select", "examine file descriptors", 3, 4, uPfeSelect},
		{"poll", "synchronous I/O multiplexing", 2, 3, uPfePoll},
		{"wait4", "wait for process", 1, 4, uPfeWait4},
		{"pfe", "pipe/fork/exec", 4, 4, uPfePfe},
		{"pwrite", "write and close", 2, 2, uPfePwrite},
		{"pread", "read until eof, close and wait for exit status", 3, 3, uPfePread},
		{"getpid", "get calling process identification", 0, 0, uVaddGetpid},
		{"getppid", "get parent process identification", 0, 0, uVaddGetppid},
		{"getcwd", "get working directory pathname", 0, 0, uVaddGetcwd},
		{"inputname", "get name of input", 0, 0, uVaddInputname},
		{"basename", "extract the base portion of a pathname", 1, 1, uVaddBasename},
		{"dirname", "extract the directory part of a pathname", 1, 1, uVaddDirname},
	}
}

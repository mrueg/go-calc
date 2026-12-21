package calc

import (
	"bufio"
	"os"
	"os/exec"
	"strings"

	"golang.org/x/term"
)

// helpAlias maps help topics to the names of their help files.
var helpAlias = map[string]string{
	"=":            "address",
	"->":           "arrow",
	"*":            "dereference",
	"%":            "mod",
	".":            "oldvalue",
	"#":            "pound",
	"//":           "quo",
	"COPYING_LGPL": "COPYING-LGPL",
	"COPYLEFT":     "copyright",
	"COPYRIGHT":    "copyright",
	"Copyleft":     "copyright",
	"Copyright":    "copyright",
	"abort":        "command",
	"cd":           "command",
	"copy":         "blkcpy",
	"copying":      "COPYING",
	"copying-lgpl": "COPYING-LGPL",
	"define":       "command",
	"dm2d":         "dms2d",
	"exit":         "command",
	"gm2g":         "gms2g",
	"hm2d":         "hms2d",
	"man":          "calc",
	"question":     "questions",
	"quit":         "command",
	"read":         "command",
	"release":      "releases",
	"show":         "command",
	"stdlib":       "resource",
	"usage":        "calc",
	"write":        "command",
}

// Copyright is the license notice shown by "help copyright".
const Copyright = "\n" +
	"calc - arbitrary precision calculator\n" +
	"\n" +
	"Copyright (C) 1999-2026  David I. Bell, Landon Curt Noll and Ernest Bowen\n" +
	"\n" +
	"Initial author:  David I. Bell\n" +
	"\n" +
	"Calc is open software; you can redistribute it and/or modify it under\n" +
	"the terms of the version 2.1 of the GNU Lesser General Public License\n" +
	"as published by the Free Software Foundation.\n" +
	"\n" +
	"Please see the file COPYING, or use the calc command:\n" +
	"\n" +
	"\thelp copying\n" +
	"\n" +
	"for important copyright and license information!\n"

// pageFile shows a help file, leaving out lines that start with ##.  The
// text goes through the pager if standard output is a terminal.
func pageFile(stream *File) {
	var text strings.Builder
	var line []byte
	for {
		c := stream.getc()
		if c != EOF {
			line = append(line, byte(c))
		}
		if c == '\n' || c == EOF && len(line) > 0 {
			if !(len(line) >= 2 && line[0] == '#' && line[1] == '#') {
				text.Write(line)
			}
			line = line[:0]
		}
		if c == EOF {
			break
		}
	}
	stdout.flush()
	if pager != "" && term.IsTerminal(int(os.Stdout.Fd())) {
		cmd := exec.Command("/bin/sh", "-c", pager)
		cmd.Stdin = strings.NewReader(text.String())
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		if err := cmd.Run(); err == nil || cmd.ProcessState != nil {
			return
		}
		eprintf("unable form pipe to pager: %s", pager)
		return
	}
	w := bufio.NewWriter(os.Stdout)
	_, _ = w.WriteString(text.String())
	_ = w.Flush()
}

// givehelp shows the help file for a topic.
func givehelp(typ string) {
	if !allowExec || !allowRead {
		eprintf("sorry, help is only allowed with -m mode 5 or 7\n")
		return
	}
	if typ == "" {
		typ = DEFAULTCALCHELP
	}
	if f, ok := helpAlias[typ]; ok {
		typ = f
	}
	if strings.Contains(typ, "/.") || strings.HasPrefix(typ, ".") {
		eprintf("bad help name\n")
		return
	}
	for _, c := range []byte(typ) {
		if strings.IndexByte("+,-./_", c) < 0 && !isletter(c) && !isdigit(c) {
			eprintf("bogus char in help name\n")
			return
		}
	}
	if typ == "copyright" {
		stdout.puts(Copyright)
		stdout.flush()
		return
	}
	stream, err := fopen(calcHelpdir+"/"+typ, "r")
	if err != nil {
		stream, err = fopen(calcCustomhelp+"/"+typ, "r")
	}
	if err != nil {
		msg := err.Error()
		if pe, ok := err.(*os.PathError); ok {
			msg = pe.Err.Error()
		}
		eprintf("unable to open help file: %s - %s\n", typ, capitalize(msg))
		return
	}
	pageFile(stream)
	stream.close()
}

// capitalize makes the first letter upper case, as strerror does.
func capitalize(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

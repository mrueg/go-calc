package calc

import (
	"embed"
	"io/fs"
)

// shareFiles are the calc resource files (the cal library and the help
// files) as upstream installs them in /usr/share/calc.  They are used when
// a file below that directory is not found on disk.
//
//go:embed all:share
var shareFiles embed.FS

func init() {
	sub, err := fs.Sub(shareFiles, "share")
	if err == nil {
		embeddedFS = sub
	}
}

// The runtime would otherwise keep the cgroup CPU limit file open on a low
// descriptor; calc's files are to get the descriptor numbers they get in C,
// as fileno() shows them.

//go:debug updatemaxprocs=0
//go:debug containermaxprocs=0

// Command calc is an arbitrary precision calculator, a Go port of
// calc by David I. Bell, Landon Curt Noll and others.
package main

import (
	"os"

	"github.com/mrueg/go-calc/internal/calc"
)

func main() {
	os.Exit(calc.Main(os.Args))
}

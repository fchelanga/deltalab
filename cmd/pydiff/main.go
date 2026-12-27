// Command pydiff ports the four output modes of CPython Tools/scripts/diff.py.
package main

import (
	"github.com/neliusmaina1905/deltalab/internal/cli"
	"os"
)

func main() { os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr)) }

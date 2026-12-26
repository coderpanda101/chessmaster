package main

import (
	"fmt"
	"os"

	"github.com/coderpanda101/chessmaster/internal/terminal"
)

var version = "dev" // Set by the Go linker for release builds.

func main() {
	var err error
	if len(os.Args) == 2 && os.Args[1] == "--version" {
		_, err = fmt.Fprintln(os.Stdout, "Chessmaster", version)
	} else {
		err = terminal.Run(os.Stdin, os.Stdout)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

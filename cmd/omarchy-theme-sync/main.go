package main

import (
	"fmt"
	"io"
	"os"

	"github.com/prepin/omarchy-theme-sync/internal/app/cli"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stderr))
}

func run(args []string, stderr io.Writer) int {
	if err := cli.Run(args); err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}

	return 0
}

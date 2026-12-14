package main

import (
	"fmt"
	"io"
	"os"

	"github.com/xenos76/kubectl-crdlist/internal/cmd"
)

var (
	executeFn = cmd.Execute
	exitFn    = os.Exit
)

func run(stderr io.Writer) int {
	if err := executeFn(); err != nil {
		_, _ = fmt.Fprintf(stderr, "Error: %v\n", err)

		return 1
	}

	return 0
}

func main() {
	if code := run(os.Stderr); code != 0 {
		exitFn(code)
	}
}

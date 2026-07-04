package main

import (
	"fmt"
	"os"

	"github.com/rishabh/codex-auth-tui/internal/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
